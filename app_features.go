package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"mochiclip/internal/analyzer"
	"mochiclip/internal/editor"
	"mochiclip/internal/llm"
	"mochiclip/internal/store"
)

// CreationHistoryDTO enriches CreationHistoryRow with live media URLs and disk asset health.
type CreationHistoryDTO struct {
	store.CreationHistoryRow
	ThumbURL      string `json:"thumbURL"`
	OutputURL     string `json:"outputURL"`
	AssetsReady   bool   `json:"assetsReady"`
	AssetsSummary string `json:"assetsSummary"`
}

func fileExists(p string) bool {
	p = strings.TrimSpace(p)
	if p == "" {
		return false
	}
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func (a *App) enrichHistoryRow(r store.CreationHistoryRow) CreationHistoryDTO {
	dto := CreationHistoryDTO{
		CreationHistoryRow: r,
		ThumbURL:           a.MediaURL(r.ThumbPath),
		OutputURL:          a.MediaURL(r.OutputPath),
		AssetsReady:        true,
	}
	if r.Mode == "ai_video" {
		pid := strings.TrimPrefix(r.ID, "hist-")
		if rows, err := a.store.ListAIVideoProjects(50); err == nil {
			for _, pr := range rows {
				if pr.ID != pid {
					continue
				}
				var p AIVideoProjectStateDTO
				if json.Unmarshal([]byte(pr.PayloadJSON), &p) == nil {
					totalShots := len(p.Shots)
					existShots := 0
					for _, s := range p.Shots {
						if fileExists(s.VideoPath) {
							existShots++
						}
					}
					assetExist := 0
					for _, as := range p.Assets {
						if fileExists(as.ImagePath) {
							assetExist++
						}
					}
					if totalShots > 0 {
						dto.AssetsSummary = fmt.Sprintf("分镜视频 %d/%d · 资产图 %d/%d", existShots, totalShots, assetExist, len(p.Assets))
						if existShots < totalShots && r.Status == "completed" {
							dto.AssetsReady = fileExists(r.OutputPath)
						}
					} else {
						dto.AssetsSummary = "仅策划草稿，无分镜文件"
					}
					if dto.ThumbPath == "" {
						for _, s := range p.Shots {
							if fileExists(s.ThumbPath) {
								dto.ThumbPath = s.ThumbPath
								dto.ThumbURL = a.MediaURL(s.ThumbPath)
								break
							}
						}
					}
				}
				break
			}
		}
		if r.OutputPath != "" && !fileExists(r.OutputPath) {
			dto.AssetsReady = false
			dto.AssetsSummary = "成片文件已移动或删除（工程素材仍可重合成）"
		}
		if dto.AssetsSummary == "" {
			dto.AssetsSummary = "工程参数已保留，可继续编辑"
		}
		return dto
	}

	if r.Mode == "video_analyze" {
		if r.OutputPath != "" && !fileExists(r.OutputPath) {
			dto.AssetsReady = false
			dto.AssetsSummary = "原参考视频已移动（拆解报告 JSON 仍完整保留）"
		} else {
			dto.AssetsReady = true
			dto.AssetsSummary = "爆款拆解报告与复刻蓝图完整"
		}
		return dto
	}
	if r.Mode == "asr" {
		if r.OutputPath != "" && !fileExists(r.OutputPath) {
			dto.AssetsReady = false
			dto.AssetsSummary = "导出 txt 已移动（数据库仍保留完整文案）"
		} else if r.Status == "completed" {
			dto.AssetsReady = true
			dto.AssetsSummary = "转写文案与 SRT 时间轴完整"
		} else {
			dto.AssetsReady = true
			dto.AssetsSummary = r.ProgressNote
		}
		return dto
	}

	var missing []string
	if r.OutputPath != "" && !fileExists(r.OutputPath) {
		missing = append(missing, "成片")
	}
	var payload map[string]any
	if json.Unmarshal([]byte(r.PayloadJSON), &payload) == nil {
		if ext, _ := payload["externalAudioPath"].(string); ext != "" && !fileExists(ext) {
			missing = append(missing, "外部音频")
		}
		if bgm, _ := payload["bgmPath"].(string); bgm != "" && !fileExists(bgm) {
			missing = append(missing, "BGM")
		}
	}
	if len(missing) > 0 {
		dto.AssetsReady = false
		dto.AssetsSummary = "缺失：" + strings.Join(missing, "、")
	} else if r.OutputPath != "" && fileExists(r.OutputPath) {
		dto.AssetsReady = true
		dto.AssetsSummary = "成片与配置完整，可随时二改重渲染"
	} else {
		dto.AssetsReady = true
		dto.AssetsSummary = "草稿文案与参数完整，可继续编辑"
	}
	return dto
}

func (a *App) SaveCreationDraft(id, mode, title, status, payloadJSON string) (CreationHistoryDTO, error) {
	if a.store == nil {
		return CreationHistoryDTO{}, errors.New("数据库未就绪")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		id = "hist-" + uuid.NewString()[:8]
	}
	if strings.TrimSpace(status) == "" {
		status = "draft"
	}
	row := store.CreationHistoryRow{
		ID:           id,
		Mode:         strings.TrimSpace(mode),
		Title:        strings.TrimSpace(title),
		Status:       strings.TrimSpace(status),
		ProgressPct:  0,
		ProgressNote: "草稿已保存",
		PayloadJSON:  payloadJSON,
	}
	if existing, err := a.store.GetCreationHistory(id); err == nil && existing != nil {
		if existing.Status == "completed" && status == "draft" {
			// Keep completed badge if user merely re-opened; caller sets explicit status when re-rendering.
			row.ProgressPct = existing.ProgressPct
			row.OutputVideoID = existing.OutputVideoID
			row.OutputPath = existing.OutputPath
			row.ThumbPath = existing.ThumbPath
		}
	}
	if err := a.store.UpsertCreationHistory(row); err != nil {
		return CreationHistoryDTO{}, err
	}
	saved, err := a.store.GetCreationHistory(id)
	if err != nil {
		return CreationHistoryDTO{}, err
	}
	return a.enrichHistoryRow(*saved), nil
}

func (a *App) ListCreationHistory(statusFilter, modeFilter string) ([]CreationHistoryDTO, error) {
	if a.store == nil {
		return nil, errors.New("数据库未就绪")
	}
	// Backfill any legacy ai_video_projects not yet mirrored into creation_history.
	if rows, err := a.store.ListAIVideoProjects(50); err == nil {
		for _, pr := range rows {
			hid := "hist-" + pr.ID
			if _, gErr := a.store.GetCreationHistory(hid); gErr != nil {
				wrap, _ := json.Marshal(map[string]any{
					"templateMode": "ai_video",
					"projectID":    pr.ID,
					"topic":        pr.Topic,
				})
				_ = a.store.UpsertCreationHistory(store.CreationHistoryRow{
					ID:           hid,
					Mode:         "ai_video",
					Title:        pr.Topic,
					Status:       "draft",
					ProgressPct:  0,
					ProgressNote: "历史 AI 视频工程",
					PayloadJSON:  string(wrap),
					CreatedAt:    pr.UpdatedAt,
				})
			}
		}
	}
	// Backfill legacy video_analyses not yet mirrored into creation_history.
	if vRows, err := a.store.ListVideoAnalyses(50); err == nil {
		for _, vr := range vRows {
			hid := "hist-" + vr.ID
			if _, gErr := a.store.GetCreationHistory(hid); gErr != nil {
				thumb := ""
				var parsed analyzer.VideoAnalysisResult
				if json.Unmarshal([]byte(vr.PayloadJSON), &parsed) == nil && len(parsed.Keyframes) > 0 {
					thumb = parsed.Keyframes[0].ImagePath
				}
				wrap, _ := json.Marshal(map[string]any{"analysisID": vr.ID, "remakeEnabled": vr.RemakeEnabled})
				note := "纯爆款拆解报告"
				if vr.RemakeEnabled {
					note = "含 AI 复刻 JSON 蓝图"
				}
				_ = a.store.UpsertCreationHistory(store.CreationHistoryRow{
					ID:           hid,
					Mode:         "video_analyze",
					Title:        vr.Title,
					Status:       "completed",
					ProgressPct:  100,
					ProgressNote: note,
					PayloadJSON:  string(wrap),
					OutputPath:   vr.SourcePath,
					ThumbPath:    thumb,
					CreatedAt:    vr.CreatedAt,
				})
			}
		}
	}
	// Backfill legacy asr_jobs not yet mirrored into creation_history.
	if aRows, err := a.store.ListASRJobs(80); err == nil {
		for _, ar := range aRows {
			hid := "hist-" + ar.ID
			if _, gErr := a.store.GetCreationHistory(hid); gErr != nil {
				wrap, _ := json.Marshal(map[string]any{"asrJobID": ar.ID, "engine": ar.Engine, "model": ar.Model})
				note := ar.Engine + " · " + ar.Model
				if ar.Status == "failed" && ar.ErrorMsg != "" {
					note = ar.ErrorMsg
				}
				_ = a.store.UpsertCreationHistory(store.CreationHistoryRow{
					ID:           hid,
					Mode:         "asr",
					Title:        ar.FileName,
					Status:       ar.Status,
					ProgressPct:  ar.ProgressPct,
					ProgressNote: note,
					PayloadJSON:  string(wrap),
					OutputPath:   ar.OutputTxtPath,
					CreatedAt:    ar.CreatedAt,
				})
			}
		}
	}
	list, err := a.store.ListCreationHistory(statusFilter, modeFilter, 160)
	if err != nil {
		return nil, err
	}
	out := make([]CreationHistoryDTO, 0, len(list))
	for _, r := range list {
		out = append(out, a.enrichHistoryRow(r))
	}
	return out, nil
}

func (a *App) DeleteCreationHistory(id string) error {
	if a.store == nil {
		return errors.New("数据库未就绪")
	}
	return a.store.DeleteCreationHistory(id)
}

func (a *App) OpenHistoryAssetsDir(id string) error {
	if a.store == nil {
		return errors.New("数据库未就绪")
	}
	r, err := a.store.GetCreationHistory(id)
	if err != nil {
		return err
	}
	if fileExists(r.OutputPath) {
		a.OpenPathInExplorer(filepath.Dir(r.OutputPath))
		return nil
	}
	if r.Mode == "ai_video" {
		pid := strings.TrimPrefix(r.ID, "hist-")
		dir := a.aiVideoDir(pid)
		if st, sErr := os.Stat(dir); sErr == nil && st.IsDir() {
			a.OpenPathInExplorer(dir)
			return nil
		}
	}
	a.OpenOutputsDir()
	return nil
}

// Viral Potential Evaluation & Auto-Iterative Optimization

func (a *App) attachVideoInspectionForViral(ctx context.Context, req *llm.ViralEvalRequest, videoPath string) (string, error) {
	videoPath = strings.TrimSpace(videoPath)
	if videoPath == "" || !fileExists(videoPath) {
		return "", nil
	}
	cfg, err := a.store.GetSettings()
	if err != nil {
		return "", nil
	}
	env := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
	if !env.FFmpegFound {
		return "", nil
	}
	tmpDir, err := os.MkdirTemp("", "mochi-viral-*")
	if err != nil {
		return "", nil
	}
	tel, _, pErr := analyzer.ProbeVideoTelemetry(ctx, env.FFmpegPath, env.FFprobePath, videoPath)
	if pErr == nil {
		req.VideoMetrics = &llm.ViralVideoMetrics{
			DurationSec:  tel.DurationSec,
			ShotCount:    tel.ShotCount,
			AvgShotSec:   tel.AvgShotSec,
			MeanVolumeDB: tel.MeanVolumeDB,
			SilenceRatio: tel.SilenceRatio,
		}
	}
	frames, fErr := analyzer.ExtractKeyframes(ctx, env.FFmpegPath, videoPath, tmpDir, tel.DurationSec, tel.CutTimestamps, 6)
	if fErr == nil && len(frames) > 0 {
		req.FrameDataURLs = analyzer.EncodeFramesAsDataURLs(frames)
	}
	// Default to full-video Base64 transfer for viral evaluation (auto-falls back to keyframes if upstream rejects video_url).
	if vidURL, _, _, vErr := analyzer.EncodeVideoForLLM(ctx, env.FFmpegPath, videoPath, tmpDir); vErr == nil && vidURL != "" {
		req.VideoDataURL = vidURL
	}
	return tmpDir, nil
}

func (a *App) EvaluateViralScore(req llm.ViralEvalRequest, videoPath string) (*llm.ViralScoreReport, error) {
	cfg, err := a.store.GetSettings()
	if err != nil {
		return nil, err
	}
	cli := a.resolveLLMClient("", cfg)
	if cli == nil {
		return nil, errors.New("未配置可用 LLM 模型，请先在「设置」中添加")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	if tmpDir, _ := a.attachVideoInspectionForViral(ctx, &req, videoPath); tmpDir != "" {
		defer os.RemoveAll(tmpDir)
	}
	return cli.EvaluateViralPotential(ctx, req)
}

func (a *App) AutoOptimizeViralContent(req llm.ViralOptimizeRequest, videoPath string) (*llm.ViralOptimizeResult, error) {
	cfg, err := a.store.GetSettings()
	if err != nil {
		return nil, err
	}
	cli := a.resolveLLMClient("", cfg)
	if cli == nil {
		return nil, errors.New("未配置可用 LLM 模型，请先在「设置」中添加")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 240*time.Second)
	defer cancel()
	if tmpDir, _ := a.attachVideoInspectionForViral(ctx, &req.ViralEvalRequest, videoPath); tmpDir != "" {
		defer os.RemoveAll(tmpDir)
	}
	return cli.AutoOptimizeViralLoop(ctx, req)
}

// Reference Video Breakdown & AI Clone Blueprint

func (a *App) analysisWorkRoot() string {
	dir := filepath.Join(a.store.DataDir(), "analysis")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func (a *App) hydrateAnalysisURLs(res *analyzer.VideoAnalysisResult) {
	if res == nil {
		return
	}
	for i := range res.Keyframes {
		res.Keyframes[i].ImageURL = a.MediaURL(res.Keyframes[i].ImagePath)
	}
}

func (a *App) AnalyzeReferenceVideo(req analyzer.AnalyzeVideoRequest) (*analyzer.VideoAnalysisResult, error) {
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
	env := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
	if !env.FFmpegFound {
		return nil, errors.New("未检测到 FFmpeg，请先在「设置」中一键下载")
	}
	if req.EnableASR && strings.TrimSpace(req.ASRBaseURL) == "" {
		if defLLM, gErr := a.store.GetDefaultLLMModel(); gErr == nil && defLLM != nil {
			req.ASRBaseURL = defLLM.BaseURL
			req.ASRAPIKey = defLLM.APIKey
		} else if strings.TrimSpace(cfg.OpenAITTSURL) != "" {
			req.ASRBaseURL = cfg.OpenAITTSURL
			req.ASRAPIKey = cfg.OpenAITTSKey
		}
	}
	histID := "hist-ana-" + uuid.NewString()[:8]
	initTitle := filepath.Base(req.VideoPath)
	_ = a.store.UpsertCreationHistory(store.CreationHistoryRow{
		ID:           histID,
		Mode:         "video_analyze",
		Title:        initTitle,
		Status:       "running",
		ProgressPct:  15,
		ProgressNote: "正在切镜、抽帧并调用多模态模型解析…",
		PayloadJSON:  "{}",
		OutputPath:   req.VideoPath,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 240*time.Second)
	defer cancel()

	res, err := analyzer.RunAnalysis(ctx, cli, env.FFmpegPath, env.FFprobePath, a.analysisWorkRoot(), req)
	if err != nil {
		_ = a.store.UpdateCreationHistoryStatus(histID, "failed", 0, err.Error(), "", "", "")
		return nil, err
	}
	a.hydrateAnalysisURLs(res)
	payloadBytes, _ := json.Marshal(res)
	_ = a.store.UpsertVideoAnalysis(store.VideoAnalysisRow{
		ID:            res.ID,
		SourcePath:    res.SourcePath,
		Title:         res.Breakdown.Title,
		RemakeEnabled: res.RemakeEnabled,
		RemakeTopic:   res.RemakeTopic,
		PayloadJSON:   string(payloadBytes),
		CreatedAt:     res.CreatedAt,
	})
	// Keep history ID aligned with res.ID so History -> VideoAnalyzer jumps cleanly.
	_ = a.store.DeleteCreationHistory(histID)
	thumb := ""
	if len(res.Keyframes) > 0 {
		thumb = res.Keyframes[0].ImagePath
	}
	wrap, _ := json.Marshal(map[string]any{"analysisID": res.ID, "remakeEnabled": res.RemakeEnabled})
	note := "纯爆款拆解报告"
	if res.RemakeEnabled {
		note = "含 AI 复刻 JSON 蓝图"
	}
	if res.VisionMode == "base64_video" {
		note += fmt.Sprintf(" · 视频直传 %.1fMB", float64(res.Base64TotalKB)/1024)
	}
	_ = a.store.UpsertCreationHistory(store.CreationHistoryRow{
		ID:           "hist-" + res.ID,
		Mode:         "video_analyze",
		Title:        res.Breakdown.Title,
		Status:       "completed",
		ProgressPct:  100,
		ProgressNote: note,
		PayloadJSON:  string(wrap),
		OutputPath:   res.SourcePath,
		ThumbPath:    thumb,
		CreatedAt:    res.CreatedAt,
	})
	return res, nil
}

func (a *App) ListVideoAnalyses() ([]analyzer.VideoAnalysisResult, error) {
	if a.store == nil {
		return nil, errors.New("数据库未就绪")
	}
	rows, err := a.store.ListVideoAnalyses(50)
	if err != nil {
		return nil, err
	}
	out := make([]analyzer.VideoAnalysisResult, 0, len(rows))
	for _, r := range rows {
		var item analyzer.VideoAnalysisResult
		if json.Unmarshal([]byte(r.PayloadJSON), &item) != nil {
			continue
		}
		if item.ID == "" {
			item.ID = r.ID
		}
		a.hydrateAnalysisURLs(&item)
		out = append(out, item)
	}
	return out, nil
}

func (a *App) DeleteVideoAnalysis(id string) error {
	if a.store == nil {
		return errors.New("数据库未就绪")
	}
	_ = os.RemoveAll(filepath.Join(a.analysisWorkRoot(), filepath.Base(id)))
	return a.store.DeleteVideoAnalysis(id)
}
