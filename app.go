package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"mochiclip/internal/animskill"
	"mochiclip/internal/editor"
	"mochiclip/internal/imagegen"
	"mochiclip/internal/llm"
	"mochiclip/internal/mcpserver"
	"mochiclip/internal/mediaagent"
	"mochiclip/internal/pipeline"
	"mochiclip/internal/postskill"
	"mochiclip/internal/publisher"
	"mochiclip/internal/scheduler"
	"mochiclip/internal/stock"
	"mochiclip/internal/store"
	"mochiclip/internal/tts"
	"mochiclip/internal/videogen"
	"mochiclip/internal/webrender"
)

type App struct {
	ctx         context.Context
	store       *store.Store
	scheduler   *scheduler.Scheduler
	pub         *publisher.NativeRodPublisher
	callbackHub *mediaagent.CallbackHub
	dataDir     string

	mu            sync.Mutex
	cancels       map[string]context.CancelFunc
	mcpSrv        *mcpserver.Server
	mcpHTTPServer *http.Server
	mcpHTTPPort   int
}

func NewApp() *App {
	dataDir, err := store.ResolveDataDir()
	if err != nil {
		dataDir = filepath.Join(".", "data")
	}
	return &App{
		dataDir:     dataDir,
		pub:         publisher.NewNativeRodPublisher(dataDir, "", false, ""),
		callbackHub: mediaagent.NewCallbackHub(),
		cancels:     make(map[string]context.CancelFunc),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	st, err := store.Open(a.dataDir)
	if err != nil {
		wailsRuntime.LogErrorf(ctx, "MochiClip store open failed: %v", err)
		return
	}
	a.store = st

	a.scheduler = scheduler.New(st, a.currentPublisher, func(job store.PublishJob) {
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "publish:updated", job)
		}
	})
	a.scheduler.Start(ctx)
	a.RestartMCPHTTPServerIfNeeded()
}

func (a *App) shutdown(_ context.Context) {
	a.stopMCPHTTPServer()
	if a.scheduler != nil {
		a.scheduler.Stop()
	}
	if a.callbackHub != nil {
		a.callbackHub.Close()
	}
	a.mu.Lock()
	for id, fn := range a.cancels {
		fn()
		delete(a.cancels, id)
	}
	a.mu.Unlock()
	if a.store != nil {
		_ = a.store.Close()
	}
}

func (a *App) currentPublisher() publisher.Publisher {
	if a.store != nil {
		if cfg, err := a.store.GetSettings(); err == nil {
			a.pub.UpdateConfig(cfg.BrowserPath, cfg.PublishHeadless, cfg.ProxyURL)
		}
	}
	return a.pub
}

// MediaHandler serves /media/<relative-path> strictly jailed under dataDir,
// and /gallery/<relative-path> strictly jailed under GetEffectiveAutoDownloadDir().
func (a *App) MediaHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var rootDir, rel string
		switch {
		case strings.HasPrefix(r.URL.Path, "/media/"):
			rootDir = a.dataDir
			rel = strings.TrimPrefix(r.URL.Path, "/media/")
		case strings.HasPrefix(r.URL.Path, "/gallery/"):
			rootDir = a.GetEffectiveAutoDownloadDir()
			rel = strings.TrimPrefix(r.URL.Path, "/gallery/")
		default:
			http.NotFound(w, r)
			return
		}
		serveJailedFile(w, r, rootDir, rel)
	})
}

func serveJailedFile(w http.ResponseWriter, r *http.Request, rootDir, rel string) {
	rel = filepath.FromSlash(rel)
	if rel == "" || filepath.IsAbs(rel) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	baseAbs, err := filepath.Abs(rootDir)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	targetAbs, err := filepath.Abs(filepath.Join(baseAbs, rel))
	if err != nil || !strings.HasPrefix(strings.ToLower(targetAbs), strings.ToLower(baseAbs+string(filepath.Separator))) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if info, statErr := os.Stat(targetAbs); statErr != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, targetAbs)
}

func mediaRelURL(rootDir, prefix, absPath string) string {
	baseAbs, err := filepath.Abs(rootDir)
	if err != nil {
		return ""
	}
	targetAbs, err := filepath.Abs(absPath)
	if err != nil {
		return ""
	}
	rel, err := filepath.Rel(baseAbs, targetAbs)
	if err != nil || strings.HasPrefix(rel, "..") {
		return ""
	}
	return prefix + filepath.ToSlash(rel)
}

func (a *App) MediaURL(absPath string) string {
	if strings.TrimSpace(absPath) == "" {
		return ""
	}
	if u := mediaRelURL(a.dataDir, "/media/", absPath); u != "" {
		return u
	}
	return mediaRelURL(a.GetEffectiveAutoDownloadDir(), "/gallery/", absPath)
}

// GetAudioPreviewURL returns a sandboxed /media/ URL for any local audio file (<=50MB),
// caching files outside dataDir under data/cache/audio_preview/.
func (a *App) GetAudioPreviewURL(absPath string) (string, error) {
	p := strings.TrimSpace(absPath)
	if p == "" {
		return "", errors.New("音频路径为空")
	}
	if u := a.MediaURL(p); u != "" {
		return u, nil
	}
	info, err := os.Stat(p)
	if err != nil || info.IsDir() {
		return "", fmt.Errorf("无法读取音频文件: %w", err)
	}
	const maxSize = 50 << 20
	if info.Size() > maxSize {
		return "", errors.New("音频文件超过 50MB 试听限制")
	}
	ext := strings.ToLower(filepath.Ext(p))
	switch ext {
	case ".mp3", ".wav", ".m4a", ".aac", ".ogg", ".flac":
	default:
		return "", fmt.Errorf("不支持的音频格式: %s", ext)
	}
	cacheDir := filepath.Join(a.dataDir, "cache", "audio_preview")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d", filepath.Clean(p), info.Size(), info.ModTime().UnixNano())))
	dst := filepath.Join(cacheDir, hex.EncodeToString(sum[:12])+ext)
	if _, statErr := os.Stat(dst); statErr != nil {
		src, oErr := os.Open(p)
		if oErr != nil {
			return "", oErr
		}
		defer src.Close()
		out, cErr := os.Create(dst)
		if cErr != nil {
			return "", cErr
		}
		_, cpErr := io.Copy(out, io.LimitReader(src, maxSize+1))
		clErr := out.Close()
		if cpErr != nil || clErr != nil {
			_ = os.Remove(dst)
			if cpErr != nil {
				return "", cpErr
			}
			return "", clErr
		}
	}
	u := a.MediaURL(dst)
	if u == "" {
		return "", errors.New("无法生成音频预览地址")
	}
	return u, nil
}

// Window controls

func (a *App) WindowMinimise() {
	if a.ctx != nil {
		wailsRuntime.WindowMinimise(a.ctx)
	}
}

func (a *App) WindowToggleMaximise() {
	if a.ctx != nil {
		wailsRuntime.WindowToggleMaximise(a.ctx)
	}
}

func (a *App) WindowClose() {
	if a.ctx != nil {
		wailsRuntime.Quit(a.ctx)
	}
}

func (a *App) OpenPathInExplorer(path string) {
	p := strings.TrimSpace(path)
	if p == "" {
		p = a.dataDir
	}
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	p = filepath.Clean(p)
	info, err := os.Stat(p)
	if err != nil {
		p = a.dataDir
		if abs, aErr := filepath.Abs(p); aErr == nil {
			p = filepath.Clean(abs)
		}
		_ = os.MkdirAll(p, 0o755)
		_ = openPathOS(p, true)
		return
	}
	_ = openPathOS(p, info.IsDir())
}

func (a *App) OpenOutputsDir() {
	dir := filepath.Join(a.dataDir, "outputs")
	_ = os.MkdirAll(dir, 0o755)
	a.OpenPathInExplorer(dir)
}

func (a *App) GetEffectiveAutoDownloadDir() string {
	configured := ""
	if a.store != nil {
		if cfg, err := a.store.GetSettings(); err == nil {
			configured = cfg.AutoDownloadDir
		}
	}
	dir := store.ResolveAutoDownloadDir(a.dataDir, configured)
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func (a *App) OpenAutoDownloadDir() {
	a.OpenPathInExplorer(a.GetEffectiveAutoDownloadDir())
}

func (a *App) SelectMediaFiles(kind string) ([]string, error) {
	title := "选择参考图片"
	filter := wailsRuntime.FileFilter{
		DisplayName: "图片文件 (*.png, *.jpg, *.jpeg, *.webp)",
		Pattern:     "*.png;*.jpg;*.jpeg;*.webp",
	}
	switch kind {
	case "video":
		title = "选择参考视频"
		filter = wailsRuntime.FileFilter{
			DisplayName: "视频文件 (*.mp4, *.mov, *.webm)",
			Pattern:     "*.mp4;*.mov;*.webm",
		}
	case "audio":
		title = "选择参考音频"
		filter = wailsRuntime.FileFilter{
			DisplayName: "音频文件 (*.mp3, *.wav, *.m4a, *.ogg)",
			Pattern:     "*.mp3;*.wav;*.m4a;*.ogg",
		}
	}
	paths, err := wailsRuntime.OpenMultipleFilesDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title:            title,
		DefaultDirectory: a.dialogDefaultDir(""),
		Filters:          []wailsRuntime.FileFilter{filter},
	})
	if err != nil {
		return nil, err
	}
	if paths == nil {
		return []string{}, nil
	}
	return paths, nil
}

func (a *App) ListSupportedPlatforms() []publisher.PlatformSpec {
	return publisher.SupportedPlatforms()
}

func (a *App) dialogDefaultDir(hint string) string {
	for _, cand := range []string{hint, a.dataDir} {
		if cand != "" {
			if info, err := os.Stat(cand); err == nil && info.IsDir() {
				return cand
			}
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	return "."
}

func (a *App) SelectDirectory(title string, defaultDir string) (string, error) {
	return wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title:            title,
		DefaultDirectory: a.dialogDefaultDir(defaultDir),
	})
}

func (a *App) SelectAudioFile() (string, error) {
	return wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title:            "选择音频文件",
		DefaultDirectory: a.dialogDefaultDir(""),
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "音频文件 (*.mp3, *.wav, *.m4a, *.flac)", Pattern: "*.mp3;*.wav;*.m4a;*.flac"},
		},
	})
}

func (a *App) SelectImageFile() (string, error) {
	return wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title:            "选择图片文件",
		DefaultDirectory: a.dialogDefaultDir(""),
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "图片文件 (*.jpg, *.jpeg, *.png, *.webp)", Pattern: "*.jpg;*.jpeg;*.png;*.webp"},
		},
	})
}

func (a *App) SelectVideoFile() (string, error) {
	return wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title:            "选择视频文件",
		DefaultDirectory: a.dialogDefaultDir(""),
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "视频文件 (*.mp4, *.mov, *.mkv, *.webm, *.avi, *.m4v)", Pattern: "*.mp4;*.mov;*.mkv;*.webm;*.avi;*.m4v"},
		},
	})
}

func (a *App) SaveTextFile(defaultName, content string) (string, error) {
	outPath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:            "导出文件",
		DefaultDirectory: a.dialogDefaultDir(""),
		DefaultFilename:  defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "JSON 文件 (*.json)", Pattern: "*.json"},
			{DisplayName: "文本文件 (*.txt, *.md)", Pattern: "*.txt;*.md"},
		},
	})
	if err != nil || strings.TrimSpace(outPath) == "" {
		return "", err
	}
	if err := os.WriteFile(outPath, []byte(content), 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

func (a *App) SelectExecutable(title string) (string, error) {
	return wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title:            title,
		DefaultDirectory: a.dialogDefaultDir(""),
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "可执行文件 (*.exe, *)", Pattern: "*.exe;*"},
		},
	})
}

// Settings & Environment

func (a *App) GetSettings() (store.AppSettings, error) {
	if a.store == nil {
		return store.DefaultSettings(), errors.New("store not ready")
	}
	return a.store.GetSettings()
}

func (a *App) SaveSettings(cfg store.AppSettings) error {
	if a.store == nil {
		return errors.New("store not ready")
	}
	if err := a.store.SaveSettings(cfg); err != nil {
		return err
	}
	a.RestartMCPHTTPServerIfNeeded()
	return nil
}

