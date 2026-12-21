package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"mochiclip/internal/analyzer"
	"mochiclip/internal/animskill"
	"mochiclip/internal/asr"
	"mochiclip/internal/editor"
	"mochiclip/internal/jianying"
	"mochiclip/internal/llm"
	"mochiclip/internal/mcpserver"
	"mochiclip/internal/pipeline"
	"mochiclip/internal/store"
)

// ============================================================================
// Viewpoints Library API
// ============================================================================

func (a *App) ListViewpointLibraries() ([]store.ViewpointLibrary, error) {
	if a.store == nil {
		return nil, errors.New("数据库未就绪")
	}
	list, err := a.store.ListViewpointLibraries()
	if list == nil {
		list = []store.ViewpointLibrary{}
	}
	return list, err
}

func (a *App) SaveViewpointLibrary(lib store.ViewpointLibrary) (store.ViewpointLibrary, error) {
	if a.store == nil {
		return lib, errors.New("数据库未就绪")
	}
	if strings.TrimSpace(lib.Name) == "" {
		return lib, errors.New("观点库名称不能为空")
	}
	if strings.TrimSpace(lib.ID) == "" {
		lib.ID = "vlib-" + uuid.NewString()[:8]
	}
	if err := a.store.UpsertViewpointLibrary(lib); err != nil {
		return lib, err
	}
	saved, err := a.store.GetViewpointLibrary(lib.ID)
	if err != nil || saved == nil {
		return lib, nil
	}
	return *saved, nil
}

func (a *App) DeleteViewpointLibrary(id string) error {
	if a.store == nil {
		return errors.New("数据库未就绪")
	}
	return a.store.DeleteViewpointLibrary(id)
}

func (a *App) ListViewpointItems(libraryID, groupLabel, status string) ([]store.ViewpointItem, error) {
	if a.store == nil {
		return nil, errors.New("数据库未就绪")
	}
	items, err := a.store.ListViewpointItems(libraryID, groupLabel, status)
	if items == nil {
		items = []store.ViewpointItem{}
	}
	return items, err
}

func (a *App) SaveViewpointItem(it store.ViewpointItem) (store.ViewpointItem, error) {
	if a.store == nil {
		return it, errors.New("数据库未就绪")
	}
	if strings.TrimSpace(it.LibraryID) == "" {
		return it, errors.New("缺少 libraryID")
	}
	if strings.TrimSpace(it.ID) == "" {
		it.ID = "vpt-" + uuid.NewString()[:8]
	}
	if strings.TrimSpace(it.Status) == "" {
		it.Status = "pending"
	}
	if err := a.store.UpsertViewpointItem(it); err != nil {
		return it, err
	}
	saved, err := a.store.GetViewpointItem(it.ID)
	if err != nil || saved == nil {
		return it, nil
	}
	return *saved, nil
}

func (a *App) UpdateViewpointItemStatus(id, status, linkedVideoID string) error {
	if a.store == nil {
		return errors.New("数据库未就绪")
	}
	return a.store.UpdateViewpointItemStatus(id, status, linkedVideoID)
}

func (a *App) DeleteViewpointItem(id string) error {
	if a.store == nil {
		return errors.New("数据库未就绪")
	}
	return a.store.DeleteViewpointItem(id)
}

func (a *App) saveViewpointDraft(draft *llm.ViewpointLibraryDraft, libraryID, fallbackName string) (store.ViewpointLibrary, error) {
	if draft == nil {
		return store.ViewpointLibrary{}, errors.New("观点库内容为空")
	}
	libID := strings.TrimSpace(libraryID)
	var lib store.ViewpointLibrary
	if libID != "" {
		if existing, err := a.store.GetViewpointLibrary(libID); err == nil && existing != nil {
			lib = *existing
		}
	}
	if lib.ID == "" {
		if libID == "" {
			libID = "vlib-" + uuid.NewString()[:8]
		}
		lib.ID = libID
	}
	if strings.TrimSpace(lib.Name) == "" {
		lib.Name = strings.TrimSpace(draft.Name)
	}
	if strings.TrimSpace(lib.Name) == "" {
		lib.Name = strings.TrimSpace(fallbackName)
	}
	if strings.TrimSpace(lib.Name) == "" {
		lib.Name = "未命名观点库"
	}
	if strings.TrimSpace(draft.Positioning) != "" {
		lib.Positioning = draft.Positioning
	}
	if strings.TrimSpace(draft.Boundaries) != "" {
		lib.Boundaries = draft.Boundaries
	}
	if strings.TrimSpace(draft.ItemFormat) != "" {
		lib.ItemFormat = draft.ItemFormat
	}
	if strings.TrimSpace(draft.Description) != "" {
		lib.Description = draft.Description
	}
	if err := a.store.UpsertViewpointLibrary(lib); err != nil {
		return lib, err
	}

	existingItems, _ := a.store.ListViewpointItems(lib.ID, "", "")
	sortBase := len(existingItems)
	items := make([]store.ViewpointItem, 0)
	for _, g := range draft.Groups {
		label := strings.TrimSpace(g.Label)
		if label == "" {
			label = "A 精选观点"
		}
		for _, it := range g.Items {
			sortBase++
			items = append(items, store.ViewpointItem{
				ID:         "vpt-" + uuid.NewString()[:8],
				LibraryID:  lib.ID,
				GroupLabel: label,
				SortOrder:  sortBase,
				Title:      strings.TrimSpace(it.Title),
				Content:    strings.TrimSpace(it.Content),
				Hook:       strings.TrimSpace(it.Hook),
				Trivia:     strings.TrimSpace(it.Trivia),
				Status:     "pending",
			})
		}
	}
	if len(items) > 0 {
		if err := a.store.BatchInsertViewpointItems(items); err != nil {
			return lib, err
		}
	}
	saved, err := a.store.GetViewpointLibrary(lib.ID)
	if err != nil || saved == nil {
		return lib, nil
	}
	return *saved, nil
}

