package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Config struct {
	BaseURL string
	APIKey  string
	Model   string
}

type ScenePlan struct {
	Text            string   `json:"text"`
	VisualKeywords  []string `json:"visual_keywords"`
	DurationHintSec float64  `json:"duration_hint_sec"`
}

type ScriptPlan struct {
	Script      string      `json:"script"`
	Scenes      []ScenePlan `json:"scenes"`
	DouyinTitle string      `json:"douyin_title"`
	DouyinTags  []string    `json:"douyin_tags"`
	XHSTitle    string      `json:"xhs_title"`
	XHSBody     string      `json:"xhs_body"`
	XHSTags     []string    `json:"xhs_tags"`
}

type GenerateRequest struct {
	Topic             string `json:"topic"`
	Style             string `json:"style"`
	Mode              string `json:"mode"` // stock_mix | web_anim | static_audio
	Language          string `json:"language"`
	TargetDurationSec int    `json:"targetDurationSec"`
	CustomPrompt      string `json:"customPrompt"`
	CopySkillID       string `json:"copySkillID"`
	CopySkillRule     string `json:"copySkillRule"`
}

type Preset struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	BaseURL string `json:"baseURL"`
	Model   string `json:"model"`
}

func Presets() []Preset {
	return []Preset{
		{ID: "deepseek", Name: "DeepSeek", BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-chat"},
		{ID: "openai", Name: "OpenAI", BaseURL: "https://api.openai.com/v1", Model: "gpt-4o-mini"},
		{ID: "kimi", Name: "Kimi (Moonshot)", BaseURL: "https://api.moonshot.cn/v1", Model: "moonshot-v1-8k"},
		{ID: "siliconflow", Name: "SiliconFlow", BaseURL: "https://api.siliconflow.cn/v1", Model: "Qwen/Qwen2.5-72B-Instruct"},
		{ID: "ollama", Name: "Ollama (本地)", BaseURL: "http://localhost:11434/v1", Model: "qwen2.5:7b"},
		{ID: "custom", Name: "自定义 OpenAI 兼容", BaseURL: "", Model: ""},
	}
}

type Client struct {
	cfg        Config
	httpClient *http.Client
}

func NewClient(cfg Config) *Client {
	return &Client{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// NormalizeBaseURL accepts either a base URL (e.g. http://host/v1) or a full
// endpoint URL (e.g. http://host/v1/chat/completions) and returns the clean base URL.
func NormalizeBaseURL(raw string) string {
	s := strings.TrimRight(strings.TrimSpace(raw), "/")
	lower := strings.ToLower(s)
	for _, suffix := range []string{"/chat/completions", "/completions", "/models"} {
		if strings.HasSuffix(lower, suffix) {
			s = strings.TrimRight(s[:len(s)-len(suffix)], "/")
			lower = strings.ToLower(s)
		}
	}
	return s
}

func (c *Client) chat(ctx context.Context, system, user string, temp float64) (string, error) {
	base := NormalizeBaseURL(c.cfg.BaseURL)
	if base == "" {
		return "", errors.New("未配置 LLM Base URL")
	}
	model := strings.TrimSpace(c.cfg.Model)
	if model == "" {
		return "", errors.New("未配置 LLM 模型名称")
	}
	endpoint := base + "/chat/completions"

	bodyBytes, err := json.Marshal(chatRequest{
		Model: model,
		Messages: []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		Temperature: temp,
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if key := strings.TrimSpace(c.cfg.APIKey); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("LLM 请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}

	var parsed chatResponse
	_ = json.Unmarshal(respBytes, &parsed)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if parsed.Error != nil && parsed.Error.Message != "" {
			return "", fmt.Errorf("LLM HTTP %d: %s", resp.StatusCode, parsed.Error.Message)
		}
		snippet := string(respBytes)
		if len(snippet) > 300 {
			snippet = snippet[:300]
		}
		return "", fmt.Errorf("LLM HTTP %d: %s", resp.StatusCode, snippet)
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("LLM 返回空 choices")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}

func (c *Client) ChatRaw(ctx context.Context, system, user string, temp float64) (string, error) {
	return c.chat(ctx, system, user, temp)
}

// ChatVision sends an OpenAI-compatible multimodal chat request with optional base64 data URLs.
// If the upstream model rejects image inputs (HTTP 400/404/415/422), it automatically falls back to text-only chat.
func (c *Client) ChatVision(ctx context.Context, system, userText string, imageDataURLs []string, temp float64) (string, error) {
	reply, _, err := c.ChatVisionWithMeta(ctx, system, userText, imageDataURLs, temp)
	return reply, err
}

// ChatVisionWithMeta behaves like ChatVision and reports whether base64 images were actually accepted.
func (c *Client) ChatVisionWithMeta(ctx context.Context, system, userText string, imageDataURLs []string, temp float64) (string, bool, error) {
	if len(imageDataURLs) == 0 {
		out, err := c.chat(ctx, system, userText, temp)
		return out, false, err
	}
	base := NormalizeBaseURL(c.cfg.BaseURL)
	if base == "" {
		return "", false, errors.New("未配置 LLM Base URL")
	}
	model := strings.TrimSpace(c.cfg.Model)
	if model == "" {
		return "", false, errors.New("未配置 LLM 模型名称")
	}
	type contentPart struct {
		Type     string `json:"type"`
		Text     string `json:"text,omitempty"`
		ImageURL *struct {
			URL string `json:"url"`
		} `json:"image_url,omitempty"`
	}
	type visionMessage struct {
		Role    string `json:"role"`
		Content any    `json:"content"`
	}
	parts := make([]contentPart, 0, len(imageDataURLs)+1)
	parts = append(parts, contentPart{Type: "text", Text: userText})
	for _, u := range imageDataURLs {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		parts = append(parts, contentPart{
			Type: "image_url",
			ImageURL: &struct {
				URL string `json:"url"`
			}{URL: u},
		})
	}
	payload := struct {
		Model       string          `json:"model"`
		Messages    []visionMessage `json:"messages"`
		Temperature float64         `json:"temperature"`
	}{
		Model: model,
		Messages: []visionMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: parts},
		},
		Temperature: temp,
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", false, err
	}
	req.Header.Set("Content-Type", "application/json")
	if key := strings.TrimSpace(c.cfg.APIKey); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", false, fmt.Errorf("LLM 多模态请求失败: %w", err)
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", false, err
	}
	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusNotFound ||
		resp.StatusCode == http.StatusUnsupportedMediaType || resp.StatusCode == http.StatusUnprocessableEntity {
		// Model or gateway does not support image_url; fall back gracefully to text-only prompt.
		fallbackText := userText + "\n\n（注：当前 LLM 接口不支持多模态图片输入，已省略抽帧画面，请基于上述物理节奏数据、转写文本和上下文完成分析。）"
		out, err := c.chat(ctx, system, fallbackText, temp)
		return out, false, err
	}
	var parsed chatResponse
	_ = json.Unmarshal(respBytes, &parsed)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if parsed.Error != nil && parsed.Error.Message != "" {
			return "", false, fmt.Errorf("LLM HTTP %d: %s", resp.StatusCode, parsed.Error.Message)
		}
		snippet := string(respBytes)
		if len(snippet) > 300 {
			snippet = snippet[:300]
		}
		return "", false, fmt.Errorf("LLM HTTP %d: %s", resp.StatusCode, snippet)
	}
	if len(parsed.Choices) == 0 {
		return "", false, errors.New("LLM 返回空 choices")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), true, nil
}

// ChatVideoWithMeta sends a video data URL (OpenAI-compatible `video_url` content part) to a multimodal LLM.
// If the upstream rejects video_url (HTTP 400/404/415/422), it falls back cleanly to keyframe images or text-only.
// Returned visionMode is one of: "base64_video" | "base64_frames" | "text_fallback" | "no_frames".
func (c *Client) ChatVideoWithMeta(ctx context.Context, system, userText, videoDataURL string, fallbackFrameDataURLs []string, temp float64) (string, string, error) {
	videoDataURL = strings.TrimSpace(videoDataURL)
	if videoDataURL == "" {
		if len(fallbackFrameDataURLs) == 0 {
			out, err := c.chat(ctx, system, userText, temp)
			return out, "no_frames", err
		}
		out, ok, err := c.ChatVisionWithMeta(ctx, system, userText, fallbackFrameDataURLs, temp)
		if ok {
			return out, "base64_frames", err
		}
		return out, "text_fallback", err
	}
	base := NormalizeBaseURL(c.cfg.BaseURL)
	if base == "" {
		return "", "", errors.New("未配置 LLM Base URL")
	}
	model := strings.TrimSpace(c.cfg.Model)
	if model == "" {
		return "", "", errors.New("未配置 LLM 模型名称")
	}
	type urlObj struct {
		URL string `json:"url"`
	}
	type contentPart struct {
		Type     string  `json:"type"`
		Text     string  `json:"text,omitempty"`
		VideoURL *urlObj `json:"video_url,omitempty"`
	}
	type videoMessage struct {
		Role    string `json:"role"`
		Content any    `json:"content"`
	}
	payload := struct {
		Model       string         `json:"model"`
		Messages    []videoMessage `json:"messages"`
		Temperature float64        `json:"temperature"`
	}{
		Model: model,
		Messages: []videoMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: []contentPart{
				{Type: "text", Text: userText},
				{Type: "video_url", VideoURL: &urlObj{URL: videoDataURL}},
			}},
		},
		Temperature: temp,
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if key := strings.TrimSpace(c.cfg.APIKey); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("LLM 视频直传请求失败: %w", err)
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", "", err
	}
	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusNotFound ||
		resp.StatusCode == http.StatusUnsupportedMediaType || resp.StatusCode == http.StatusUnprocessableEntity {
		// Upstream does not accept video_url; degrade cleanly to keyframe images or text.
		if len(fallbackFrameDataURLs) > 0 {
			out, ok, fErr := c.ChatVisionWithMeta(ctx, system, userText, fallbackFrameDataURLs, temp)
			if ok {
				return out, "base64_frames", fErr
			}
			return out, "text_fallback", fErr
		}
		out, fErr := c.chat(ctx, system, userText+"\n\n（注：当前模型接口不支持视频直传，已省略视频画面。）", temp)
		return out, "text_fallback", fErr
	}
	var parsed chatResponse
	_ = json.Unmarshal(respBytes, &parsed)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if parsed.Error != nil && parsed.Error.Message != "" {
			return "", "", fmt.Errorf("LLM HTTP %d: %s", resp.StatusCode, parsed.Error.Message)
		}
		snippet := string(respBytes)
		if len(snippet) > 300 {
			snippet = snippet[:300]
		}
		return "", "", fmt.Errorf("LLM HTTP %d: %s", resp.StatusCode, snippet)
	}
	if len(parsed.Choices) == 0 {
		return "", "", errors.New("LLM 返回空 choices")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), "base64_video", nil
}

