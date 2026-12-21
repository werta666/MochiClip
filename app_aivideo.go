package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sync/errgroup"

	"mochiclip/internal/editor"
	"mochiclip/internal/jianying"
	"mochiclip/internal/llm"
	"mochiclip/internal/mediaagent"
	"mochiclip/internal/store"
	"mochiclip/internal/tts"
)

type AIVideoPlanRequest struct {
	Topic              string `json:"topic"`
	Language           string `json:"language"`
	TargetDurationSec  int    `json:"targetDurationSec"`
	ClipDurationSec    int    `json:"clipDurationSec"`
	VideoModelID       string `json:"videoModelID"`
	CopySkillID        string `json:"copySkillID"`
	StyleSkillID       string `json:"styleSkillID"`
	AudioFusionEnabled bool   `json:"audioFusionEnabled"`
	CustomPrompt       string `json:"customPrompt"`
}

type AIVideoAssetDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"` // character | scene | prop
	Prompt    string `json:"prompt"`
	Needed    bool   `json:"needed"`
	ImagePath string `json:"imagePath"`
	ImageURL  string `json:"imageURL"`
	Status    string `json:"status"` // idle | running | success | failed
	ErrorMsg  string `json:"errorMsg"`
}

type AIVideoShotDTO struct {
	ID                 string   `json:"id"`
	Index              int      `json:"index"`
	Narration          string   `json:"narration"`
	KeyframePrompt     string   `json:"keyframePrompt"`
	KeyframePath       string   `json:"keyframePath"`
	KeyframeURL        string   `json:"keyframeURL"`
	KeyframeStatus     string   `json:"keyframeStatus"` // idle | running | success | failed
	KeyframeError      string   `json:"keyframeError"`
	VideoPrompt        string   `json:"videoPrompt"`
	DurationSec        int      `json:"durationSec"`
	SpokenDurationSec  float64  `json:"spokenDurationSec"`
	RefAssetIDs        []string `json:"refAssetIDs"`
	AudioPrompt        string   `json:"audioPrompt"`
	AudioRefPath       string   `json:"audioRefPath"`
	AudioRefURL        string   `json:"audioRefURL"`
	ContinuityFromPrev bool     `json:"continuityFromPrev"`
	ContinuityReason   string   `json:"continuityReason"`
	Enabled            bool     `json:"enabled"`
	VideoPath          string   `json:"videoPath"`
	VideoURL           string   `json:"videoURL"`
	ThumbPath          string   `json:"thumbPath"`
	ThumbURL           string   `json:"thumbURL"`
	Status             string   `json:"status"` // idle | waiting_prev | running | success | failed
	ProgressNote       string   `json:"progressNote"`
	ErrorMsg           string   `json:"errorMsg"`
}

type AIVideoProjectStateDTO struct {
	ProjectID          string            `json:"projectID"`
	Topic              string            `json:"topic"`
	CustomPrompt       string            `json:"customPrompt"`
	CopySkillID        string            `json:"copySkillID"`
	StyleSkillID       string            `json:"styleSkillID"`
	TargetDuration     string            `json:"targetDuration"`
	ClipDuration       string            `json:"clipDuration"`
	Aspect             string            `json:"aspect"`
	MediaSize          string            `json:"mediaSize"`
	ImageModelID       string            `json:"imageModelID"`
	VideoModelID       string            `json:"videoModelID"`
	AudioFusionEnabled bool              `json:"audioFusionEnabled"`
	AudioMode          string            `json:"audioMode"`
	ExternalAudioPath  string            `json:"externalAudioPath"`
	Voice              string            `json:"voice"`
	RateNum            int               `json:"rateNum"`
	BGMPath            string            `json:"bgmPath"`
	BGMVolume          float64           `json:"bgmVolume"`
	AutoTrimSilence    bool              `json:"autoTrimSilence"`
	SubtitleEnabled    bool              `json:"subtitleEnabled"`
	SubtitleSize       int               `json:"subtitleSize"`
	SubtitleColor      string            `json:"subtitleColor"`
	SafeZone           string            `json:"safeZone"`
	Transition         string            `json:"transition"`
	StyleBible         string            `json:"styleBible"`
	Script             string            `json:"script"`
	DouyinTitle        string            `json:"douyinTitle"`
	DouyinTags         []string          `json:"douyinTags"`
	XHSTitle           string            `json:"xhsTitle"`
	XHSTags            []string          `json:"xhsTags"`
	Assets             []AIVideoAssetDTO `json:"assets"`
	Shots              []AIVideoShotDTO  `json:"shots"`
	UpdatedAt          string            `json:"updatedAt"`
}

type AIVideoPlanDTO struct {
	ProjectID   string            `json:"projectID"`
	StyleBible  string            `json:"styleBible"`
	Script      string            `json:"script"`
	DouyinTitle string            `json:"douyinTitle"`
	DouyinTags  []string          `json:"douyinTags"`
	XHSTitle    string            `json:"xhsTitle"`
	XHSTags     []string          `json:"xhsTags"`
	Assets      []AIVideoAssetDTO `json:"assets"`
	Shots       []AIVideoShotDTO  `json:"shots"`
}

type AIVideoAudioRefDTO struct {
	Path     string `json:"path"`
	AudioURL string `json:"audioURL"`
}

type AIVideoProgressEvent struct {
	TaskID    string `json:"taskID"`
	ProjectID string `json:"projectID"`
	Kind      string `json:"kind"` // asset | shot | compose
	ItemID    string `json:"itemID"`
	Status    string `json:"status"` // waiting_prev | running | success | failed | cancelled
	Note      string `json:"note"`
	MediaPath string `json:"mediaPath"`
	MediaURL  string `json:"mediaURL"`
	ThumbPath string `json:"thumbPath"`
	ThumbURL  string `json:"thumbURL"`
	Error     string `json:"error"`
	Percent   int    `json:"percent"`
}

type AIVideoBatchRequest struct {
	ProjectID       string            `json:"projectID"`
	VideoModelID    string            `json:"videoModelID"`
	Size            string            `json:"size"`
	StyleBible      string            `json:"styleBible"`
	Assets          []AIVideoAssetDTO `json:"assets"`
	Shots           []AIVideoShotDTO  `json:"shots"`
	ForceRegenerate bool              `json:"forceRegenerate"`
}

type AIVideoSingleShotRequest struct {
	ProjectID     string            `json:"projectID"`
	VideoModelID  string            `json:"videoModelID"`
	Size          string            `json:"size"`
	StyleBible    string            `json:"styleBible"`
	Assets        []AIVideoAssetDTO `json:"assets"`
	Shot          AIVideoShotDTO    `json:"shot"`
	PrevVideoPath string            `json:"prevVideoPath"`
}

type AIVideoComposeRequest struct {
	ProjectID          string           `json:"projectID"`
	Topic              string           `json:"topic"`
	Script             string           `json:"script"`
	DouyinTitle        string           `json:"douyinTitle"`
	DouyinTags         []string         `json:"douyinTags"`
	XHSTitle           string           `json:"xhsTitle"`
	XHSTags            []string         `json:"xhsTags"`
	Aspect             string           `json:"aspect"`
	EditEngine         string           `json:"editEngine"` // ffmpeg | jianying
	Transition         string           `json:"transition"`
	AudioFusionEnabled bool             `json:"audioFusionEnabled"`
	AudioMode          string           `json:"audioMode"` // tts | file
	ExternalAudioPath  string           `json:"externalAudioPath"`
	AutoTrimSilence    bool             `json:"autoTrimSilence"`
	Voice              string           `json:"voice"`
	Rate               string           `json:"rate"`
	BGMPath            string           `json:"bgmPath"`
	BGMVolume          float64          `json:"bgmVolume"`
	SubtitleEnabled    bool             `json:"subtitleEnabled"`
	SubtitleSize       int              `json:"subtitleSize"`
	SubtitleColor      string           `json:"subtitleColor"`
	SubtitleSafeZone   string           `json:"subtitleSafeZone"`
	Shots              []AIVideoShotDTO `json:"shots"`
}