func (a *App) GenerateViewpointsAI(req llm.GenerateViewpointsRequest, libraryID string) (store.ViewpointLibrary, error) {
	if a.store == nil {
		return store.ViewpointLibrary{}, errors.New("数据库未就绪")
	}
	cfg, err := a.store.GetSettings()
	if err != nil {
		return store.ViewpointLibrary{}, err
	}
	client := a.resolveLLMClient("", cfg)
	if client == nil {
		return store.ViewpointLibrary{}, errors.New("请先在设置添加并启用一个 LLM 对话模型")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	draft, err := client.GenerateViewpoints(ctx, req)
	if err != nil {
		return store.ViewpointLibrary{}, err
	}
	return a.saveViewpointDraft(draft, libraryID, req.Topic)
}

func (a *App) ImportViewpointsMarkdown(md, libraryName string) (store.ViewpointLibrary, error) {
	if a.store == nil {
		return store.ViewpointLibrary{}, errors.New("数据库未就绪")
	}
	if strings.TrimSpace(md) == "" {
		return store.ViewpointLibrary{}, errors.New("Markdown 内容为空")
	}
	draft, err := llm.ParseViewpointsMarkdown(md)
	if err != nil {
		return store.ViewpointLibrary{}, err
	}
	if strings.TrimSpace(libraryName) != "" {
		draft.Name = strings.TrimSpace(libraryName)
	}
	return a.saveViewpointDraft(draft, "", libraryName)
}

func (a *App) ExportViewpointsMarkdown(libraryID string) (string, error) {
	if a.store == nil {
		return "", errors.New("数据库未就绪")
	}
	lib, err := a.store.GetViewpointLibrary(libraryID)
	if err != nil || lib == nil {
		return "", errors.New("未找到观点库")
	}
	items, err := a.store.ListViewpointItems(libraryID, "", "")
	if err != nil {
		return "", err
	}
	groupOrder := make([]string, 0)
	groupMap := make(map[string][]llm.ViewpointItemDraft)
	for _, it := range items {
		label := strings.TrimSpace(it.GroupLabel)
		if label == "" {
			label = "A 精选观点"
		}
		if _, ok := groupMap[label]; !ok {
			groupOrder = append(groupOrder, label)
		}
		groupMap[label] = append(groupMap[label], llm.ViewpointItemDraft{
			Title:   it.Title,
			Content: it.Content,
			Hook:    it.Hook,
			Trivia:  it.Trivia,
		})
	}
	draft := llm.ViewpointLibraryDraft{
		Name:        lib.Name,
		Positioning: lib.Positioning,
		Boundaries:  lib.Boundaries,
		ItemFormat:  lib.ItemFormat,
		Description: lib.Description,
		Groups:      make([]llm.ViewpointGroup, 0, len(groupOrder)),
	}
	for _, label := range groupOrder {
		draft.Groups = append(draft.Groups, llm.ViewpointGroup{
			Label: label,
			Items: groupMap[label],
		})
	}
	return llm.ExportViewpointsMarkdown(draft), nil
}

// ============================================================================
// ASR Background Queue API
// ============================================================================

type ASRProgressEvent struct {
	JobID      string `json:"jobID"`
	Status     string `json:"status"`
	Percent    int    `json:"percent"`
	FileName   string `json:"fileName"`
	Transcript string `json:"transcript"`
	Error      string `json:"error"`
}

func (a *App) emitASRProgress(evt ASRProgressEvent) {
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "asr:progress", evt)
	}
}