func normalizeMCPPort(port int) int {
	if port <= 0 || port > 65535 {
		return 18765
	}
	return port
}

func (a *App) stopMCPHTTPServer() {
	a.mu.Lock()
	srv := a.mcpHTTPServer
	a.mcpHTTPServer = nil
	a.mcpHTTPPort = 0
	a.mu.Unlock()
	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
}

func (a *App) RestartMCPHTTPServerIfNeeded() {
	cfg := store.DefaultSettings()
	if a.store != nil {
		if c, err := a.store.GetSettings(); err == nil {
			cfg = c
		}
	}
	if !cfg.MCPHTTPEnabled {
		a.stopMCPHTTPServer()
		return
	}
	port := normalizeMCPPort(cfg.MCPHTTPPort)
	a.mu.Lock()
	if a.mcpHTTPServer != nil && a.mcpHTTPPort == port {
		a.mu.Unlock()
		return
	}
	oldSrv := a.mcpHTTPServer
	a.mcpHTTPServer = nil
	a.mcpHTTPPort = 0
	if a.mcpSrv == nil {
		a.mcpSrv = mcpserver.New(a.MCPBackend(), mcpserver.ServerInfo{
			Name:    "MochiClip",
			Version: "1.0.0",
		})
	}
	handler := a.mcpSrv.HTTPHandler()
	a.mu.Unlock()

	if oldSrv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = oldSrv.Shutdown(ctx)
		cancel()
	}

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		msg := fmt.Sprintf("MochiClip MCP HTTP server failed to bind %s: %v", addr, err)
		if a.ctx != nil {
			wailsRuntime.LogErrorf(a.ctx, "%s", msg)
		} else {
			log.Println(msg)
		}
		return
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	a.mu.Lock()
	a.mcpHTTPServer = srv
	a.mcpHTTPPort = port
	a.mu.Unlock()

	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			msg := fmt.Sprintf("MochiClip MCP HTTP server error: %v", err)
			if a.ctx != nil {
				wailsRuntime.LogErrorf(a.ctx, "%s", msg)
			} else {
				log.Println(msg)
			}
		}
	}()
}

func (a *App) GetDataDir() string {
	return a.dataDir
}

func (a *App) GetMediaEnv() editor.MediaEnv {
	cfg := store.DefaultSettings()
	if a.store != nil {
		if c, err := a.store.GetSettings(); err == nil {
			cfg = c
		}
	}
	return editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
}

func (a *App) InstallFFmpeg() (editor.MediaEnv, error) {
	binDir := filepath.Join(filepath.Dir(a.dataDir), "bin")
	if cwd, err := os.Getwd(); err == nil {
		if _, statErr := os.Stat(filepath.Join(cwd, "go.mod")); statErr == nil {
			binDir = filepath.Join(cwd, "bin")
		}
	}
	ff, fp, err := editor.InstallPortableFFmpeg(context.Background(), binDir, func(pct float64, msg string) {
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "ffmpeg:download", map[string]any{"percent": pct, "message": msg})
		}
	})
	if err != nil {
		return editor.MediaEnv{}, err
	}
	if a.store != nil {
		if cfg, gErr := a.store.GetSettings(); gErr == nil {
			cfg.FFmpegPath = ff
			cfg.FFprobePath = fp
			_ = a.store.SaveSettings(cfg)
		}
	}
	return editor.DetectEnvironment(ff, fp), nil
}

func (a *App) ScanLocalMaterials(dir string) ([]stock.Material, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, nil
	}
	return stock.ScanLocalMaterials(dir)
}

func (a *App) GetPublisherSetup() publisher.SetupStatus {
	return a.currentPublisher().CheckSetup(context.Background())
}

func (a *App) GetLLMPresets() []llm.Preset           { return llm.Presets() }
func (a *App) GetImageGenPresets() []imagegen.Preset { return imagegen.Presets() }
func (a *App) GetVideoGenPresets() []videogen.Preset { return videogen.Presets() }
func (a *App) GetAnimPresets() []webrender.AnimPreset { return webrender.Presets() }
func (a *App) ListPostingSkills() []postskill.Skill  { return postskill.BuiltinSkills() }

// LLM, TTS & ImageGen Testing

func (a *App) TestLLM(baseURL, apiKey, model string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	c := llm.NewClient(llm.Config{BaseURL: baseURL, APIKey: apiKey, Model: model})
	return c.TestConnection(ctx)
}

func (a *App) FetchLLMModels(baseURL, apiKey string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	c := llm.NewClient(llm.Config{BaseURL: baseURL, APIKey: apiKey})
	return c.ListModels(ctx)
}

func (a *App) ListLLMModels() ([]store.LLMModel, error) {
	return a.store.ListLLMModels()
}

func (a *App) SaveLLMModel(m store.LLMModel) (store.LLMModel, error) {
	m.BaseURL = llm.NormalizeBaseURL(m.BaseURL)
	m.Model = strings.TrimSpace(m.Model)
	if strings.TrimSpace(m.Name) == "" {
		m.Name = m.Model
	}
	if strings.TrimSpace(m.ID) == "" {
		m.ID = "llm-" + uuid.NewString()[:8]
	}
	if existing, err := a.store.ListLLMModels(); err == nil && len(existing) == 0 {
		m.IsDefault = true
	}
	if err := a.store.UpsertLLMModel(m); err != nil {
		return m, err
	}
	saved, err := a.store.GetLLMModel(m.ID)
	if err != nil {
		return m, nil
	}
	return *saved, nil
}

func (a *App) SetDefaultLLMModel(id string) error {
	return a.store.SetDefaultLLMModel(id)
}

func (a *App) DeleteLLMModel(id string) error {
	return a.store.DeleteLLMModel(id)
}

func (a *App) resolveLLMClient(preferredID string, cfg store.AppSettings) *llm.Client {
	if a.store != nil {
		if pid := strings.TrimSpace(preferredID); pid != "" {
			if m, err := a.store.GetLLMModel(pid); err == nil && m != nil && strings.TrimSpace(m.BaseURL) != "" {
				return llm.NewClient(llm.Config{BaseURL: m.BaseURL, APIKey: m.APIKey, Model: m.Model})
			}
		}
		if m, err := a.store.GetDefaultLLMModel(); err == nil && m != nil && strings.TrimSpace(m.BaseURL) != "" {
			return llm.NewClient(llm.Config{BaseURL: m.BaseURL, APIKey: m.APIKey, Model: m.Model})
		}
	}
	if strings.TrimSpace(cfg.LLMBaseURL) != "" {
		return llm.NewClient(llm.Config{BaseURL: cfg.LLMBaseURL, APIKey: cfg.LLMAPIKey, Model: cfg.LLMModel})
	}
	return nil
}

func (a *App) TestImageGen(baseURL, apiKey, model, size string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	ig := imagegen.NewClient(imagegen.Config{BaseURL: baseURL, APIKey: apiKey, Model: model, Size: size})
	out := filepath.Join(a.dataDir, "work", "test_imagegen.png")
	if _, err := ig.Generate(ctx, "Minimalist Apple white desk with a cup of coffee, soft daylight", size, out); err != nil {
		return "", err
	}
	return a.MediaURL(out) + fmt.Sprintf("?t=%d", time.Now().UnixMilli()), nil
}

