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
	"mochiclip/internal/asr"
	"mochiclip/internal/editor"
	"mochiclip/internal/jianying"
	"mochiclip/internal/publisher"
	"mochiclip/internal/qc"
	"mochiclip/internal/tts"
)

const jianyingRulesKVKey = "jianying_edit_rules_v1"

// ==================== #5 Jianying Cloud Libraries & Rule-Driven Automation ====================

func (a *App) LoadJianyingCloudLibraries(configuredDir string) jianying.CloudLibrarySnapshot {
	dir := strings.TrimSpace(configuredDir)
	if dir == "" && a.store != nil {
		if cfg, err := a.store.GetSettings(); err == nil {
			dir = strings.TrimSpace(cfg.CoverSkillDir)
		}
	}
	return jianying.LoadCloudLibraries(dir)
}

func (a *App) ListJianyingEditRules() ([]jianying.EditRule, error) {
	builtins := jianying.DefaultEditRules()
	if a.store == nil {
		return builtins, nil
	}
	raw, err := a.store.GetKV(jianyingRulesKVKey)
	if err != nil || strings.TrimSpace(raw) == "" {
		return builtins, nil
	}
	var custom []jianying.EditRule
	if json.Unmarshal([]byte(raw), &custom) != nil {
		return builtins, nil
	}
	return append(builtins, custom...), nil
}

func (a *App) SaveJianyingEditRule(rule jianying.EditRule) ([]jianying.EditRule, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	rule.Name = strings.TrimSpace(rule.Name)
	if rule.Name == "" {
		return nil, errors.New("规则名称不能为空")
	}
	if strings.TrimSpace(rule.ID) == "" || rule.IsBuiltin {
		rule.ID = "rule-custom-" + uuid.NewString()[:8]
	}
	rule.IsBuiltin = false

	var custom []jianying.EditRule
	if raw, err := a.store.GetKV(jianyingRulesKVKey); err == nil && strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &custom)
	}
	updated := false
	for i := range custom {
		if custom[i].ID == rule.ID {
			custom[i] = rule
			updated = true
			break
		}
	}
	if !updated {
		custom = append([]jianying.EditRule{rule}, custom...)
	}
	b, err := json.Marshal(custom)
	if err != nil {
		return nil, err
	}
	if err := a.store.SetKV(jianyingRulesKVKey, string(b)); err != nil {
		return nil, err
	}
	return append(jianying.DefaultEditRules(), custom...), nil
}

func (a *App) DeleteJianyingEditRule(id string) ([]jianying.EditRule, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	var custom []jianying.EditRule
	if raw, err := a.store.GetKV(jianyingRulesKVKey); err == nil && strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &custom)
	}
	next := make([]jianying.EditRule, 0, len(custom))
	for _, r := range custom {
		if r.ID != strings.TrimSpace(id) {
			next = append(next, r)
		}
	}
	b, _ := json.Marshal(next)
	_ = a.store.SetKV(jianyingRulesKVKey, string(b))
	return append(jianying.DefaultEditRules(), next...), nil
}

type BatchRuleBuildRequest struct {
	Rule       jianying.EditRule `json:"rule"`
	RootDir    string            `json:"rootDir"`
	NamePrefix string            `json:"namePrefix"`
	Titles     []string          `json:"titles"`
	Scripts    []string          `json:"scripts"`
	MediaPaths []string          `json:"mediaPaths"`
	Voice      string            `json:"voice"`
	BGMPath    string            `json:"bgmPath"`
	EnableTTS  bool              `json:"enableTTS"`
	Overwrite  bool              `json:"overwrite"`
}