func isDirWritable(dir string) bool {
	if strings.TrimSpace(dir) == "" {
		return false
	}
	f, err := os.CreateTemp(dir, ".mochi-write-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

type ASRInstallEvent struct {
	Percent int    `json:"percent"`
	Message string `json:"message"`
	Done    bool   `json:"done"`
	Error   string `json:"error"`
}

func (a *App) DetectLocalASREnv(pythonPath, modelDir string) asr.ASRModelEnvStatus {
	if a.store != nil {
		if cfg, err := a.store.GetSettings(); err == nil {
			if strings.TrimSpace(pythonPath) == "" {
				pythonPath = cfg.ASRPythonPath
			}
			if strings.TrimSpace(modelDir) == "" {
				modelDir = cfg.ASRModelDir
			}
		}
	}
	return asr.DetectLocalASREnv(pythonPath, modelDir)
}

func (a *App) InstallLocalASREnv(pythonPath, modelDir string) (asr.ASRModelEnvStatus, error) {
	if a.store != nil {
		if cfg, err := a.store.GetSettings(); err == nil {
			if strings.TrimSpace(pythonPath) == "" {
				pythonPath = cfg.ASRPythonPath
			}
			if strings.TrimSpace(modelDir) == "" {
				modelDir = cfg.ASRModelDir
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	emit := func(pct int, msg string) {
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "asr:install", ASRInstallEvent{Percent: pct, Message: msg})
		}
	}
	st, err := asr.InstallLocalASREnv(ctx, pythonPath, modelDir, emit)
	if a.ctx != nil {
		errStr := ""
		if err != nil {
			errStr = err.Error()
		}
		wailsRuntime.EventsEmit(a.ctx, "asr:install", ASRInstallEvent{
			Percent: func() int {
				if err != nil {
					return 0
				}
				return 100
			}(),
			Message: st.Summary,
			Done:    true,
			Error:   errStr,
		})
	}
	return st, err
}

func (a *App) StartASRJobs(paths []string, engine, model string) ([]store.ASRJob, error) {
	if a.store == nil {
		return nil, errors.New("数据库未就绪")
	}
	cfg, err := a.store.GetSettings()
	if err != nil {
		return nil, err
	}
	engine = strings.TrimSpace(engine)
	if engine == "" {
		engine = strings.TrimSpace(cfg.ASREngine)
	}
	// Local-first auto-selection when engine is empty or "auto".
	if engine == "" || engine == "auto" {
		if asr.DetectLocalASREnv(cfg.ASRPythonPath, cfg.ASRModelDir).Ready {
			engine = "local_funasr"
		} else {
			engine = "api"
		}
	}
	model = strings.TrimSpace(model)
	if model == "" {
		model = strings.TrimSpace(cfg.ASRModel)
	}
	if model == "" {
		if engine == "local_funasr" {
			model = asr.SenseVoiceRepoID
		} else {
			model = asr.DefaultAPIModel
		}
	}

	jobs := make([]store.ASRJob, 0, len(paths))
	now := time.Now().Format(time.RFC3339Nano)
	for _, rawPath := range paths {
		p := strings.TrimSpace(rawPath)
		if p == "" {
			continue
		}
		job := store.ASRJob{
			ID:        "asr-" + uuid.NewString()[:8],
			SourcePath: p,
			FileName:  filepath.Base(p),
			Engine:    engine,
			Model:     model,
			Status:    "queued",
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := a.store.UpsertASRJob(job); err != nil {
			return nil, err
		}
		wrap, _ := json.Marshal(map[string]any{"asrJobID": job.ID, "engine": job.Engine, "model": job.Model})
		_ = a.store.UpsertCreationHistory(store.CreationHistoryRow{
			ID:           "hist-" + job.ID,
			Mode:         "asr",
			Title:        job.FileName,
			Status:       "queued",
			ProgressPct:  0,
			ProgressNote: fmt.Sprintf("排队中 · %s (%s)", job.Engine, job.Model),
			PayloadJSON:  string(wrap),
			CreatedAt:    now,
		})
		jobs = append(jobs, job)
		a.emitASRProgress(ASRProgressEvent{
			JobID:    job.ID,
			Status:   "queued",
			Percent:  0,
			FileName: job.FileName,
		})
	}
	if len(jobs) == 0 {
		return []store.ASRJob{}, errors.New("请选择至少一个音频或视频文件")
	}

	env := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
	fallbackOutDir := filepath.Join(a.dataDir, "asr_outputs")
	_ = os.MkdirAll(fallbackOutDir, 0o755)
	apiURL := strings.TrimSpace(cfg.ASRAPIURL)
	apiKey := strings.TrimSpace(cfg.ASRAPIKey)
	if apiKey == "" && strings.TrimSpace(cfg.OpenAITTSKey) != "" {
		apiKey = strings.TrimSpace(cfg.OpenAITTSKey)
	}

	workers := cfg.ASRConcurrency
	if workers <= 0 {
		workers = 2
	}
	if workers > 6 {
		workers = 6
	}
	go func(queue []store.ASRJob, maxWorkers int) {
		sem := make(chan struct{}, maxWorkers)
		var wg sync.WaitGroup
		for _, job := range queue {
			wg.Add(1)
			go func(job store.ASRJob) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				_ = a.store.UpdateASRJobStatus(job.ID, "running", 5, 0, "", "", "", "", "")
				_ = a.store.UpdateCreationHistoryStatus("hist-"+job.ID, "running", 5, fmt.Sprintf("识别中 · %s", job.Engine), "", "", "")
				a.emitASRProgress(ASRProgressEvent{
					JobID:    job.ID,
					Status:   "running",
					Percent:  5,
					FileName: job.FileName,
				})

				srcDir := filepath.Dir(job.SourcePath)
				outDir := srcDir
				if !isDirWritable(srcDir) {
					outDir = fallbackOutDir
				}

				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
				res, tErr := asr.Transcribe(ctx, asr.TranscribeRequest{
					SourcePath:      job.SourcePath,
					Engine:          job.Engine,
					APIURL:          apiURL,
					APIKey:          apiKey,
					Model:           job.Model,
					FFmpegPath:      env.FFmpegPath,
					PythonPath:      cfg.ASRPythonPath,
					ModelScopeCache: cfg.ASRModelDir,
					OutputDir:       outDir,
					Concurrency:     maxWorkers,
					OnProgress: func(pct int, _ string) {
						if pct < 5 {
							pct = 5
						}
						if pct > 98 {
							pct = 98
						}
						_ = a.store.UpdateASRJobStatus(job.ID, "running", pct, 0, "", "", "", "", "")
						_ = a.store.UpdateCreationHistoryStatus("hist-"+job.ID, "running", pct, fmt.Sprintf("识别中 %d%%", pct), "", "", "")
						a.emitASRProgress(ASRProgressEvent{
							JobID:    job.ID,
							Status:   "running",
							Percent:  pct,
							FileName: job.FileName,
						})
					},
				})
				cancel()

				if tErr != nil {
					_ = a.store.UpdateASRJobStatus(job.ID, "failed", 0, 0, "", "", "", "", tErr.Error())
					_ = a.store.UpdateCreationHistoryStatus("hist-"+job.ID, "failed", 0, tErr.Error(), "", "", "")
					a.emitASRProgress(ASRProgressEvent{
						JobID:    job.ID,
						Status:   "failed",
						Percent:  0,
						FileName: job.FileName,
						Error:    tErr.Error(),
					})
					return
				}

				_ = a.store.UpdateASRJobStatus(
					job.ID,
					"completed",
					100,
					res.DurationSec,
					res.Transcript,
					res.SRTContent,
					res.OutputTxtPath,
					res.OutputSrtPath,
					"",
				)
				_ = a.store.UpdateCreationHistoryStatus("hist-"+job.ID, "completed", 100, fmt.Sprintf("已完成 · %.1fs", res.DurationSec), "", res.OutputTxtPath, "")
				a.emitASRProgress(ASRProgressEvent{
					JobID:      job.ID,
					Status:     "completed",
					Percent:    100,
					FileName:   job.FileName,
					Transcript: res.Transcript,
				})
			}(job)
		}
		wg.Wait()
	}(jobs, workers)

	return jobs, nil
}

func (a *App) ListASRJobs() ([]store.ASRJob, error) {
	if a.store == nil {
		return nil, errors.New("数据库未就绪")
	}
	list, err := a.store.ListASRJobs(100)
	if list == nil {
		list = []store.ASRJob{}
	}
	return list, err
}

func (a *App) DeleteASRJob(id string) error {
	if a.store == nil {
		return errors.New("数据库未就绪")
	}
	return a.store.DeleteASRJob(id)
}

func (a *App) ExportASRSubtitle(id, format string) (string, error) {
	if a.store == nil {
		return "", errors.New("数据库未就绪")
	}
	job, err := a.store.GetASRJob(id)
	if err != nil || job == nil {
		return "", errors.New("未找到转写任务")
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if format != "txt" {
		format = "srt"
	}
	content := job.SRTContent
	filterName := "SRT 字幕 (*.srt)"
	filterPattern := "*.srt"
	if format == "txt" {
		content = job.Transcript
		filterName = "文本文件 (*.txt)"
		filterPattern = "*.txt"
	}
	stem := strings.TrimSuffix(job.FileName, filepath.Ext(job.FileName))
	if stem == "" {
		stem = job.ID
	}
	outPath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:            "导出转写结果",
		DefaultDirectory: a.dialogDefaultDir(""),
		DefaultFilename:  stem + "." + format,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: filterName, Pattern: filterPattern},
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

// ============================================================================
// Jianying Draft & SAMI TTS API
// ============================================================================

type JianyingStatusDTO struct {
	DraftsRoot       string `json:"draftsRoot"`
	DraftsRootExists bool   `json:"draftsRootExists"`
	DeviceID         string `json:"deviceID"`
	IID              string `json:"iid"`
	ConfigFound      bool   `json:"configFound"`
	ConfigSource     string `json:"configSource"`
	SpeakerCount     int    `json:"speakerCount"`
}

type JianyingUpdateResult struct {
	UpdatedCount int    `json:"updatedCount"`
	BackupPath   string `json:"backupPath"`
}

func (a *App) GetJianyingStatus() JianyingStatusDTO {
	cfg := store.DefaultSettings()
	if a.store != nil {
		if c, err := a.store.GetSettings(); err == nil {
			cfg = c
		}
	}
	root := jianying.DetectDraftsRoot(cfg.JianyingDraftDir)
	rootExists := false
	if root != "" {
		if st, err := os.Stat(root); err == nil && st.IsDir() {
			rootExists = true
		}
	}
	localCfg := jianying.DetectLocalConfig()
	deviceID := strings.TrimSpace(cfg.JianyingDeviceID)
	iid := strings.TrimSpace(cfg.JianyingIID)
	configSource := localCfg.Source
	configFound := localCfg.Found
	if deviceID == "" {
		deviceID = localCfg.DeviceID
	} else {
		configFound = true
		if configSource == "" {
			configSource = "settings"
		}
	}
	if iid == "" {
		iid = localCfg.IID
	}
	return JianyingStatusDTO{
		DraftsRoot:       root,
		DraftsRootExists: rootExists,
		DeviceID:         deviceID,
		IID:              iid,
		ConfigFound:      configFound,
		ConfigSource:     configSource,
		SpeakerCount:     len(jianying.PopularSpeakers()),
	}
}

func (a *App) ListJianyingDrafts(root string) ([]jianying.DraftSummary, error) {
	if strings.TrimSpace(root) == "" {
		cfg := store.DefaultSettings()
		if a.store != nil {
			if c, err := a.store.GetSettings(); err == nil {
				cfg = c
			}
		}
		root = jianying.DetectDraftsRoot(cfg.JianyingDraftDir)
	}
	if strings.TrimSpace(root) == "" {
		return []jianying.DraftSummary{}, nil
	}
	list, err := jianying.ListDrafts(root)
	if list == nil {
		list = []jianying.DraftSummary{}
	}
	return list, err
}

func (a *App) InspectJianyingDraft(draftPath string) (*jianying.DraftInspection, error) {
	return jianying.InspectDraft(draftPath)
}

func (a *App) UpdateJianyingDraftTexts(draftPath string, edits []jianying.TextEdit) (JianyingUpdateResult, error) {
	count, backupPath, err := jianying.UpdateDraftTexts(draftPath, edits)
	return JianyingUpdateResult{
		UpdatedCount: count,
		BackupPath:   backupPath,
	}, err
}

func (a *App) ExportToJianyingDraft(req jianying.ExportDraftRequest) (*jianying.ExportDraftResult, error) {
	cfg := store.DefaultSettings()
	if a.store != nil {
		if c, err := a.store.GetSettings(); err == nil {
			cfg = c
		}
	}
	if strings.TrimSpace(req.RootDir) == "" {
		req.RootDir = jianying.DetectDraftsRoot(cfg.JianyingDraftDir)
	}
	if strings.TrimSpace(req.RootDir) == "" {
		return nil, errors.New("未检测到剪映草稿目录，请先在设置中配置剪映草稿目录路径")
	}
	if strings.TrimSpace(req.FFprobePath) == "" {
		env := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
		req.FFprobePath = env.FFprobePath
	}
	return jianying.ExportDraft(req)
}

func (a *App) ListJianyingSpeakers() []jianying.SpeakerOption {
	return jianying.PopularSpeakers()
}

func (a *App) PreviewJianyingVoice(text, speaker string) (VoicePreviewResult, error) {
	if strings.TrimSpace(speaker) == "" {
		speaker = "zh_male_vopyounan"
	}
	return a.PreviewVoice(text, "jianying_sami", speaker, "+0%")
}

// ============================================================================
// MCP Status & Backend Adapter (22 Tools)
// ============================================================================

type MCPStatusDTO struct {
	ExePath         string `json:"exePath"`
	HTTPEnabled     bool   `json:"httpEnabled"`
	HTTPPort        int    `json:"httpPort"`
	HTTPURL         string `json:"httpURL"`
	HTTPRunning     bool   `json:"httpRunning"`
	ToolCount       int    `json:"toolCount"`
	StdioConfigJSON string `json:"stdioConfigJSON"`
	HTTPConfigJSON  string `json:"httpConfigJSON"`
}

func (a *App) GetMCPStatus() MCPStatusDTO {
	cfg := store.DefaultSettings()
	if a.store != nil {
		if c, err := a.store.GetSettings(); err == nil {
			cfg = c
		}
	}
	exePath, err := os.Executable()
	if err != nil {
		exePath = "MochiClip.exe"
	}
	port := normalizeMCPPort(cfg.MCPHTTPPort)
	httpURL := fmt.Sprintf("http://127.0.0.1:%d/mcp", port)
	a.mu.Lock()
	running := a.mcpHTTPServer != nil
	if running && a.mcpHTTPPort > 0 {
		port = a.mcpHTTPPort
		httpURL = fmt.Sprintf("http://127.0.0.1:%d/mcp", port)
	}
	a.mu.Unlock()

	stdioBytes, _ := json.MarshalIndent(map[string]any{
		"mcpServers": map[string]any{
			"mochiclip": map[string]any{
				"command": exePath,
				"args":    []string{"--mcp"},
			},
		},
	}, "", "  ")
	httpBytes, _ := json.MarshalIndent(map[string]any{
		"mcpServers": map[string]any{
			"mochiclip": map[string]any{
				"type": "http",
				"url":  httpURL,
			},
		},
	}, "", "  ")

	return MCPStatusDTO{
		ExePath:         exePath,
		HTTPEnabled:     cfg.MCPHTTPEnabled,
		HTTPPort:        port,
		HTTPURL:         httpURL,
		HTTPRunning:     running,
		ToolCount:       len(mcpserver.ToolDefinitions()),
		StdioConfigJSON: string(stdioBytes),
		HTTPConfigJSON:  string(httpBytes),
	}
}

func (a *App) MCPBackend() mcpserver.Backend {
	return &appMCPBackend{app: a}
}

type appMCPBackend struct {
	app *App
}

func unmarshalArgs[T any](raw json.RawMessage) (T, error) {
	var v T
	if len(raw) == 0 || string(raw) == "null" {
		return v, nil
	}
	err := json.Unmarshal(raw, &v)
	return v, err
}

func (b *appMCPBackend) GetStatus(_ context.Context) (any, error) {
	a := b.app
	env := a.GetMediaEnv()
	jy := a.GetJianyingStatus()
	mcp := a.GetMCPStatus()
	videoCount, accCount, vpCount, asrCount := 0, 0, 0, 0
	if list, err := a.store.ListVideos(); err == nil {
		videoCount = len(list)
	}
	if list, err := a.store.ListAccounts(); err == nil {
		accCount = len(list)
	}
	if list, err := a.store.ListViewpointLibraries(); err == nil {
		vpCount = len(list)
	}
	if list, err := a.store.ListASRJobs(200); err == nil {
		asrCount = len(list)
	}
	return map[string]any{
		"dataDir":  a.dataDir,
		"ffmpeg":   env,
		"jianying": jy,
		"mcp":      mcp,
		"counts": map[string]int{
			"videos":             videoCount,
			"accounts":           accCount,
			"viewpointLibraries": vpCount,
			"asrJobs":            asrCount,
		},
	}, nil
}

func (b *appMCPBackend) ListSkills(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		Category string `json:"category"`
	}](args)
	if err != nil {
		return nil, err
	}
	cat := strings.ToLower(strings.TrimSpace(p.Category))
	out := make(map[string]any)
	if cat == "" || cat == "all" || cat == "animation" {
		if list, err := b.app.ListAnimSkills(); err == nil {
			out["animationSkills"] = list
		}
	}
	if cat == "" || cat == "all" || cat == "post" || cat == "copy" {
		if list, err := b.app.ListCopySkills(); err == nil {
			out["copySkills"] = list
		}
		out["postingSkills"] = b.app.ListPostingSkills()
	}
	return out, nil
}

func (b *appMCPBackend) SaveSkill(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Category string `json:"category"`
		Content  string `json:"content"`
	}](args)
	if err != nil {
		return nil, err
	}
	cat := strings.ToLower(strings.TrimSpace(p.Category))
	if cat == "post" || cat == "copy" {
		return b.app.SaveCopySkill(store.CopySkill{
			ID:         p.ID,
			Name:       p.Name,
			Category:   p.Category,
			SystemRule: p.Content,
		})
	}
	return b.app.SaveAnimSkill(animskill.Skill{
		ID:           p.ID,
		Name:         p.Name,
		Category:     p.Category,
		Scope:        "both",
		Instructions: p.Content,
	})
}