func (a *App) GenerateScript(req llm.GenerateRequest) (*llm.ScriptPlan, error) {
	cfg, err := a.store.GetSettings()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.CopySkillRule) == "" && strings.TrimSpace(req.CopySkillID) != "" {
		if sk, sErr := a.store.GetCopySkill(req.CopySkillID); sErr == nil && sk != nil {
			req.CopySkillRule = sk.SystemRule
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	c := a.resolveLLMClient("", cfg)
	if c == nil {
		return nil, errors.New("请先在设置添加并启用一个 LLM 对话模型")
	}
	return c.GeneratePlan(ctx, req)
}

// Copy Skills (editable script / copywriting / prompt skills)

func (a *App) ListCopySkills() ([]store.CopySkill, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	return a.store.ListCopySkills()
}

func (a *App) SaveCopySkill(sk store.CopySkill) (store.CopySkill, error) {
	if a.store == nil {
		return sk, errors.New("store not ready")
	}
	if strings.TrimSpace(sk.ID) == "" {
		sk.ID = "copy-" + uuid.NewString()[:8]
	}
	if err := a.store.UpsertCopySkill(sk); err != nil {
		return sk, err
	}
	saved, err := a.store.GetCopySkill(sk.ID)
	if err != nil {
		return sk, nil
	}
	return *saved, nil
}

func (a *App) DeleteCopySkill(id string) error {
	if a.store == nil {
		return errors.New("store not ready")
	}
	return a.store.DeleteCopySkill(id)
}

func (a *App) ListVoices() []tts.VoiceOption {
	return tts.DefaultVoices()
}

func (a *App) FetchOnlineEdgeVoices() ([]tts.VoiceOption, error) {
	proxy := ""
	if a.store != nil {
		if cfg, err := a.store.GetSettings(); err == nil {
			proxy = cfg.ProxyURL
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	list, err := tts.FetchEdgeVoices(ctx, proxy)
	if err != nil {
		return nil, err
	}
	// Append offline Windows SAPI fallback voices at the bottom.
	for _, v := range tts.DefaultVoices() {
		if v.Provider == "local_sapi" {
			list = append(list, v)
		}
	}
	return list, nil
}

type ExportVoiceRequest struct {
	Text     string `json:"text"`
	Provider string `json:"provider"` // edge | openai | local_sapi | custom_http
	Voice    string `json:"voice"`
	Rate     string `json:"rate"`
	Pitch    string `json:"pitch"`
}

type ExportedAudioDTO struct {
	Name        string  `json:"name"`
	FilePath    string  `json:"filePath"`
	AudioURL    string  `json:"audioURL"`
	SizeBytes   int64   `json:"sizeBytes"`
	DurationSec float64 `json:"durationSec"`
	CreatedAt   string  `json:"createdAt"`
}

type ExportVoiceResult struct {
	ExportedAudioDTO
	ProviderUsed string `json:"providerUsed"`
	FallbackNote string `json:"fallbackNote"`
}

func (a *App) ExportVoiceAudio(req ExportVoiceRequest) (ExportVoiceResult, error) {
	cfg := store.DefaultSettings()
	if a.store != nil {
		if c, err := a.store.GetSettings(); err == nil {
			cfg = c
		}
	}
	if strings.TrimSpace(req.Text) == "" {
		return ExportVoiceResult{}, errors.New("请输入要转成音频的文本")
	}
	provider := strings.TrimSpace(req.Provider)
	if provider == "" {
		provider = "edge"
	}
	voice := strings.TrimSpace(req.Voice)
	if voice == "" {
		voice = "zh-CN-XiaoxiaoNeural"
	}
	rate := strings.TrimSpace(req.Rate)
	if rate == "" {
		rate = "+0%"
	}
	pitch := strings.TrimSpace(req.Pitch)
	if pitch == "" {
		pitch = "+0Hz"
	}

	audioDir := filepath.Join(a.dataDir, "outputs", "audio")
	if err := os.MkdirAll(audioDir, 0o755); err != nil {
		return ExportVoiceResult{}, err
	}
	shortVoice := strings.TrimSuffix(voice, "Neural")
	if parts := strings.Split(shortVoice, "-"); len(parts) > 0 {
		shortVoice = parts[len(parts)-1]
	}
	shortVoice = strings.ReplaceAll(shortVoice, " ", "_")
	stamp := time.Now().Format("20060102_150405")
	outPath := filepath.Join(audioDir, fmt.Sprintf("voice_%s_%s.mp3", shortVoice, stamp))

	env := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	res, err := tts.Synthesize(ctx, tts.SynthesizeOptions{
		Provider:             provider,
		Text:                 req.Text,
		Voice:                voice,
		Rate:                 rate,
		Pitch:                pitch,
		EdgeChromiumVersion:  cfg.EdgeChromiumVersion,
		ProxyURL:             cfg.ProxyURL,
		OutPath:              outPath,
		OpenAIBaseURL:        cfg.OpenAITTSURL,
		OpenAIAPIKey:         cfg.OpenAITTSKey,
		OpenAIModel:          cfg.OpenAITTSModel,
		OpenAIVoice:          cfg.OpenAITTSVoice,
		CustomTTSURL:         cfg.CustomTTSURL,
		CustomTTSHeadersJSON: cfg.CustomTTSHeadersJSON,
		JianyingDeviceID:     cfg.JianyingDeviceID,
		JianyingIID:          cfg.JianyingIID,
		FFmpegPath:           env.FFmpegPath,
		AllowOfflineFallback: false,
		ProbeDuration: func(p string) (float64, error) {
			return editor.ProbeDuration(ctx, env.FFprobePath, p)
		},
	})
	if err != nil {
		return ExportVoiceResult{}, err
	}
	info, _ := os.Stat(res.AudioPath)
	var sz int64
	if info != nil {
		sz = info.Size()
	}
	return ExportVoiceResult{
		ExportedAudioDTO: ExportedAudioDTO{
			Name:        filepath.Base(res.AudioPath),
			FilePath:    res.AudioPath,
			AudioURL:    a.MediaURL(res.AudioPath),
			SizeBytes:   sz,
			DurationSec: res.DurationSec,
			CreatedAt:   time.Now().Format(time.RFC3339),
		},
		ProviderUsed: res.ProviderUsed,
		FallbackNote: res.FallbackNote,
	}, nil
}

func (a *App) ListExportedAudios() ([]ExportedAudioDTO, error) {
	audioDir := filepath.Join(a.dataDir, "outputs", "audio")
	entries, err := os.ReadDir(audioDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []ExportedAudioDTO{}, nil
		}
		return nil, err
	}
	out := make([]ExportedAudioDTO, 0, len(entries))
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext != ".mp3" && ext != ".wav" && ext != ".m4a" {
			continue
		}
		fp := filepath.Join(audioDir, e.Name())
		info, iErr := e.Info()
		if iErr != nil {
			continue
		}
		out = append(out, ExportedAudioDTO{
			Name:      e.Name(),
			FilePath:  fp,
			AudioURL:  a.MediaURL(fp),
			SizeBytes: info.Size(),
			CreatedAt: info.ModTime().Format(time.RFC3339),
		})
	}
	return out, nil
}

func (a *App) DeleteExportedAudio(filePath string) error {
	audioDir, _ := filepath.Abs(filepath.Join(a.dataDir, "outputs", "audio"))
	target, _ := filepath.Abs(filePath)
	if audioDir == "" || !strings.HasPrefix(strings.ToLower(target), strings.ToLower(audioDir+string(filepath.Separator))) {
		return errors.New("只能删除音频导出目录内的文件")
	}
	return os.Remove(target)
}

type VoicePreviewResult struct {
	AudioURL     string `json:"audioURL"`
	ProviderUsed string `json:"providerUsed"`
	FallbackNote string `json:"fallbackNote"`
}

func (a *App) PreviewVoice(text, provider, voice, rate string) (VoicePreviewResult, error) {
	cfg, err := a.store.GetSettings()
	if err != nil {
		return VoicePreviewResult{}, err
	}
	if strings.TrimSpace(text) == "" {
		text = "你好，这是 MochiClip 的配音试听效果。"
	}
	if strings.TrimSpace(provider) == "" {
		provider = cfg.TTSProvider
	}
	outPath := filepath.Join(a.dataDir, "work", "preview.mp3")
	env := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := tts.Synthesize(ctx, tts.SynthesizeOptions{
		Provider:             provider,
		Text:                 text,
		Voice:                voice,
		Rate:                 rate,
		Pitch:                cfg.TTSPitch,
		EdgeChromiumVersion:  cfg.EdgeChromiumVersion,
		ProxyURL:             cfg.ProxyURL,
		OutPath:              outPath,
		OpenAIBaseURL:        cfg.OpenAITTSURL,
		OpenAIAPIKey:         cfg.OpenAITTSKey,
		OpenAIModel:          cfg.OpenAITTSModel,
		OpenAIVoice:          cfg.OpenAITTSVoice,
		CustomTTSURL:         cfg.CustomTTSURL,
		CustomTTSHeadersJSON: cfg.CustomTTSHeadersJSON,
		JianyingDeviceID:     cfg.JianyingDeviceID,
		JianyingIID:          cfg.JianyingIID,
		FFmpegPath:           env.FFmpegPath,
		AllowOfflineFallback: true,
	})
	if err != nil {
		return VoicePreviewResult{}, err
	}
	return VoicePreviewResult{
		AudioURL:     a.MediaURL(res.AudioPath) + fmt.Sprintf("?t=%d", time.Now().UnixMilli()),
		ProviderUsed: res.ProviderUsed,
		FallbackNote: res.FallbackNote,
	}, nil
}

// Mode 2: Web Animation HTML Preview / LLM Generation

func (a *App) GetAnimationPreviewHTML(style, title, script, aspect string) string {
	w, h := 720, 1280
	if aspect == "16:9" {
		w, h = 1280, 720
	}
	lines := tts.SplitIntoSentences(script)
	return webrender.BuildPresetHTML(style, title, lines, w, h)
}

func (a *App) loadAnimSkillInstructions(skillID string) string {
	if strings.TrimSpace(skillID) == "" {
		return ""
	}
	if dir, err := animskill.ResolveSkillsDir(a.dataDir); err == nil {
		if sk, sErr := animskill.Get(dir, skillID); sErr == nil {
			return sk.Instructions
		}
	}
	return ""
}

func (a *App) GenerateWebAnimationHTML(topic, visualStyle, script, skillID, aspect string, durationSec float64) (string, error) {
	cfg, err := a.store.GetSettings()
	if err != nil {
		return "", err
	}
	w, h := 720, 1280
	if aspect == "16:9" {
		w, h = 1280, 720
	}
	if durationSec <= 0 {
		durationSec = 15
	}
	skillInstructions := a.loadAnimSkillInstructions(skillID)
	var timedSegs []llm.TimedSegment
	if strings.TrimSpace(script) != "" {
		for _, cue := range tts.AllocateCues(script, durationSec) {
			timedSegs = append(timedSegs, llm.TimedSegment{StartSec: cue.StartSec, EndSec: cue.EndSec, Text: cue.Text})
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	c := a.resolveLLMClient("", cfg)
	if c == nil {
		return "", errors.New("请先在设置添加并启用一个 LLM 对话模型")
	}
	return c.GenerateWebAnimationHTML(ctx, topic, visualStyle, script, skillInstructions, timedSegs, w, h, durationSec)
}

// Animation Skills (curated GitHub SKILL.md files stored in skills/web-anim/)

func (a *App) GetAnimSkillsDir() (string, error) {
	return animskill.ResolveSkillsDir(a.dataDir)
}

func (a *App) ListAnimSkills() ([]animskill.Skill, error) {
	dir, err := animskill.ResolveSkillsDir(a.dataDir)
	if err != nil {
		return nil, err
	}
	return animskill.List(dir)
}

func (a *App) SaveAnimSkill(sk animskill.Skill) (animskill.Skill, error) {
	dir, err := animskill.ResolveSkillsDir(a.dataDir)
	if err != nil {
		return sk, err
	}
	return animskill.Save(dir, sk)
}

func (a *App) DeleteAnimSkill(id string) error {
	dir, err := animskill.ResolveSkillsDir(a.dataDir)
	if err != nil {
		return err
	}
	return animskill.Delete(dir, id)
}

// Multi-file & folder Skill import with strict frontmatter/JSON compliance validation.

type SkillImportError struct {
	File   string `json:"file"`
	Reason string `json:"reason"`
}

type SkillImportReport struct {
	Total       int                `json:"total"`
	Imported    int                `json:"imported"`
	Skipped     int                `json:"skipped"`
	Errors      []SkillImportError `json:"errors"`
	ImportedIDs []string           `json:"importedIDs"`
}

var skillSlugRe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

func (a *App) SelectSkillFiles() ([]string, error) {
	paths, err := wailsRuntime.OpenMultipleFilesDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title:            "选择 Skill 文件 (Markdown / JSON)",
		DefaultDirectory: a.dialogDefaultDir(""),
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Skill 文件 (*.md, *.json, *.txt)", Pattern: "*.md;*.json;*.txt"},
		},
	})
	if err != nil {
		return nil, err
	}
	if paths == nil {
		return []string{}, nil
	}
	return paths, nil
}

func slugifySkillID(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.Trim(skillSlugRe.ReplaceAllString(s, "-"), "-")
	return s
}

func parseAndValidateSkillFile(fp string) (animskill.Skill, error) {
	info, err := os.Stat(fp)
	if err != nil {
		return animskill.Skill{}, fmt.Errorf("无法读取文件: %v", err)
	}
	if info.IsDir() {
		return animskill.Skill{}, errors.New("目标是目录而非文件")
	}
	if info.Size() > 2<<20 {
		return animskill.Skill{}, errors.New("文件超过 2MB 限制")
	}
	rawBytes, err := os.ReadFile(fp)
	if err != nil {
		return animskill.Skill{}, fmt.Errorf("读取失败: %v", err)
	}
	ext := strings.ToLower(filepath.Ext(fp))
	baseName := strings.TrimSuffix(filepath.Base(fp), filepath.Ext(fp))
	fallbackID := baseName
	if strings.EqualFold(baseName, "SKILL") {
		parent := filepath.Base(filepath.Dir(fp))
		if parent != "" && parent != "." && parent != string(filepath.Separator) {
			fallbackID = parent
		}
	}

	var sk animskill.Skill
	switch ext {
	case ".json":
		var j struct {
			ID           string `json:"id"`
			Name         string `json:"name"`
			Source       string `json:"source"`
			Scope        string `json:"scope"`
			Family       string `json:"family"`
			Category     string `json:"category"`
			Preview      string `json:"preview"`
			Description  string `json:"description"`
			Instructions string `json:"instructions"`
			SystemRule   string `json:"systemRule"`
		}
		if err := json.Unmarshal(rawBytes, &j); err != nil {
			return animskill.Skill{}, fmt.Errorf("JSON 解析失败: %v", err)
		}
		if strings.TrimSpace(j.Name) == "" {
			return animskill.Skill{}, errors.New("缺少必填字段 name")
		}
		instr := strings.TrimSpace(j.Instructions)
		if instr == "" {
			instr = strings.TrimSpace(j.SystemRule)
		}
		sk = animskill.Skill{
			ID:           strings.TrimSpace(j.ID),
			Name:         strings.TrimSpace(j.Name),
			Source:       strings.TrimSpace(j.Source),
			Scope:        strings.ToLower(strings.TrimSpace(j.Scope)),
			Family:       strings.TrimSpace(j.Family),
			Category:     strings.TrimSpace(j.Category),
			Preview:      strings.TrimSpace(j.Preview),
			Description:  strings.TrimSpace(j.Description),
			Instructions: instr,
		}
		if sk.ID == "" {
			sk.ID = fallbackID
		}
	case ".md", ".txt":
		raw := strings.ReplaceAll(string(rawBytes), "\r\n", "\n")
		if strings.HasPrefix(raw, "---\n") && !strings.Contains(raw[4:], "\n---\n") && !strings.HasSuffix(raw[4:], "\n---") {
			return animskill.Skill{}, errors.New("YAML frontmatter 未正确闭合（缺少 ---）")
		}
		sk = animskill.ParseMarkdown(raw, fallbackID)
		if strings.HasPrefix(raw, "---\n") {
			if end := strings.Index(raw[4:], "\n---\n"); end != -1 {
				meta := raw[4 : 4+end]
				hasName := false
				for _, line := range strings.Split(meta, "\n") {
					k, v, ok := strings.Cut(line, ":")
					if !ok {
						continue
					}
					if strings.EqualFold(strings.TrimSpace(k), "name") && strings.TrimSpace(v) != "" {
						hasName = true
					}
				}
				if !hasName && strings.TrimSpace(sk.ID) == "" {
					return animskill.Skill{}, errors.New("YAML frontmatter 缺少 name 或 id")
				}
			}
		}
	default:
		return animskill.Skill{}, fmt.Errorf("不支持的文件扩展名: %s", ext)
	}

	if strings.TrimSpace(sk.Name) == "" {
		return animskill.Skill{}, errors.New("name 不能为空")
	}
	slug := slugifySkillID(sk.ID)
	if slug == "" {
		slug = slugifySkillID(sk.Name)
	}
	if slug == "" {
		return animskill.Skill{}, errors.New("无法生成合法的 Skill slug ID")
	}
	sk.ID = slug

	scope := strings.ToLower(strings.TrimSpace(sk.Scope))
	if scope == "" {
		scope = "both"
	}
	switch scope {
	case "web_anim", "ai_video", "both":
		sk.Scope = scope
	default:
		return animskill.Skill{}, fmt.Errorf("scope 非法 (%s)，仅允许 web_anim | ai_video | both", scope)
	}

	if utf8.RuneCountInString(strings.TrimSpace(sk.Instructions)) < 20 {
		return animskill.Skill{}, errors.New("instructions 正文长度不足 20 字符")
	}
	return sk, nil
}

