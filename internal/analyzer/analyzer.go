package analyzer

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"mochiclip/internal/llm"
	"mochiclip/internal/procutil"
)

type PhysicalTelemetry struct {
	DurationSec   float64   `json:"durationSec"`
	Width         int       `json:"width"`
	Height        int       `json:"height"`
	FPS           float64   `json:"fps"`
	Aspect        string    `json:"aspect"`
	HasAudio      bool      `json:"hasAudio"`
	ShotCount     int       `json:"shotCount"`
	AvgShotSec    float64   `json:"avgShotSec"`
	First3sCuts   int       `json:"first3sCuts"`
	CutTimestamps []float64 `json:"cutTimestamps"`
	MeanVolumeDB  float64   `json:"meanVolumeDB"`
	SilenceRatio  float64   `json:"silenceRatio"`
	PacingLabel   string    `json:"pacingLabel"`
}

type KeyframeItem struct {
	Index     int     `json:"index"`
	TimeSec   float64 `json:"timeSec"`
	ImagePath string  `json:"imagePath"`
	ImageURL  string  `json:"imageURL"`
}

type AnalyzeVideoRequest struct {
	VideoPath        string `json:"videoPath"`
	EnableRemake     bool   `json:"enableRemake"`
	RemakeTopic      string `json:"remakeTopic"`
	ManualTranscript string `json:"manualTranscript"`
	EnableASR        bool   `json:"enableASR"`
	ASRBaseURL       string `json:"asrBaseURL"`
	ASRAPIKey        string `json:"asrAPIKey"`
	ASRModel         string `json:"asrModel"`
	MaxFrames        int    `json:"maxFrames"`
	TransferMode     string `json:"transferMode"` // frames | video
}

type BreakdownShot struct {
	Index        int     `json:"index"`
	StartSec     float64 `json:"startSec"`
	EndSec       float64 `json:"endSec"`
	DurationSec  float64 `json:"durationSec"`
	BeatRole     string  `json:"beatRole"`
	VisualDesc   string  `json:"visualDesc"`
	Narration    string  `json:"narration"`
	OnScreenText string  `json:"onScreenText"`
	CameraMotion string  `json:"cameraMotion"`
	AudioCue     string  `json:"audioCue"`
}

type VideoBreakdownReport struct {
	Title               string          `json:"title"`
	Transcript          string          `json:"transcript"`
	Hook3sAnalysis      string          `json:"hook3sAnalysis"`
	NarrativeFormula    string          `json:"narrativeFormula"`
	ContentHighlights   []string        `json:"contentHighlights"`
	VisualStyleTraits   []string        `json:"visualStyleTraits"`
	EditingPacingTraits []string        `json:"editingPacingTraits"`
	BgmMood             string          `json:"bgmMood"`
	ViralReasons        []string        `json:"viralReasons"`
	EmotionCurve        string          `json:"emotionCurve"`
	Shots               []BreakdownShot `json:"shots"`
}

type CloneSourceDNA struct {
	HookFormula        string  `json:"hookFormula"`
	NarrativeStructure string  `json:"narrativeStructure"`
	AvgShotSec         float64 `json:"avgShotSec"`
	PacingStyle        string  `json:"pacingStyle"`
	VisualStyle        string  `json:"visualStyle"`
	BgmMood            string  `json:"bgmMood"`
	RecommendedMode    string  `json:"recommendedMode"`
	RecommendedSkillID string  `json:"recommendedSkillID"`
}

type CloneAsset struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Prompt string `json:"prompt"`
}

type CloneShot struct {
	Index              int      `json:"index"`
	StartSec           float64  `json:"startSec"`
	EndSec             float64  `json:"endSec"`
	DurationSec        float64  `json:"durationSec"`
	BeatRole           string   `json:"beatRole"`
	Narration          string   `json:"narration"`
	OnScreenText       string   `json:"onScreenText"`
	CameraMotion       string   `json:"cameraMotion"`
	KeyframePrompt     string   `json:"keyframePrompt"`
	VideoPrompt        string   `json:"videoPrompt"`
	VisualKeywords     []string `json:"visualKeywords"`
	ContinuityFromPrev bool     `json:"continuityFromPrev"`
	AudioCue           string   `json:"audioCue"`
}