func (a *App) BatchBuildJianyingByRule(req BatchRuleBuildRequest) (*BatchCloneJianyingResult, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	cleanScripts := make([]string, 0, len(req.Scripts))
	for _, s := range req.Scripts {
		if t := strings.TrimSpace(s); t != "" {
			cleanScripts = append(cleanScripts, t)
		}
	}
	if len(cleanScripts) == 0 {
		return nil, errors.New("请至少输入一条文案")
	}
	cfg, err := a.store.GetSettings()
	if err != nil {
		return nil, err
	}
	mediaEnv := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
	prefix := strings.TrimSpace(req.NamePrefix)
	if prefix == "" {
		prefix = req.Rule.Name
	}
	if prefix == "" {
		prefix = "规则草稿"
	}
	root := strings.TrimSpace(req.RootDir)
	if root == "" {
		root = cfg.JianyingDraftDir
	}
	voiceDir := filepath.Join(a.dataDir, "outputs", "jianying_rule_audio")
	_ = os.MkdirAll(voiceDir, 0o755)

	res := &BatchCloneJianyingResult{
		Created: []jianying.ExportDraftResult{},
		Errors:  []string{},
	}

	for i, script := range cleanScripts {
		title := ""
		if i < len(req.Titles) {
			title = strings.TrimSpace(req.Titles[i])
		}
		if title == "" {
			firstLine := strings.SplitN(strings.ReplaceAll(script, "\r\n", "\n"), "\n", 2)[0]
			title = truncateRunes(strings.TrimSpace(firstLine), 16)
		}
		draftName := fmt.Sprintf("%s_%02d_%s", prefix, i+1, time.Now().Format("0102_1504"))

		voicePath := ""
		durSec := 0.0
		if req.EnableTTS {
			voice := strings.TrimSpace(req.Voice)
			if voice == "" {
				voice = cfg.TTSVoice
			}
			rate := strings.TrimSpace(req.Rule.VoiceRate)
			if rate == "" {
				rate = cfg.TTSRate
			}
			outAudio := filepath.Join(voiceDir, fmt.Sprintf("%s_%02d_%d.mp3", sanitizeSlug(prefix), i+1, time.Now().Unix()))
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			if strings.HasPrefix(voice, "sami:") {
				speakerID := strings.TrimPrefix(voice, "sami:")
				jcfg := jianying.DetectLocalConfig()
				devID := firstNonEmptyStr(cfg.JianyingDeviceID, jcfg.DeviceID)
				iid := firstNonEmptyStr(cfg.JianyingIID, jcfg.IID)
				sRes, sErr := jianying.SynthesizeSAMI(ctx, jianying.SAMIRequest{
					Text:         script,
					Speaker:      speakerID,
					DeviceID:     devID,
					IID:          iid,
					OutPath:      outAudio,
					FFmpegPath:   mediaEnv.FFmpegPath,
					OutputFormat: "mp3",
				})
				if sErr != nil {
					res.Errors = append(res.Errors, fmt.Sprintf("第 %d 条剪映配音失败：%v", i+1, sErr))
				} else if sRes != nil {
					voicePath = sRes.AudioPath
					if d, pErr := editor.ProbeDuration(ctx, mediaEnv.FFprobePath, voicePath); pErr == nil && d > 0 {
						durSec = d
					}
				}
			} else {
				ttsRes, tErr := tts.Synthesize(ctx, tts.SynthesizeOptions{
					Provider:             cfg.TTSProvider,
					Text:                 script,
					Voice:                voice,
					Rate:                 rate,
					Pitch:                cfg.TTSPitch,
					EdgeChromiumVersion:  cfg.EdgeChromiumVersion,
					ProxyURL:             cfg.ProxyURL,
					OutPath:              outAudio,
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
					res.Errors = append(res.Errors, fmt.Sprintf("第 %d 条配音失败：%v", i+1, tErr))
				} else if ttsRes != nil {
					voicePath = ttsRes.AudioPath
					durSec = ttsRes.DurationSec
				}
			}
			cancel()
		}

		built, bErr := jianying.BuildDraftByRule(jianying.RuleBuildRequest{
			Rule:             req.Rule,
			RootDir:          root,
			DraftName:        draftName,
			Title:            title,
			Script:           script,
			MediaPaths:       req.MediaPaths,
			VoiceAudioPath:   voicePath,
			VoiceDurationSec: durSec,
			BGMPath:          req.BGMPath,
			FFprobePath:      mediaEnv.FFprobePath,
			Overwrite:        req.Overwrite,
		})
		if bErr != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("第 %d 条生成失败：%v", i+1, bErr))
			continue
		}
		res.Created = append(res.Created, *built)
	}
	return res, nil
}

// ==================== #3 Automated Video QC (Duration + ASR Similarity) ====================