func (a *App) ImportSkillsFromFiles(paths []string, target string) (SkillImportReport, error) {
	report := SkillImportReport{
		Errors:      []SkillImportError{},
		ImportedIDs: []string{},
	}
	target = strings.ToLower(strings.TrimSpace(target))
	if target != "copy" {
		target = "anim"
	}
	if target == "copy" && a.store == nil {
		return report, errors.New("数据库未就绪")
	}
	seen := make(map[string]bool)
	for _, rawPath := range paths {
		fp := strings.TrimSpace(rawPath)
		if fp == "" {
			continue
		}
		if seen[fp] {
			continue
		}
		seen[fp] = true
		report.Total++
		sk, err := parseAndValidateSkillFile(fp)
		if err != nil {
			report.Skipped++
			report.Errors = append(report.Errors, SkillImportError{File: fp, Reason: err.Error()})
			continue
		}
		if target == "copy" {
			cat := sk.Category
			if cat == "" {
				cat = "通用"
			}
			saved, saveErr := a.SaveCopySkill(store.CopySkill{
				ID:          sk.ID,
				Name:        sk.Name,
				Category:    cat,
				Description: sk.Description,
				SystemRule:  sk.Instructions,
				IsBuiltin:   false,
			})
			if saveErr != nil {
				report.Skipped++
				report.Errors = append(report.Errors, SkillImportError{File: fp, Reason: saveErr.Error()})
				continue
			}
			report.Imported++
			report.ImportedIDs = append(report.ImportedIDs, saved.ID)
		} else {
			saved, saveErr := a.SaveAnimSkill(sk)
			if saveErr != nil {
				report.Skipped++
				report.Errors = append(report.Errors, SkillImportError{File: fp, Reason: saveErr.Error()})
				continue
			}
			report.Imported++
			report.ImportedIDs = append(report.ImportedIDs, saved.ID)
		}
	}
	return report, nil
}

func (a *App) ImportSkillsFromDir(dir string, target string) (SkillImportReport, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return SkillImportReport{Errors: []SkillImportError{}, ImportedIDs: []string{}}, errors.New("目录路径为空")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return SkillImportReport{Errors: []SkillImportError{}, ImportedIDs: []string{}}, err
	}
	var paths []string
	for _, e := range entries {
		full := filepath.Join(dir, e.Name())
		if e.IsDir() {
			subEntries, sErr := os.ReadDir(full)
			if sErr != nil {
				continue
			}
			for _, se := range subEntries {
				if !se.IsDir() && strings.EqualFold(se.Name(), "SKILL.md") {
					paths = append(paths, filepath.Join(full, se.Name()))
					break
				}
			}
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext == ".md" || ext == ".json" {
			paths = append(paths, full)
		}
	}
	return a.ImportSkillsFromFiles(paths, target)
}

// Template Library

func (a *App) ListTemplates() ([]store.VideoTemplate, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	return a.store.ListTemplates()
}

func (a *App) SaveTemplate(tpl store.VideoTemplate) (store.VideoTemplate, error) {
	if a.store == nil {
		return tpl, errors.New("store not ready")
	}
	if strings.TrimSpace(tpl.ID) == "" {
		tpl.ID = "tpl-" + uuid.NewString()[:8]
	}
	if err := a.store.UpsertTemplate(tpl); err != nil {
		return tpl, err
	}
	return tpl, nil
}

func (a *App) DeleteTemplate(id string) error {
	if a.store == nil {
		return errors.New("store not ready")
	}
	return a.store.DeleteTemplate(id)
}

// Batch Template Generation Mode ("按模板生成")

func (a *App) StartBatchTemplateGenerate(templateID string, topics []string, externalAudioPath string, copySkillID string, safeZoneOverride string) (string, error) {
	return a.StartBatchTemplateGenerateWithEngine(templateID, topics, externalAudioPath, copySkillID, safeZoneOverride, "ffmpeg")
}

func (a *App) StartBatchTemplateGenerateWithEngine(templateID string, topics []string, externalAudioPath string, copySkillID string, safeZoneOverride string, editEngine string) (string, error) {
	if a.store == nil {
		return "", errors.New("数据库未就绪")
	}
	tpl, err := a.store.GetTemplate(templateID)
	if err != nil {
		return "", fmt.Errorf("未找到模板: %w", err)
	}
	cfg, err := a.store.GetSettings()
	if err != nil {
		return "", err
	}
	cleanTopics := make([]string, 0, len(topics))
	for _, t := range topics {
		if s := strings.TrimSpace(t); s != "" {
			cleanTopics = append(cleanTopics, s)
		}
	}
	if len(cleanTopics) == 0 && strings.TrimSpace(externalAudioPath) != "" {
		cleanTopics = []string{strings.TrimSuffix(filepath.Base(externalAudioPath), filepath.Ext(externalAudioPath))}
	}
	if len(cleanTopics) == 0 {
		return "", errors.New("请输入至少一个主题或导入音频文件")
	}

	// Template batch runs strictly apply preset templates + TTS/audio fusion (never LLM HTML generation).

	batchID := "batch-" + uuid.NewString()[:8]
	runCtx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.cancels[batchID] = cancel
	a.mu.Unlock()

	go func() {
		defer func() {
			a.mu.Lock()
			delete(a.cancels, batchID)
			a.mu.Unlock()
		}()
		total := len(cleanTopics)
		lastVid := ""
		for idx, topic := range cleanTopics {
			if runCtx.Err() != nil {
				if a.ctx != nil {
					wailsRuntime.EventsEmit(a.ctx, "pipeline:progress", pipeline.ProgressEvent{
						TaskID: batchID, Stage: "cancelled", Percent: 0, Message: "已取消批量任务", Status: "cancelled",
					})
				}
				return
			}
			audioMode := "tts"
			if strings.TrimSpace(externalAudioPath) != "" && total == 1 {
				audioMode = "file"
			}
			safeZone := tpl.Config.SubtitleSafeZone
			if strings.TrimSpace(safeZoneOverride) != "" {
				safeZone = strings.TrimSpace(safeZoneOverride)
			}
			req := pipeline.GenerateRequest{
				TaskID:            batchID,
				TemplateMode:      tpl.Config.TemplateMode,
				Topic:             topic,
				Style:             tpl.Config.ScriptStyle,
				CopySkillID:       strings.TrimSpace(copySkillID),
				Language:          "zh-CN",
				TargetDuration:    tpl.Config.TargetDuration,
				AudioMode:         audioMode,
				ExternalAudioPath: externalAudioPath,
				AutoTrimSilence:   tpl.Config.AutoTrimSilence,
				Voice:             tpl.Config.Voice,
				Rate:              tpl.Config.Rate,
				BGMVolume:         tpl.Config.BGMVolume,
				Aspect:            tpl.Config.Aspect,
				EditEngine:        strings.TrimSpace(editEngine),
				MaterialSource:    "auto",
				LocalMaterialDir:  cfg.LocalMaterialDir,
				Transition:        tpl.Config.Transition,
				AnimStyle:         tpl.Config.AnimStyle,
				AnimSkillID:       "",
				SkillInstructions: "",
				AIPageGenerate:    false,
				CustomHTML:        tpl.Config.CustomHTML,
				AnimFPS:           24,
				StaticStyle:       tpl.Config.StaticStyle,
				SubtitleEnabled:   tpl.Config.SubtitleEnabled,
				SubtitleFont:      cfg.DefaultFont,
				SubtitleSize:      tpl.Config.SubtitleSize,
				SubtitleColor:     tpl.Config.SubtitleColor,
				SubtitleSafeZone:  safeZone,
			}
			rec, runErr := pipeline.Run(runCtx, a.store, cfg, req, func(evt pipeline.ProgressEvent) {
				overall := ((float64(idx) + evt.Percent/100.0) / float64(total)) * 100.0
				msg := evt.Message
				if total > 1 {
					msg = fmt.Sprintf("[%d/%d %s] %s", idx+1, total, topic, evt.Message)
				}
				if a.ctx != nil {
					wailsRuntime.EventsEmit(a.ctx, "pipeline:progress", pipeline.ProgressEvent{
						TaskID:  batchID,
						Stage:   evt.Stage,
						Percent: overall,
						Message: msg,
						Status:  "running",
					})
				}
			})
			if runErr != nil {
				if a.ctx != nil {
					wailsRuntime.EventsEmit(a.ctx, "pipeline:progress", pipeline.ProgressEvent{
						TaskID: batchID, Stage: "error", Percent: 0, Message: runErr.Error(), Status: "failed", Error: runErr.Error(),
					})
				}
				return
			}
			if rec != nil {
				lastVid = rec.ID
			}
		}
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "pipeline:progress", pipeline.ProgressEvent{
				TaskID:  batchID,
				Stage:   "done",
				Percent: 100,
				Message: fmt.Sprintf("模板「%s」已完成 %d 条成片", tpl.Name, total),
				Status:  "success",
				VideoID: lastVid,
			})
		}
	}()
	return batchID, nil
}

// Mode 3: Posting Skills & Image Post Studio

type PostDTO struct {
	store.PostRecord
	ImageURLs []string `json:"imageURLs"`
}

func (a *App) GeneratePostContent(req postskill.GeneratePostRequest) (*postskill.PostPlan, error) {
	cfg, err := a.store.GetSettings()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	c := a.resolveLLMClient("", cfg)
	if c == nil {
		return nil, errors.New("请先在设置添加并启用一个 LLM 对话模型")
	}
	if strings.TrimSpace(req.CustomSystemRule) == "" && strings.TrimSpace(req.SkillID) != "" {
		if sk, sErr := a.store.GetCopySkill(req.SkillID); sErr == nil && sk != nil {
			req.CustomSystemRule = sk.SystemRule
		}
	}
	return postskill.GeneratePost(ctx, c, req)
}

// Multi-model AI Image / AI Video Registry & Agent Assembly

type MediaModelTestResult struct {
	OK            bool   `json:"ok"`
	MediaURL      string `json:"mediaURL"`
	FilePath      string `json:"filePath"`
	TaskID        string `json:"taskID"`
	AssembledJSON string `json:"assembledJSON"`
	UsedAgent     bool   `json:"usedAgent"`
	ElapsedMs     int64  `json:"elapsedMs"`
	Message       string `json:"message"`
}

func (a *App) mediaExecutor(cfg store.AppSettings, agentLLMModelID string) *mediaagent.Executor {
	return mediaagent.NewExecutor(a.resolveLLMClient(agentLLMModelID, cfg), a.callbackHub)
}

func (a *App) ListMediaModels(kind string) ([]store.MediaModel, error) {
	return a.store.ListMediaModels(kind)
}

func (a *App) SaveMediaModel(m store.MediaModel) (store.MediaModel, error) {
	if strings.TrimSpace(m.ID) == "" {
		prefix := "img-"
		if m.Kind == "video" {
			prefix = "vid-"
		}
		m.ID = prefix + uuid.NewString()[:8]
	}
	if err := a.store.UpsertMediaModel(m); err != nil {
		return m, err
	}
	saved, err := a.store.GetMediaModel(m.ID)
	if err != nil {
		return m, nil
	}
	return *saved, nil
}

func (a *App) DeleteMediaModel(id string) error {
	return a.store.DeleteMediaModel(id)
}

func (a *App) SetDefaultMediaModel(id string) error {
	return a.store.SetDefaultMediaModel(id)
}

func (a *App) GetMobileSizes() []mediaagent.SizePreset {
	return mediaagent.MobileSizes()
}

func (a *App) GetLocalCallbackBaseURL() string {
	if a.callbackHub == nil {
		return ""
	}
	return a.callbackHub.BaseURL()
}