type CloneRemake struct {
	Topic             string       `json:"topic"`
	Aspect            string       `json:"aspect"`
	TargetDurationSec int          `json:"targetDurationSec"`
	DouyinTitle       string       `json:"douyinTitle"`
	DouyinTags        []string     `json:"douyinTags"`
	XHSTitle          string       `json:"xhsTitle"`
	XHSTags           []string     `json:"xhsTags"`
	FullScript        string       `json:"fullScript"`
	StyleBible        string       `json:"styleBible"`
	Assets            []CloneAsset `json:"assets"`
	Shots             []CloneShot  `json:"shots"`
}

type VideoCloneBlueprint struct {
	SchemaVersion string         `json:"schemaVersion"`
	SourceDNA     CloneSourceDNA `json:"sourceDNA"`
	Remake        CloneRemake    `json:"remake"`
}

type VideoAnalysisResult struct {
	ID               string               `json:"id"`
	SourcePath       string               `json:"sourcePath"`
	FileName         string               `json:"fileName"`
	CreatedAt        string               `json:"createdAt"`
	Telemetry        PhysicalTelemetry    `json:"telemetry"`
	Keyframes        []KeyframeItem       `json:"keyframes"`
	TranscriptSource string               `json:"transcriptSource"`
	VisionMode       string               `json:"visionMode"`      // base64_frames | text_fallback | no_frames
	FramesSentCount  int                  `json:"framesSentCount"`
	Base64TotalKB    int                  `json:"base64TotalKB"`
	Breakdown        VideoBreakdownReport `json:"breakdown"`
	RemakeEnabled    bool                 `json:"remakeEnabled"`
	RemakeTopic      string               `json:"remakeTopic"`
	CloneBlueprint   *VideoCloneBlueprint `json:"cloneBlueprint,omitempty"`
	CloneJSON        string               `json:"cloneJSON"`
	Warnings         []string             `json:"warnings"`
}

var (
	ptsTimeRe       = regexp.MustCompile(`pts_time:([0-9]+(?:\.[0-9]+)?)`)
	meanVolRe       = regexp.MustCompile(`mean_volume:\s*(-?[0-9]+(?:\.[0-9]+)?)\s*dB`)
	silenceDurRe    = regexp.MustCompile(`silence_duration:\s*([0-9]+(?:\.[0-9]+)?)`)
)

func parseFraction(raw string) float64 {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "0/0" {
		return 0
	}
	if num, den, ok := strings.Cut(raw, "/"); ok {
		a, err1 := strconv.ParseFloat(num, 64)
		b, err2 := strconv.ParseFloat(den, 64)
		if err1 == nil && err2 == nil && b > 0 {
			return a / b
		}
		return 0
	}
	v, _ := strconv.ParseFloat(raw, 64)
	return v
}