func (b *appMCPBackend) ListTemplates(_ context.Context) (any, error) {
	return b.app.ListTemplates()
}

func (b *appMCPBackend) GenerateScript(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		Topic       string `json:"topic"`
		Style       string `json:"style"`
		DurationSec int    `json:"durationSec"`
		Platform    string `json:"platform"`
		SkillID     string `json:"skillID"`
	}](args)
	if err != nil {
		return nil, err
	}
	return b.app.GenerateScript(llm.GenerateRequest{
		Topic:             p.Topic,
		Style:             p.Style,
		TargetDurationSec: p.DurationSec,
		CopySkillID:       p.SkillID,
		Language:          "zh-CN",
	})
}

func (b *appMCPBackend) StartVideoRender(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		Title       string `json:"title"`
		Script      string `json:"script"`
		Mode        string `json:"mode"`
		TemplateID  string `json:"templateID"`
		Voice       string `json:"voice"`
		TTSProvider string `json:"ttsProvider"`
		Width       int    `json:"width"`
		Height      int    `json:"height"`
	}](args)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.TemplateID) != "" {
		taskID, err := b.app.StartBatchTemplateGenerate(p.TemplateID, []string{p.Title}, "", "", "")
		return map[string]any{"taskID": taskID, "mode": "template_batch"}, err
	}
	aspect := "9:16"
	if p.Width > 0 && p.Height > 0 && p.Width > p.Height {
		aspect = "16:9"
	}
	mode := strings.TrimSpace(p.Mode)
	if mode == "" {
		mode = "stock_mix"
	}
	taskID, err := b.app.StartGenerate(pipeline.GenerateRequest{
		TemplateMode: mode,
		Topic:        p.Title,
		DouyinTitle:  p.Title,
		Script:       p.Script,
		Voice:        p.Voice,
		Aspect:       aspect,
		Language:     "zh-CN",
		AudioMode:    "tts",
		MaterialSource: "auto",
		SubtitleEnabled: true,
	})
	return map[string]any{"taskID": taskID, "mode": mode}, err
}

