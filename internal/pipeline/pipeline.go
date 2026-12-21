package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"mochiclip/internal/editor"
	"mochiclip/internal/imagegen"
	"mochiclip/internal/jianying"
	"mochiclip/internal/llm"
	"mochiclip/internal/mediaagent"
	"mochiclip/internal/stock"
	"mochiclip/internal/store"
	"mochiclip/internal/tts"
	"mochiclip/internal/webrender"
)

type GenerateRequest struct {
	TaskID           string          `json:"taskID"`
	HistoryID        string          `json:"historyID"`
	TemplateMode     string          `json:"templateMode"` // stock_mix | web_anim | static_audio
	Topic            string          `json:"topic"`
	Style            string          `json:"style"`
	CopySkillID      string          `json:"copySkillID"`
	Language         string          `json:"language"`
	TargetDuration   int             `json:"targetDuration"`
	Script           string          `json:"script"`
	Scenes           []llm.ScenePlan `json:"scenes"`
	DouyinTitle      string          `json:"douyinTitle"`
	DouyinTags       []string        `json:"douyinTags"`
	XHSTitle         string          `json:"xhsTitle"`
	XHSBody          string          `json:"xhsBody"`
	XHSTags          []string        `json:"xhsTags"`

	// Audio (AI TTS or dropped external audio file + auto silence trim)
	AudioMode         string  `json:"audioMode"` // tts | file
	ExternalAudioPath string  `json:"externalAudioPath"`
	AutoTrimSilence   bool    `json:"autoTrimSilence"`
	Voice             string  `json:"voice"`
	Rate              string  `json:"rate"`
	BGMPath           string  `json:"bgmPath"`
	BGMVolume         float64 `json:"bgmVolume"`

	// Video & Edit options
	Aspect               string `json:"aspect"`         // 9:16 | 16:9
	EditEngine           string `json:"editEngine"`     // ffmpeg | jianying
	MaterialSource       string `json:"materialSource"` // auto | stock | local | ai_video
	LocalMaterialDir     string `json:"localMaterialDir"`
	Transition           string `json:"transition"` // none | fade | dissolve | slideleft | wipeleft | zoomin
	ImageModelID         string `json:"imageModelID"`
	ImageSize            string `json:"imageSize"`
	VideoModelID         string `json:"videoModelID"`
	VideoClipDurationSec int    `json:"videoClipDurationSec"`

	// Mode 2: Web Animation -> Video
	AnimStyle         string `json:"animStyle"` // pixel_city | minimal_line | kinetic_type | manim_board | orbital_flow | cyber_terminal | retro_vapor | data_cards | llm_custom
	AnimSkillID       string `json:"animSkillID"`
	SkillInstructions string `json:"skillInstructions"`
	AIPageGenerate    bool   `json:"aiPageGenerate"`
	CustomHTML        string `json:"customHTML"`
	AnimFPS           int    `json:"animFPS"`

	// Mode 4: Static / Random-Image Audio Video
	StaticStyle     string `json:"staticStyle"` // clean_static | ken_burns | vinyl_wave
	StaticImagePath string `json:"staticImagePath"`

	// Subtitles
	SubtitleEnabled  bool   `json:"subtitleEnabled"`
	SubtitleFont     string `json:"subtitleFont"`
	SubtitleSize     int    `json:"subtitleSize"`
	SubtitleColor    string `json:"subtitleColor"`
	SubtitleSafeZone string `json:"subtitleSafeZone"` // none | douyin | xiaohongshu
}

type ProgressEvent struct {
	TaskID  string  `json:"taskID"`
	Stage   string  `json:"stage"`
	Percent float64 `json:"percent"`
	Message string  `json:"message"`
	Status  string  `json:"status"` // running | success | failed | cancelled
	VideoID string  `json:"videoID"`
	Error   string  `json:"error"`
}

