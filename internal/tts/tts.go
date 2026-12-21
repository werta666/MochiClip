package tts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mochiclip/internal/jianying"
)

type VoiceOption struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Language string `json:"language"`
	Gender   string `json:"gender"`
	Style    string `json:"style"`
	Provider string `json:"provider"`
}

func DefaultVoices() []VoiceOption {
	voices := []VoiceOption{
		// 普通话主力角色
		{ID: "zh-CN-XiaoxiaoNeural", Name: "晓晓 · 温暖自然女声（全能推荐）", Language: "zh-CN", Gender: "Female", Style: "温暖 / 亲和 / 情感", Provider: "edge"},
		{ID: "zh-CN-YunxiNeural", Name: "云希 · 阳光少年男声（故事/科普）", Language: "zh-CN", Gender: "Male", Style: "活泼 / 阳光 / 叙事", Provider: "edge"},
		{ID: "zh-CN-YunjianNeural", Name: "云健 · 热血激情解说（影视/体育）", Language: "zh-CN", Gender: "Male", Style: "激昂 / 解说 / 有力量", Provider: "edge"},
		{ID: "zh-CN-XiaoyiNeural", Name: "晓伊 · 灵动活泼女声（种草/动漫）", Language: "zh-CN", Gender: "Female", Style: "活泼 / 灵动 / 种草", Provider: "edge"},
		{ID: "zh-CN-YunyangNeural", Name: "云扬 · 专业新闻播报（财经/干货）", Language: "zh-CN", Gender: "Male", Style: "专业 / 沉稳 / 播音腔", Provider: "edge"},
		{ID: "zh-CN-YunxiaNeural", Name: "云夏 · 清脆童声男孩（趣味/寓言）", Language: "zh-CN", Gender: "Male", Style: "可爱 / 童声 / 轻松", Provider: "edge"},
		// 特色方言与港台角色
		{ID: "zh-CN-liaoning-XiaobeiNeural", Name: "晓北 · 幽默东北话女声", Language: "zh-CN-liaoning", Gender: "Female", Style: "东北方言 / 幽默", Provider: "edge"},
		{ID: "zh-CN-shaanxi-XiaoniNeural", Name: "晓妮 · 爽朗陕西话女声", Language: "zh-CN-shaanxi", Gender: "Female", Style: "陕西方言 / 爽朗", Provider: "edge"},
		{ID: "zh-HK-HiuGaaiNeural", Name: "晓佳 · 温柔粤语女声", Language: "zh-HK", Gender: "Female", Style: "粤语 / 自然", Provider: "edge"},
		{ID: "zh-HK-HiuMaanNeural", Name: "晓曼 · 优雅粤语女声", Language: "zh-HK", Gender: "Female", Style: "粤语 / 优雅", Provider: "edge"},
		{ID: "zh-HK-WanLungNeural", Name: "云龙 · 磁性粤语男声", Language: "zh-HK", Gender: "Male", Style: "粤语 / 沉稳", Provider: "edge"},
		{ID: "zh-TW-HsiaoChenNeural", Name: "晓臻 · 甜美台湾腔女声", Language: "zh-TW", Gender: "Female", Style: "台湾腔 / 亲切", Provider: "edge"},
		{ID: "zh-TW-HsiaoYuNeural", Name: "晓雨 · 清新台湾腔女声", Language: "zh-TW", Gender: "Female", Style: "台湾腔 / 清新", Provider: "edge"},
		{ID: "zh-TW-YunJheNeural", Name: "云哲 · 温和台湾腔男声", Language: "zh-TW", Gender: "Male", Style: "台湾腔 / 温和", Provider: "edge"},
		// 英文 / 日文爆款角色
		{ID: "en-US-EmmaMultilingualNeural", Name: "Emma · 多语种美音女声（中英混读）", Language: "en-US", Gender: "Female", Style: "多语种 / 高级自然", Provider: "edge"},
		{ID: "en-US-AndrewMultilingualNeural", Name: "Andrew · 多语种美音男声（中英混读）", Language: "en-US", Gender: "Male", Style: "多语种 / 播客质感", Provider: "edge"},
		{ID: "en-US-AvaMultilingualNeural", Name: "Ava · 质感美音女声（中英混读）", Language: "en-US", Gender: "Female", Style: "优雅 / 清晰", Provider: "edge"},
		{ID: "en-US-AriaNeural", Name: "Aria · 标准美式女声", Language: "en-US", Gender: "Female", Style: "自信 / 清晰", Provider: "edge"},
		{ID: "en-US-GuyNeural", Name: "Guy · 深沉美式男声", Language: "en-US", Gender: "Male", Style: "播客 / 故事", Provider: "edge"},
		{ID: "ja-JP-NanamiNeural", Name: "七海 (Nanami) · 治愈日语女声", Language: "ja-JP", Gender: "Female", Style: "日语 / 治愈", Provider: "edge"},
		{ID: "ja-JP-KeitaNeural", Name: "庆太 (Keita) · 清爽日语男声", Language: "ja-JP", Gender: "Male", Style: "日语 / 叙事", Provider: "edge"},
		// Windows 本地离线保底
		{ID: "Microsoft Huihui Desktop", Name: "慧慧 · Windows 本地离线中文", Language: "zh-CN", Gender: "Female", Style: "离线 / 零网络", Provider: "local_sapi"},
		{ID: "Microsoft Zira Desktop", Name: "Zira · Windows 本地离线英文", Language: "en-US", Gender: "Female", Style: "离线 / 零网络", Provider: "local_sapi"},
	}
	for _, s := range jianying.PopularSpeakers() {
		voices = append(voices, VoiceOption{
			ID:       s.ID,
			Name:     s.Name,
			Language: s.Language,
			Gender:   s.Gender,
			Style:    s.Style,
			Provider: "jianying_sami",
		})
	}
	return voices
}