func (b *appMCPBackend) ListHistory(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		Limit int `json:"limit"`
	}](args)
	if err != nil {
		return nil, err
	}
	list, err := b.app.ListCreationHistory("", "")
	if err != nil {
		return nil, err
	}
	if p.Limit > 0 && p.Limit < len(list) {
		list = list[:p.Limit]
	}
	return list, nil
}

func (b *appMCPBackend) ListVideos(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		Limit int `json:"limit"`
	}](args)
	if err != nil {
		return nil, err
	}
	list, err := b.app.ListVideos()
	if err != nil {
		return nil, err
	}
	if p.Limit > 0 && p.Limit < len(list) {
		list = list[:p.Limit]
	}
	return list, nil
}

func (b *appMCPBackend) EvaluateViralScore(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		Title    string `json:"title"`
		Script   string `json:"script"`
		Platform string `json:"platform"`
	}](args)
	if err != nil {
		return nil, err
	}
	return b.app.EvaluateViralScore(llm.ViralEvalRequest{
		Title:  p.Title,
		Script: p.Script,
		Mode:   p.Platform,
	}, "")
}

func (b *appMCPBackend) AutoOptimizeViral(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		Title       string `json:"title"`
		Script      string `json:"script"`
		Platform    string `json:"platform"`
		TargetScore int    `json:"targetScore"`
	}](args)
	if err != nil {
		return nil, err
	}
	return b.app.AutoOptimizeViralContent(llm.ViralOptimizeRequest{
		ViralEvalRequest: llm.ViralEvalRequest{
			Title:  p.Title,
			Script: p.Script,
			Mode:   p.Platform,
		},
		TargetScore: p.TargetScore,
		MaxRounds:   3,
	}, "")
}