func (a *App) aiVideoDir(projectID string) string {
	pid := strings.TrimSpace(projectID)
	if pid == "" {
		pid = "aivid-" + uuid.NewString()[:8]
	}
	return filepath.Join(a.dataDir, "work", "aivideo", pid)
}

func (a *App) emitAIVideoProgress(evt AIVideoProgressEvent) {
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "aivideo:progress", evt)
	}
}

// persistAIVideoShotPatch updates a single shot inside SQLite ai_video_projects + creation_history
// so background polling/generation survives tab switches and page unmounts without losing progress or video paths.
func (a *App) persistAIVideoShotPatch(projectID, shotID, status, note, videoPath, thumbPath, errMsg string) {
	if a.store == nil || strings.TrimSpace(projectID) == "" || strings.TrimSpace(shotID) == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	rows, err := a.store.ListAIVideoProjects(50)
	if err != nil {
		return
	}
	for _, r := range rows {
		if r.ID != projectID {
			continue
		}
		var proj AIVideoProjectStateDTO
		if json.Unmarshal([]byte(r.PayloadJSON), &proj) != nil {
			return
		}
		changed := false
		for i := range proj.Shots {
			if proj.Shots[i].ID != shotID {
				continue
			}
			if status != "" {
				proj.Shots[i].Status = status
			}
			if note != "" || status == "failed" {
				proj.Shots[i].ProgressNote = note
			}
			if videoPath != "" {
				proj.Shots[i].VideoPath = videoPath
				proj.Shots[i].VideoURL = a.MediaURL(videoPath)
			}
			if thumbPath != "" {
				proj.Shots[i].ThumbPath = thumbPath
				proj.Shots[i].ThumbURL = a.MediaURL(thumbPath)
			}
			if status == "success" {
				proj.Shots[i].ErrorMsg = ""
			} else if errMsg != "" {
				proj.Shots[i].ErrorMsg = errMsg
			}
			changed = true
			break
		}
		if changed {
			_ = a.SaveAIVideoProject(proj)
		}
		return
	}
}