func (a *App) PreviewMediaModelPayload(m store.MediaModel, prompt, size string, durationSec int) (mediaagent.AssemblePreview, error) {
	cfg, _ := a.store.GetSettings()
	lc := a.resolveLLMClient(m.AgentLLMModelID, cfg)
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	if strings.TrimSpace(prompt) == "" {
		prompt = "Minimalist warm studio desk morning sunlight, photorealistic, vertical mobile framing"
	}
	return mediaagent.AssemblePayload(ctx, lc, m, mediaagent.TaskInput{
		Prompt:      prompt,
		Size:        size,
		DurationSec: durationSec,
		CallbackURL: m.CallbackURL,
	})
}

func (a *App) TestMediaModel(m store.MediaModel, prompt, size string, durationSec int) (MediaModelTestResult, error) {
	cfg, _ := a.store.GetSettings()
	execAgent := a.mediaExecutor(cfg, m.AgentLLMModelID)
	timeout := m.PollTimeoutSec
	if timeout < 60 {
		timeout = 180
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout+30)*time.Second)
	defer cancel()
	ext := ".png"
	if m.Kind == "video" {
		ext = ".mp4"
	}
	outPath := filepath.Join(
		a.GetEffectiveAutoDownloadDir(),
		fmt.Sprintf("%s_test_%s_%s%s", time.Now().Format("20060102_150405"), m.Kind, uuid.NewString()[:8], ext),
	)
	if strings.TrimSpace(prompt) == "" {
		prompt = "Minimalist aesthetic coffee cup on wooden desk by sunlit window, vertical mobile wallpaper"
	}
	res, err := execAgent.Run(ctx, m, mediaagent.TaskInput{
		Prompt:      prompt,
		Size:        size,
		DurationSec: durationSec,
		CallbackURL: m.CallbackURL,
	}, outPath, func(line string) {
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "media:progress", map[string]string{
				"id":   "test",
				"line": line,
			})
		}
	})
	if err != nil {
		return MediaModelTestResult{OK: false, Message: err.Error()}, err
	}
	return MediaModelTestResult{
		OK:            true,
		MediaURL:      a.MediaURL(res.FilePath),
		FilePath:      res.FilePath,
		TaskID:        res.TaskID,
		AssembledJSON: res.AssembledJSON,
		UsedAgent:     res.UsedAgent,
		ElapsedMs:     res.ElapsedMs,
		Message:       fmt.Sprintf("调用成功（%.1fs）", float64(res.ElapsedMs)/1000.0),
	}, nil
}

// AI Generation Chat Workspace

type MediaRefDTO struct {
	Kind       string `json:"kind"` // image | video | audio
	Name       string `json:"name"`
	Path       string `json:"path"`
	SizeBytes  int64  `json:"sizeBytes"`
	PreviewURL string `json:"previewURL"`
}

type MediaRefInput struct {
	Kind string `json:"kind"` // image | video | audio
	Name string `json:"name"`
	Path string `json:"path"`
}

type AIGenTaskRequest struct {
	Mode          string          `json:"mode"` // image | video
	ModelID       string          `json:"modelID"`
	Prompt        string          `json:"prompt"`
	CopySkillID   string          `json:"copySkillID"`
	Size          string          `json:"size"`
	DurationSec   int             `json:"durationSec"`
	FirstLastMode bool            `json:"firstLastMode"`
	Images        []MediaRefInput `json:"images"`
	Videos        []MediaRefInput `json:"videos"`
	Audios        []MediaRefInput `json:"audios"`
	FirstFrame    *MediaRefInput  `json:"firstFrame,omitempty"`
	LastFrame     *MediaRefInput  `json:"lastFrame,omitempty"`
}

type AIGenMessageDTO struct {
	store.AIGenMessage
	OutputURL string `json:"outputURL"`
}

type aiGenStoredRef struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	Path  string `json:"path"`
	Order int    `json:"order"`
}

func normalizeMediaKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "video":
		return "video"
	case "audio":
		return "audio"
	default:
		return "image"
	}
}

func mediaRefSizeLimit(kind string) int64 {
	switch kind {
	case "video":
		return 40 << 20
	case "audio":
		return 20 << 20
	default:
		return 15 << 20
	}
}

func sanitizeRefFilename(name string) string {
	base := filepath.Base(name)
	ext := strings.ToLower(filepath.Ext(base))
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	var b strings.Builder
	for _, r := range stem {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	clean := b.String()
	if clean == "" {
		clean = "ref"
	}
	if len(clean) > 48 {
		clean = clean[:48]
	}
	return clean + ext
}

func detectMediaMIME(path string, data []byte, kind string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".mp4":
		return "video/mp4"
	case ".mov":
		return "video/quicktime"
	case ".webm":
		return "video/webm"
	case ".mp3":
		return "audio/mpeg"
	case ".wav":
		return "audio/wav"
	case ".m4a":
		return "audio/mp4"
	case ".ogg":
		return "audio/ogg"
	}
	if len(data) > 0 {
		if m := http.DetectContentType(data); m != "" && m != "application/octet-stream" {
			return m
		}
	}
	switch kind {
	case "video":
		return "video/mp4"
	case "audio":
		return "audio/mpeg"
	default:
		return "image/png"
	}
}

func encodeMediaRefDataURL(path, kind string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("读取参考文件失败 (%s): %w", filepath.Base(path), err)
	}
	limit := mediaRefSizeLimit(kind)
	if info.Size() > limit {
		return "", fmt.Errorf("参考文件 %s 超过大小上限 (%dMB)", filepath.Base(path), limit>>20)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("读取参考文件失败 (%s): %w", filepath.Base(path), err)
	}
	mime := detectMediaMIME(path, data, kind)
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

func (a *App) ImportMediaRefs(paths []string, kind string) ([]MediaRefDTO, error) {
	normKind := normalizeMediaKind(kind)
	if len(paths) == 0 {
		return []MediaRefDTO{}, nil
	}
	refsDir := filepath.Join(a.dataDir, "cache", "refs")
	if err := os.MkdirAll(refsDir, 0o755); err != nil {
		return nil, err
	}
	limit := mediaRefSizeLimit(normKind)
	out := make([]MediaRefDTO, 0, len(paths))
	for _, rawPath := range paths {
		srcPath := strings.TrimSpace(rawPath)
		if srcPath == "" {
			continue
		}
		info, err := os.Stat(srcPath)
		if err != nil || info.IsDir() {
			return nil, fmt.Errorf("无效文件: %s", filepath.Base(srcPath))
		}
		if info.Size() > limit {
			return nil, fmt.Errorf("%s 超过大小上限 (%dMB)", filepath.Base(srcPath), limit>>20)
		}
		dstPath := filepath.Join(refsDir, fmt.Sprintf("%s_%s", uuid.NewString()[:8], sanitizeRefFilename(srcPath)))
		src, err := os.Open(srcPath)
		if err != nil {
			return nil, err
		}
		dst, err := os.Create(dstPath)
		if err != nil {
			_ = src.Close()
			return nil, err
		}
		written, copyErr := io.Copy(dst, io.LimitReader(src, limit+1))
		_ = src.Close()
		closeErr := dst.Close()
		if copyErr != nil || closeErr != nil {
			_ = os.Remove(dstPath)
			if copyErr != nil {
				return nil, copyErr
			}
			return nil, closeErr
		}
		out = append(out, MediaRefDTO{
			Kind:       normKind,
			Name:       filepath.Base(srcPath),
			Path:       dstPath,
			SizeBytes:  written,
			PreviewURL: a.MediaURL(dstPath),
		})
	}
	return out, nil
}

func (a *App) ListAIGenMessages() ([]AIGenMessageDTO, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	list, err := a.store.ListAIGenMessages(200)
	if err != nil {
		return nil, err
	}
	out := make([]AIGenMessageDTO, 0, len(list))
	for _, m := range list {
		out = append(out, AIGenMessageDTO{
			AIGenMessage: m,
			OutputURL:    a.MediaURL(m.OutputPath),
		})
	}
	return out, nil
}

func (a *App) DeleteAIGenMessage(id string) error {
	if a.store == nil {
		return errors.New("store not ready")
	}
	return a.store.DeleteAIGenMessage(id)
}

func (a *App) ClearAIGenMessages() error {
	if a.store == nil {
		return errors.New("store not ready")
	}
	return a.store.ClearAIGenMessages()
}