func ParseFFprobeJSON(raw []byte) (PhysicalTelemetry, error) {
	var parsed struct {
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
		Streams []struct {
			CodecType    string `json:"codec_type"`
			Width        int    `json:"width"`
			Height       int    `json:"height"`
			AvgFrameRate string `json:"avg_frame_rate"`
			RFrameRate   string `json:"r_frame_rate"`
			Duration     string `json:"duration"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return PhysicalTelemetry{}, err
	}
	var tel PhysicalTelemetry
	tel.DurationSec, _ = strconv.ParseFloat(strings.TrimSpace(parsed.Format.Duration), 64)
	for _, st := range parsed.Streams {
		switch st.CodecType {
		case "video":
			if tel.Width == 0 && st.Width > 0 {
				tel.Width = st.Width
				tel.Height = st.Height
				fps := parseFraction(st.AvgFrameRate)
				if fps <= 0 {
					fps = parseFraction(st.RFrameRate)
				}
				tel.FPS = math.Round(fps*100) / 100
				if tel.DurationSec <= 0 {
					tel.DurationSec, _ = strconv.ParseFloat(strings.TrimSpace(st.Duration), 64)
				}
			}
		case "audio":
			tel.HasAudio = true
		}
	}
	if tel.Width > 0 && tel.Height > 0 {
		if tel.Height > tel.Width {
			tel.Aspect = "9:16"
		} else if tel.Width > tel.Height {
			tel.Aspect = "16:9"
		} else {
			tel.Aspect = "1:1"
		}
	} else {
		tel.Aspect = "9:16"
	}
	tel.DurationSec = math.Round(tel.DurationSec*100) / 100
	return tel, nil
}

func ParseSceneCuts(stderr string, durationSec float64) (cuts []float64, first3s int, shotCount int, avgShot float64) {
	seen := make([]float64, 0)
	for _, m := range ptsTimeRe.FindAllStringSubmatch(stderr, -1) {
		v, err := strconv.ParseFloat(m[1], 64)
		if err != nil || v <= 0.15 {
			continue
		}
		if durationSec > 0 && v >= durationSec-0.1 {
			continue
		}
		if len(seen) > 0 && v-seen[len(seen)-1] < 0.35 {
			continue
		}
		seen = append(seen, math.Round(v*100)/100)
	}
	cuts = seen
	for _, ts := range cuts {
		if ts <= 3.0 {
			first3s++
		}
	}
	shotCount = len(cuts) + 1
	if durationSec > 0 {
		avgShot = math.Round((durationSec/float64(shotCount))*100) / 100
	}
	return cuts, first3s, shotCount, avgShot
}

func ParseVolumeAndSilence(stderr string, durationSec float64) (meanDB float64, silenceRatio float64) {
	if m := meanVolRe.FindStringSubmatch(stderr); len(m) > 1 {
		meanDB, _ = strconv.ParseFloat(m[1], 64)
		meanDB = math.Round(meanDB*10) / 10
	}
	totalSilence := 0.0
	for _, m := range silenceDurRe.FindAllStringSubmatch(stderr, -1) {
		v, err := strconv.ParseFloat(m[1], 64)
		if err == nil && v > 0 {
			totalSilence += v
		}
	}
	if durationSec > 0 {
		silenceRatio = math.Min(1, totalSilence/durationSec)
		silenceRatio = math.Round(silenceRatio*1000) / 1000
	}
	return meanDB, silenceRatio
}

func classifyPacing(avgShot float64) string {
	switch {
	case avgShot <= 0:
		return "未知"
	case avgShot < 1.8:
		return "极快卡点"
	case avgShot < 3.2:
		return "快节奏爆款"
	case avgShot < 5.5:
		return "中速叙事"
	default:
		return "慢节奏沉浸"
	}
}

func ProbeVideoTelemetry(ctx context.Context, ffmpegPath, ffprobePath, videoPath string) (PhysicalTelemetry, []string, error) {
	var warnings []string
	probeBin := ffprobePath
	if probeBin == "" {
		probeBin = "ffprobe"
	}
	ffBin := ffmpegPath
	if ffBin == "" {
		ffBin = "ffmpeg"
	}
	probeCmd := exec.CommandContext(ctx, probeBin,
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		videoPath,
	)
	procutil.HideWindow(probeCmd)
	probeOut, err := probeCmd.Output()
	if err != nil {
		return PhysicalTelemetry{}, nil, fmt.Errorf("ffprobe 解析失败: %w", err)
	}
	tel, err := ParseFFprobeJSON(probeOut)
	if err != nil {
		return PhysicalTelemetry{}, nil, fmt.Errorf("解析 ffprobe JSON 失败: %w", err)
	}

	// Scene cut detection (best-effort)
	var sceneErr bytes.Buffer
	sceneCmd := exec.CommandContext(ctx, ffBin,
		"-hide_banner", "-nostats",
		"-i", videoPath,
		"-vf", `select=gt(scene\,0.32),showinfo`,
		"-f", "null", "-",
	)
	procutil.HideWindow(sceneCmd)
	sceneCmd.Stderr = &sceneErr
	if err := sceneCmd.Run(); err != nil {
		warnings = append(warnings, "切镜检测未能完成，已按整段视频分析")
	}
	tel.CutTimestamps, tel.First3sCuts, tel.ShotCount, tel.AvgShotSec = ParseSceneCuts(sceneErr.String(), tel.DurationSec)
	tel.PacingLabel = classifyPacing(tel.AvgShotSec)

	// Volume + silence detection (best-effort when audio stream exists)
	if tel.HasAudio {
		var audioErr bytes.Buffer
		audioCmd := exec.CommandContext(ctx, ffBin,
			"-hide_banner", "-nostats",
			"-i", videoPath,
			"-af", "volumedetect,silencedetect=noise=-35dB:d=0.45",
			"-f", "null", "-",
		)
		procutil.HideWindow(audioCmd)
		audioCmd.Stderr = &audioErr
		if err := audioCmd.Run(); err == nil {
			tel.MeanVolumeDB, tel.SilenceRatio = ParseVolumeAndSilence(audioErr.String(), tel.DurationSec)
		} else {
			warnings = append(warnings, "音频响度检测跳过")
		}
	}
	return tel, warnings, nil
}

func SelectSampleTimestamps(durationSec float64, cuts []float64, maxFrames int) []float64 {
	if maxFrames < 4 {
		maxFrames = 4
	}
	if maxFrames > 12 {
		maxFrames = 12
	}
	if durationSec <= 0.2 {
		return []float64{0}
	}
	var candidates []float64
	// Always capture opening hook frames.
	for _, t := range []float64{0.3, 1.8} {
		if t < durationSec-0.1 {
			candidates = append(candidates, t)
		}
	}
	// Evenly distributed timeline anchors.
	for i := 0; i < maxFrames; i++ {
		t := durationSec * (float64(i) + 0.5) / float64(maxFrames)
		candidates = append(candidates, t)
	}
	// Cut-aligned frames slightly after transitions.
	for _, c := range cuts {
		t := c + 0.25
		if t < durationSec-0.1 {
			candidates = append(candidates, t)
		}
	}
	sort.Float64s(candidates)
	// Deduplicate keeping well-spaced frames.
	minGap := math.Max(0.4, durationSec/float64(maxFrames*2))
	var dedup []float64
	for _, t := range candidates {
		t = math.Round(t*100) / 100
		if len(dedup) == 0 || t-dedup[len(dedup)-1] >= minGap {
			dedup = append(dedup, t)
		}
	}
	if len(dedup) <= maxFrames {
		return dedup
	}
	// Downsample uniformly while preserving first and last.
	out := make([]float64, 0, maxFrames)
	for i := 0; i < maxFrames; i++ {
		idx := int(math.Round(float64(i) * float64(len(dedup)-1) / float64(maxFrames-1)))
		if idx >= len(dedup) {
			idx = len(dedup) - 1
		}
		out = append(out, dedup[idx])
	}
	return out
}

func ExtractKeyframes(ctx context.Context, ffmpegPath, videoPath, outDir string, durationSec float64, cuts []float64, maxFrames int) ([]KeyframeItem, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	ffBin := ffmpegPath
	if ffBin == "" {
		ffBin = "ffmpeg"
	}
	times := SelectSampleTimestamps(durationSec, cuts, maxFrames)
	items := make([]KeyframeItem, 0, len(times))
	for i, ts := range times {
		fp := filepath.Join(outDir, fmt.Sprintf("frame_%02d.jpg", i+1))
		cmd := exec.CommandContext(ctx, ffBin,
			"-y", "-hide_banner", "-loglevel", "error",
			"-ss", fmt.Sprintf("%.2f", ts),
			"-i", videoPath,
			"-frames:v", "1",
			"-vf", "scale=480:-2",
			"-q:v", "5",
			fp,
		)
		procutil.HideWindow(cmd)
		if err := cmd.Run(); err != nil {
			continue
		}
		if st, statErr := os.Stat(fp); statErr == nil && st.Size() > 100 {
			items = append(items, KeyframeItem{
				Index:     len(items) + 1,
				TimeSec:   ts,
				ImagePath: fp,
			})
		}
	}
	return items, nil
}

func EncodeFramesAsDataURLs(frames []KeyframeItem) []string {
	out := make([]string, 0, len(frames))
	for _, f := range frames {
		raw, err := os.ReadFile(f.ImagePath)
		if err != nil || len(raw) == 0 {
			continue
		}
		out = append(out, "data:image/jpeg;base64,"+base64.StdEncoding.EncodeToString(raw))
	}
	return out
}

func TranscribeAudioOptional(ctx context.Context, ffmpegPath, videoPath, outDir, baseURL, apiKey, model string) (string, error) {
	base := llm.NormalizeBaseURL(baseURL)
	if base == "" {
		return "", errors.New("未配置 ASR 接口地址")
	}
	if strings.TrimSpace(model) == "" {
		model = "whisper-1"
	}
	ffBin := ffmpegPath
	if ffBin == "" {
		ffBin = "ffmpeg"
	}
	audioPath := filepath.Join(outDir, "audio_16k.mp3")
	extract := exec.CommandContext(ctx, ffBin,
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", videoPath,
		"-vn", "-ac", "1", "-ar", "16000", "-b:a", "48k",
		audioPath,
	)
	procutil.HideWindow(extract)
	if err := extract.Run(); err != nil {
		return "", fmt.Errorf("提取音频失败: %w", err)
	}
	f, err := os.Open(audioPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", "audio.mp3")
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(fw, f); err != nil {
		return "", err
	}
	_ = mw.WriteField("model", model)
	_ = mw.WriteField("response_format", "json")
	if err := mw.Close(); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/audio/transcriptions", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if strings.TrimSpace(apiKey) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiKey))
	}
	cli := &http.Client{Timeout: 90 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		return "", fmt.Errorf("ASR 请求失败: %w", err)
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("ASR HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	var parsed struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", err
	}
	return strings.TrimSpace(parsed.Text), nil
}

type rawAnalysisOutput struct {
	Breakdown      VideoBreakdownReport `json:"breakdown"`
	CloneBlueprint *VideoCloneBlueprint `json:"cloneBlueprint,omitempty"`
}

func ParseAnalysisJSON(raw string, enableRemake bool) (*rawAnalysisOutput, error) {
	cleaned := strings.TrimSpace(raw)
	if idx := strings.Index(cleaned, "{"); idx >= 0 {
		cleaned = cleaned[idx:]
	}
	if idx := strings.LastIndex(cleaned, "}"); idx >= 0 {
		cleaned = cleaned[:idx+1]
	}
	var out rawAnalysisOutput
	if err := json.Unmarshal([]byte(cleaned), &out); err != nil {
		return nil, fmt.Errorf("解析视频拆解 JSON 失败: %w", err)
	}
	if out.Breakdown.ContentHighlights == nil {
		out.Breakdown.ContentHighlights = []string{}
	}
	if out.Breakdown.VisualStyleTraits == nil {
		out.Breakdown.VisualStyleTraits = []string{}
	}
	if out.Breakdown.EditingPacingTraits == nil {
		out.Breakdown.EditingPacingTraits = []string{}
	}
	if out.Breakdown.ViralReasons == nil {
		out.Breakdown.ViralReasons = []string{}
	}
	if out.Breakdown.Shots == nil {
		out.Breakdown.Shots = []BreakdownShot{}
	}
	if enableRemake && out.CloneBlueprint != nil {
		if out.CloneBlueprint.SchemaVersion == "" {
			out.CloneBlueprint.SchemaVersion = "mochi-clone/1.0"
		}
		if out.CloneBlueprint.Remake.Assets == nil {
			out.CloneBlueprint.Remake.Assets = []CloneAsset{}
		}
		if out.CloneBlueprint.Remake.Shots == nil {
			out.CloneBlueprint.Remake.Shots = []CloneShot{}
		}
		for i := range out.CloneBlueprint.Remake.Shots {
			if out.CloneBlueprint.Remake.Shots[i].Index <= 0 {
				out.CloneBlueprint.Remake.Shots[i].Index = i + 1
			}
			if out.CloneBlueprint.Remake.Shots[i].VisualKeywords == nil {
				out.CloneBlueprint.Remake.Shots[i].VisualKeywords = []string{}
			}
		}
	}
	return &out, nil
}

func buildAnalysisSystemPrompt(enableRemake bool) string {
	base := `你是顶级短视频爆款拆解与复刻总监（融合 ViralForge DNA 拆解、Riffsheet 逐镜留存向量与 Beatra Remake 方法论）。
你会收到视频的 FFmpeg 实测物理参数（时长、画幅、切镜时间戳、ASL 平均镜长、前3秒切镜数、音量响度/静音率）、可选口播转写文本、以及多张按时间轴采样的关键抽帧图。

任务：
1. 完整拆解视频爆款结构：识别花字/口播文案、黄金3秒钩子策略、叙事公式、内容亮点、视觉画风特征、剪辑节奏特征、BGM氛围、爆款传播原因、情绪曲线以及逐镜拆解时间表（beatRole 取 hook|setup|value|twist|cta）。
`
	if enableRemake {
		base += `2. 同时生成可直接导入创作台/AI视频模式的结构化复刻蓝图 cloneBlueprint（schemaVersion 固定 "mochi-clone/1.0"）：
   - sourceDNA 提取原片可复用基因（推荐 recommendedMode 取 ai_video | stock_mix | web_anim）。
   - remake 若用户给了新主题则按原片节奏和情绪曲线改写为新主题；未给新主题则保留原结构生成可直接拍摄/AI生成的原创复刻版（不要照抄原片品牌词）。
   - remake.shots 每镜提供 narration、onScreenText、cameraMotion、keyframePrompt（英文画面构图提示词）、videoPrompt（英文动态视频提示词）、visualKeywords（2-3个英文检索词供混剪）、continuityFromPrev（若需衔接上镜尾帧置 true）。
`
	}
	schema := `{
  "breakdown": {
    "title": "视频主题概括",
    "transcript": "完整口播/字幕文案（若未提供ASR请结合画面花字整理）",
    "hook3sAnalysis": "黄金3秒钩子拆解",
    "narrativeFormula": "叙事公式，如：反常识钩子 -> 3点证据 -> 情绪反转 -> 收藏CTA",
    "contentHighlights": ["核心亮点1", "核心亮点2"],
    "visualStyleTraits": ["视觉风格特征1", "视觉风格特征2"],
    "editingPacingTraits": ["剪辑节奏特征1", "剪辑节奏特征2"],
    "bgmMood": "配乐情绪与BPM建议",
    "viralReasons": ["爆款原因1", "爆款原因2", "爆款原因3"],
    "emotionCurve": "情绪曲线走向说明",
    "shots": [
      {
        "index": 1, "startSec": 0.0, "endSec": 3.0, "durationSec": 3.0,
        "beatRole": "hook", "visualDesc": "...", "narration": "...",
        "onScreenText": "...", "cameraMotion": "...", "audioCue": "..."
      }
    ]
  }`
	if enableRemake {
		schema += `,
  "cloneBlueprint": {
    "schemaVersion": "mochi-clone/1.0",
    "sourceDNA": {
      "hookFormula": "...", "narrativeStructure": "...",
      "avgShotSec": 2.5, "pacingStyle": "...", "visualStyle": "...",
      "bgmMood": "...", "recommendedMode": "ai_video", "recommendedSkillID": "frame-atlas-102"
    },
    "remake": {
      "topic": "...", "aspect": "9:16", "targetDurationSec": 20,
      "douyinTitle": "...", "douyinTags": ["标签1", "标签2"],
      "xhsTitle": "...", "xhsTags": ["标签1", "标签2"],
      "fullScript": "...", "styleBible": "英文全局画风锁描述",
      "assets": [{"id": "asset-1", "name": "主角", "kind": "character", "prompt": "English consistency prompt"}],
      "shots": [
        {
          "index": 1, "startSec": 0.0, "endSec": 3.0, "durationSec": 3.0,
          "beatRole": "hook", "narration": "...", "onScreenText": "...",
          "cameraMotion": "...", "keyframePrompt": "English frame prompt",
          "videoPrompt": "English motion prompt", "visualKeywords": ["keyword1", "keyword2"],
          "continuityFromPrev": false, "audioCue": "..."
        }
      ]
    }
  }`
	}
	schema += "\n}"
	return base + "\n仅输出严格 JSON（不要 markdown 代码块，不要多余解释）：\n" + schema
}

func RunAnalysis(ctx context.Context, llmClient *llm.Client, ffmpegPath, ffprobePath, workRoot string, req AnalyzeVideoRequest) (*VideoAnalysisResult, error) {
	if llmClient == nil {
		return nil, errors.New("未配置可用 LLM 模型，请先在设置中添加")
	}
	videoPath := strings.TrimSpace(req.VideoPath)
	if videoPath == "" {
		return nil, errors.New("请先选择需要解析的本地视频文件")
	}
	if st, err := os.Stat(videoPath); err != nil || st.IsDir() {
		return nil, fmt.Errorf("视频文件不存在或无法读取: %s", videoPath)
	}
	maxFrames := req.MaxFrames
	if maxFrames <= 0 {
		maxFrames = 8
	}
	if maxFrames < 4 {
		maxFrames = 4
	}
	if maxFrames > 12 {
		maxFrames = 12
	}

	analysisID := "ana-" + uuid.NewString()[:8]
	outDir := filepath.Join(workRoot, analysisID)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	tel, warnings, err := ProbeVideoTelemetry(ctx, ffmpegPath, ffprobePath, videoPath)
	if err != nil {
		return nil, err
	}
	frames, err := ExtractKeyframes(ctx, ffmpegPath, videoPath, outDir, tel.DurationSec, tel.CutTimestamps, maxFrames)
	if err != nil {
		warnings = append(warnings, "抽帧失败："+err.Error())
	}

	transcript := strings.TrimSpace(req.ManualTranscript)
	transcriptSource := "vision_ocr"
	if transcript != "" {
		transcriptSource = "manual"
	} else if req.EnableASR && tel.HasAudio {
		if txt, asrErr := TranscribeAudioOptional(ctx, ffmpegPath, videoPath, outDir, req.ASRBaseURL, req.ASRAPIKey, req.ASRModel); asrErr == nil && txt != "" {
			transcript = txt
			transcriptSource = "asr"
		} else if asrErr != nil {
			warnings = append(warnings, "ASR 转写未成功（已降级为视觉花字与节奏解析）："+asrErr.Error())
		}
	}

	var ub strings.Builder
	fmt.Fprintf(&ub, "文件名：%s\n", filepath.Base(videoPath))
	fmt.Fprintf(&ub, "物理参数：时长 %.2fs，分辨率 %dx%d（%s），FPS %.1f，有音轨=%v\n",
		tel.DurationSec, tel.Width, tel.Height, tel.Aspect, tel.FPS, tel.HasAudio)
	fmt.Fprintf(&ub, "剪辑节奏：检测到 %d 个镜头，平均镜长 %.2fs（%s），前3秒切镜 %d 次，切镜时间戳 %v\n",
		tel.ShotCount, tel.AvgShotSec, tel.PacingLabel, tel.First3sCuts, tel.CutTimestamps)
	if tel.HasAudio {
		fmt.Fprintf(&ub, "音频统计：平均响度 %.1f dB，静音占比 %.1f%%\n", tel.MeanVolumeDB, tel.SilenceRatio*100)
	}
	if transcript != "" {
		fmt.Fprintf(&ub, "\n口播转写文本（来源：%s）：\n%s\n", transcriptSource, transcript)
	} else {
		ub.WriteString("\n未提供口播转写文本，请结合关键帧画面花字、人物动作与切镜节奏推断结构与核心文案。\n")
	}
	if len(frames) > 0 {
		var tsList []string
		for _, f := range frames {
			tsList = append(tsList, fmt.Sprintf("#%d@%.1fs", f.Index, f.TimeSec))
		}
		fmt.Fprintf(&ub, "关键抽帧时间点：%s\n", strings.Join(tsList, ", "))
	}
	if req.EnableRemake {
		if t := strings.TrimSpace(req.RemakeTopic); t != "" {
			fmt.Fprintf(&ub, "\nAI 复刻要求：已勾选 AI 复刻，请将新主题「%s」严格套入原片爆款结构与节奏公式生成 cloneBlueprint JSON。\n", t)
		} else {
			ub.WriteString("\nAI 复刻要求：已勾选 AI 复刻，请保留原片结构 DNA 输出可直接再创作的完整原创 cloneBlueprint JSON。\n")
		}
	}

	dataURLs := EncodeFramesAsDataURLs(frames)
	totalB64Bytes := 0
	for _, u := range dataURLs {
		totalB64Bytes += len(u)
	}
	b64KB := (totalB64Bytes + 1023) / 1024
	sysPrompt := buildAnalysisSystemPrompt(req.EnableRemake)

	var (
		rawResp    string
		visionMode string
	)
	if strings.ToLower(strings.TrimSpace(req.TransferMode)) == "video" {
		vidDataURL, vBytes, vWarn, vErr := EncodeVideoForLLM(ctx, ffmpegPath, videoPath, outDir)
		if vWarn != "" {
			warnings = append(warnings, vWarn)
		}
		if vErr != nil {
			warnings = append(warnings, "视频直传 Base64 预处理失败，已回退为关键帧模式："+vErr.Error())
		}
		if vidDataURL != "" {
			ub.WriteString("\n已直接附带原视频 Base64 数据，请结合完整画面运动、转场节奏与声音语义完成拆解。\n")
		}
		rawResp, visionMode, err = llmClient.ChatVideoWithMeta(ctx, sysPrompt, ub.String(), vidDataURL, dataURLs, 0.3)
		if err != nil {
			return nil, err
		}
		if visionMode == "base64_video" {
			b64KB = (vBytes + 1023) / 1024
		} else if visionMode == "base64_frames" {
			warnings = append(warnings, "当前 LLM 接口不支持 video_url 直传，已自动回退为 Base64 关键帧传输")
		} else if visionMode == "text_fallback" {
			warnings = append(warnings, "当前 LLM 接口拒绝了视频与 Base64 图片输入，已自动降级为纯文本节奏与文案解析")
		}
	} else {
		var usedVision bool
		rawResp, usedVision, err = llmClient.ChatVisionWithMeta(ctx, sysPrompt, ub.String(), dataURLs, 0.3)
		if err != nil {
			return nil, err
		}
		visionMode = "no_frames"
		if len(dataURLs) > 0 {
			if usedVision {
				visionMode = "base64_frames"
			} else {
				visionMode = "text_fallback"
				warnings = append(warnings, "当前 LLM 接口拒绝了 Base64 关键帧图片，已自动降级为纯文本节奏与文案解析")
			}
		}
	}
	parsed, err := ParseAnalysisJSON(rawResp, req.EnableRemake)
	if err != nil {
		return nil, err
	}
	if transcript != "" && strings.TrimSpace(parsed.Breakdown.Transcript) == "" {
		parsed.Breakdown.Transcript = transcript
	}

	cloneJSON := ""
	if req.EnableRemake && parsed.CloneBlueprint != nil {
		if b, mErr := json.MarshalIndent(parsed.CloneBlueprint, "", "  "); mErr == nil {
			cloneJSON = string(b)
		}
	}
	if warnings == nil {
		warnings = []string{}
	}
	return &VideoAnalysisResult{
		ID:               analysisID,
		SourcePath:       videoPath,
		FileName:         filepath.Base(videoPath),
		CreatedAt:        time.Now().Format(time.RFC3339),
		Telemetry:        tel,
		Keyframes:        frames,
		TranscriptSource: transcriptSource,
		VisionMode:       visionMode,
		FramesSentCount:  len(dataURLs),
		Base64TotalKB:    b64KB,
		Breakdown:        parsed.Breakdown,
		RemakeEnabled:    req.EnableRemake,
		RemakeTopic:      strings.TrimSpace(req.RemakeTopic),
		CloneBlueprint:   parsed.CloneBlueprint,
		CloneJSON:        cloneJSON,
		Warnings:         warnings,
	}, nil
}

// EncodeVideoForLLM reads the video into a data:video/mp4;base64,... URL.
// Files over 18 MB are silently transcoded via FFmpeg into a compact 640px proxy first.
func EncodeVideoForLLM(ctx context.Context, ffmpegPath, videoPath, outDir string) (dataURL string, b64Len int, warning string, err error) {
	const maxRawBytes = 18 * 1024 * 1024
	target := videoPath
	info, sErr := os.Stat(videoPath)
	if sErr != nil {
		return "", 0, "", sErr
	}
	if info.Size() > maxRawBytes {
		ffBin := ffmpegPath
		if ffBin == "" {
			ffBin = "ffmpeg"
		}
		proxyPath := filepath.Join(outDir, "llm_proxy.mp4")
		cmd := exec.CommandContext(ctx, ffBin,
			"-y", "-hide_banner", "-loglevel", "error",
			"-i", videoPath,
			"-vf", "scale='min(640,iw)':-2",
			"-c:v", "libx264", "-preset", "fast", "-crf", "30",
			"-c:a", "aac", "-b:a", "64k", "-ac", "1",
			"-movflags", "+faststart",
			proxyPath,
		)
		procutil.HideWindow(cmd)
		if rErr := cmd.Run(); rErr != nil {
			return "", 0, "", fmt.Errorf("视频超过 18MB 且轻量转码失败: %w", rErr)
		}
		target = proxyPath
		warning = fmt.Sprintf("原视频 %.1f MB 较大，已自动静默压制为轻量 640p 代理文件进行 Base64 直传", float64(info.Size())/1024/1024)
	}
	raw, rErr := os.ReadFile(target)
	if rErr != nil {
		return "", 0, warning, rErr
	}
	encoded := base64.StdEncoding.EncodeToString(raw)
	mime := "video/mp4"
	switch strings.ToLower(filepath.Ext(target)) {
	case ".webm":
		mime = "video/webm"
	case ".mov":
		mime = "video/quicktime"
	}
	url := "data:" + mime + ";base64," + encoded
	return url, len(url), warning, nil
}