func (b *appMCPBackend) AnalyzeVideo(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		VideoPath string `json:"videoPath"`
		Prompt    string `json:"prompt"`
	}](args)
	if err != nil {
		return nil, err
	}
	return b.app.AnalyzeReferenceVideo(analyzer.AnalyzeVideoRequest{
		VideoPath:   p.VideoPath,
		RemakeTopic: p.Prompt,
		EnableRemake: strings.TrimSpace(p.Prompt) != "",
		MaxFrames:   8,
	})
}

func (b *appMCPBackend) ListViewpointLibraries(_ context.Context) (any, error) {
	return b.app.ListViewpointLibraries()
}

func (b *appMCPBackend) GenerateViewpoints(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		LibraryID   string `json:"libraryID"`
		LibraryName string `json:"libraryName"`
		Positioning string `json:"positioning"`
		Boundaries  string `json:"boundaries"`
		Count       int    `json:"count"`
	}](args)
	if err != nil {
		return nil, err
	}
	topic := strings.TrimSpace(p.LibraryName)
	if topic == "" {
		topic = strings.TrimSpace(p.Positioning)
	}
	return b.app.GenerateViewpointsAI(llm.GenerateViewpointsRequest{
		Topic:       topic,
		Positioning: p.Positioning,
		Boundaries:  p.Boundaries,
		CountPerGrp: p.Count,
	}, p.LibraryID)
}