type SynthesizeOptions struct {
	Provider             string // edge | jianying_sami | openai | local_sapi | custom_http
	Text                 string
	Voice                string
	Rate                 string // e.g. "+0%", "+15%", "-10%"
	Pitch                string // e.g. "+0Hz"
	EdgeChromiumVersion  string
	ProxyURL             string
	OutPath              string
	JianyingDeviceID     string
	JianyingIID          string
	FFmpegPath           string
	OpenAIBaseURL        string
	OpenAIAPIKey         string
	OpenAIModel          string
	OpenAIVoice          string
	CustomTTSURL         string
	CustomTTSHeadersJSON string
	AllowOfflineFallback bool
	ProbeDuration        func(path string) (float64, error)
}

type Result struct {
	AudioPath    string        `json:"audioPath"`
	DurationSec  float64       `json:"durationSec"`
	Cues         []SubtitleCue `json:"cues"`
	ExactTiming  bool          `json:"exactTiming"`
	ProviderUsed string        `json:"providerUsed"`
	FallbackNote string        `json:"fallbackNote"`
}

func Synthesize(ctx context.Context, opts SynthesizeOptions) (*Result, error) {
	text := strings.TrimSpace(opts.Text)
	if text == "" {
		return nil, errors.New("配音文本不能为空")
	}
	if opts.OutPath == "" {
		return nil, errors.New("缺少输出音频路径")
	}
	if err := os.MkdirAll(filepath.Dir(opts.OutPath), 0o755); err != nil {
		return nil, err
	}

	provider := strings.ToLower(strings.TrimSpace(opts.Provider))
	if provider == "" {
		provider = "edge"
	}

	var audioBytes []byte
	var exactCues []SubtitleCue
	var err error
	providerUsed := provider
	fallbackNote := ""

	switch provider {
	case "jianying_sami":
		audioBytes, exactCues, providerUsed, fallbackNote, err = synthesizeJianyingOrFallback(ctx, text, opts)
	case "openai":
		audioBytes, err = synthesizeOpenAI(ctx, text, opts)
	case "local_sapi":
		audioBytes, err = synthesizeLocalSAPI(ctx, text, opts)
	case "custom_http":
		audioBytes, err = synthesizeCustomHTTP(ctx, text, opts)
	default:
		audioBytes, exactCues, err = synthesizeEdgeNative(ctx, text, opts)
		if err != nil && opts.AllowOfflineFallback {
			// Seamless fallback to local SAPI offline TTS so pipeline never dies on network/DRM wobble.
			if sapiBytes, sapiErr := synthesizeLocalSAPI(ctx, text, opts); sapiErr == nil {
				audioBytes = sapiBytes
				exactCues = nil
				err = nil
				providerUsed = "local_sapi"
				fallbackNote = "Edge-TTS 暂不可用，已自动切换 Windows 本地离线语音"
			}
		}
	}
	if err != nil {
		return nil, err
	}
	if len(audioBytes) == 0 {
		return nil, errors.New("TTS 返回空音频")
	}

	outPath := opts.OutPath
	// If bytes start with RIFF WAV header, ensure .wav extension so browsers/FFmpeg recognize cleanly.
	if len(audioBytes) >= 4 && string(audioBytes[:4]) == "RIFF" && strings.EqualFold(filepath.Ext(outPath), ".mp3") {
		outPath = strings.TrimSuffix(outPath, filepath.Ext(outPath)) + ".wav"
	} else if len(audioBytes) >= 4 && string(audioBytes[:4]) == "OggS" && strings.EqualFold(filepath.Ext(outPath), ".mp3") {
		outPath = strings.TrimSuffix(outPath, filepath.Ext(outPath)) + ".ogg"
	}
	if err := os.WriteFile(outPath, audioBytes, 0o644); err != nil {
		return nil, err
	}

	dur := 0.0
	if opts.ProbeDuration != nil {
		if d, pErr := opts.ProbeDuration(outPath); pErr == nil && d > 0 {
			dur = d
		}
	}
	if dur <= 0 {
		if len(audioBytes) >= 4 && string(audioBytes[:4]) == "RIFF" {
			// 22050Hz 16-bit mono WAV = 44100 bytes/sec
			dur = float64(len(audioBytes)-44) / 44100.0
		} else {
			dur = float64(len(audioBytes)) / 6000.0
		}
		if dur < 1.0 {
			dur = 1.0
		}
	}

	cues := exactCues
	hasExact := len(cues) > 0
	if !hasExact {
		cues = AllocateCues(text, dur)
	}

	return &Result{
		AudioPath:    outPath,
		DurationSec:  dur,
		Cues:         cues,
		ExactTiming:  hasExact,
		ProviderUsed: providerUsed,
		FallbackNote: fallbackNote,
	}, nil
}