func (a *App) StartAIGenTask(req AIGenTaskRequest) (AIGenMessageDTO, error) {
	if a.store == nil {
		return AIGenMessageDTO{}, errors.New("数据库未就绪")
	}
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return AIGenMessageDTO{}, errors.New("请输入提示词")
	}
	mode := "image"
	if strings.TrimSpace(req.Mode) == "video" {
		mode = "video"
	}

	var model *store.MediaModel
	var err error
	if id := strings.TrimSpace(req.ModelID); id != "" {
		model, err = a.store.GetMediaModel(id)
	} else {
		model, err = a.store.GetDefaultMediaModel(mode)
	}
	if err != nil || model == nil {
		return AIGenMessageDTO{}, fmt.Errorf("未找到可用的 %s 模型，请先在设置配置", mode)
	}

	size := strings.TrimSpace(req.Size)
	if size == "" {
		size = model.DefaultSize
	}
	firstLastMode := mode == "video" && req.FirstLastMode
	durationSec := 0
	if mode == "video" {
		durationSec = req.DurationSec
		if durationSec <= 0 {
			if model.DefaultDurationSec > 0 {
				durationSec = model.DefaultDurationSec
			} else {
				durationSec = 5
			}
		}
		if model.MinDurationSec > 0 && durationSec < model.MinDurationSec {
			durationSec = model.MinDurationSec
		}
		if model.MaxDurationSec > 0 && durationSec > model.MaxDurationSec {
			durationSec = model.MaxDurationSec
		}
	}

	orderedImages := make([]MediaRefInput, 0, len(req.Images))
	if !firstLastMode && len(req.Images) > 0 {
		for _, idx := range mediaagent.ParseImageRefOrder(prompt, len(req.Images)) {
			orderedImages = append(orderedImages, req.Images[idx])
		}
	}

	storedRefs := make([]aiGenStoredRef, 0)
	if firstLastMode {
		if req.FirstFrame != nil && strings.TrimSpace(req.FirstFrame.Path) != "" {
			storedRefs = append(storedRefs, aiGenStoredRef{Kind: "image", Name: "首帧 · " + req.FirstFrame.Name, Path: req.FirstFrame.Path})
		}
		if req.LastFrame != nil && strings.TrimSpace(req.LastFrame.Path) != "" {
			storedRefs = append(storedRefs, aiGenStoredRef{Kind: "image", Name: "尾帧 · " + req.LastFrame.Name, Path: req.LastFrame.Path})
		}
	} else {
		for i, ref := range orderedImages {
			storedRefs = append(storedRefs, aiGenStoredRef{Kind: "image", Name: ref.Name, Path: ref.Path, Order: i + 1})
		}
		for i, ref := range req.Audios {
			storedRefs = append(storedRefs, aiGenStoredRef{Kind: "audio", Name: ref.Name, Path: ref.Path, Order: i + 1})
		}
	}
	for i, ref := range req.Videos {
		storedRefs = append(storedRefs, aiGenStoredRef{Kind: "video", Name: ref.Name, Path: ref.Path, Order: i + 1})
	}
	refsJSONBytes, _ := json.Marshal(storedRefs)

	shortID := uuid.NewString()[:8]
	msg := store.AIGenMessage{
		ID:            "gen-" + shortID,
		Mode:          mode,
		ModelID:       model.ID,
		ModelName:     model.Name,
		Prompt:        prompt,
		Size:          size,
		DurationSec:   durationSec,
		FirstLastMode: firstLastMode,
		InputRefsJSON: string(refsJSONBytes),
		Status:        "running",
		AssembledJSON: "{}",
		CreatedAt:     time.Now().Format(time.RFC3339Nano),
	}
	if err := a.store.UpsertAIGenMessage(msg); err != nil {
		return AIGenMessageDTO{}, err
	}

	modelCopy := *model
	videosCopy := append([]MediaRefInput(nil), req.Videos...)
	audiosCopy := append([]MediaRefInput(nil), req.Audios...)
	var firstFrameCopy, lastFrameCopy *MediaRefInput
	if req.FirstFrame != nil {
		cp := *req.FirstFrame
		firstFrameCopy = &cp
	}
	if req.LastFrame != nil {
		cp := *req.LastFrame
		lastFrameCopy = &cp
	}

	go func() {
		start := time.Now()
		emitLog := func(line string) {
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "aigen:log", map[string]string{
					"id":   msg.ID,
					"line": line,
				})
			}
		}
		fail := func(err error) {
			msg.Status = "failed"
			msg.ErrorMsg = err.Error()
			msg.ElapsedMs = time.Since(start).Milliseconds()
			_ = a.store.UpsertAIGenMessage(msg)
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "aigen:updated", AIGenMessageDTO{
					AIGenMessage: msg,
					OutputURL:    a.MediaURL(msg.OutputPath),
				})
			}
		}

		taskIn := mediaagent.TaskInput{
			Prompt:        prompt,
			Size:          size,
			DurationSec:   durationSec,
			FirstLastMode: firstLastMode,
			CallbackURL:   modelCopy.CallbackURL,
		}
		if firstLastMode {
			if firstFrameCopy != nil && strings.TrimSpace(firstFrameCopy.Path) != "" {
				encoded, eErr := encodeMediaRefDataURL(firstFrameCopy.Path, "image")
				if eErr != nil {
					fail(eErr)
					return
				}
				taskIn.FirstFrame = encoded
			}
			if lastFrameCopy != nil && strings.TrimSpace(lastFrameCopy.Path) != "" {
				encoded, eErr := encodeMediaRefDataURL(lastFrameCopy.Path, "image")
				if eErr != nil {
					fail(eErr)
					return
				}
				taskIn.LastFrame = encoded
			}
		} else {
			for _, ref := range orderedImages {
				if strings.TrimSpace(ref.Path) == "" {
					continue
				}
				encoded, eErr := encodeMediaRefDataURL(ref.Path, "image")
				if eErr != nil {
					fail(eErr)
					return
				}
				taskIn.Images = append(taskIn.Images, encoded)
			}
			for _, ref := range audiosCopy {
				if strings.TrimSpace(ref.Path) == "" {
					continue
				}
				encoded, eErr := encodeMediaRefDataURL(ref.Path, "audio")
				if eErr != nil {
					fail(eErr)
					return
				}
				taskIn.Audios = append(taskIn.Audios, encoded)
			}
		}
		for _, ref := range videosCopy {
			if strings.TrimSpace(ref.Path) == "" {
				continue
			}
			encoded, eErr := encodeMediaRefDataURL(ref.Path, "video")
			if eErr != nil {
				fail(eErr)
				return
			}
			taskIn.Videos = append(taskIn.Videos, encoded)
		}

		cfg, _ := a.store.GetSettings()
		execAgent := a.mediaExecutor(cfg, modelCopy.AgentLLMModelID)
		if skillID := strings.TrimSpace(req.CopySkillID); skillID != "" {
			if sk, sErr := a.store.GetCopySkill(skillID); sErr == nil && sk != nil && strings.TrimSpace(sk.SystemRule) != "" {
				if lc := a.resolveLLMClient(modelCopy.AgentLLMModelID, cfg); lc != nil {
					emitLog("正在按文案 Skill「" + sk.Name + "」润色提示词…")
					enhCtx, enhCancel := context.WithTimeout(context.Background(), 30*time.Second)
					if enhanced, eErr := lc.EnhanceMediaPrompt(enhCtx, mode, taskIn.Prompt, sk.SystemRule); eErr == nil && enhanced != "" {
						taskIn.Prompt = enhanced
						emitLog("提示词润色完成")
					}
					enhCancel()
				}
			}
		}
		timeout := modelCopy.PollTimeoutSec
		if timeout < 120 {
			timeout = 300
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout+60)*time.Second)
		defer cancel()

		ext := ".png"
		if mode == "video" {
			ext = ".mp4"
		}
		outPath := filepath.Join(
			a.GetEffectiveAutoDownloadDir(),
			fmt.Sprintf("%s_%s_%s%s", time.Now().Format("20060102_150405"), mode, shortID, ext),
		)

		res, runErr := execAgent.Run(ctx, modelCopy, taskIn, outPath, emitLog)
		if runErr != nil {
			fail(runErr)
			return
		}
		msg.Status = "succeeded"
		msg.OutputPath = res.FilePath
		msg.TaskID = res.TaskID
		msg.AssembledJSON = res.AssembledJSON
		msg.UsedAgent = res.UsedAgent
		msg.ElapsedMs = res.ElapsedMs
		_ = a.store.UpsertAIGenMessage(msg)
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "aigen:updated", AIGenMessageDTO{
				AIGenMessage: msg,
				OutputURL:    a.MediaURL(msg.OutputPath),
			})
		}
	}()

	return AIGenMessageDTO{
		AIGenMessage: msg,
		OutputURL:    "",
	}, nil
}

type SaveAndRenderPostRequest struct {
	Topic        string                `json:"topic"`
	SkillID      string                `json:"skillID"`
	Platform     string                `json:"platform"`
	Title        string                `json:"title"`
	Candidates   []string              `json:"candidates"`
	Body         string                `json:"body"`
	Tags         []string              `json:"tags"`
	Slides       []postskill.SlideCard `json:"slides"`
	RenderMode   string                `json:"renderMode"` // local_card | ai_image
	ImageModelID string                `json:"imageModelID"`
	ImageSize    string                `json:"imageSize"`
}

func (a *App) SaveAndRenderPost(req SaveAndRenderPostRequest) (PostDTO, error) {
	cfg, err := a.store.GetSettings()
	if err != nil {
		return PostDTO{}, err
	}
	postID := "post-" + uuid.NewString()[:8]
	postDir := filepath.Join(a.dataDir, "posts", postID)
	if err := os.MkdirAll(postDir, 0o755); err != nil {
		return PostDTO{}, err
	}

	tagLine := ""
	for i, t := range req.Tags {
		if i >= 3 {
			break
		}
		tagLine += "#" + strings.TrimPrefix(t, "#") + " "
	}

	var imagePaths []string
	var imageURLs []string
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	ig := imagegen.NewClient(imagegen.Config{
		BaseURL: cfg.ImageGenBaseURL,
		APIKey:  cfg.ImageGenAPIKey,
		Model:   cfg.ImageGenModel,
		Size:    cfg.ImageGenSize,
	})
	var imgModel *store.MediaModel
	if req.RenderMode == "ai_image" {
		if strings.TrimSpace(req.ImageModelID) != "" {
			if m, mErr := a.store.GetMediaModel(req.ImageModelID); mErr == nil {
				imgModel = m
			}
		} else if m, mErr := a.store.GetDefaultMediaModel("image"); mErr == nil {
			imgModel = m
		}
	}
	var agentLLMID string
	if imgModel != nil {
		agentLLMID = imgModel.AgentLLMModelID
	}
	execAgent := a.mediaExecutor(cfg, agentLLMID)

	for i, slide := range req.Slides {
		outPNG := filepath.Join(postDir, fmt.Sprintf("slide_%02d.png", i+1))
		if req.RenderMode == "ai_image" {
			prompt := strings.TrimSpace(slide.ImagePromptEN)
			if prompt == "" {
				prompt = slide.ImagePromptZH
			}
			useModel := imgModel != nil && strings.TrimSpace(imgModel.SubmitURL) != "" &&
				(strings.TrimSpace(imgModel.APIKey) != "" || strings.Contains(imgModel.SubmitURL, "127.0.0.1") || strings.Contains(imgModel.SubmitURL, "localhost"))
			if useModel {
				size := strings.TrimSpace(req.ImageSize)
				if size == "" {
					size = imgModel.DefaultSize
				}
				if _, gErr := execAgent.Run(ctx, *imgModel, mediaagent.TaskInput{
					Prompt: prompt,
					Size:   size,
				}, outPNG, nil); gErr != nil {
					return PostDTO{}, fmt.Errorf("第 %d 张 AI 生图（%s）失败: %w", i+1, imgModel.Name, gErr)
				}
			} else {
				size := strings.TrimSpace(req.ImageSize)
				if size == "" {
					size = cfg.ImageGenSize
				}
				if _, gErr := ig.Generate(ctx, prompt, size, outPNG); gErr != nil {
					return PostDTO{}, fmt.Errorf("第 %d 张 AI 生图失败: %w", i+1, gErr)
				}
			}
		} else {
			htmlStr := postskill.BuildOfflineCardHTML(slide, i, len(req.Slides), req.Topic, strings.TrimSpace(tagLine))
			htmlFile := filepath.Join(postDir, fmt.Sprintf("slide_%02d.html", i+1))
			if err := os.WriteFile(htmlFile, []byte(htmlStr), 0o644); err != nil {
				return PostDTO{}, err
			}
			if err := webrender.RenderHTMLToPNG(ctx, htmlFile, outPNG, 1080, 1440); err != nil {
				return PostDTO{}, fmt.Errorf("第 %d 张图卡渲染失败: %w", i+1, err)
			}
		}
		imagePaths = append(imagePaths, outPNG)
		imageURLs = append(imageURLs, a.MediaURL(outPNG))
	}

	candBytes, _ := json.Marshal(req.Candidates)
	tagsBytes, _ := json.Marshal(req.Tags)
	slidesBytes, _ := json.Marshal(req.Slides)
	imgsBytes, _ := json.Marshal(imagePaths)

	rec := store.PostRecord{
		ID:              postID,
		Topic:           req.Topic,
		SkillID:         req.SkillID,
		Platform:        req.Platform,
		Title:           req.Title,
		TitleCandidates: string(candBytes),
		Body:            req.Body,
		TagsJSON:        string(tagsBytes),
		SlidesJSON:      string(slidesBytes),
		ImagePathsJSON:  string(imgsBytes),
		CreatedAt:       time.Now().Format(time.RFC3339),
	}
	if err := a.store.UpsertPost(rec); err != nil {
		return PostDTO{}, err
	}
	return PostDTO{PostRecord: rec, ImageURLs: imageURLs}, nil
}

func (a *App) ListPosts() ([]PostDTO, error) {
	list, err := a.store.ListPosts()
	if err != nil {
		return nil, err
	}
	out := make([]PostDTO, 0, len(list))
	for _, p := range list {
		var paths []string
		_ = json.Unmarshal([]byte(p.ImagePathsJSON), &paths)
		urls := make([]string, 0, len(paths))
		for _, fp := range paths {
			if u := a.MediaURL(fp); u != "" {
				urls = append(urls, u)
			}
		}
		out = append(out, PostDTO{PostRecord: p, ImageURLs: urls})
	}
	return out, nil
}

func (a *App) DeletePost(id string) error {
	if p, err := a.store.GetPost(id); err == nil {
		var paths []string
		_ = json.Unmarshal([]byte(p.ImagePathsJSON), &paths)
		if len(paths) > 0 {
			_ = os.RemoveAll(filepath.Dir(paths[0]))
		}
	}
	return a.store.DeletePost(id)
}

// Studio video pipeline