func (b *appMCPBackend) ListASRJobs(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		Limit int `json:"limit"`
	}](args)
	if err != nil {
		return nil, err
	}
	list, err := b.app.ListASRJobs()
	if err != nil {
		return nil, err
	}
	if p.Limit > 0 && p.Limit < len(list) {
		list = list[:p.Limit]
	}
	return list, nil
}

func (b *appMCPBackend) StartASRJob(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		SourcePath string `json:"sourcePath"`
		Engine     string `json:"engine"`
		Model      string `json:"model"`
	}](args)
	if err != nil {
		return nil, err
	}
	jobs, err := b.app.StartASRJobs([]string{p.SourcePath}, p.Engine, p.Model)
	if err != nil {
		return nil, err
	}
	if len(jobs) == 1 {
		return jobs[0], nil
	}
	return jobs, nil
}

func (b *appMCPBackend) ListJianyingDrafts(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		RootDir string `json:"rootDir"`
	}](args)
	if err != nil {
		return nil, err
	}
	return b.app.ListJianyingDrafts(p.RootDir)
}

func (b *appMCPBackend) InspectJianyingDraft(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		DraftPath string `json:"draftPath"`
	}](args)
	if err != nil {
		return nil, err
	}
	return b.app.InspectJianyingDraft(p.DraftPath)
}