func (a *App) PlanAIVideoStoryboard(req AIVideoPlanRequest) (*AIVideoPlanDTO, error) {
	if a.store == nil {
		return nil, errors.New("数据库未就绪")
	}
	cfg, err := a.store.GetSettings()
	if err != nil {
		return nil, err
	}
	c := a.resolveLLMClient("", cfg)
	if c == nil {
		return nil, errors.New("请先在设置添加并启用一个 LLM 对话模型")
	}

	copyRule := ""
	if strings.TrimSpace(req.CopySkillID) != "" {
		if sk, sErr := a.store.GetCopySkill(req.CopySkillID); sErr == nil && sk != nil {
			copyRule = sk.SystemRule
		}
	}
	styleName := strings.TrimSpace(req.StyleSkillID)
	styleInstr := a.loadAnimSkillInstructions(req.StyleSkillID)

	minClip, maxClip, defClip := 2, 10, req.ClipDurationSec
	if strings.TrimSpace(req.VideoModelID) != "" {
		if mdl, mErr := a.store.GetMediaModel(req.VideoModelID); mErr == nil && mdl != nil {
			if mdl.MinDurationSec > 0 {
				minClip = mdl.MinDurationSec
			}
			if mdl.MaxDurationSec > 0 {
				maxClip = max(minClip, mdl.MaxDurationSec)
			}
			if defClip <= 0 && mdl.DefaultDurationSec > 0 {
				defClip = mdl.DefaultDurationSec
			}
		}
	}
	if defClip <= 0 {
		defClip = 5
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	plan, err := c.PlanAIVideoStoryboard(ctx, llm.AIVideoPlanRequest{
		Topic:                  req.Topic,
		Language:               req.Language,
		TargetDurationSec:      req.TargetDurationSec,
		ClipDurationSec:        defClip,
		MinClipDurationSec:     minClip,
		MaxClipDurationSec:     maxClip,
		CopySkillRule:          copyRule,
		StyleSkillName:         styleName,
		StyleSkillInstructions: styleInstr,
		AudioFusionEnabled:     req.AudioFusionEnabled,
		CustomPrompt:           req.CustomPrompt,
	})
	if err != nil {
		return nil, err
	}

	dto := &AIVideoPlanDTO{
		ProjectID:   "aivid-" + uuid.NewString()[:8],
		StyleBible:  plan.StyleBible,
		Script:      plan.Script,
		DouyinTitle: plan.DouyinTitle,
		DouyinTags:  plan.DouyinTags,
		XHSTitle:    plan.XHSTitle,
		XHSTags:     plan.XHSTags,
		Assets:      make([]AIVideoAssetDTO, 0, len(plan.Assets)),
		Shots:       make([]AIVideoShotDTO, 0, len(plan.Shots)),
	}
	for _, as := range plan.Assets {
		dto.Assets = append(dto.Assets, AIVideoAssetDTO{
			ID:     as.ID,
			Name:   as.Name,
			Kind:   as.Kind,
			Prompt: as.Prompt,
			Needed: as.Needed,
			Status: "idle",
		})
	}
	for _, sh := range plan.Shots {
		dto.Shots = append(dto.Shots, AIVideoShotDTO{
			ID:                 sh.ID,
			Index:              sh.Index,
			Narration:          sh.Narration,
			KeyframePrompt:     sh.KeyframePrompt,
			KeyframeStatus:     "idle",
			VideoPrompt:        sh.VideoPrompt,
			DurationSec:        sh.DurationSec,
			RefAssetIDs:        sh.RefAssetIDs,
			AudioPrompt:        sh.AudioPrompt,
			ContinuityFromPrev: sh.ContinuityFromPrev,
			ContinuityReason:   sh.ContinuityReason,
			Enabled:            true,
			Status:             "idle",
		})
	}
	return dto, nil
}

func (a *App) GenerateSingleAIVideoAsset(projectID, imageModelID, size string, asset AIVideoAssetDTO) (AIVideoAssetDTO, error) {
	if a.store == nil {
		return asset, errors.New("数据库未就绪")
	}
	var model *store.MediaModel
	var err error
	if strings.TrimSpace(imageModelID) != "" {
		model, err = a.store.GetMediaModel(imageModelID)
	} else {
		model, err = a.store.GetDefaultMediaModel("image")
	}
	if err != nil || model == nil {
		return asset, errors.New("未找到可用的生图模型，请先在设置配置")
	}
	cfg, _ := a.store.GetSettings()
	execAgent := a.mediaExecutor(cfg, model.AgentLLMModelID)

	assetsDir := filepath.Join(a.aiVideoDir(projectID), "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return asset, err
	}
	outPath := filepath.Join(assetsDir, sanitizeSlug(asset.ID)+".png")
	effSize := strings.TrimSpace(size)
	if effSize == "" {
		effSize = model.DefaultSize
	}

	a.emitAIVideoProgress(AIVideoProgressEvent{
		ProjectID: projectID, Kind: "asset", ItemID: asset.ID, Status: "running", Note: "正在生成资产图…",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 240*time.Second)
	defer cancel()
	res, runErr := execAgent.Run(ctx, *model, mediaagent.TaskInput{
		Prompt: asset.Prompt,
		Size:   effSize,
	}, outPath, func(msg string) {
		a.emitAIVideoProgress(AIVideoProgressEvent{
			ProjectID: projectID, Kind: "asset", ItemID: asset.ID, Status: "running", Note: msg,
		})
	})
	if runErr != nil {
		asset.Status = "failed"
		asset.ErrorMsg = runErr.Error()
		a.emitAIVideoProgress(AIVideoProgressEvent{
			ProjectID: projectID, Kind: "asset", ItemID: asset.ID, Status: "failed", Error: runErr.Error(),
		})
		return asset, runErr
	}
	asset.ImagePath = res.FilePath
	asset.ImageURL = a.MediaURL(res.FilePath) + fmt.Sprintf("?t=%d", time.Now().UnixMilli())
	asset.Status = "success"
	asset.ErrorMsg = ""
	a.emitAIVideoProgress(AIVideoProgressEvent{
		ProjectID: projectID, Kind: "asset", ItemID: asset.ID, Status: "success",
		MediaPath: asset.ImagePath, MediaURL: asset.ImageURL, Note: "资产图就绪",
	})
	return asset, nil
}

func (a *App) GenerateAIVideoAssets(projectID, imageModelID, size string, assets []AIVideoAssetDTO) ([]AIVideoAssetDTO, error) {
	out := append([]AIVideoAssetDTO(nil), assets...)
	g, _ := errgroup.WithContext(context.Background())
	g.SetLimit(2)
	var mu sync.Mutex
	var firstErr error
	for i := range out {
		if !out[i].Needed || strings.TrimSpace(out[i].ImagePath) != "" {
			continue
		}
		idx := i
		item := out[idx]
		g.Go(func() error {
			updated, err := a.GenerateSingleAIVideoAsset(projectID, imageModelID, size, item)
			mu.Lock()
			out[idx] = updated
			if err != nil && firstErr == nil {
				firstErr = err
			}
			mu.Unlock()
			return nil
		})
	}
	_ = g.Wait()
	return out, firstErr
}

func (a *App) SynthesizeAIVideoShotAudio(projectID, shotID, text, voice, rate string) (AIVideoAudioRefDTO, error) {
	cfg, err := a.store.GetSettings()
	if err != nil {
		return AIVideoAudioRefDTO{}, err
	}
	audioDir := filepath.Join(a.aiVideoDir(projectID), "audio")
	if err := os.MkdirAll(audioDir, 0o755); err != nil {
		return AIVideoAudioRefDTO{}, err
	}
	if strings.TrimSpace(voice) == "" {
		voice = cfg.TTSVoice
	}
	if strings.TrimSpace(rate) == "" {
		rate = cfg.TTSRate
	}
	mediaEnv := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	res, err := tts.Synthesize(ctx, tts.SynthesizeOptions{
		Provider:             cfg.TTSProvider,
		Text:                 text,
		Voice:                voice,
		Rate:                 rate,
		Pitch:                cfg.TTSPitch,
		EdgeChromiumVersion:  cfg.EdgeChromiumVersion,
		ProxyURL:             cfg.ProxyURL,
		OutPath:              filepath.Join(audioDir, sanitizeSlug(shotID)+".mp3"),
		OpenAIBaseURL:        cfg.OpenAITTSURL,
		OpenAIAPIKey:         cfg.OpenAITTSKey,
		OpenAIModel:          cfg.OpenAITTSModel,
		OpenAIVoice:          cfg.OpenAITTSVoice,
		CustomTTSURL:         cfg.CustomTTSURL,
		CustomTTSHeadersJSON: cfg.CustomTTSHeadersJSON,
		AllowOfflineFallback: true,
		ProbeDuration: func(p string) (float64, error) {
			return editor.ProbeDuration(ctx, mediaEnv.FFprobePath, p)
		},
	})
	if err != nil {
		return AIVideoAudioRefDTO{}, err
	}
	return AIVideoAudioRefDTO{
		Path:     res.AudioPath,
		AudioURL: a.MediaURL(res.AudioPath) + fmt.Sprintf("?t=%d", time.Now().UnixMilli()),
	}, nil
}

func (a *App) executeSingleAIVideoShot(
	ctx context.Context,
	projectID, taskID string,
	model store.MediaModel,
	cfg store.AppSettings,
	size, styleBible string,
	assetMap map[string]AIVideoAssetDTO,
	shot AIVideoShotDTO,
	prevVideoPath string,
) (AIVideoShotDTO, error) {
	mediaEnv := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
	execAgent := a.mediaExecutor(cfg, model.AgentLLMModelID)

	shotsDir := filepath.Join(a.aiVideoDir(projectID), "shots")
	if err := os.MkdirAll(shotsDir, 0o755); err != nil {
		return shot, err
	}

	prompt := strings.TrimSpace(shot.VideoPrompt)
	if sb := strings.TrimSpace(styleBible); sb != "" && !strings.Contains(strings.ToLower(prompt), strings.ToLower(sb[:min(24, len(sb))])) {
		prompt = sb + ", " + prompt
	}
	if ap := strings.TrimSpace(shot.AudioPrompt); ap != "" {
		prompt += "\nAudio/Dialogue cue: " + ap
	}

	dur := shot.DurationSec
	if dur <= 0 {
		dur = model.DefaultDurationSec
		if dur <= 0 {
			dur = 5
		}
	}
	if model.MinDurationSec > 0 && dur < model.MinDurationSec {
		dur = model.MinDurationSec
	}
	if model.MaxDurationSec > 0 && dur > model.MaxDurationSec {
		dur = model.MaxDurationSec
	}
	effSize := strings.TrimSpace(size)
	if effSize == "" {
		effSize = model.DefaultSize
	}

	taskIn := mediaagent.TaskInput{
		Prompt:      prompt,
		Size:        effSize,
		DurationSec: dur,
		CallbackURL: model.CallbackURL,
	}

	// First-frame priority: (1) previous shot tail frame if continuity is enabled,
	// (2) optional approved keyframe image. Never set FirstLastMode=true without a real last frame!
	continuityAttached := false
	keyframeAttached := false
	if shot.ContinuityFromPrev && strings.TrimSpace(prevVideoPath) != "" && mediaEnv.FFmpegFound {
		tailPNG := filepath.Join(shotsDir, sanitizeSlug(shot.ID)+"_prev_tail.png")
		if err := editor.ExtractLastFrame(ctx, mediaEnv.FFmpegPath, prevVideoPath, tailPNG); err == nil {
			if enc, eErr := encodeMediaRefDataURL(tailPNG, "image"); eErr == nil {
				taskIn.FirstFrame = enc
				taskIn.ImageURL = enc
				taskIn.Images = append(taskIn.Images, enc)
				continuityAttached = true
			}
		}
	} else if strings.TrimSpace(shot.KeyframePath) != "" {
		if _, statErr := os.Stat(shot.KeyframePath); statErr == nil {
			if enc, eErr := encodeMediaRefDataURL(shot.KeyframePath, "image"); eErr == nil {
				taskIn.FirstFrame = enc
				taskIn.ImageURL = enc
				taskIn.Images = append(taskIn.Images, enc)
				keyframeAttached = true
			}
		}
	}

	if continuityAttached {
		taskIn.Prompt = "第 1 张参考图（Image 1）是上一镜的最后一帧画面，请严格保持人物外貌、服装、道具、场景光线与构图一致，直接从该帧自然延续动作，不要跳切或换人。\n" + taskIn.Prompt
	} else if keyframeAttached {
		taskIn.Prompt = "第 1 张参考图（Image 1）是本镜的开场首帧画面，请保持主体与场景一致并从该帧自然开始运动。\n" + taskIn.Prompt
	}

	for _, aid := range shot.RefAssetIDs {
		if as, ok := assetMap[aid]; ok && strings.TrimSpace(as.ImagePath) != "" {
			if enc, eErr := encodeMediaRefDataURL(as.ImagePath, "image"); eErr == nil {
				taskIn.Images = append(taskIn.Images, enc)
			}
		}
	}
	if strings.TrimSpace(shot.AudioRefPath) != "" {
		if enc, eErr := encodeMediaRefDataURL(shot.AudioRefPath, "audio"); eErr == nil {
			taskIn.Audios = append(taskIn.Audios, enc)
		}
	}

	outMP4 := filepath.Join(shotsDir, sanitizeSlug(shot.ID)+".mp4")
	res, err := execAgent.Run(ctx, model, taskIn, outMP4, func(msg string) {
		a.persistAIVideoShotPatch(projectID, shot.ID, "running", msg, "", "", "")
		a.emitAIVideoProgress(AIVideoProgressEvent{
			TaskID: taskID, ProjectID: projectID, Kind: "shot", ItemID: shot.ID, Status: "running", Note: msg,
		})
	})
	if err != nil {
		shot.Status = "failed"
		shot.ErrorMsg = err.Error()
		shot.ProgressNote = ""
		a.persistAIVideoShotPatch(projectID, shot.ID, "failed", "", "", "", err.Error())
		a.emitAIVideoProgress(AIVideoProgressEvent{
			TaskID: taskID, ProjectID: projectID, Kind: "shot", ItemID: shot.ID, Status: "failed", Error: err.Error(),
		})
		return shot, err
	}

	stamp := time.Now().UnixMilli()
	shot.VideoPath = res.FilePath
	shot.VideoURL = a.MediaURL(res.FilePath) + fmt.Sprintf("?t=%d", stamp)
	if mediaEnv.FFmpegFound {
		thumbPNG := filepath.Join(shotsDir, sanitizeSlug(shot.ID)+"_thumb.png")
		if editor.ExtractLastFrame(ctx, mediaEnv.FFmpegPath, res.FilePath, thumbPNG) == nil {
			shot.ThumbPath = thumbPNG
			shot.ThumbURL = a.MediaURL(thumbPNG) + fmt.Sprintf("?t=%d", stamp)
		}
	}
	shot.Status = "success"
	shot.ErrorMsg = ""
	if continuityAttached {
		shot.ProgressNote = fmt.Sprintf("完成 (%ds · 已承接上一镜尾帧)", dur)
	} else {
		shot.ProgressNote = fmt.Sprintf("完成 (%ds)", dur)
	}
	a.persistAIVideoShotPatch(projectID, shot.ID, "success", shot.ProgressNote, shot.VideoPath, shot.ThumbPath, "")
	a.emitAIVideoProgress(AIVideoProgressEvent{
		TaskID: taskID, ProjectID: projectID, Kind: "shot", ItemID: shot.ID, Status: "success",
		MediaPath: shot.VideoPath, MediaURL: shot.VideoURL,
		ThumbPath: shot.ThumbPath, ThumbURL: shot.ThumbURL, Note: shot.ProgressNote,
	})
	return shot, nil
}

func (a *App) GenerateSingleAIVideoShot(req AIVideoSingleShotRequest) (AIVideoShotDTO, error) {
	if a.store == nil {
		return req.Shot, errors.New("数据库未就绪")
	}
	var model *store.MediaModel
	var err error
	if strings.TrimSpace(req.VideoModelID) != "" {
		model, err = a.store.GetMediaModel(req.VideoModelID)
	} else {
		model, err = a.store.GetDefaultMediaModel("video")
	}
	if err != nil || model == nil {
		return req.Shot, errors.New("未找到可用的 AI 视频生成模型，请先在设置配置")
	}
	cfg, _ := a.store.GetSettings()
	assetMap := make(map[string]AIVideoAssetDTO, len(req.Assets))
	for _, as := range req.Assets {
		assetMap[as.ID] = as
	}
	ctx, cancel := context.WithTimeout(context.Background(), 360*time.Second)
	defer cancel()
	return a.executeSingleAIVideoShot(ctx, req.ProjectID, "", *model, cfg, req.Size, req.StyleBible, assetMap, req.Shot, req.PrevVideoPath)
}

func (a *App) BatchGenerateAIVideoShots(req AIVideoBatchRequest) (string, error) {
	if a.store == nil {
		return "", errors.New("数据库未就绪")
	}
	var model *store.MediaModel
	var err error
	if strings.TrimSpace(req.VideoModelID) != "" {
		model, err = a.store.GetMediaModel(req.VideoModelID)
	} else {
		model, err = a.store.GetDefaultMediaModel("video")
	}
	if err != nil || model == nil {
		return "", errors.New("未找到可用的 AI 视频生成模型，请先在设置配置")
	}
	cfg, _ := a.store.GetSettings()

	enabledIndices := make([]int, 0, len(req.Shots))
	for i, s := range req.Shots {
		if s.Enabled {
			enabledIndices = append(enabledIndices, i)
		}
	}
	if len(enabledIndices) == 0 {
		return "", errors.New("没有启用的分镜")
	}

	taskID := "aibatch-" + uuid.NewString()[:8]
	runCtx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.cancels[taskID] = cancel
	a.mu.Unlock()

	modelCopy := *model
	shotsCopy := append([]AIVideoShotDTO(nil), req.Shots...)
	assetMap := make(map[string]AIVideoAssetDTO, len(req.Assets))
	for _, as := range req.Assets {
		assetMap[as.ID] = as
	}

	go func() {
		defer func() {
			a.mu.Lock()
			delete(a.cancels, taskID)
			a.mu.Unlock()
		}()

		doneCh := make([]chan bool, len(shotsCopy))
		for _, idx := range enabledIndices {
			doneCh[idx] = make(chan bool, 1)
		}
		sem := make(chan struct{}, 2)
		var mu sync.Mutex
		var wg sync.WaitGroup

		for pos, idx := range enabledIndices {
			wg.Add(1)
			go func(pos, idx int) {
				defer wg.Done()
				sh := shotsCopy[idx]
				prevVideoPath := ""

				// Skip already-succeeded shots unless forceRegenerate is explicitly requested.
				if !req.ForceRegenerate && sh.Status == "success" && strings.TrimSpace(sh.VideoPath) != "" {
					if _, statErr := os.Stat(sh.VideoPath); statErr == nil {
						a.emitAIVideoProgress(AIVideoProgressEvent{
							TaskID: taskID, ProjectID: req.ProjectID, Kind: "shot", ItemID: sh.ID,
							Status: "success", MediaPath: sh.VideoPath, MediaURL: sh.VideoURL,
							ThumbPath: sh.ThumbPath, ThumbURL: sh.ThumbURL, Note: "复用已生成分镜",
						})
						doneCh[idx] <- true
						return
					}
				}

				if sh.ContinuityFromPrev && pos > 0 {
					prevIdx := enabledIndices[pos-1]
					a.persistAIVideoShotPatch(req.ProjectID, sh.ID, "waiting_prev", "等待上一镜完成以抽取尾帧衔接…", "", "", "")
					a.emitAIVideoProgress(AIVideoProgressEvent{
						TaskID: taskID, ProjectID: req.ProjectID, Kind: "shot", ItemID: sh.ID,
						Status: "waiting_prev", Note: "等待上一镜完成以抽取尾帧衔接…",
					})
					select {
					case ok := <-doneCh[prevIdx]:
						if !ok {
							a.persistAIVideoShotPatch(req.ProjectID, sh.ID, "failed", "", "", "", "上一镜未成功，已跳过本镜连贯生成")
							a.emitAIVideoProgress(AIVideoProgressEvent{
								TaskID: taskID, ProjectID: req.ProjectID, Kind: "shot", ItemID: sh.ID,
								Status: "failed", Error: "上一镜未成功，已跳过本镜连贯生成",
							})
							doneCh[idx] <- false
							return
						}
						mu.Lock()
						prevVideoPath = shotsCopy[prevIdx].VideoPath
						mu.Unlock()
					case <-runCtx.Done():
						a.persistAIVideoShotPatch(req.ProjectID, sh.ID, "idle", "已取消", "", "", "")
						a.emitAIVideoProgress(AIVideoProgressEvent{
							TaskID: taskID, ProjectID: req.ProjectID, Kind: "shot", ItemID: sh.ID, Status: "cancelled", Note: "已取消",
						})
						doneCh[idx] <- false
						return
					}
				}

				select {
				case sem <- struct{}{}:
					defer func() { <-sem }()
				case <-runCtx.Done():
					a.persistAIVideoShotPatch(req.ProjectID, sh.ID, "idle", "已取消", "", "", "")
					a.emitAIVideoProgress(AIVideoProgressEvent{
						TaskID: taskID, ProjectID: req.ProjectID, Kind: "shot", ItemID: sh.ID, Status: "cancelled", Note: "已取消",
					})
					doneCh[idx] <- false
					return
				}

				a.persistAIVideoShotPatch(req.ProjectID, sh.ID, "running", "正在生成分镜视频…", "", "", "")
				a.emitAIVideoProgress(AIVideoProgressEvent{
					TaskID: taskID, ProjectID: req.ProjectID, Kind: "shot", ItemID: sh.ID,
					Status: "running", Note: "正在生成分镜视频…",
				})
				updated, runErr := a.executeSingleAIVideoShot(runCtx, req.ProjectID, taskID, modelCopy, cfg, req.Size, req.StyleBible, assetMap, sh, prevVideoPath)
				mu.Lock()
				shotsCopy[idx] = updated
				mu.Unlock()
				doneCh[idx] <- (runErr == nil)
			}(pos, idx)
		}
		wg.Wait()
		okCount, failCount := 0, 0
		for _, idx := range enabledIndices {
			sh := shotsCopy[idx]
			if sh.Status == "success" && sh.VideoPath != "" {
				okCount++
			} else if sh.Status == "failed" {
				failCount++
			}
		}
		batchStatus := "success"
		if okCount == 0 && failCount > 0 {
			batchStatus = "failed"
		}
		if errors.Is(runCtx.Err(), context.Canceled) {
			batchStatus = "cancelled"
		}
		a.emitAIVideoProgress(AIVideoProgressEvent{
			TaskID:    taskID,
			ProjectID: req.ProjectID,
			Kind:      "batch_done",
			Status:    batchStatus,
			Percent:   100,
			Note:      fmt.Sprintf("批量分镜完成：成功 %d 个，失败 %d 个", okCount, failCount),
		})
	}()
	return taskID, nil
}

func (a *App) ComposeAIVideoProject(req AIVideoComposeRequest) (*store.VideoRecord, error) {
	if a.store == nil {
		return nil, errors.New("数据库未就绪")
	}
	cfg, err := a.store.GetSettings()
	if err != nil {
		return nil, err
	}
	mediaEnv := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
	if !mediaEnv.FFmpegFound {
		return nil, errors.New("未检测到 FFmpeg，请在设置下载或指定路径")
	}

	clipPaths := make([]string, 0, len(req.Shots))
	targetDurs := make([]float64, 0, len(req.Shots))
	for _, s := range req.Shots {
		if s.Enabled && strings.TrimSpace(s.VideoPath) != "" {
			if _, statErr := os.Stat(s.VideoPath); statErr == nil {
				clipPaths = append(clipPaths, s.VideoPath)
				td := s.SpokenDurationSec
				if td <= 0 {
					td = float64(s.DurationSec)
				}
				targetDurs = append(targetDurs, td)
			}
		}
	}
	if len(clipPaths) == 0 {
		return nil, errors.New("没有已生成且启用的分镜视频可拼接")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	videoID := "vid-" + uuid.NewString()[:8]
	workDir := filepath.Join(a.dataDir, "work", videoID)
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return nil, err
	}
	defer os.RemoveAll(workDir)

	w, h := 720, 1280
	aspect := req.Aspect
	if aspect == "" {
		aspect = "9:16"
	}
	if aspect == "16:9" {
		w, h = 1280, 720
	}

	a.emitAIVideoProgress(AIVideoProgressEvent{ProjectID: req.ProjectID, Kind: "compose", Status: "running", Percent: 15, Note: "准备音频与字幕…"})

	script := strings.TrimSpace(req.Script)
	var voicePath, subFile, subPath string
	var durationSec float64
	var cues []tts.SubtitleCue
	exactTiming := false

	if req.AudioFusionEnabled {
		if req.AudioMode == "file" && strings.TrimSpace(req.ExternalAudioPath) != "" {
			voicePath = strings.TrimSpace(req.ExternalAudioPath)
			d, pErr := editor.ProbeDuration(ctx, mediaEnv.FFprobePath, voicePath)
			if pErr != nil || d <= 0 {
				return nil, fmt.Errorf("无法读取导入音频时长: %w", pErr)
			}
			durationSec = d
		} else if script != "" {
			voice := req.Voice
			if voice == "" {
				voice = cfg.TTSVoice
			}
			rate := req.Rate
			if rate == "" {
				rate = cfg.TTSRate
			}
			ttsRes, tErr := tts.Synthesize(ctx, tts.SynthesizeOptions{
				Provider:             cfg.TTSProvider,
				Text:                 script,
				Voice:                voice,
				Rate:                 rate,
				Pitch:                cfg.TTSPitch,
				EdgeChromiumVersion:  cfg.EdgeChromiumVersion,
				ProxyURL:             cfg.ProxyURL,
				OutPath:              filepath.Join(workDir, "voice.mp3"),
				OpenAIBaseURL:        cfg.OpenAITTSURL,
				OpenAIAPIKey:         cfg.OpenAITTSKey,
				OpenAIModel:          cfg.OpenAITTSModel,
				OpenAIVoice:          cfg.OpenAITTSVoice,
				CustomTTSURL:         cfg.CustomTTSURL,
				CustomTTSHeadersJSON: cfg.CustomTTSHeadersJSON,
				AllowOfflineFallback: true,
				ProbeDuration: func(p string) (float64, error) {
					return editor.ProbeDuration(ctx, mediaEnv.FFprobePath, p)
				},
			})
			if tErr != nil {
				return nil, tErr
			}
			voicePath = ttsRes.AudioPath
			durationSec = ttsRes.DurationSec
			cues = ttsRes.Cues
			exactTiming = ttsRes.ExactTiming
		}

		if voicePath != "" && req.AutoTrimSilence && mediaEnv.FFprobeFound {
			trimmedPath := filepath.Join(workDir, "voice_trimmed.m4a")
			if trimRes, tErr := editor.TrimSilence(ctx, mediaEnv.FFmpegPath, mediaEnv.FFprobePath, voicePath, trimmedPath, -32, 0.55, 0.15); tErr == nil && trimRes.SavedSec > 0.2 {
				voicePath = trimRes.OutputPath
				durationSec = trimRes.TrimmedDuration
				if exactTiming && len(cues) > 0 && len(trimRes.KeptRanges) > 0 {
					kept := make([]tts.TimeRange, len(trimRes.KeptRanges))
					for i, r := range trimRes.KeptRanges {
						kept[i] = tts.TimeRange{Start: r.Start, End: r.End}
					}
					cues = tts.RemapCues(cues, kept, durationSec)
				} else if script != "" {
					cues = tts.AllocateCues(script, durationSec)
				}
			}
		}

		if req.SubtitleEnabled && len(cues) == 0 && script != "" && durationSec > 0 {
			cues = tts.AllocateCues(script, durationSec)
		}
		if req.SubtitleEnabled && len(cues) > 0 {
			assText := tts.BuildASS(cues, tts.SubtitleStyle{
				FontName:     cfg.DefaultFont,
				FontSize:     req.SubtitleSize,
				PrimaryColor: req.SubtitleColor,
				OutlineColor: "#000000",
				OutlineWidth: 4,
				SafeZone:     req.SubtitleSafeZone,
			}, w, h)
			subFile = "subtitles.ass"
			subPath = filepath.Join(workDir, subFile)
			if err := os.WriteFile(subPath, []byte(assText), 0o644); err != nil {
				return nil, err
			}
		}
	}

	now := time.Now()
	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		topic = "AI视频成片"
	}
	outDir := filepath.Join(a.dataDir, "outputs", fmt.Sprintf("%s_%s_%s", now.Format("20060102_150405"), sanitizeSlug(topic), videoID))
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	outPath := filepath.Join(outDir, "video.mp4")
	thumbPath := filepath.Join(outDir, "cover.jpg")

	if strings.EqualFold(strings.TrimSpace(req.EditEngine), "jianying") {
		a.emitAIVideoProgress(AIVideoProgressEvent{ProjectID: req.ProjectID, Kind: "compose", Status: "running", Percent: 65, Note: "正在导出可编辑剪映草稿…"})
		jyClips := make([]jianying.DraftMediaClip, 0, len(clipPaths))
		for i, cp := range clipPaths {
			jyClips = append(jyClips, jianying.DraftMediaClip{
				Path:        cp,
				IsImage:     false,
				DurationSec: targetDurs[i],
				Width:       w,
				Height:      h,
			})
		}
		var voiceTrack *jianying.DraftAudioTrack
		if req.AudioFusionEnabled && voicePath != "" {
			ext := filepath.Ext(voicePath)
			if ext == "" {
				ext = ".mp3"
			}
			dstVoice := filepath.Join(outDir, "voice"+ext)
			persistedVoice := voicePath
			if copySimpleFile(voicePath, dstVoice) == nil {
				persistedVoice = dstVoice
			}
			voiceTrack = &jianying.DraftAudioTrack{Path: persistedVoice, DurationSec: durationSec, Volume: 1.0, Name: "AI配音"}
		}
		var bgmTrack *jianying.DraftAudioTrack
		if strings.TrimSpace(req.BGMPath) != "" {
			vol := req.BGMVolume
			if vol <= 0 {
				vol = 0.2
			}
			bgmTrack = &jianying.DraftAudioTrack{Path: req.BGMPath, Volume: vol, Name: filepath.Base(req.BGMPath)}
		}
		subs := make([]jianying.DraftSubtitleLine, 0, len(cues))
		if req.SubtitleEnabled {
			for _, c := range cues {
				subs = append(subs, jianying.DraftSubtitleLine{Text: c.Text, StartSec: c.StartSec, EndSec: c.EndSec})
			}
		}
		draftName := fmt.Sprintf("MochiClip_AI_%s_%s", sanitizeSlug(topic), now.Format("0102_150405"))
		jyRes, jErr := jianying.ExportDraft(jianying.ExportDraftRequest{
			RootDir:     cfg.JianyingDraftDir,
			DraftName:   draftName,
			Width:       w,
			Height:      h,
			FPS:         30,
			Overwrite:   true,
			VideoClips:  jyClips,
			VoiceAudio:  voiceTrack,
			BGMAudio:    bgmTrack,
			Subtitles:   subs,
			FFprobePath: mediaEnv.FFprobePath,
		})
		if jErr != nil {
			a.emitAIVideoProgress(AIVideoProgressEvent{ProjectID: req.ProjectID, Kind: "compose", Status: "failed", Error: jErr.Error()})
			return nil, fmt.Errorf("导出剪映草稿失败: %w", jErr)
		}
		dyTagsJSON, _ := json.Marshal(req.DouyinTags)
		xhsTagsJSON, _ := json.Marshal(req.XHSTags)
		rec := store.VideoRecord{
			ID: videoID, Topic: topic + " [剪映草稿]", Script: script, ScenesJSON: "[]",
			DouyinTitle: req.DouyinTitle, DouyinTags: string(dyTagsJSON),
			XHSTitle: req.XHSTitle, XHSTags: string(xhsTagsJSON),
			VideoPath: "", ThumbPath: "", SubtitlePath: jyRes.DraftPath,
			DurationSec: jyRes.DurationSec, Width: w, Height: h, Aspect: aspect,
			Status: "jianying_draft", CreatedAt: now.Format(time.RFC3339),
		}
		_ = a.store.UpsertVideo(rec)
		a.emitAIVideoProgress(AIVideoProgressEvent{
			ProjectID: req.ProjectID, Kind: "compose", Status: "success", Percent: 100,
			Note: fmt.Sprintf("剪映草稿已生成：%s（%s）", jyRes.DraftName, jyRes.DraftPath),
		})
		return &rec, nil
	}

	res, err := editor.ConcatVideoClips(ctx, editor.ConcatRequest{
		FFmpegPath:         mediaEnv.FFmpegPath,
		FFprobePath:        mediaEnv.FFprobePath,
		Encoder:            cfg.HWAccel,
		WorkDir:            workDir,
		ClipPaths:           clipPaths,
		TargetClipDurations: targetDurs,
		Width:               w,
		Height:             h,
		Transition:         req.Transition,
		TransitionDur:      0.35,
		AudioFusionEnabled: req.AudioFusionEnabled && voicePath != "",
		VoicePath:          voicePath,
		BGMPath:            req.BGMPath,
		BGMVolume:          req.BGMVolume,
		SubtitleFile:       subFile,
		OutputPath:         outPath,
		ThumbPath:          thumbPath,
	}, func(pct float64, stage string) {
		a.emitAIVideoProgress(AIVideoProgressEvent{
			ProjectID: req.ProjectID, Kind: "compose", Status: "running",
			Percent: 30 + int(pct*65), Note: stage,
		})
	})
	if err != nil {
		a.emitAIVideoProgress(AIVideoProgressEvent{ProjectID: req.ProjectID, Kind: "compose", Status: "failed", Error: err.Error()})
		return nil, err
	}

	finalSub := ""
	if subPath != "" {
		dst := filepath.Join(outDir, "subtitles.ass")
		if copySimpleFile(subPath, dst) == nil {
			finalSub = dst
		}
	}
	if voicePath != "" {
		ext := filepath.Ext(voicePath)
		if ext == "" {
			ext = ".mp3"
		}
		_ = copySimpleFile(voicePath, filepath.Join(outDir, "voice"+ext))
	}

	createdAt := now.Format(time.RFC3339)
	dyTitle := req.DouyinTitle
	if strings.TrimSpace(dyTitle) == "" {
		dyTitle = topic
	}
	xhsTitle := req.XHSTitle
	if strings.TrimSpace(xhsTitle) == "" {
		xhsTitle = topic
	}
	meta := map[string]any{
		"id": videoID, "topic": topic, "templateMode": "ai_video",
		"script": script, "douyinTitle": dyTitle, "douyinTags": req.DouyinTags,
		"xhsTitle": xhsTitle, "xhsTags": req.XHSTags,
		"durationSec": res.DurationSec, "width": w, "height": h, "aspect": aspect,
		"encoderUsed": res.EncoderUsed, "createdAt": createdAt,
	}
	if b, mErr := json.MarshalIndent(meta, "", "  "); mErr == nil {
		_ = os.WriteFile(filepath.Join(outDir, "metadata.json"), b, 0o644)
	}

	dyTagsJSON, _ := json.Marshal(req.DouyinTags)
	xhsTagsJSON, _ := json.Marshal(req.XHSTags)
	rec := store.VideoRecord{
		ID: videoID, Topic: topic, Script: script, ScenesJSON: "[]",
		DouyinTitle: dyTitle, DouyinTags: string(dyTagsJSON),
		XHSTitle: xhsTitle, XHSTags: string(xhsTagsJSON),
		VideoPath: outPath, ThumbPath: thumbPath, SubtitlePath: finalSub,
		DurationSec: res.DurationSec, Width: w, Height: h, Aspect: aspect,
		Status: "ready", CreatedAt: createdAt,
	}
	if err := a.store.UpsertVideo(rec); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.ProjectID) != "" {
		_ = a.store.UpdateCreationHistoryStatus("hist-"+req.ProjectID, "completed", 100, "成片已导出到成片库", rec.ID, outPath, thumbPath)
	}
	a.emitAIVideoProgress(AIVideoProgressEvent{
		ProjectID: req.ProjectID, Kind: "compose", Status: "success", Percent: 100,
		MediaPath: outPath, MediaURL: a.MediaURL(outPath), ThumbPath: thumbPath, ThumbURL: a.MediaURL(thumbPath),
		Note: "成片已导出到成片库",
	})
	return &rec, nil
}

