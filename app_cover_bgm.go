package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"mochiclip/internal/editor"
	"mochiclip/internal/store"
)

// ==================== BGM Music Library ====================

func (a *App) bgmDir() string {
	dir := filepath.Join(a.dataDir, "bgm")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func (a *App) ListBGMTracks() ([]store.BGMTrack, error) {
	if a.store == nil {
		return []store.BGMTrack{}, nil
	}
	list, err := a.store.ListBGMTracks()
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (a *App) ImportBGMTracks() ([]store.BGMTrack, error) {
	if a.ctx == nil {
		return nil, errors.New("app context not ready")
	}
	paths, err := wailsRuntime.OpenMultipleFilesDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择要导入的 BGM 音频文件",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "音频文件", Pattern: "*.mp3;*.wav;*.m4a;*.aac;*.ogg;*.flac"},
		},
	})
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return []store.BGMTrack{}, nil
	}
	imported := make([]store.BGMTrack, 0, len(paths))
	for _, p := range paths {
		t, iErr := a.ImportBGMFile(p, "", "通用", "")
		if iErr == nil && t != nil {
			imported = append(imported, *t)
		}
	}
	return imported, nil
}

func (a *App) ImportBGMFile(srcPath, name, category, tags string) (*store.BGMTrack, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	srcPath = strings.TrimSpace(srcPath)
	if srcPath == "" {
		return nil, errors.New("音频路径为空")
	}
	info, err := os.Stat(srcPath)
	if err != nil || info.IsDir() {
		return nil, fmt.Errorf("无法读取音频文件: %w", err)
	}
	ext := strings.ToLower(filepath.Ext(srcPath))
	switch ext {
	case ".mp3", ".wav", ".m4a", ".aac", ".ogg", ".flac":
	default:
		return nil, fmt.Errorf("不支持的音频格式: %s", ext)
	}

	id := "bgm-" + uuid.NewString()[:8]
	baseName := strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
	displayName := strings.TrimSpace(name)
	if displayName == "" {
		displayName = baseName
	}
	safeBase := sanitizeSlug(baseName)
	dst := filepath.Join(a.bgmDir(), fmt.Sprintf("%s_%s%s", safeBase, id[4:], ext))

	in, err := os.Open(srcPath)
	if err != nil {
		return nil, err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return nil, err
	}
	n, cpErr := io.Copy(out, in)
	clErr := out.Close()
	if cpErr != nil || clErr != nil {
		_ = os.Remove(dst)
		if cpErr != nil {
			return nil, cpErr
		}
		return nil, clErr
	}

	durSec := 0.0
	if cfg, cErr := a.store.GetSettings(); cErr == nil {
		env := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
		if env.FFprobeFound {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			if d, pErr := editor.ProbeDuration(ctx, env.FFprobePath, dst); pErr == nil && d > 0 {
				durSec = d
			}
			cancel()
		}
	}

	if strings.TrimSpace(category) == "" {
		category = "通用"
	}
	track := store.BGMTrack{
		ID:          id,
		Name:        displayName,
		Category:    strings.TrimSpace(category),
		FilePath:    dst,
		DurationSec: durSec,
		SizeBytes:   n,
		Tags:        strings.TrimSpace(tags),
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	if err := a.store.UpsertBGMTrack(track); err != nil {
		_ = os.Remove(dst)
		return nil, err
	}
	return &track, nil
}

func (a *App) UpdateBGMTrack(id, name, category, tags string) (*store.BGMTrack, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	existing, err := a.store.GetBGMTrack(strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if n := strings.TrimSpace(name); n != "" {
		existing.Name = n
	}
	if c := strings.TrimSpace(category); c != "" {
		existing.Category = c
	}
	existing.Tags = strings.TrimSpace(tags)
	if err := a.store.UpsertBGMTrack(*existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (a *App) DeleteBGMTrack(id string) error {
	if a.store == nil {
		return errors.New("store not ready")
	}
	existing, err := a.store.GetBGMTrack(strings.TrimSpace(id))
	if err == nil && existing != nil && existing.FilePath != "" {
		dirAbs, _ := filepath.Abs(a.bgmDir())
		fileAbs, _ := filepath.Abs(existing.FilePath)
		if strings.HasPrefix(strings.ToLower(fileAbs), strings.ToLower(dirAbs+string(filepath.Separator))) {
			_ = os.Remove(fileAbs)
		}
	}
	return a.store.DeleteBGMTrack(strings.TrimSpace(id))
}

func (a *App) OpenBGMDir() error {
	a.OpenPathInExplorer(a.bgmDir())
	return nil
}

// ==================== Canvas Cover Skill Detection & Studio ====================

type CoverSkillEnvStatus struct {
	Found         bool     `json:"found"`
	BaseDir       string   `json:"baseDir"`
	RoyCoverPy    string   `json:"royCoverPy"`
	TemplateHTML  string   `json:"templateHTML"`
	ShotCJS       string   `json:"shotCJS"`
	BuiltInReady  bool     `json:"builtInReady"`
	RequiresImage bool     `json:"requiresImage"`
	Summary       string   `json:"summary"`
	Missing       []string `json:"missing"`
}

func (a *App) DetectCoverSkillEnv(configuredDir string) CoverSkillEnvStatus {
	base := strings.TrimSpace(configuredDir)
	if base == "" && a.store != nil {
		if cfg, err := a.store.GetSettings(); err == nil {
			base = strings.TrimSpace(cfg.CoverSkillDir)
		}
	}
	candidates := []string{}
	if base != "" {
		candidates = append(candidates, base)
	}
	candidates = append(candidates,
		`E:\BaiduNetdiskDownload\AI自动化视频工作流_引擎脚本`,
		`D:\AI自动化视频工作流_引擎脚本`,
		`C:\AI自动化视频工作流_引擎脚本`,
	)

	chosen := ""
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			chosen = c
			break
		}
	}

	status := CoverSkillEnvStatus{
		BaseDir:       chosen,
		BuiltInReady:  true,
		RequiresImage: false,
		Missing:       []string{},
	}
	if chosen == "" {
		status.Summary = "未检测到外部封面脚本目录；内置 HTML5 Canvas 封面引擎已就绪（零生图消耗）"
		status.Missing = append(status.Missing, "外部封面脚本目录")
		return status
	}

	royPy := filepath.Join(chosen, "脚本", "90_公共库", "01_工具", "roy_cover.py")
	tplHTML := filepath.Join(chosen, "脚本", "04_剪辑", "roy16x9", "template.html")
	shotCJS := filepath.Join(chosen, "脚本", "04_剪辑", "motion", "shot_html.cjs")

	if fileExists(royPy) {
		status.RoyCoverPy = royPy
	} else {
		status.Missing = append(status.Missing, "roy_cover.py")
	}
	if fileExists(tplHTML) {
		status.TemplateHTML = tplHTML
	} else {
		status.Missing = append(status.Missing, "roy16x9/template.html")
	}
	if fileExists(shotCJS) {
		status.ShotCJS = shotCJS
	} else {
		status.Missing = append(status.Missing, "motion/shot_html.cjs")
	}

	status.Found = status.RoyCoverPy != "" && status.TemplateHTML != ""
	if status.Found {
		status.Summary = "已检测到外部 Canvas 封面模板（roy_cover.py + template.html），纯 HTML/Canvas 渲染，无需消耗生图 API"
	} else {
		status.Summary = "外部目录部分组件缺失，可直接使用内置 HTML5 Canvas 封面引擎（零生图消耗）"
	}
	return status
}

type CoverCopyResult struct {
	Title     string `json:"title"`
	Subtitle  string `json:"subtitle"`
	EnTagline string `json:"enTagline"`
	Tag       string `json:"tag"`
	Brand     string `json:"brand"`
}

func (a *App) GenerateCoverCopy(topic, script, preset string) (*CoverCopyResult, error) {
	if a.store == nil {
		return nil, errors.New("数据库未就绪")
	}
	cfg, err := a.store.GetSettings()
	if err != nil {
		return nil, err
	}
	cli := a.resolveLLMClient("", cfg)
	if cli == nil {
		return nil, errors.New("未配置可用 LLM 模型，请先在「设置」中添加")
	}
	topic = strings.TrimSpace(topic)
	script = strings.TrimSpace(script)
	if topic == "" && script == "" {
		return nil, errors.New("请输入视频主题或文案")
	}

	sysPrompt := `你是顶级短视频封面文案策划（适配抖音/小红书/B站高点击率封面）。
只输出严格 JSON（不要 markdown 代码块，不要解释）：
{
  "title": "主大标题（4-7个中文字，强反常识或直击痛点，适合超大粗体）",
  "subtitle": "副标题钩子（8-16个字，制造好奇或点出收益）",
  "enTagline": "简短高级感英文装饰词（2-4个词，如 WAKE UP EARLY）",
  "tag": "角落分类标签（2-4个字，如 认知觉醒 / 效率干货 / 情感真相）",
  "brand": "品牌角标文字（如 MochiClip 干货）"
}`
	userPrompt := fmt.Sprintf("封面版式：%s\n主题：%s\n文案摘要：%s", preset, topic, truncateRunes(script, 600))
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	raw, err := cli.ChatVision(ctx, sysPrompt, userPrompt, nil, 0.55)
	if err != nil {
		return nil, err
	}
	cleaned := strings.TrimSpace(raw)
	if idx := strings.Index(cleaned, "{"); idx >= 0 {
		cleaned = cleaned[idx:]
	}
	if idx := strings.LastIndex(cleaned, "}"); idx >= 0 {
		cleaned = cleaned[:idx+1]
	}
	var out CoverCopyResult
	if err := json.Unmarshal([]byte(cleaned), &out); err != nil {
		return nil, fmt.Errorf("解析封面文案 JSON 失败: %w", err)
	}
	return &out, nil
}

func (a *App) coversDir() string {
	dir := filepath.Join(a.dataDir, "covers")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

type SaveCoverResult struct {
	FilePath string `json:"filePath"`
	FileName string `json:"fileName"`
	URL      string `json:"url"`
}

func (a *App) SaveCoverPNG(dataURL, fileName, targetDir string) (*SaveCoverResult, error) {
	raw := strings.TrimSpace(dataURL)
	if idx := strings.Index(raw, ","); idx >= 0 {
		raw = raw[idx+1:]
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(data) < 64 {
		return nil, errors.New("无效的 PNG 图片数据")
	}
	dir := strings.TrimSpace(targetDir)
	if dir == "" {
		dir = a.coversDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(fileName)
	if name == "" {
		name = "cover_" + time.Now().Format("20060102_150405") + ".png"
	}
	name = sanitizeSlug(strings.TrimSuffix(name, filepath.Ext(name))) + ".png"
	outPath := filepath.Join(dir, name)
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		return nil, err
	}
	return &SaveCoverResult{
		FilePath: outPath,
		FileName: name,
		URL:      a.MediaURL(outPath),
	}, nil
}

func (a *App) OpenCoversDir() error {
	a.OpenPathInExplorer(a.coversDir())
	return nil
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