func (b *appMCPBackend) ExportJianyingDraft(_ context.Context, args json.RawMessage) (any, error) {
	req, err := unmarshalArgs[jianying.ExportDraftRequest](args)
	if err != nil {
		return nil, err
	}
	return b.app.ExportToJianyingDraft(req)
}

func (b *appMCPBackend) ListHotTrends(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		Platform string `json:"platform"`
		Limit    int    `json:"limit"`
	}](args)
	if err != nil {
		return nil, err
	}
	src := strings.TrimSpace(p.Platform)
	if src == "" || src == "douyin" {
		src = "douyin_hot"
	}
	list, err := b.app.ListHotTrends(src)
	if err != nil {
		return nil, err
	}
	if p.Limit > 0 && p.Limit < len(list) {
		list = list[:p.Limit]
	}
	return list, nil
}

func (b *appMCPBackend) DownloadHotVideo(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		URL       string `json:"url"`
		AccountID string `json:"accountID"`
		Title     string `json:"title"`
	}](args)
	if err != nil {
		return nil, err
	}
	return b.app.DownloadHotTrendVideo(p.URL, p.Title, p.AccountID)
}

func (b *appMCPBackend) ListAccounts(_ context.Context) (any, error) {
	return b.app.ListAccounts()
}

func (b *appMCPBackend) CreatePublishJob(_ context.Context, args json.RawMessage) (any, error) {
	p, err := unmarshalArgs[struct {
		VideoID     string   `json:"videoID"`
		AccountID   string   `json:"accountID"`
		Title       string   `json:"title"`
		Description string   `json:"description"`
		Tags        []string `json:"tags"`
		ScheduledAt string   `json:"scheduledAt"`
	}](args)
	if err != nil {
		return nil, err
	}
	return b.app.CreatePublishJob(CreatePublishJobRequest{
		VideoID:     p.VideoID,
		AccountID:   p.AccountID,
		Mode:        "video",
		Title:       p.Title,
		Body:        p.Description,
		Tags:        p.Tags,
		ScheduledAt: p.ScheduledAt,
	})
}
