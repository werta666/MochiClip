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
			Timeout: 90 * time.Second,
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

// GenerateWebAnimationHTML asks the LLM to author a self-contained deterministic Canvas/SVG HTML animation.
// When skillInstructions is provided, the curated GitHub animation SKILL.md rules guide visual craft and pacing.
func (c *Client) GenerateWebAnimationHTML(ctx context.Context, topic, visualStyle, script, skillInstructions string, width, height int, durationSec float64) (string, error) {
	if width <= 0 {
		width = 720
	}
	if height <= 0 {
		height = 1280
	}
	system := `你是顶级创意前端图形程序员。请生成一个**单文件、零外部依赖、确定性时间驱动**的 HTML5 Canvas 动画网页，用于直接渲染成短视频。
硬性技术规范：
1. 必须包含 <canvas id="c" width="W" height="H"> 铺满 100% 视口，无滚动条、无外链字体或网络请求。
2. 必须暴露全局函数 window.__setTime = function(t, dur) { ... }，每次调用时严格根据当前秒数 t（0 到 dur）完整重绘画面，禁止依赖 Date.now() 决定主画面位置。
3. 为便于实时预览，末尾追加：if (typeof window.__MANUAL_RENDER__ === 'undefined') { const t0 = performance.now(); (function loop(now){ window.__setTime(((now - t0)/1000) % 12, 12); requestAnimationFrame(loop); })(t0); }
4. 画面构图需留出底部 22% 字幕安全区，视觉高级、有流畅节奏感。
5. 只输出完整的 <!doctype html>...</html> 代码，不要任何解释文字。`

	if extra := strings.TrimSpace(skillInstructions); extra != "" {
		system += "\n\n【专业动画 Skill 指导规范】\n" + extra
	}

	user := fmt.Sprintf("主题：%s\n视觉风格：%s（如像素艺术/极简矢量线条/几何动态排版等）\n画布尺寸：%dx%d\n视频总时长：%.1f 秒\n参考口播内容：%s",
		topic, visualStyle, width, height, durationSec, script)

	raw, err := c.chat(ctx, system, user, 0.75)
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

	system := `你是资深抖音与小红书短视频编导。你必须只返回一个严格合法的 JSON 对象，不要包含任何解释、前言或额外文字。
JSON 结构如下：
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
  "xhs_body": "小红书正文文案（分段清晰、自然有温度）",
  "xhs_tags": ["话题1", "话题2", "话题3", "话题4"]
}`

	if rule := strings.TrimSpace(req.CopySkillRule); rule != "" {
		system += "\n\n【文案 Skill 指导规则】\n" + rule
	}

	user := fmt.Sprintf(
		"主题：%s\n风格：%s\n语言：%s\n目标时长：约 %d 秒（中文约 %d 字，英文约 %d 词）\n建议分镜数：%d 个。\nvisual_keywords 必须使用简短准确的英文画面关键词（适合 Pexels/Pixabay 搜索）。\n额外要求：%s",
		topic, style, lang, dur, approxChars, approxChars, sceneCount, strings.TrimSpace(req.CustomPrompt),
	)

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