func sanitizeSlug(s string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r > 0x2E80:
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('_')
		}
		if b.Len() >= 28 {
			break
		}
	}
	res := strings.Trim(b.String(), "_-")
	if res == "" {
		return "item"
	}
	return res
}

func copySimpleFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if cErr := out.Close(); err == nil {
		err = cErr
	}
	return err
}

func (a *App) GenerateSingleAIVideoKeyframe(projectID, imageModelID, size, styleBible string, assets []AIVideoAssetDTO, shot AIVideoShotDTO) (AIVideoShotDTO, error) {
	if a.store == nil {
		return shot, errors.New("数据库未就绪")
	}
	var model *store.MediaModel
	var err error
	if strings.TrimSpace(imageModelID) != "" {
		model, err = a.store.GetMediaModel(imageModelID)
	} else {
		model, err = a.store.GetDefaultMediaModel("image")
	}
	if err != nil || model == nil {
		return shot, errors.New("未找到可用的生图模型，请先在设置配置")
	}
	cfg, _ := a.store.GetSettings()
	execAgent := a.mediaExecutor(cfg, model.AgentLLMModelID)

	kfDir := filepath.Join(a.aiVideoDir(projectID), "keyframes")
	if err := os.MkdirAll(kfDir, 0o755); err != nil {
		return shot, err
	}
	prompt := strings.TrimSpace(shot.KeyframePrompt)
	if prompt == "" {
		prompt = strings.TrimSpace(shot.VideoPrompt)
	}
	if sb := strings.TrimSpace(styleBible); sb != "" && !strings.Contains(strings.ToLower(prompt), strings.ToLower(sb[:min(24, len(sb))])) {
		prompt = sb + ", " + prompt
	}
	assetMap := make(map[string]AIVideoAssetDTO, len(assets))
	for _, as := range assets {
		assetMap[as.ID] = as
	}
	var refImages []string
	for _, aid := range shot.RefAssetIDs {
		if as, ok := assetMap[aid]; ok && strings.TrimSpace(as.ImagePath) != "" {
			if enc, eErr := encodeMediaRefDataURL(as.ImagePath, "image"); eErr == nil {
				refImages = append(refImages, enc)
			}
		}
	}
	effSize := strings.TrimSpace(size)
	if effSize == "" {
		effSize = model.DefaultSize
	}
	outPath := filepath.Join(kfDir, sanitizeSlug(shot.ID)+".png")

	a.emitAIVideoProgress(AIVideoProgressEvent{
		ProjectID: projectID, Kind: "keyframe", ItemID: shot.ID, Status: "running", Note: "正在生成首帧图…",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 240*time.Second)
	defer cancel()
	res, runErr := execAgent.Run(ctx, *model, mediaagent.TaskInput{
		Prompt: prompt,
		Size:   effSize,
		Images: refImages,
	}, outPath, func(msg string) {
		a.emitAIVideoProgress(AIVideoProgressEvent{
			ProjectID: projectID, Kind: "keyframe", ItemID: shot.ID, Status: "running", Note: msg,
		})
	})
	if runErr != nil {
		shot.KeyframeStatus = "failed"
		shot.KeyframeError = runErr.Error()
		a.emitAIVideoProgress(AIVideoProgressEvent{
			ProjectID: projectID, Kind: "keyframe", ItemID: shot.ID, Status: "failed", Error: runErr.Error(),
		})
		return shot, runErr
	}
	shot.KeyframePath = res.FilePath
	shot.KeyframeURL = a.MediaURL(res.FilePath) + fmt.Sprintf("?t=%d", time.Now().UnixMilli())
	shot.KeyframeStatus = "success"
	shot.KeyframeError = ""
	a.emitAIVideoProgress(AIVideoProgressEvent{
		ProjectID: projectID, Kind: "keyframe", ItemID: shot.ID, Status: "success",
		MediaPath: shot.KeyframePath, MediaURL: shot.KeyframeURL, Note: "首帧图就绪",
	})
	return shot, nil
}

func (a *App) GenerateAIVideoKeyframes(projectID, imageModelID, size, styleBible string, assets []AIVideoAssetDTO, shots []AIVideoShotDTO, force bool) ([]AIVideoShotDTO, error) {
	out := append([]AIVideoShotDTO(nil), shots...)
	g, _ := errgroup.WithContext(context.Background())
	g.SetLimit(2)
	var mu sync.Mutex
	var firstErr error
	for i := range out {
		sh := out[i]
		if !sh.Enabled || sh.ContinuityFromPrev {
			continue
		}
		if !force && sh.KeyframeStatus == "success" && strings.TrimSpace(sh.KeyframePath) != "" {
			if _, statErr := os.Stat(sh.KeyframePath); statErr == nil {
				continue
			}
		}
		idx := i
		item := sh
		g.Go(func() error {
			updated, err := a.GenerateSingleAIVideoKeyframe(projectID, imageModelID, size, styleBible, assets, item)
			mu.Lock()
			out[idx] = updated
			if err != nil && firstErr == nil {
				firstErr = err
			}
			mu.Unlock()
			return nil
		})
	}
	_ = g.Wait()
	return out, firstErr
}

func (a *App) MeasureAIVideoShotDurations(projectID string, shots []AIVideoShotDTO, voice, rate string, minSec, maxSec int) ([]AIVideoShotDTO, error) {
	cfg, err := a.store.GetSettings()
	if err != nil {
		return shots, err
	}
	if strings.TrimSpace(voice) == "" {
		voice = cfg.TTSVoice
	}
	if strings.TrimSpace(rate) == "" {
		rate = cfg.TTSRate
	}
	if minSec <= 0 {
		minSec = 1
	}
	if maxSec < minSec {
		maxSec = 30
	}
	mediaEnv := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
	tmpDir := filepath.Join(a.aiVideoDir(projectID), "measure")
	_ = os.MkdirAll(tmpDir, 0o755)
	defer os.RemoveAll(tmpDir)

	out := append([]AIVideoShotDTO(nil), shots...)
	for i := range out {
		if !out[i].Enabled {
			continue
		}
		txt := strings.TrimSpace(out[i].Narration)
		if txt == "" {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		res, tErr := tts.Synthesize(ctx, tts.SynthesizeOptions{
			Provider:             cfg.TTSProvider,
			Text:                 txt,
			Voice:                voice,
			Rate:                 rate,
			Pitch:                cfg.TTSPitch,
			EdgeChromiumVersion:  cfg.EdgeChromiumVersion,
			ProxyURL:             cfg.ProxyURL,
			OutPath:              filepath.Join(tmpDir, sanitizeSlug(out[i].ID)+".mp3"),
			OpenAIBaseURL:        cfg.OpenAITTSURL,
			OpenAIAPIKey:         cfg.OpenAITTSKey,
			OpenAIModel:          cfg.OpenAITTSModel,
			OpenAIVoice:          cfg.OpenAITTSVoice,
			CustomTTSURL:         cfg.CustomTTSURL,
			CustomTTSHeadersJSON: cfg.CustomTTSHeadersJSON,
			AllowOfflineFallback: true,
			ProbeDuration: func(p string) (float64, error) {
				return editor.ProbeDuration(ctx, mediaEnv.FFprobePath, p)
			},
		})
		cancel()
		if tErr != nil || res == nil || res.DurationSec <= 0 {
			continue
		}
		out[i].SpokenDurationSec = res.DurationSec
		aligned := int(math.Ceil(res.DurationSec))
		if aligned < minSec {
			aligned = minSec
		}
		if aligned > maxSec {
			aligned = maxSec
		}
		out[i].DurationSec = aligned
	}
	return out, nil
}

func (a *App) SaveAIVideoProject(proj AIVideoProjectStateDTO) error {
	if a.store == nil {
		return errors.New("数据库未就绪")
	}
	id := strings.TrimSpace(proj.ProjectID)
	if id == "" {
		return errors.New("缺少 projectID")
	}
	proj.UpdatedAt = time.Now().Format(time.RFC3339)
	b, err := json.Marshal(proj)
	if err != nil {
		return err
	}
	if err := a.store.UpsertAIVideoProject(id, strings.TrimSpace(proj.Topic), string(b)); err != nil {
		return err
	}
	status := "draft"
	total := len(proj.Shots)
	ready := 0
	running := 0
	failed := 0
	firstThumb := ""
	for _, s := range proj.Shots {
		if s.VideoPath != "" && s.Status == "success" {
			ready++
			if firstThumb == "" && s.ThumbPath != "" {
				firstThumb = s.ThumbPath
			}
		}
		if s.Status == "running" || s.Status == "waiting_prev" || s.KeyframeStatus == "running" {
			running++
		}
		if s.Status == "failed" {
			failed++
		}
	}
	pct := 0
	if total > 0 {
		pct = ready * 100 / total
	}
	note := fmt.Sprintf("分镜 %d/%d 就绪", ready, total)
	if running > 0 {
		status = "running"
		note = fmt.Sprintf("正在生成分镜（已完成 %d/%d）", ready, total)
	} else if existing, gErr := a.store.GetCreationHistory("hist-" + id); gErr == nil && existing != nil && existing.Status == "completed" && existing.OutputPath != "" {
		status = "completed"
		pct = 100
		note = existing.ProgressNote
	} else if failed > 0 && ready == 0 {
		status = "failed"
		note = fmt.Sprintf("%d 个分镜失败", failed)
	}
	payloadWrap, _ := json.Marshal(map[string]any{
		"templateMode": "ai_video",
		"projectID":    id,
		"topic":        strings.TrimSpace(proj.Topic),
	})
	_ = a.store.UpsertCreationHistory(store.CreationHistoryRow{
		ID:           "hist-" + id,
		Mode:         "ai_video",
		Title:        strings.TrimSpace(proj.Topic),
		Status:       status,
		ProgressPct:  pct,
		ProgressNote: note,
		PayloadJSON:  string(payloadWrap),
		ThumbPath:    firstThumb,
	})
	return nil
}

func (a *App) ListAIVideoProjects() ([]AIVideoProjectStateDTO, error) {
	if a.store == nil {
		return nil, errors.New("数据库未就绪")
	}
	rows, err := a.store.ListAIVideoProjects(30)
	if err != nil {
		return nil, err
	}
	stamp := time.Now().UnixMilli()
	refresh := func(p string) string {
		if strings.TrimSpace(p) == "" {
			return ""
		}
		if _, statErr := os.Stat(p); statErr != nil {
			return ""
		}
		u := a.MediaURL(p)
		if u == "" {
			return ""
		}
		return fmt.Sprintf("%s?t=%d", u, stamp)
	}
	out := make([]AIVideoProjectStateDTO, 0, len(rows))
	for _, r := range rows {
		var p AIVideoProjectStateDTO
		if json.Unmarshal([]byte(r.PayloadJSON), &p) != nil || strings.TrimSpace(p.ProjectID) == "" {
			continue
		}
		p.UpdatedAt = r.UpdatedAt
		for i := range p.Assets {
			if u := refresh(p.Assets[i].ImagePath); u != "" {
				p.Assets[i].ImageURL = u
			} else if p.Assets[i].ImagePath != "" {
				p.Assets[i].ImagePath = ""
				p.Assets[i].ImageURL = ""
				if p.Assets[i].Status == "success" {
					p.Assets[i].Status = "idle"
				}
			}
		}
		for i := range p.Shots {
			if u := refresh(p.Shots[i].KeyframePath); u != "" {
				p.Shots[i].KeyframeURL = u
			} else if p.Shots[i].KeyframePath != "" {
				p.Shots[i].KeyframePath = ""
				p.Shots[i].KeyframeURL = ""
				if p.Shots[i].KeyframeStatus == "success" {
					p.Shots[i].KeyframeStatus = "idle"
				}
			}
			if u := refresh(p.Shots[i].VideoPath); u != "" {
				p.Shots[i].VideoURL = u
			} else if p.Shots[i].VideoPath != "" {
				p.Shots[i].VideoPath = ""
				p.Shots[i].VideoURL = ""
				if p.Shots[i].Status == "success" {
					p.Shots[i].Status = "idle"
				}
			}
			if u := refresh(p.Shots[i].ThumbPath); u != "" {
				p.Shots[i].ThumbURL = u
			} else {
				p.Shots[i].ThumbURL = ""
			}
			if u := refresh(p.Shots[i].AudioRefPath); u != "" {
				p.Shots[i].AudioRefURL = u
			} else {
				p.Shots[i].AudioRefURL = ""
			}
			if p.Shots[i].Status == "running" || p.Shots[i].Status == "waiting_prev" {
				p.Shots[i].Status = "idle"
			}
			if p.Shots[i].KeyframeStatus == "running" {
				p.Shots[i].KeyframeStatus = "idle"
			}
		}
		out = append(out, p)
	}
	return out, nil
}

func (a *App) DeleteAIVideoProject(id string) error {
	if a.store == nil {
		return errors.New("数据库未就绪")
	}
	return a.store.DeleteAIVideoProject(id)
}