func (a *App) StartGenerate(req pipeline.GenerateRequest) (string, error) {
	if a.store == nil {
		return "", errors.New("数据库未就绪")
	}
	cfg, err := a.store.GetSettings()
	if err != nil {
		return "", err
	}
	taskID := req.TaskID
	if taskID == "" {
		taskID = "task-" + uuid.NewString()[:8]
	}
	req.TaskID = taskID
	if strings.TrimSpace(req.SkillInstructions) == "" && strings.TrimSpace(req.AnimSkillID) != "" {
		req.SkillInstructions = a.loadAnimSkillInstructions(req.AnimSkillID)
	}

	historyID := strings.TrimSpace(req.HistoryID)
	if historyID == "" {
		historyID = "hist-" + taskID
	}
	req.HistoryID = historyID
	mode := strings.TrimSpace(req.TemplateMode)
	if mode == "" {
		mode = "stock_mix"
	}
	title := strings.TrimSpace(req.Topic)
	if title == "" {
		title = strings.TrimSpace(req.DouyinTitle)
	}
	if title == "" {
		title = "未命名创作任务"
	}
	if payloadBytes, pErr := json.Marshal(req); pErr == nil {
		_ = a.store.UpsertCreationHistory(store.CreationHistoryRow{
			ID:           historyID,
			Mode:         mode,
			Title:        title,
			Status:       "running",
			ProgressPct:  2,
			ProgressNote: "正在初始化自动剪辑引擎…",
			PayloadJSON:  string(payloadBytes),
		})
	}

	runCtx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.cancels[taskID] = cancel
	a.mu.Unlock()

	go func() {
		defer func() {
			a.mu.Lock()
			delete(a.cancels, taskID)
			a.mu.Unlock()
		}()
		lastPct := 0
		_, runErr := pipeline.Run(runCtx, a.store, cfg, req, func(evt pipeline.ProgressEvent) {
			pct := int(evt.Percent)
			if evt.Status == "success" {
				outPath, thumbPath := "", ""
				if evt.VideoID != "" {
					if vr, gErr := a.store.GetVideo(evt.VideoID); gErr == nil && vr != nil {
						outPath = vr.VideoPath
						thumbPath = vr.ThumbPath
					}
				}
				_ = a.store.UpdateCreationHistoryStatus(historyID, "completed", 100, evt.Message, evt.VideoID, outPath, thumbPath)
			} else if pct >= lastPct+15 || evt.Stage == "render" || evt.Stage == "tts" {
				lastPct = pct
				_ = a.store.UpdateCreationHistoryStatus(historyID, "running", pct, evt.Message, "", "", "")
			}
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "pipeline:progress", evt)
			}
		})
		if runErr != nil {
			status := "failed"
			if errors.Is(runCtx.Err(), context.Canceled) {
				status = "cancelled"
			}
			histStatus := "failed"
			if status == "cancelled" {
				histStatus = "draft"
			}
			_ = a.store.UpdateCreationHistoryStatus(historyID, histStatus, lastPct, runErr.Error(), "", "", "")
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "pipeline:progress", pipeline.ProgressEvent{
					TaskID:  taskID,
					Stage:   "error",
					Percent: 0,
					Message: runErr.Error(),
					Status:  status,
					Error:   runErr.Error(),
				})
			}
		}
	}()
	return taskID, nil
}

func (a *App) CancelGenerate(taskID string) {
	a.mu.Lock()
	fn, ok := a.cancels[taskID]
	a.mu.Unlock()
	if ok {
		fn()
	}
}

// Library

type VideoDTO struct {
	store.VideoRecord
	VideoURL string `json:"videoURL"`
	ThumbURL string `json:"thumbURL"`
}

func (a *App) ListVideos() ([]VideoDTO, error) {
	list, err := a.store.ListVideos()
	if err != nil {
		return nil, err
	}
	out := make([]VideoDTO, 0, len(list))
	for _, v := range list {
		if v.Status == "jianying_draft" || strings.TrimSpace(v.VideoPath) == "" {
			continue
		}
		out = append(out, VideoDTO{
			VideoRecord: v,
			VideoURL:    a.MediaURL(v.VideoPath),
			ThumbURL:    a.MediaURL(v.ThumbPath),
		})
	}
	return out, nil
}

func (a *App) UpdateVideoCopy(id, douyinTitle, douyinTags, xhsTitle, xhsBody, xhsTags string) error {
	return a.store.UpdateVideoCopy(id, douyinTitle, douyinTags, xhsTitle, xhsBody, xhsTags)
}

func (a *App) DeleteVideo(id string) error {
	if v, err := a.store.GetVideo(id); err == nil {
		if v.VideoPath != "" {
			outputsRoot := filepath.Clean(filepath.Join(a.dataDir, "outputs"))
			parentDir := filepath.Clean(filepath.Dir(v.VideoPath))
			// Only remove parent folder when it is a dedicated child directory under data/outputs/.
			if parentDir != outputsRoot && filepath.Dir(parentDir) == outputsRoot {
				_ = os.RemoveAll(parentDir)
			} else {
				_ = os.Remove(v.VideoPath)
				if v.ThumbPath != "" {
					_ = os.Remove(v.ThumbPath)
				}
			}
		} else if v.ThumbPath != "" {
			_ = os.Remove(v.ThumbPath)
		}
	}
	return a.store.DeleteVideo(id)
}

// Publish Center

func (a *App) ListAccounts() ([]store.AccountRecord, error) {
	return a.store.ListAccounts()
}

func (a *App) startAccountLogin(acc store.AccountRecord) {
	go func() {
		emitLog := func(line string) {
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "publish:log", map[string]string{
					"accountID": acc.ID,
					"name":      acc.Name,
					"line":      line,
				})
			}
		}
		err := a.currentPublisher().Login(context.Background(), acc.ID, acc.Platform, acc.CookiePath, emitLog)
		acc.LastCheckedAt = time.Now().Format(time.RFC3339)
		if err != nil {
			acc.Status = "expired"
			emitLog("登录未完成：" + err.Error())
		} else {
			acc.Status = "online"
		}
		_ = a.store.UpsertAccount(acc)
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "account:updated", acc)
		}
	}()
}

func (a *App) AddAccountAndLogin(platform, name string) (store.AccountRecord, error) {
	p := publisher.NormalizePlatform(platform)
	n := strings.TrimSpace(name)
	if n == "" {
		n = p + "-" + uuid.NewString()[:4]
	}
	id := "acc-" + uuid.NewString()[:8]
	cookiePath := filepath.Join(a.dataDir, "cookies", fmt.Sprintf("%s_%s.json", p, id))

	acc := store.AccountRecord{
		ID:         id,
		Platform:   p,
		Name:       n,
		CookiePath: cookiePath,
		Status:     "pending",
		CreatedAt:  time.Now().Format(time.RFC3339),
	}
	if err := a.store.UpsertAccount(acc); err != nil {
		return acc, err
	}
	a.startAccountLogin(acc)
	return acc, nil
}

func (a *App) ReloginAccount(accountID string) (store.AccountRecord, error) {
	acc, err := a.store.GetAccount(accountID)
	if err != nil {
		return store.AccountRecord{}, err
	}
	acc.Status = "pending"
	_ = a.store.UpsertAccount(*acc)
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "account:updated", *acc)
	}
	a.startAccountLogin(*acc)
	return *acc, nil
}

func (a *App) CheckAccountAuth(accountID string) (store.AccountRecord, error) {
	acc, err := a.store.GetAccount(accountID)
	if err != nil {
		return store.AccountRecord{}, err
	}
	ok, msg, _ := a.currentPublisher().CheckAuth(context.Background(), acc.ID, acc.Platform, acc.CookiePath)
	acc.LastCheckedAt = time.Now().Format(time.RFC3339)
	if ok {
		acc.Status = "online"
	} else {
		acc.Status = "expired"
	}
	if err := a.store.UpsertAccount(*acc); err != nil {
		return *acc, err
	}
	if a.ctx != nil {
		if msg != "" {
			wailsRuntime.EventsEmit(a.ctx, "publish:log", map[string]string{
				"accountID": acc.ID,
				"name":      acc.Name,
				"line":      msg,
			})
		}
		wailsRuntime.EventsEmit(a.ctx, "account:updated", *acc)
	}
	return *acc, nil
}

// Account Analytics (isolated per account; Douyin supported in v1)

type AccountAnalyticsDTO struct {
	Account   store.AccountRecord    `json:"account"`
	Snapshot  *store.AccountSnapshot `json:"snapshot"`
	Works     []store.AccountWork    `json:"works"`
	Supported bool                   `json:"supported"`
	Warnings  []string               `json:"warnings"`
}

func (a *App) ListAnalyticsSnapshots() ([]store.AccountSnapshot, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	return a.store.ListAccountSnapshots()
}

func (a *App) GetAccountAnalytics(accountID string) (*AccountAnalyticsDTO, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	acc, err := a.store.GetAccount(accountID)
	if err != nil {
		return nil, err
	}
	snap, err := a.store.GetAccountSnapshot(accountID)
	if err != nil {
		return nil, err
	}
	works, err := a.store.ListAccountWorks(accountID)
	if err != nil {
		return nil, err
	}
	if works == nil {
		works = []store.AccountWork{}
	}
	return &AccountAnalyticsDTO{
		Account:   *acc,
		Snapshot:  snap,
		Works:     works,
		Supported: publisher.SupportsAnalytics(acc.Platform),
		Warnings:  []string{},
	}, nil
}

func (a *App) SyncAccountAnalytics(accountID string) (*AccountAnalyticsDTO, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	acc, err := a.store.GetAccount(accountID)
	if err != nil {
		return nil, err
	}
	if !publisher.SupportsAnalytics(acc.Platform) {
		return nil, errors.New("该平台暂未适配数据分析，当前第一版已支持抖音")
	}
	_ = a.currentPublisher()
	logf := func(line string) {
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "analytics:log", map[string]string{
				"accountID": acc.ID,
				"line":      line,
			})
		}
	}
	res, err := a.pub.FetchAccountAnalytics(context.Background(), acc.ID, acc.Platform, acc.CookiePath, logf)
	if err != nil {
		if errors.Is(err, publisher.ErrAuthExpired) {
			acc.Status = "expired"
			acc.LastCheckedAt = time.Now().Format(time.RFC3339)
			_ = a.store.UpsertAccount(*acc)
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "account:updated", *acc)
			}
		}
		return nil, err
	}

	snap := store.AccountSnapshot{
		AccountID:          acc.ID,
		Platform:           res.Snapshot.Platform,
		Nickname:           res.Snapshot.Nickname,
		UniqueID:           res.Snapshot.UniqueID,
		AvatarURL:          res.Snapshot.AvatarURL,
		Signature:          res.Snapshot.Signature,
		FollowerCount:      res.Snapshot.FollowerCount,
		FollowingCount:     res.Snapshot.FollowingCount,
		TotalLiked:         res.Snapshot.TotalLiked,
		WorkCount:          res.Snapshot.WorkCount,
		RecentPlayCount:    res.Snapshot.RecentPlayCount,
		RecentLikeCount:    res.Snapshot.RecentLikeCount,
		RecentCommentCount: res.Snapshot.RecentCommentCount,
		RecentShareCount:   res.Snapshot.RecentShareCount,
		RecentFansDelta:    res.Snapshot.RecentFansDelta,
		ProfileVisits:      res.Snapshot.ProfileVisits,
		FetchedAt:          res.Snapshot.FetchedAt,
	}
	works := make([]store.AccountWork, 0, len(res.Works))
	for _, w := range res.Works {
		works = append(works, store.AccountWork{
			AccountID:         acc.ID,
			WorkID:            w.WorkID,
			Title:             w.Title,
			CoverURL:          w.CoverURL,
			ShareURL:          w.ShareURL,
			PublishedAt:       w.PublishedAt,
			DurationSec:       w.DurationSec,
			StatusText:        w.StatusText,
			PlayCount:         w.PlayCount,
			LikeCount:         w.LikeCount,
			CommentCount:      w.CommentCount,
			ShareCount:        w.ShareCount,
			CollectCount:      w.CollectCount,
			FinishRate:        w.FinishRate,
			FinishRate5s:      w.FinishRate5s,
			BounceRate2s:      w.BounceRate2s,
			AvgPlaySec:        w.AvgPlaySec,
			AvgViewProportion: w.AvgViewProportion,
			FanViewProportion: w.FanViewProportion,
			CoverShow:         w.CoverShow,
			HomepageVisits:    w.HomepageVisits,
		})
	}
	if err := a.store.SaveAccountAnalytics(snap, works); err != nil {
		return nil, err
	}
	if len(res.HotItems) > 0 {
		ht := make([]store.HotTrendItem, 0, len(res.HotItems))
		for _, it := range res.HotItems {
			ht = append(ht, store.HotTrendItem{
				Source:     it.Source,
				RankIdx:    it.RankIdx,
				Title:      it.Title,
				HotValue:   it.HotValue,
				Label:      it.Label,
				BoardName:  it.BoardName,
				TimeText:   it.TimeText,
				CoverURL:   it.CoverURL,
				AuthorName: it.AuthorName,
				LikeCount:  it.LikeCount,
				TargetURL:  it.TargetURL,
				FetchedAt:  it.FetchedAt,
			})
		}
		_ = a.store.ReplaceHotTrends("douyin_treasure", ht)
	}
	acc.Status = "online"
	acc.LastCheckedAt = snap.FetchedAt
	_ = a.store.UpsertAccount(*acc)
	dto := &AccountAnalyticsDTO{
		Account:   *acc,
		Snapshot:  &snap,
		Works:     works,
		Supported: true,
		Warnings:  res.Warnings,
	}
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "account:updated", *acc)
		wailsRuntime.EventsEmit(a.ctx, "analytics:updated", dto)
	}
	return dto, nil
}