func Run(ctx context.Context, st *store.Store, cfg store.AppSettings, req GenerateRequest, emit func(ProgressEvent)) (*store.VideoRecord, error) {
	taskID := req.TaskID
	if taskID == "" {
		taskID = uuid.NewString()
	}
	report := func(stage string, pct float64, msg string) {
		if emit != nil {
			emit(ProgressEvent{TaskID: taskID, Stage: stage, Percent: pct, Message: msg, Status: "running"})
		}
	}

	mediaEnv := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
	if !mediaEnv.FFmpegFound {
		return nil, errors.New("未检测到 FFmpeg：请在设置点击「一键下载便携 FFmpeg」或指定路径")
	}

	mode := strings.ToLower(strings.TrimSpace(req.TemplateMode))
	if mode == "" {
		mode = "stock_mix"
	}

	videoID := "vid-" + uuid.NewString()[:8]
	workDir := filepath.Join(st.DataDir(), "work", videoID)
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return nil, err
	}

	// Stage 1: Script & scene plan (0–15%)
	report("script", 5, "正在规划分镜文案…")
	script := strings.TrimSpace(req.Script)
	scenes := req.Scenes
	dyTitle, dyTags := req.DouyinTitle, req.DouyinTags
	xhsTitle, xhsBody, xhsTags := req.XHSTitle, req.XHSBody, req.XHSTags

	audioMode := strings.ToLower(strings.TrimSpace(req.AudioMode))
	if audioMode == "" {
		audioMode = "tts"
	}

	if script == "" && audioMode != "file" {
		client := resolveDefaultLLMClient(st, cfg)
		if client == nil {
			return nil, errors.New("AI 文案生成失败: 未配置可用的 LLM 对话模型")
		}
		copyRule := ""
		if strings.TrimSpace(req.CopySkillID) != "" {
			if sk, sErr := st.GetCopySkill(req.CopySkillID); sErr == nil && sk != nil {
				copyRule = sk.SystemRule
			}
		}
		plan, err := client.GeneratePlan(ctx, llm.GenerateRequest{
			Topic:             req.Topic,
			Style:             req.Style,
			Language:          req.Language,
			TargetDurationSec: req.TargetDuration,
			CopySkillID:       req.CopySkillID,
			CopySkillRule:     copyRule,
		})
		if err != nil {
			return nil, fmt.Errorf("AI 文案生成失败: %w", err)
		}
		script = plan.Script
		scenes = plan.Scenes
		if dyTitle == "" {
			dyTitle = plan.DouyinTitle
		}
		if len(dyTags) == 0 {
			dyTags = plan.DouyinTags
		}
		if xhsTitle == "" {
			xhsTitle = plan.XHSTitle
		}
		if xhsBody == "" {
			xhsBody = plan.XHSBody
		}
		if len(xhsTags) == 0 {
			xhsTags = plan.XHSTags
		}
	}
	report("script", 15, "文案与分镜规划完成")

	// Stage 2: Audio (External file drop-in OR AI/Local TTS) + Auto Silence Trim + Subtitles (15–35%)
	var voicePath string
	var durationSec float64
	var cues []tts.SubtitleCue
	exactTiming := false

	if audioMode == "file" {
		extAudio := strings.TrimSpace(req.ExternalAudioPath)
		if extAudio == "" {
			return nil, errors.New("音频融合模式需要选择本地音频文件")
		}
		report("tts", 20, "正在分析导入音频…")
		voicePath = extAudio
		d, err := editor.ProbeDuration(ctx, mediaEnv.FFprobePath, extAudio)
		if err != nil || d <= 0 {
			return nil, fmt.Errorf("无法读取导入音频时长: %w", err)
		}
		durationSec = d
		if script != "" {
			cues = tts.AllocateCues(script, durationSec)
		}
	} else {
		report("tts", 20, "正在合成语音…")
		voice := req.Voice
		if voice == "" {
			voice = cfg.TTSVoice
		}
		rate := req.Rate
		if rate == "" {
			rate = cfg.TTSRate
		}
		ttsRes, err := tts.Synthesize(ctx, tts.SynthesizeOptions{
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
		if err != nil {
			return nil, err
		}
		voicePath = ttsRes.AudioPath
		durationSec = ttsRes.DurationSec
		cues = ttsRes.Cues
		exactTiming = ttsRes.ExactTiming
		if ttsRes.FallbackNote != "" {
			report("tts", 26, ttsRes.FallbackNote)
		}
	}

	// Real Auto-Editing: optional automatic dead-air silence trimming!
	if req.AutoTrimSilence && mediaEnv.FFprobeFound {
		report("tts", 28, "自动剪辑：检测并裁剪静音气口…")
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
			report("tts", 32, fmt.Sprintf("已自动剪去 %.1fs 静音气口（%d 处）", trimRes.SavedSec, trimRes.CutsCount))
		}
	}

	aspect := req.Aspect
	if aspect == "" {
		aspect = cfg.DefaultAspect
	}
	w, h := 1080, 1920
	if aspect == "16:9" {
		w, h = 1920, 1080
	}

	subFile := ""
	subPath := ""
	if req.SubtitleEnabled && len(cues) > 0 {
		font := req.SubtitleFont
		if font == "" {
			font = cfg.DefaultFont
		}
		style := tts.SubtitleStyle{
			FontName:     font,
			FontSize:     req.SubtitleSize,
			PrimaryColor: req.SubtitleColor,
			OutlineColor: "#000000",
			OutlineWidth: 4,
			SafeZone:     req.SubtitleSafeZone,
		}
		assText := tts.BuildASS(cues, style, w, h)
		subFile = "subtitles.ass"
		subPath = filepath.Join(workDir, subFile)
		if err := os.WriteFile(subPath, []byte(assText), 0o644); err != nil {
			return nil, err
		}
	}
	report("tts", 35, fmt.Sprintf("音频与字幕就绪 · 时长 %.1fs", durationSec))

	now := time.Now()
	outDir := buildOutputDir(st.DataDir(), firstNonEmpty(req.Topic, dyTitle), videoID, now)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	outPath := filepath.Join(outDir, "video.mp4")
	thumbPath := filepath.Join(outDir, "cover.jpg")
	encoderUsed := cfg.HWAccel
	if encoderUsed == "" || encoderUsed == "auto" {
		encoderUsed = mediaEnv.RecommendedEncoder
	}

	// Stage 3 & 4: Dispatch by selected template mode
	switch mode {
	case "web_anim":
		// Mode 2: Web Animation (Pixel / Minimal Line / Kinetic / LLM HTML) -> MP4
		report("stock", 42, "正在准备网页动画场景…")
		animW, animH := 720, 1280
		if aspect == "16:9" {
			animW, animH = 1280, 720
		}
		w, h = animW, animH
		htmlContent := strings.TrimSpace(req.CustomHTML)
		aiPageGen := req.AIPageGenerate || req.AnimStyle == "llm_custom"
		if htmlContent == "" && aiPageGen {
			report("stock", 46, "正在按音频时间轴与所选 Skill 生成定制页面…")
			client := resolveDefaultLLMClient(st, cfg)
			if client == nil {
				return nil, errors.New("页面生成内容已开启，请先在设置添加并启用一个 LLM 对话模型")
			}
			segCues := cues
			if len(segCues) == 0 && script != "" {
				segCues = tts.AllocateCues(script, durationSec)
			}
			timedSegs := make([]llm.TimedSegment, 0, len(segCues))
			for _, c := range segCues {
				timedSegs = append(timedSegs, llm.TimedSegment{StartSec: c.StartSec, EndSec: c.EndSec, Text: c.Text})
			}
			genHTML, err := client.GenerateWebAnimationHTML(ctx, firstNonEmpty(req.Topic, dyTitle), req.AnimStyle, script, req.SkillInstructions, timedSegs, animW, animH, durationSec)
			if err != nil {
				return nil, fmt.Errorf("AI 生成定制动画页面失败: %w", err)
			}
			htmlContent = genHTML
		}
		if htmlContent == "" {
			lines := tts.SplitIntoSentences(script)
			htmlContent = webrender.BuildPresetHTML(req.AnimStyle, firstNonEmpty(dyTitle, req.Topic), lines, animW, animH)
		}
		// Disable interactive auto-loop during deterministic frame stepping.
		htmlContent = strings.Replace(htmlContent, "<script>", "<script>window.__MANUAL_RENDER__=true;\n", 1)
		htmlPath := filepath.Join(workDir, "animation.html")
		if err := os.WriteFile(htmlPath, []byte(htmlContent), 0o644); err != nil {
			return nil, err
		}
		fps := req.AnimFPS
		if fps <= 0 {
			fps = 24
		}
		err := webrender.RenderAnimationVideo(ctx, webrender.AnimationVideoRequest{
			FFmpegPath:   mediaEnv.FFmpegPath,
			Encoder:      encoderUsed,
			WorkDir:      workDir,
			HTMLPath:     htmlPath,
			VoicePath:    voicePath,
			BGMPath:      req.BGMPath,
			BGMVolume:    req.BGMVolume,
			SubtitleFile: subFile,
			DurationSec:  durationSec,
			Width:        animW,
			Height:       animH,
			FPS:          fps,
			OutputPath:   outPath,
			ThumbPath:    thumbPath,
		}, func(pct float64, msg string) {
			report("render", 50+pct*45, msg)
		})
		if err != nil {
			return nil, err
		}

	case "static_audio":
		// Mode 4: Static / Random-Image Audio Video
		report("stock", 45, "正在准备静态背景画面…")
		imgPath := strings.TrimSpace(req.StaticImagePath)
		if imgPath == "" {
			if req.ImageModelID != "" {
				if mdl, mErr := st.GetMediaModel(req.ImageModelID); mErr == nil && mdl != nil {
					report("stock", 47, "正在调用 AI 生图模型「"+mdl.Name+"」…")
					execAgent := buildMediaExecutor(st, cfg, mdl.AgentLLMModelID)
					size := firstNonEmpty(req.ImageSize, mdl.DefaultSize)
					if aspect == "16:9" && req.ImageSize == "" {
						size = "1280x720"
					}
					if res, gErr := execAgent.Run(ctx, *mdl, mediaagent.TaskInput{
						Prompt: "Minimalist aesthetic background for " + req.Topic + ", clean atmospheric lighting, no text",
						Size:   size,
					}, filepath.Join(workDir, "ai_bg.png"), func(m string) { report("stock", 50, m) }); gErr == nil {
						imgPath = res.FilePath
					} else {
						return nil, fmt.Errorf("AI 生图模型「%s」失败: %w", mdl.Name, gErr)
					}
				}
			}
			if imgPath == "" {
				localDir := firstNonEmpty(req.LocalMaterialDir, cfg.LocalMaterialDir)
				sc := stock.NewClient()
				picked, err := sc.PickRandomImage(ctx, localDir, cfg.PexelsAPIKey, req.Topic, filepath.Join(st.DataDir(), "cache", "stock"), aspect != "16:9")
				if err != nil {
					if mdl, mErr := st.GetDefaultMediaModel("image"); mErr == nil && mdl != nil && strings.TrimSpace(mdl.APIKey) != "" {
						execAgent := buildMediaExecutor(st, cfg, mdl.AgentLLMModelID)
						if res, gErr := execAgent.Run(ctx, *mdl, mediaagent.TaskInput{
							Prompt: "Minimalist aesthetic background for " + req.Topic + ", clean atmospheric lighting, no text",
							Size:   firstNonEmpty(req.ImageSize, mdl.DefaultSize),
						}, filepath.Join(workDir, "ai_bg.png"), nil); gErr == nil {
							picked, err = res.FilePath, nil
						}
					} else if strings.TrimSpace(cfg.ImageGenAPIKey) != "" {
						ig := imagegen.NewClient(imagegen.Config{
							BaseURL: cfg.ImageGenBaseURL,
							APIKey:  cfg.ImageGenAPIKey,
							Model:   cfg.ImageGenModel,
							Size:    cfg.ImageGenSize,
						})
						picked, err = ig.Generate(ctx, "Minimalist aesthetic background for "+req.Topic+", clean atmospheric lighting, no text", cfg.ImageGenSize, filepath.Join(workDir, "ai_bg.png"))
					}
				}
				if err != nil {
					return nil, err
				}
				imgPath = picked
			}
		}
		if strings.EqualFold(strings.TrimSpace(req.EditEngine), "jianying") {
			report("render", 70, "正在导出可编辑剪映草稿…")
			persistedImg := imgPath
			if strings.HasPrefix(strings.ToLower(imgPath), strings.ToLower(workDir)) {
				dstImg := filepath.Join(outDir, "assets", filepath.Base(imgPath))
				_ = os.MkdirAll(filepath.Dir(dstImg), 0o755)
				if copyFile(imgPath, dstImg) == nil {
					persistedImg = dstImg
				}
			}
			jyRes, jErr := exportPipelineJianyingDraft(cfg, mediaEnv.FFprobePath, req, outDir, firstNonEmpty(req.Topic, "音频成片"), w, h,
				[]jianying.DraftMediaClip{{Path: persistedImg, IsImage: true, DurationSec: durationSec, Width: w, Height: h}},
				voicePath, durationSec, cues)
			if jErr != nil {
				return nil, fmt.Errorf("导出剪映草稿失败: %w", jErr)
			}
			encoderUsed = "jianying_draft"
			outPath = ""
			thumbPath = persistedImg
			subPath = jyRes.DraftPath
			finalMsg := fmt.Sprintf("剪映草稿已生成：%s（打开剪映即可精剪）", jyRes.DraftName)
			return finalizeJianyingRecord(st, outDir, workDir, videoID, taskID, mode, firstNonEmpty(req.Topic, "音频成片"), script, scenes, dyTitle, dyTags, xhsTitle, xhsBody, xhsTags, durationSec, w, h, aspect, thumbPath, jyRes.DraftPath, now, finalMsg, emit)
		}
		res, err := editor.RenderStaticAudioVideo(ctx, editor.StaticVideoRequest{
			FFmpegPath:   mediaEnv.FFmpegPath,
			FFprobePath:  mediaEnv.FFprobePath,
			Encoder:      encoderUsed,
			WorkDir:      workDir,
			ImagePath:    imgPath,
			VoicePath:    voicePath,
			BGMPath:      req.BGMPath,
			BGMVolume:    req.BGMVolume,
			SubtitleFile: subFile,
			Style:        req.StaticStyle,
			DurationSec:  durationSec,
			Width:        w,
			Height:       h,
			OutputPath:   outPath,
			ThumbPath:    thumbPath,
		}, func(pct float64, msg string) {
			report("render", 55+pct*40, msg)
		})
		if err != nil {
			return nil, err
		}
		encoderUsed = res.EncoderUsed

	default:
		// Mode 1: Semantic Stock/Local Mix OR AI Video Gen clips + xfade auto-edit
		var matItems []editor.MaterialItem
		var sceneWeights []float64

		if req.MaterialSource == "ai_video" {
			var mdl *store.MediaModel
			var mErr error
			if strings.TrimSpace(req.VideoModelID) != "" {
				mdl, mErr = st.GetMediaModel(req.VideoModelID)
			} else {
				mdl, mErr = st.GetDefaultMediaModel("video")
			}
			if mErr != nil || mdl == nil {
				return nil, errors.New("未找到可用的 AI 视频生成模型，请在设置添加")
			}
			execAgent := buildMediaExecutor(st, cfg, mdl.AgentLLMModelID)
			clipDur := req.VideoClipDurationSec
			if clipDur <= 0 {
				clipDur = mdl.DefaultDurationSec
			}
			if clipDur <= 0 {
				clipDur = 5
			}
			size := firstNonEmpty(req.ImageSize, mdl.DefaultSize)
			if aspect == "16:9" && req.ImageSize == "" {
				size = "1280x720"
			}
			prompts := make([]string, 0, 4)
			for i, sc := range scenes {
				if i >= 4 {
					break
				}
				p := strings.TrimSpace(strings.Join(sc.VisualKeywords, ", "))
				if p == "" {
					p = strings.TrimSpace(sc.Text)
				}
				if p != "" {
					prompts = append(prompts, p)
				}
			}
			if len(prompts) == 0 {
				prompts = []string{firstNonEmpty(req.Topic, script)}
			}
			for i, p := range prompts {
				report("stock", 40+float64(i)*20/float64(len(prompts)), fmt.Sprintf("AI 视频生成分镜 %d/%d（%s · %ds）…", i+1, len(prompts), mdl.Name, clipDur))
				outClip := filepath.Join(workDir, fmt.Sprintf("aivid_%02d.mp4", i+1))
				res, gErr := execAgent.Run(ctx, *mdl, mediaagent.TaskInput{
					Prompt:      p,
					Size:        size,
					DurationSec: clipDur,
				}, outClip, func(msg string) {
					report("stock", 42+float64(i)*18/float64(len(prompts)), fmt.Sprintf("[%d/%d] %s", i+1, len(prompts), msg))
				})
				if gErr != nil {
					return nil, fmt.Errorf("AI 视频分镜 %d 生成失败: %w", i+1, gErr)
				}
				d, _ := editor.ProbeDuration(ctx, mediaEnv.FFprobePath, res.FilePath)
				if d <= 0 {
					d = float64(clipDur)
				}
				matItems = append(matItems, editor.MaterialItem{LocalPath: res.FilePath, IsImage: false, Duration: d})
				sceneWeights = append(sceneWeights, d)
			}
		} else {
			report("stock", 40, "正在按分镜语义精准检索素材…")
			sceneQueries := make([]stock.SceneQuery, 0, len(scenes))
			var keywords []string
			for _, sc := range scenes {
				if len(sc.VisualKeywords) > 0 {
					keywords = append(keywords, sc.VisualKeywords...)
				}
				sceneQueries = append(sceneQueries, stock.SceneQuery{
					Keywords:    sc.VisualKeywords,
					DurationSec: sc.DurationHintSec,
				})
				sceneWeights = append(sceneWeights, sc.DurationHintSec)
			}
			if len(keywords) == 0 {
				keywords = []string{req.Topic}
			}

			pexelsKey := cfg.PexelsAPIKey
			pixabayKey := cfg.PixabayAPIKey
			localDir := firstNonEmpty(req.LocalMaterialDir, cfg.LocalMaterialDir)
			switch req.MaterialSource {
			case "local":
				pexelsKey = ""
				pixabayKey = ""
			case "stock":
				localDir = ""
			}

			stockClient := stock.NewClient()
			materials, err := stockClient.FetchMaterials(ctx, stock.SearchOptions{
				Keywords:         keywords,
				Scenes:           sceneQueries,
				Aspect:           aspect,
				PexelsAPIKey:     pexelsKey,
				PixabayAPIKey:    pixabayKey,
				LocalMaterialDir: localDir,
				CacheDir:         filepath.Join(st.DataDir(), "cache", "stock"),
				MaxItems:         12,
			})
			if err != nil {
				return nil, err
			}

			matItems = make([]editor.MaterialItem, 0, len(materials))
			for _, m := range materials {
				matItems = append(matItems, editor.MaterialItem{
					LocalPath: m.LocalPath,
					IsImage:   m.IsImage,
					Duration:  m.Duration,
				})
			}
		}

		var clips []editor.ClipSegment
		if len(sceneWeights) >= 2 && len(matItems) >= len(sceneWeights) {
			clips = editor.PlanClipsByScenes(durationSec, sceneWeights, matItems)
		} else {
			clips = editor.PlanClips(durationSec, matItems, 4.5)
		}
		report("stock", 60, fmt.Sprintf("素材准备完成：%d 段素材 · %d 个分镜", len(matItems), len(clips)))

		if strings.EqualFold(strings.TrimSpace(req.EditEngine), "jianying") {
			report("render", 70, "正在导出可编辑剪映草稿…")
			jyClips := make([]jianying.DraftMediaClip, 0, len(clips))
			assetsDir := filepath.Join(outDir, "assets")
			_ = os.MkdirAll(assetsDir, 0o755)
			for idx, cl := range clips {
				src := cl.MaterialPath
				if strings.HasPrefix(strings.ToLower(src), strings.ToLower(workDir)) {
					dst := filepath.Join(assetsDir, fmt.Sprintf("clip_%02d%s", idx+1, filepath.Ext(src)))
					if copyFile(src, dst) == nil {
						src = dst
					}
				}
				jyClips = append(jyClips, jianying.DraftMediaClip{
					Path:        src,
					IsImage:     cl.IsImage,
					DurationSec: cl.DurationSec,
					Width:       w,
					Height:      h,
				})
			}
			jyRes, jErr := exportPipelineJianyingDraft(cfg, mediaEnv.FFprobePath, req, outDir, firstNonEmpty(req.Topic, "混剪成片"), w, h, jyClips, voicePath, durationSec, cues)
			if jErr != nil {
				return nil, fmt.Errorf("导出剪映草稿失败: %w", jErr)
			}
			finalMsg := fmt.Sprintf("剪映草稿已生成：%s（打开剪映即可精剪）", jyRes.DraftName)
			return finalizeJianyingRecord(st, outDir, workDir, videoID, taskID, mode, firstNonEmpty(req.Topic, "混剪成片"), script, scenes, dyTitle, dyTags, xhsTitle, xhsBody, xhsTags, durationSec, w, h, aspect, "", jyRes.DraftPath, now, finalMsg, emit)
		}

		res, err := editor.RenderVideo(ctx, editor.RenderRequest{
			FFmpegPath:    mediaEnv.FFmpegPath,
			FFprobePath:   mediaEnv.FFprobePath,
			Encoder:       encoderUsed,
			WorkDir:       workDir,
			VoicePath:     voicePath,
			BGMPath:       req.BGMPath,
			BGMVolume:     req.BGMVolume,
			SubtitleFile:  subFile,
			Transition:    req.Transition,
			TransitionDur: 0.4,
			Clips:         clips,
			DurationSec:   durationSec,
			Width:         w,
			Height:        h,
			OutputPath:    outPath,
			ThumbPath:     thumbPath,
		}, func(pct float64, stage string) {
			report("render", 60+pct*35, stage)
		})
		if err != nil {
			return nil, err
		}
		encoderUsed = res.EncoderUsed
	}

	// Stage 5: Persist assets into dedicated per-video folder + metadata.json + DB record (95–100%)
	finalSubPath := ""
	if subPath != "" {
		destSub := filepath.Join(outDir, "subtitles.ass")
		if copyFile(subPath, destSub) == nil {
			finalSubPath = destSub
		} else {
			finalSubPath = subPath
		}
	}
	if voicePath != "" {
		ext := filepath.Ext(voicePath)
		if ext == "" {
			ext = ".mp3"
		}
		_ = copyFile(voicePath, filepath.Join(outDir, "voice"+ext))
	}

	createdAt := now.Format(time.RFC3339)
	meta := map[string]any{
		"id":           videoID,
		"topic":        firstNonEmpty(req.Topic, "音频成片"),
		"templateMode": mode,
		"script":       script,
		"scenes":       scenes,
		"douyinTitle":  firstNonEmpty(dyTitle, req.Topic),
		"douyinTags":   dyTags,
		"xhsTitle":     firstNonEmpty(xhsTitle, req.Topic),
		"xhsBody":      xhsBody,
		"xhsTags":      xhsTags,
		"durationSec":  durationSec,
		"width":        w,
		"height":       h,
		"aspect":       aspect,
		"encoderUsed":  encoderUsed,
		"createdAt":    createdAt,
	}
	if metaBytes, mErr := json.MarshalIndent(meta, "", "  "); mErr == nil {
		_ = os.WriteFile(filepath.Join(outDir, "metadata.json"), metaBytes, 0o644)
	}

	scenesJSON, _ := json.Marshal(scenes)
	dyTagsJSON, _ := json.Marshal(dyTags)
	xhsTagsJSON, _ := json.Marshal(xhsTags)

	rec := store.VideoRecord{
		ID:           videoID,
		Topic:        firstNonEmpty(req.Topic, "音频成片"),
		Script:       script,
		ScenesJSON:   string(scenesJSON),
		DouyinTitle:  firstNonEmpty(dyTitle, req.Topic),
		DouyinTags:   string(dyTagsJSON),
		XHSTitle:     firstNonEmpty(xhsTitle, req.Topic),
		XHSBody:      xhsBody,
		XHSTags:      string(xhsTagsJSON),
		VideoPath:    outPath,
		ThumbPath:    thumbPath,
		SubtitlePath: finalSubPath,
		DurationSec:  durationSec,
		Width:        w,
		Height:       h,
		Aspect:       aspect,
		Status:       "ready",
		CreatedAt:    createdAt,
	}
	if err := st.UpsertVideo(rec); err != nil {
		return nil, err
	}
	_ = os.RemoveAll(workDir)
	if emit != nil {
		emit(ProgressEvent{
			TaskID:  taskID,
			Stage:   "done",
			Percent: 100,
			Message: fmt.Sprintf("成片完成（%s）", encoderUsed),
			Status:  "success",
			VideoID: videoID,
		})
	}
	return &rec, nil
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func sanitizeFolderSlug(topic string, maxRunes int) string {
	var b strings.Builder
	lastUnderscore := false
	for _, r := range strings.TrimSpace(topic) {
		switch r {
		case '\\', '/', ':', '*', '?', '"', '<', '>', '|', '\r', '\n', '\t':
			continue
		case ' ':
			if !lastUnderscore && b.Len() > 0 {
				b.WriteByte('_')
				lastUnderscore = true
			}
		default:
			b.WriteRune(r)
			lastUnderscore = false
		}
	}
	s := strings.Trim(b.String(), " ._")
	runes := []rune(s)
	if maxRunes > 0 && len(runes) > maxRunes {
		s = strings.Trim(string(runes[:maxRunes]), " ._")
	}
	if s == "" {
		return "video"
	}
	return s
}

func buildOutputDir(dataDir, topic, videoID string, now time.Time) string {
	slug := sanitizeFolderSlug(topic, 24)
	shortID := strings.TrimPrefix(videoID, "vid-")
	if len(shortID) > 8 {
		shortID = shortID[:8]
	}
	if shortID == "" {
		shortID = uuid.NewString()[:8]
	}
	folderName := fmt.Sprintf("%s_%s_%s", now.Format("20060102_150405"), slug, shortID)
	return filepath.Join(dataDir, "outputs", folderName)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func resolveDefaultLLMClient(st *store.Store, cfg store.AppSettings) *llm.Client {
	if st != nil {
		if m, err := st.GetDefaultLLMModel(); err == nil && m != nil && strings.TrimSpace(m.BaseURL) != "" {
			return llm.NewClient(llm.Config{BaseURL: m.BaseURL, APIKey: m.APIKey, Model: m.Model})
		}
	}
	if strings.TrimSpace(cfg.LLMBaseURL) != "" {
		return llm.NewClient(llm.Config{BaseURL: cfg.LLMBaseURL, APIKey: cfg.LLMAPIKey, Model: cfg.LLMModel})
	}
	return nil
}

func buildMediaExecutor(st *store.Store, cfg store.AppSettings, agentLLMModelID string) *mediaagent.Executor {
	var lc *llm.Client
	if st != nil {
		if id := strings.TrimSpace(agentLLMModelID); id != "" {
			if m, err := st.GetLLMModel(id); err == nil && m != nil && strings.TrimSpace(m.BaseURL) != "" {
				lc = llm.NewClient(llm.Config{BaseURL: m.BaseURL, APIKey: m.APIKey, Model: m.Model})
			}
		}
		if lc == nil {
			if m, err := st.GetDefaultLLMModel(); err == nil && m != nil && strings.TrimSpace(m.BaseURL) != "" {
				lc = llm.NewClient(llm.Config{BaseURL: m.BaseURL, APIKey: m.APIKey, Model: m.Model})
			}
		}
	}
	if lc == nil && strings.TrimSpace(cfg.LLMBaseURL) != "" {
		lc = llm.NewClient(llm.Config{
			BaseURL: cfg.LLMBaseURL,
			APIKey:  cfg.LLMAPIKey,
			Model:   cfg.LLMModel,
		})
	}
	return mediaagent.NewExecutor(lc, nil)
}

func exportPipelineJianyingDraft(cfg store.AppSettings, ffprobePath string, req GenerateRequest, outDir, topic string, w, h int, clips []jianying.DraftMediaClip, voicePath string, durationSec float64, cues []tts.SubtitleCue) (*jianying.ExportDraftResult, error) {
	var voiceTrack *jianying.DraftAudioTrack
	if strings.TrimSpace(voicePath) != "" {
		persistedVoice := voicePath
		ext := filepath.Ext(voicePath)
		if ext == "" {
			ext = ".mp3"
		}
		dst := filepath.Join(outDir, "voice"+ext)
		if copyFile(voicePath, dst) == nil {
			persistedVoice = dst
		}
		voiceTrack = &jianying.DraftAudioTrack{
			Path:        persistedVoice,
			DurationSec: durationSec,
			Volume:      1.0,
			Name:        "AI配音",
		}
	}
	var bgmTrack *jianying.DraftAudioTrack
	if strings.TrimSpace(req.BGMPath) != "" {
		vol := req.BGMVolume
		if vol <= 0 {
			vol = 0.2
		}
		bgmTrack = &jianying.DraftAudioTrack{
			Path:   req.BGMPath,
			Volume: vol,
			Name:   filepath.Base(req.BGMPath),
		}
	}
	subs := make([]jianying.DraftSubtitleLine, 0, len(cues))
	if req.SubtitleEnabled {
		for _, c := range cues {
			subs = append(subs, jianying.DraftSubtitleLine{
				Text:     c.Text,
				StartSec: c.StartSec,
				EndSec:   c.EndSec,
			})
		}
	}
	draftName := fmt.Sprintf("MochiClip_%s_%s", sanitizeFolderSlug(topic, 16), time.Now().Format("0102_150405"))
	return jianying.ExportDraft(jianying.ExportDraftRequest{
		RootDir:     cfg.JianyingDraftDir,
		DraftName:   draftName,
		Width:       w,
		Height:      h,
		FPS:         30,
		Overwrite:   true,
		VideoClips:  clips,
		VoiceAudio:  voiceTrack,
		BGMAudio:    bgmTrack,
		Subtitles:   subs,
		FFprobePath: ffprobePath,
	})
}

func finalizeJianyingRecord(
	st *store.Store,
	outDir, workDir, videoID, taskID, mode, topic, script string,
	scenes []llm.ScenePlan,
	dyTitle string, dyTags []string,
	xhsTitle, xhsBody string, xhsTags []string,
	durationSec float64, w, h int, aspect, thumbPath, draftPath string,
	now time.Time, msg string,
	emit func(ProgressEvent),
) (*store.VideoRecord, error) {
	createdAt := now.Format(time.RFC3339)
	meta := map[string]any{
		"id":           videoID,
		"topic":        topic,
		"templateMode": mode,
		"editEngine":   "jianying",
		"draftPath":    draftPath,
		"script":       script,
		"durationSec":  durationSec,
		"createdAt":    createdAt,
	}
	if b, err := json.MarshalIndent(meta, "", "  "); err == nil {
		_ = os.WriteFile(filepath.Join(outDir, "metadata.json"), b, 0o644)
	}
	scenesJSON, _ := json.Marshal(scenes)
	dyTagsJSON, _ := json.Marshal(dyTags)
	xhsTagsJSON, _ := json.Marshal(xhsTags)
	rec := store.VideoRecord{
		ID:           videoID,
		Topic:        topic + " [剪映草稿]",
		Script:       script,
		ScenesJSON:   string(scenesJSON),
		DouyinTitle:  firstNonEmpty(dyTitle, topic),
		DouyinTags:   string(dyTagsJSON),
		XHSTitle:     firstNonEmpty(xhsTitle, topic),
		XHSBody:      xhsBody,
		XHSTags:      string(xhsTagsJSON),
		VideoPath:    "",
		ThumbPath:    thumbPath,
		SubtitlePath: draftPath,
		DurationSec:  durationSec,
		Width:        w,
		Height:       h,
		Aspect:       aspect,
		Status:       "jianying_draft",
		CreatedAt:    createdAt,
	}
	if st != nil {
		_ = st.UpsertVideo(rec)
	}
	_ = os.RemoveAll(workDir)
	if emit != nil {
		emit(ProgressEvent{
			TaskID:  taskID,
			Stage:   "done",
			Percent: 100,
			Message: msg,
			Status:  "success",
			VideoID: videoID,
		})
	}
	return &rec, nil
}