func synthesizeOpenAI(ctx context.Context, text string, opts SynthesizeOptions) ([]byte, error) {
	base := strings.TrimRight(strings.TrimSpace(opts.OpenAIBaseURL), "/")
	if base == "" {
		return nil, errors.New("未配置 OpenAI 兼容 TTS Base URL")
	}
	model := strings.TrimSpace(opts.OpenAIModel)
	if model == "" {
		model = "tts-1"
	}
	voice := strings.TrimSpace(opts.OpenAIVoice)
	if voice == "" {
		voice = "alloy"
	}
	payload, err := json.Marshal(map[string]any{
		"model":           model,
		"input":           text,
		"voice":           voice,
		"response_format": "mp3",
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/audio/speech", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if key := strings.TrimSpace(opts.OpenAIAPIKey); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OpenAI TTS 请求失败: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 25<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("OpenAI TTS HTTP %d: %s", resp.StatusCode, string(data))
	}
	return data, nil
}

func synthesizeJianyingOrFallback(ctx context.Context, text string, opts SynthesizeOptions) ([]byte, []SubtitleCue, string, string, error) {
	tmpOut := opts.OutPath + ".sami.mp3"
	if strings.EqualFold(filepath.Ext(opts.OutPath), ".wav") {
		tmpOut = opts.OutPath + ".sami.wav"
	}
	defer os.Remove(tmpOut)

	samiRes, samiErr := jianying.SynthesizeSAMI(ctx, jianying.SAMIRequest{
		Text:       text,
		Speaker:    opts.Voice,
		DeviceID:   opts.JianyingDeviceID,
		IID:        opts.JianyingIID,
		OutPath:    tmpOut,
		FFmpegPath: opts.FFmpegPath,
	})
	if samiErr == nil && samiRes != nil {
		b, rErr := os.ReadFile(samiRes.AudioPath)
		if rErr == nil && len(b) > 0 {
			return b, nil, "jianying_sami", "", nil
		}
		samiErr = rErr
	}

	// Clean fallback to Edge-TTS when device_id/iid missing or SAMI unreachable.
	edgeOpts := opts
	edgeOpts.Provider = "edge"
	if strings.Contains(strings.ToLower(opts.Voice), "male") && !strings.Contains(strings.ToLower(opts.Voice), "female") {
		edgeOpts.Voice = "zh-CN-YunxiNeural"
	} else {
		edgeOpts.Voice = "zh-CN-XiaoxiaoNeural"
	}
	audioBytes, exactCues, edgeErr := synthesizeEdgeNative(ctx, text, edgeOpts)
	if edgeErr == nil {
		return audioBytes, exactCues, "edge", fmt.Sprintf("剪映 SAMI 暂不可用（%v），已自动切换 Edge-TTS (%s)", samiErr, edgeOpts.Voice), nil
	}
	if opts.AllowOfflineFallback {
		if sapiBytes, sapiErr := synthesizeLocalSAPI(ctx, text, opts); sapiErr == nil {
			return sapiBytes, nil, "local_sapi", "剪映 SAMI 与 Edge-TTS 暂不可用，已自动切换 Windows 本地离线语音", nil
		}
	}
	return nil, nil, "jianying_sami", "", fmt.Errorf("剪映 SAMI 失败 (%v)，回退 Edge-TTS 也失败 (%v)", samiErr, edgeErr)
}

// synthesizeCustomHTTP posts JSON {"text","voice","rate"} to a local/self-hosted TTS server (e.g. GPT-SoVITS / FishAudio / CosyVoice).
func synthesizeCustomHTTP(ctx context.Context, text string, opts SynthesizeOptions) ([]byte, error) {
	endpoint := strings.TrimSpace(opts.CustomTTSURL)
	if endpoint == "" {
		return nil, errors.New("未配置自定义本地 TTS URL")
	}
	payload, err := json.Marshal(map[string]any{
		"text":  text,
		"voice": opts.Voice,
		"rate":  opts.Rate,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if hdr := strings.TrimSpace(opts.CustomTTSHeadersJSON); hdr != "" {
		var m map[string]string
		if json.Unmarshal([]byte(hdr), &m) == nil {
			for k, v := range m {
				req.Header.Set(k, v)
			}
		}
	}
	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("自定义 TTS 请求失败: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 25<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("自定义 TTS HTTP %d: %s", resp.StatusCode, string(data))
	}
	return data, nil
}