func (a *App) RunVideoQualityCheck(videoID string, threshold float64, runASR bool) (*qc.Report, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	v, err := a.store.GetVideo(strings.TrimSpace(videoID))
	if err != nil {
		return nil, fmt.Errorf("未找到成片记录: %w", err)
	}
	if strings.TrimSpace(v.VideoPath) == "" || !fileExists(v.VideoPath) {
		return nil, errors.New("成片文件不存在")
	}
	cfg, _ := a.store.GetSettings()
	env := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
	if !env.FFmpegFound {
		return nil, errors.New("未检测到 FFmpeg")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	tel, _, pErr := analyzer.ProbeVideoTelemetry(ctx, env.FFmpegPath, env.FFprobePath, v.VideoPath)
	if pErr != nil {
		return nil, fmt.Errorf("视频物理探测失败: %w", pErr)
	}

	expectedText := strings.TrimSpace(v.Script)
	rep := &qc.Report{
		VideoID:        v.ID,
		VideoPath:      v.VideoPath,
		ExpectedChars:  len([]rune(qc.NormalizeText(expectedText))),
		DurationSec:    tel.DurationSec,
		ExpectedDurSec: v.DurationSec,
		Width:          tel.Width,
		Height:         tel.Height,
		HasAudio:       tel.HasAudio,
		Threshold:      threshold,
	}

	if runASR && tel.HasAudio {
		engine := strings.TrimSpace(cfg.ASREngine)
		if engine == "" || engine == "auto" {
			st := asr.DetectLocalASREnv(cfg.ASRPythonPath, cfg.ASRModelDir)
			if st.Ready {
				engine = "local_funasr"
			} else if strings.TrimSpace(cfg.ASRAPIKey) != "" {
				engine = "api"
			}
		}
		if engine == "local_funasr" || (engine == "api" && strings.TrimSpace(cfg.ASRAPIKey) != "") {
			tmpDir, _ := os.MkdirTemp("", "mochi-qc-*")
			defer os.RemoveAll(tmpDir)
			tRes, tErr := asr.Transcribe(ctx, asr.TranscribeRequest{
				SourcePath:      v.VideoPath,
				Engine:          engine,
				APIURL:          cfg.ASRAPIURL,
				APIKey:          cfg.ASRAPIKey,
				Model:           cfg.ASRModel,
				Language:        "zh",
				FFmpegPath:      env.FFmpegPath,
				PythonPath:      cfg.ASRPythonPath,
				ModelScopeCache: cfg.ASRModelDir,
				OutputDir:       tmpDir,
			})
			if tErr == nil && tRes != nil {
				rep.ASRTranscript = strings.TrimSpace(tRes.Transcript)
				rep.ActualChars = len([]rune(qc.NormalizeText(rep.ASRTranscript)))
				rep.Similarity = qc.TextSimilarity(expectedText, rep.ASRTranscript)
			}
		}
	}

	qc.Evaluate(rep)
	return rep, nil
}

// ==================== #4 Post-Publish Ops Diagnostics ====================

func (a *App) GetAccountOpsRecommendations(accountID string) (*publisher.OpsRecommendation, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	works, err := a.store.ListAccountWorks(strings.TrimSpace(accountID))
	if err != nil {
		return nil, err
	}
	inputs := make([]publisher.OpsWorkInput, 0, len(works))
	for _, w := range works {
		inputs = append(inputs, publisher.OpsWorkInput{
			WorkID:       w.WorkID,
			Title:        w.Title,
			PlayCount:    w.PlayCount,
			LikeCount:    w.LikeCount,
			FinishRate:   w.FinishRate,
			BounceRate2s: w.BounceRate2s,
			PublishedAt:  w.PublishedAt,
			ShareURL:     w.ShareURL,
		})
	}
	rec := publisher.ComputeOpsRecommendations(inputs)
	return &rec, nil
}

// ==================== #6 Jianying 11.x Win32 + Native OCR Auto-Export ====================

func (a *App) DetectJianyingExePath() string {
	return jianying.DetectJianyingExe()
}

func (a *App) AutoExportJianyingDraft(req jianying.AutoExportRequest) (*jianying.AutoExportResult, error) {
	ffprobePath := ""
	if a.store != nil {
		if cfg, err := a.store.GetSettings(); err == nil {
			env := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
			ffprobePath = env.FFprobePath
		}
	}
	if strings.TrimSpace(req.OutputDir) == "" {
		req.OutputDir = filepath.Join(a.GetEffectiveAutoDownloadDir(), "jianying_exports")
	}
	req.FFprobePath = ffprobePath
	res, err := jianying.AutoExportDraft(context.Background(), req)
	if res != nil && !res.DryRun && res.OutputPath != "" && ffprobePath != "" {
		pctx, pcancel := context.WithTimeout(context.Background(), 15*time.Second)
		if d, dErr := editor.ProbeDuration(pctx, ffprobePath, res.OutputPath); dErr == nil && d > 0 {
			res.DurationSec = d
		}
		pcancel()
	}
	return res, err
}