// ListModels fetches available model IDs from OpenAI-compatible GET <baseURL>/models.
func (c *Client) ListModels(ctx context.Context) ([]string, error) {
	base := NormalizeBaseURL(c.cfg.BaseURL)
	if base == "" {
		return nil, errors.New("未配置 LLM Base URL")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/models", nil)
	if err != nil {
		return nil, err
	}
	if key := strings.TrimSpace(c.cfg.APIKey); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("获取模型列表失败: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("获取模型列表 HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("解析模型列表 JSON 失败: %w", err)
	}
	seen := make(map[string]bool)
	out := make([]string, 0, len(parsed.Data))
	for _, item := range parsed.Data {
		id := strings.TrimSpace(item.ID)
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("接口返回空模型列表")
	}
	return out, nil
}

func (c *Client) TestConnection(ctx context.Context) (string, error) {
	start := time.Now()
	reply, err := c.chat(ctx, "You are a concise health-check assistant.", "Reply with exactly: OK", 0)
	if err != nil {
		return "", err
	}
	ms := time.Since(start).Milliseconds()
	return fmt.Sprintf("连接成功 · %s · %dms · %s", c.cfg.Model, ms, reply), nil
}

// TimedSegment represents one narration cue on the final audio timeline.
type TimedSegment struct {
	StartSec float64 `json:"startSec"`
	EndSec   float64 `json:"endSec"`
	Text     string  `json:"text"`
}

func formatTimedSegments(segments []TimedSegment) string {
	var b strings.Builder
	for i, s := range segments {
		t := strings.TrimSpace(s.Text)
		if t == "" {
			continue
		}
		fmt.Fprintf(&b, "%d. [%.2fs - %.2fs] %s\n", i+1, s.StartSec, s.EndSec, t)
	}
	return strings.TrimSpace(b.String())
}

// GenerateWebAnimationHTML asks the LLM to author a self-contained deterministic Canvas HTML animation
// synchronized segment-by-segment with the provided audio timeline.
func (c *Client) GenerateWebAnimationHTML(ctx context.Context, topic, visualStyle, script, skillInstructions string, segments []TimedSegment, width, height int, durationSec float64) (string, error) {
	if width <= 0 {
		width = 720
	}
	if height <= 0 {
		height = 1280
	}
	system := `你是顶级创意前端图形程序员与纯代码分镜导演。请生成一个**单文件、零外部依赖、严格按音频时间轴音画同步**的 HTML5 Canvas 动画网页，用于直接逐帧渲染成短视频。
硬性技术规范：
1. 必须包含 <canvas id="c" width="W" height="H"> 铺满 100% 视口，无滚动条、无外链字体、无图片 URL 或网络请求。
2. 必须暴露全局函数 window.__setTime = function(t, dur) { ... }，每次调用时严格根据当前秒数 t（0 到 dur）完整重绘画面。禁止依赖 Date.now() 或渲染循环内的 Math.random()，所有纹理/抖动/粒子位置必须用固定种子伪随机函数生成。
3. 代码分镜导演核心要求：必须把用户提供的每段音频时间戳内嵌为 SCENES 数组（含 start、end、label、关键词与专属场景绘制函数），在 window.__setTime(t, dur) 中按 scale = (dur > 0 && TOTAL > 0) ? (TOTAL / dur) : 1 计算 ts = t * scale，找到 ts 所在段落并计算 localP = clamp((ts - s.start) / max(0.15, s.end - s.start), 0, 1)。**严禁复读同一个静态循环背景**，必须根据每句文案的实际语义设计独特构图、角色动作/道具、视角变化与干净转场。
4. 材质与画风忠实度：严格落实【动画 Skill 视觉与动效规范】中的色彩、材质纹理、切边/笔触、光影方向、动作缓动节奏（例如 Papercraft 折痕起立过冲与彩影、Stickman 简洁动作因果、Vox 撕边半调拼贴）。
5. 为便于实时预览，末尾追加：if (typeof window.__MANUAL_RENDER__ === 'undefined') { const t0 = performance.now(); (function loop(now){ const d = TOTAL_DUR || 12; window.__setTime(((now - t0)/1000) % d, d); requestAnimationFrame(loop); })(t0); }
6. 底部 22% 为字幕安全区（视频合成时会烧录同步字幕），禁止在底部 22% 绘制大段重复台词或遮挡字幕的卡片；画面内只放与语义对应的视觉图形、贴纸短词/标签/数据/章节号。
7. 只输出完整的 <!doctype html>...</html> 代码，不要任何解释文字。`

	if extra := strings.TrimSpace(skillInstructions); extra != "" {
		system += "\n\n【动画 Skill 视觉与动效规范（必须严格落实）】\n" + extra
	}

	timelineText := formatTimedSegments(segments)
	if timelineText == "" {
		timelineText = fmt.Sprintf("1. [0.00s - %.2fs] %s", durationSec, strings.TrimSpace(script))
	}

	user := fmt.Sprintf("主题：%s\n视觉风格参考：%s\n画布尺寸：%dx%d\n音频总时长：%.2f 秒\n\n【音频分段语义时间轴（必须逐段对应绘制画面，严格按起止秒数切换）】\n%s\n\n完整口播参考：%s",
		topic, visualStyle, width, height, durationSec, timelineText, script)

	raw, err := c.chat(ctx, system, user, 0.7)
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```html")
	s = strings.TrimPrefix(s, "```HTML")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)
	if idx := strings.Index(strings.ToLower(s), "<!doctype"); idx != -1 {
		s = s[idx:]
	} else if idx := strings.Index(strings.ToLower(s), "<html"); idx != -1 {
		s = s[idx:]
	}
	if !strings.Contains(s, "__setTime") || !strings.Contains(strings.ToLower(s), "<canvas") {
		return "", errors.New("LLM 生成的动画网页未包含 canvas 或 window.__setTime 钩子")
	}
	return s, nil
}

func (c *Client) GeneratePlan(ctx context.Context, req GenerateRequest) (*ScriptPlan, error) {
	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		return nil, errors.New("主题不能为空")
	}
	dur := req.TargetDurationSec
	if dur <= 0 {
		dur = 45
	}
	style := strings.TrimSpace(req.Style)
	if style == "" {
		style = "口播干货"
	}
	lang := strings.TrimSpace(req.Language)
	if lang == "" {
		lang = "zh-CN"
	}

	approxChars := int(float64(dur) * 4.2)
	if strings.HasPrefix(lang, "en") {
		approxChars = int(float64(dur) * 2.5) // ~words
	}
	sceneCount := max(3, min(10, dur/6))

	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	leanMode := mode == "web_anim" || mode == "static_audio"

	var system string
	var user string
	if leanMode {
		system = `你是资深抖音与小红书短视频编导。只返回一个严格合法的 JSON 对象，不要解释或多余文字：
{
  "script": "完整的口播文案（无动作括号、无主播提示词，可直接用于配音朗读）",
  "douyin_title": "抖音吸睛标题（<=28字）",
  "douyin_tags": ["标签1", "标签2", "标签3"]
}`
		user = fmt.Sprintf(
			"主题：%s\n风格：%s\n语言：%s\n目标时长：约 %d 秒（中文约 %d 字，英文约 %d 词）\n额外要求：%s",
			topic, style, lang, dur, approxChars, approxChars, strings.TrimSpace(req.CustomPrompt),
		)
	} else {
		system = `你是资深抖音与小红书短视频编导。只返回一个严格合法的 JSON 对象，不要解释或多余文字：
{
  "script": "完整的口播文案（无动作括号、无主播提示词，可直接用于配音朗读）",
  "scenes": [
    {
      "text": "该分镜对应的口播句子",
      "visual_keywords": ["2 to 3 concise English stock video search keywords"],
      "duration_hint_sec": 5.0
    }
  ],
  "douyin_title": "抖音吸睛标题（<=28字）",
  "douyin_tags": ["标签1", "标签2", "标签3"],
  "xhs_title": "小红书种草标题（<=20字）",
  "xhs_tags": ["话题1", "话题2", "话题3"]
}`
		user = fmt.Sprintf(
			"主题：%s\n风格：%s\n语言：%s\n目标时长：约 %d 秒（中文约 %d 字，英文约 %d 词）\n建议分镜数：%d 个。\nvisual_keywords 必须使用简短准确的英文画面关键词（适合 Pexels/Pixabay 搜索）。\n额外要求：%s",
			topic, style, lang, dur, approxChars, approxChars, sceneCount, strings.TrimSpace(req.CustomPrompt),
		)
	}

	if rule := strings.TrimSpace(req.CopySkillRule); rule != "" {
		system += "\n\n【文案 Skill 指导规则】\n" + rule
	}

	raw, err := c.chat(ctx, system, user, 0.7)
	if err != nil {
		return nil, err
	}
	plan, err := ParseScriptPlanJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("解析 LLM JSON 失败: %w", err)
	}
	return plan, nil
}