// Hot Trends (Douyin Hot Search Billboard + Creator Center Hot Treasure)

func (a *App) ListHotTrends(source string) ([]store.HotTrendItem, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	if strings.TrimSpace(source) == "" {
		source = "douyin_hot"
	}
	items, err := a.store.ListHotTrends(source)
	if items == nil {
		items = []store.HotTrendItem{}
	}
	return items, err
}

func (a *App) findDouyinAccount(accountID string) *store.AccountRecord {
	if a.store == nil {
		return nil
	}
	if strings.TrimSpace(accountID) != "" {
		if acc, err := a.store.GetAccount(accountID); err == nil && acc != nil && acc.Platform == "douyin" {
			return acc
		}
	}
	accs, _ := a.store.ListAccounts()
	for i := range accs {
		if accs[i].Platform == "douyin" {
			return &accs[i]
		}
	}
	return nil
}

func (a *App) GetDouhotStatus(accountID string) publisher.DouhotStatus {
	acc := a.findDouyinAccount(accountID)
	if acc == nil || a.store == nil {
		return publisher.DouhotStatus{}
	}
	raw, err := a.store.GetKV("douhot_status:" + acc.ID)
	if err != nil || raw == "" {
		return publisher.DouhotStatus{}
	}
	var st publisher.DouhotStatus
	if json.Unmarshal([]byte(raw), &st) != nil {
		return publisher.DouhotStatus{}
	}
	return st
}

func (a *App) saveDouhotStatus(accountID string, st publisher.DouhotStatus) {
	if a.store == nil || strings.TrimSpace(accountID) == "" {
		return
	}
	if b, err := json.Marshal(st); err == nil {
		_ = a.store.SetKV("douhot_status:"+accountID, string(b))
	}
}

func (a *App) LoginDouhot(accountID string) (publisher.DouhotStatus, error) {
	acc := a.findDouyinAccount(accountID)
	if acc == nil {
		return publisher.DouhotStatus{}, errors.New("请先在发布中心绑定并登录一个抖音账号")
	}
	_ = a.currentPublisher()
	st, err := a.pub.LoginDouhot(context.Background(), acc.ID, acc.CookiePath, func(line string) {
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "analytics:log", map[string]string{
				"accountID": acc.ID,
				"line":      line,
			})
		}
	})
	if err == nil {
		a.saveDouhotStatus(acc.ID, st)
	}
	return st, err
}

func (a *App) RefreshHotTrends(source string, accountID string, keyword string) ([]store.HotTrendItem, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	var (
		raw []publisher.HotTrendData
		err error
	)
	switch source {
	case "douyin_treasure":
		acc := a.findDouyinAccount(accountID)
		if acc == nil {
			return nil, errors.New("请先在发布中心绑定并登录一个抖音账号，再使用抖音热点宝搜索")
		}
		_ = a.currentPublisher()
		var st publisher.DouhotStatus
		raw, st, err = a.pub.SearchDouhotHotspot(context.Background(), acc.ID, acc.CookiePath, keyword, func(line string) {
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "analytics:log", map[string]string{
					"accountID": acc.ID,
					"line":      line,
				})
			}
		})
		if st.UpdatedAt != "" {
			a.saveDouhotStatus(acc.ID, st)
		}
	default:
		source = "douyin_hot"
		raw, err = publisher.FetchDouyinHotBillboard(context.Background())
	}
	if err != nil {
		return nil, err
	}
	out := make([]store.HotTrendItem, 0, len(raw))
	for _, it := range raw {
		out = append(out, store.HotTrendItem{
			Source:     source,
			RankIdx:    it.RankIdx,
			Title:      it.Title,
			HotValue:   it.HotValue,
			Label:      it.Label,
			BoardName:  it.BoardName,
			TimeText:   it.TimeText,
			CoverURL:   it.CoverURL,
			AuthorName: it.AuthorName,
			LikeCount:  it.LikeCount,
			TargetURL:  it.TargetURL,
			FetchedAt:  it.FetchedAt,
		})
	}
	if err := a.store.ReplaceHotTrends(source, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (a *App) DownloadHotTrendVideo(targetURL, titleHint, accountID string) (*publisher.DouyinDownloadResult, error) {
	targetURL = strings.TrimSpace(targetURL)
	if targetURL == "" {
		return nil, errors.New("请提供抖音视频链接或分享口令")
	}
	destDir := filepath.Join(a.GetEffectiveAutoDownloadDir(), "douyin_hot")
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return nil, err
	}
	cookiePath := ""
	resolvedAccountID := strings.TrimSpace(accountID)
	if acc := a.findDouyinAccount(resolvedAccountID); acc != nil {
		cookiePath = acc.CookiePath
		resolvedAccountID = acc.ID
	}
	_ = a.currentPublisher()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	return a.pub.DownloadDouyinVideo(ctx, publisher.DouyinDownloadRequest{
		TargetURL:  targetURL,
		CookiePath: cookiePath,
		DestDir:    destDir,
		TitleHint:  strings.TrimSpace(titleHint),
		AccountID:  resolvedAccountID,
		OnLog: func(line string) {
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "analytics:log", map[string]string{
					"accountID": resolvedAccountID,
					"line":      line,
				})
			}
		},
	})
}

// AI Account Diagnosis & Retention Works Review

func (a *App) GetAccountAIReports(accountID string) ([]store.AccountAIReport, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	list, err := a.store.ListAccountAIReports(accountID)
	if list == nil {
		list = []store.AccountAIReport{}
	}
	return list, err
}

func (a *App) RunAccountAIAnalysis(accountID string, reportType string) (*store.AccountAIReport, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	if reportType != "works" {
		reportType = "account"
	}
	acc, err := a.store.GetAccount(accountID)
	if err != nil {
		return nil, err
	}
	snap, err := a.store.GetAccountSnapshot(accountID)
	if err != nil {
		return nil, err
	}
	if snap == nil {
		return nil, errors.New("请先点击「同步当前账号数据」后再运行 AI 分析")
	}
	works, err := a.store.ListAccountWorks(accountID)
	if err != nil {
		return nil, err
	}
	cfg, err := a.store.GetSettings()
	if err != nil {
		return nil, err
	}
	client := a.resolveLLMClient("", cfg)
	if client == nil {
		return nil, errors.New("请先在设置添加并启用一个 LLM 对话模型")
	}
	modelName := cfg.LLMModel
	if def, dErr := a.store.GetDefaultLLMModel(); dErr == nil && def != nil && strings.TrimSpace(def.Name) != "" {
		modelName = def.Name
	}

	buildSummary := func(subset []store.AccountWork) string {
		var b strings.Builder
		limit := len(subset)
		if limit > 12 {
			limit = 12
		}
		for i := 0; i < limit; i++ {
			w := subset[i]
			fmt.Fprintf(&b, "%d. [%s][%s] 时长%.1fs | %s | 播放=%d 点赞=%d 评论=%d 分享=%d 收藏=%d | 完播=%.1f%% 5秒完播=%.1f%% 2秒跳出=%.1f%% 均播=%.1fs 播放占比=%.1f%% 粉丝占比=%.1f%% 曝光=%d 主页访问=%d\n",
				i+1, w.PublishedAt, w.StatusText, w.DurationSec, w.Title,
				w.PlayCount, w.LikeCount, w.CommentCount, w.ShareCount, w.CollectCount,
				w.FinishRate, w.FinishRate5s, w.BounceRate2s, w.AvgPlaySec, w.AvgViewProportion, w.FanViewProportion, w.CoverShow, w.HomepageVisits)
		}
		if b.Len() == 0 {
			return "暂无作品数据"
		}
		return b.String()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	var contentJSON string
	if reportType == "works" {
		var withRetention []store.AccountWork
		for _, w := range works {
			if w.FinishRate > 0 || w.BounceRate2s > 0 || w.AvgPlaySec > 0 || w.FinishRate5s > 0 {
				withRetention = append(withRetention, w)
			}
		}
		target := withRetention
		if len(target) == 0 {
			target = works
		}
		contentJSON, err = client.AnalyzeWorks(ctx, acc.Platform, buildSummary(target))
	} else {
		contentJSON, err = client.AnalyzeAccount(ctx, llm.AnalyticsInput{
			Platform:        acc.Platform,
			Nickname:        snap.Nickname,
			Signature:       snap.Signature,
			FollowerCount:   snap.FollowerCount,
			FollowingCount:  snap.FollowingCount,
			TotalLiked:      snap.TotalLiked,
			WorkCount:       snap.WorkCount,
			RecentPlayCount: snap.RecentPlayCount,
			RecentLikeCount: snap.RecentLikeCount,
			RecentComments:  snap.RecentCommentCount,
			RecentShares:    snap.RecentShareCount,
			RecentFansDelta: snap.RecentFansDelta,
			ProfileVisits:   snap.ProfileVisits,
			WorksSummary:    buildSummary(works),
		})
	}
	if err != nil {
		return nil, err
	}
	rep := store.AccountAIReport{
		AccountID:   acc.ID,
		ReportType:  reportType,
		ModelName:   modelName,
		ContentJSON: contentJSON,
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	if err := a.store.SaveAccountAIReport(rep); err != nil {
		return nil, err
	}
	return &rep, nil
}

func (a *App) DeleteAccount(accountID string) error {
	if acc, err := a.store.GetAccount(accountID); err == nil {
		if acc.CookiePath != "" {
			_ = os.Remove(acc.CookiePath)
		}
		_ = os.RemoveAll(filepath.Join(a.dataDir, "profiles", acc.ID))
	}
	return a.store.DeleteAccount(accountID)
}

type PublishJobDTO struct {
	store.PublishJob
	ScreenshotURL string `json:"screenshotURL"`
}

func (a *App) ListPublishJobs() ([]PublishJobDTO, error) {
	list, err := a.store.ListPublishJobs()
	if err != nil {
		return nil, err
	}
	out := make([]PublishJobDTO, 0, len(list))
	for _, j := range list {
		out = append(out, PublishJobDTO{
			PublishJob:    j,
			ScreenshotURL: a.MediaURL(j.ScreenshotPath),
		})
	}
	return out, nil
}

type CreatePublishJobRequest struct {
	VideoID     string   `json:"videoID"`
	AccountID   string   `json:"accountID"`
	Mode        string   `json:"mode"`
	Title       string   `json:"title"`
	Body        string   `json:"body"`
	Tags        []string `json:"tags"`
	ScheduledAt string   `json:"scheduledAt"`
}

func (a *App) CreatePublishJob(req CreatePublishJobRequest) (store.PublishJob, error) {
	acc, err := a.store.GetAccount(req.AccountID)
	if err != nil {
		return store.PublishJob{}, errors.New("未找到所选账号")
	}
	coverPath := ""
	if req.Mode != "images" {
		video, err := a.store.GetVideo(req.VideoID)
		if err != nil {
			return store.PublishJob{}, errors.New("未找到所选成片")
		}
		coverPath = video.ThumbPath
	}
	tagsBytes, _ := json.Marshal(req.Tags)
	status := "pending"
	if strings.TrimSpace(req.ScheduledAt) != "" {
		status = "scheduled"
	}
	job := store.PublishJob{
		ID:          "job-" + uuid.NewString()[:8],
		VideoID:     req.VideoID,
		AccountID:   acc.ID,
		Platform:    acc.Platform,
		Mode:        req.Mode,
		Title:       req.Title,
		Body:        req.Body,
		TagsJSON:    string(tagsBytes),
		CoverPath:   coverPath,
		ScheduledAt: strings.TrimSpace(req.ScheduledAt),
		Status:      status,
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	if err := a.store.UpsertPublishJob(job); err != nil {
		return job, err
	}
	return job, nil
}

func (a *App) CancelPublishJob(jobID string) error {
	job, err := a.store.GetPublishJob(jobID)
	if err != nil {
		return err
	}
	return a.store.UpdatePublishJobStatus(jobID, "cancelled", job.LogText, job.ScreenshotPath, "")
}

func (a *App) RunPublishJobNow(jobID string) {
	go a.scheduler.ExecuteJob(context.Background(), jobID)
}
