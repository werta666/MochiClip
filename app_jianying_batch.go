package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"mochiclip/internal/editor"
	"mochiclip/internal/jianying"
	"mochiclip/internal/publisher"
	"mochiclip/internal/tts"
)

// ==================== Jianying Batch Template Clone ====================

type BatchCloneJianyingRequest struct {
	TemplateDir string   `json:"templateDir"`
	RootDir     string   `json:"rootDir"`
	NamePrefix  string   `json:"namePrefix"`
	Scripts     []string `json:"scripts"`
	Voice       string   `json:"voice"`
	Rate        string   `json:"rate"`
	GapMs       int      `json:"gapMs"`
	BGMPath     string   `json:"bgmPath"`
	BGMVolume   float64  `json:"bgmVolume"`
	EnableTTS   bool     `json:"enableTTS"`
	Overwrite   bool     `json:"overwrite"`
}

type BatchCloneJianyingResult struct {
	Created []jianying.ExportDraftResult `json:"created"`
	Errors  []string                     `json:"errors"`
}

func (a *App) BatchCloneJianyingTemplates(req BatchCloneJianyingRequest) (*BatchCloneJianyingResult, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	if strings.TrimSpace(req.TemplateDir) == "" {
		return nil, errors.New("请选择一个明文剪映模板草稿")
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
		prefix = filepath.Base(req.TemplateDir)
	}
	root := strings.TrimSpace(req.RootDir)
	if root == "" {
		root = cfg.JianyingDraftDir
	}
	if root == "" {
		root = filepath.Dir(req.TemplateDir)
	}
	voiceDir := filepath.Join(a.dataDir, "outputs", "jianying_batch_audio")
	_ = os.MkdirAll(voiceDir, 0o755)

	res := &BatchCloneJianyingResult{
		Created: []jianying.ExportDraftResult{},
		Errors:  []string{},
	}

	for i, script := range cleanScripts {
		draftName := fmt.Sprintf("%s_%02d_%s", prefix, i+1, time.Now().Format("0102_1504"))
		voicePath := ""
		durSec := 0.0

		if req.EnableTTS {
			voice := req.Voice
			if voice == "" {
				voice = cfg.TTSVoice
			}
			rate := req.Rate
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

		cloned, cErr := jianying.CloneFromTemplate(jianying.CloneTemplateRequest{
			TemplateDir:      req.TemplateDir,
			RootDir:          root,
			DraftName:        draftName,
			ScriptText:       script,
			VoiceAudioPath:   voicePath,
			VoiceDurationSec: durSec,
			BGMPath:          req.BGMPath,
			BGMVolume:        req.BGMVolume,
			GapMs:            req.GapMs,
			FFprobePath:      mediaEnv.FFprobePath,
			Overwrite:        req.Overwrite,
		})
		if cErr != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("第 %d 条克隆失败：%v", i+1, cErr))
			continue
		}
		res.Created = append(res.Created, *cloned)
	}
	return res, nil
}

// ==================== Douyin Creator Profile Batch Fetch & Like Filter Download ====================

func (a *App) FetchDouyinCreatorVideos(profileURL, accountID string, maxItems int) ([]publisher.CreatorVideoItem, error) {
	profileURL = strings.TrimSpace(profileURL)
	if profileURL == "" {
		return nil, errors.New("请提供抖音博主主页链接")
	}
	cookiePath := ""
	resolvedAcc := strings.TrimSpace(accountID)
	if acc := a.findDouyinAccount(resolvedAcc); acc != nil {
		cookiePath = acc.CookiePath
		resolvedAcc = acc.ID
	}
	_ = a.currentPublisher()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	return a.pub.FetchCreatorVideos(ctx, publisher.CreatorFetchRequest{
		ProfileURL: profileURL,
		CookiePath: cookiePath,
		AccountID:  resolvedAcc,
		MaxItems:   maxItems,
		OnLog: func(line string) {
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "analyzer:creator_log", map[string]string{"line": line})
			}
		},
	})
}

type BatchDownloadResult struct {
	Downloaded []publisher.DouyinDownloadResult `json:"downloaded"`
	Skipped    int                              `json:"skipped"`
	Errors     []string                         `json:"errors"`
}

func (a *App) BatchDownloadDouyinVideos(items []publisher.CreatorVideoItem, minLikes int64, accountID string) (*BatchDownloadResult, error) {
	if len(items) == 0 {
		return nil, errors.New("请先选择要下载的视频")
	}
	destDir := filepath.Join(a.GetEffectiveAutoDownloadDir(), "douyin_creator")
	_ = os.MkdirAll(destDir, 0o755)
	cookiePath := ""
	resolvedAcc := strings.TrimSpace(accountID)
	if acc := a.findDouyinAccount(resolvedAcc); acc != nil {
		cookiePath = acc.CookiePath
		resolvedAcc = acc.ID
	}
	_ = a.currentPublisher()

	out := &BatchDownloadResult{
		Downloaded: []publisher.DouyinDownloadResult{},
		Errors:     []string{},
	}
	for i, it := range items {
		if minLikes > 0 && it.LikeCount < minLikes {
			out.Skipped++
			continue
		}
		target := strings.TrimSpace(it.ShareURL)
		if target == "" {
			target = strings.TrimSpace(it.PlayURL)
		}
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "analyzer:creator_log", map[string]string{
				"line": fmt.Sprintf("正在下载 %d/%d：%s", i+1, len(items), truncateRunes(it.Title, 24)),
			})
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		dl, err := a.pub.DownloadDouyinVideo(ctx, publisher.DouyinDownloadRequest{
			TargetURL:  target,
			CookiePath: cookiePath,
			DestDir:    destDir,
			TitleHint:  it.Title,
			AccountID:  resolvedAcc,
		})
		cancel()
		if err != nil {
			out.Errors = append(out.Errors, fmt.Sprintf("%s：%v", truncateRunes(it.Title, 18), err))
			continue
		}
		out.Downloaded = append(out.Downloaded, *dl)
	}
	return out, nil
}