// EnhanceMediaPrompt applies a user-selected CopySkill rule to polish an image/video generation prompt.
// Preserves @图片N / @图N references verbatim so image ordering stays intact.
func (c *Client) EnhanceMediaPrompt(ctx context.Context, mode, prompt, skillRule string) (string, error) {
	rule := strings.TrimSpace(skillRule)
	orig := strings.TrimSpace(prompt)
	if rule == "" || orig == "" {
		return orig, nil
	}
	system := "你是 AI 画面提示词润色专家。根据以下文案/提示词 Skill 规则优化用户的" + mode + "提示词。\n" +
		"硬性要求：\n1. 完整保留原文中所有的 @图片1、@图片2、@图1 等引用标记及顺序。\n2. 只输出最终优化后的提示词文本本身，不要任何解释、标题或引号。\n\n【Skill 规则】\n" + rule
	out, err := c.chat(ctx, system, orig, 0.5)
	if err != nil {
		return "", err
	}
	out = strings.TrimSpace(strings.Trim(out, "`\""))
	if out == "" {
		return orig, nil
	}
	return out, nil
}

// ParseScriptPlanJSON strips optional markdown code fences and extracts the JSON object robustly.
func ParseScriptPlanJSON(raw string) (*ScriptPlan, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```JSON")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)

	start := strings.IndexByte(s, '{')
	end := strings.LastIndexByte(s, '}')
	if start == -1 || end == -1 || end <= start {
		return nil, errors.New("未找到有效 JSON 对象")
	}
	s = s[start : end+1]

	var plan ScriptPlan
	if err := json.Unmarshal([]byte(s), &plan); err != nil {
		return nil, err
	}
	plan.Script = strings.TrimSpace(plan.Script)
	if plan.Script == "" && len(plan.Scenes) > 0 {
		parts := make([]string, 0, len(plan.Scenes))
		for _, sc := range plan.Scenes {
			if t := strings.TrimSpace(sc.Text); t != "" {
				parts = append(parts, t)
			}
		}
		plan.Script = strings.Join(parts, "")
	}
	if plan.Script == "" {
		return nil, errors.New("生成结果缺少 script 文案")
	}
	if len(plan.Scenes) == 0 {
		plan.Scenes = []ScenePlan{{
			Text:            plan.Script,
			VisualKeywords:  []string{"minimalist lifestyle"},
			DurationHintSec: 5,
		}}
	}
	return &plan, nil
}
