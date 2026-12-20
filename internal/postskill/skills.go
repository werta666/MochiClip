package postskill

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"strings"

	"mochiclip/internal/llm"
)

type Skill struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	SourceRef   string `json:"sourceRef"`
	Platform    string `json:"platform"`
	Description string `json:"description"`
	SystemRule  string `json:"-"`
}

type SlideCard struct {
	Role          string   `json:"role"` // cover | content | summary
	Headline      string   `json:"headline"`
	Bullets       []string `json:"bullets"`
	ImagePromptEN string   `json:"image_prompt_en"`
	ImagePromptZH string   `json:"image_prompt_zh"`
}

type PostPlan struct {
	TitleCandidates []string    `json:"title_candidates"`
	PolishedTitle   string      `json:"polished_title"`
	Body            string      `json:"body"`
	Tags            []string    `json:"tags"`
	ComplianceNotes []string    `json:"compliance_notes"`
	Slides          []SlideCard `json:"slides"`
}

type GeneratePostRequest struct {
	Topic            string `json:"topic"`
	Draft            string `json:"draft"`
	SkillID          string `json:"skillID"`
	CustomSystemRule string `json:"customSystemRule"`
	Platform         string `json:"platform"` // xiaohongshu | douyin | multi
	SlideCount       int    `json:"slideCount"`
	ImageStyle       string `json:"imageStyle"` // ins极简 | 苹果科技感 | 胶片素人感 | 扁平插画
}

// BuiltinSkills distills top GitHub Xiaohongshu / social posting & image-prompt skills.
func BuiltinSkills() []Skill {
	return []Skill{
		{
			ID:          "xhs_koc",
			Name:        "小红书 KOC 爆款种草",
			SourceRef:   "灵感源自 JuneYaooo/xhs-writer-skill & redfox-community",
			Platform:    "xiaohongshu",
			Description: "5类高点击标题公式 + 去AI味KOC真实口吻 + Emoji节奏 + SEO埋词 + 违禁词自检",
			SystemRule: `你是顶级小红书 KOC 内容主理人，严格遵守以下爆款写作心法：
1. 彻底去除“AI说明书味”，像真人朋友聊天，真诚克制有细节。
2. title_candidates 必须给出 5 个不同角度的标题（<=20字）：痛点反差型、数字清单型、好奇悬念型、过来人避坑型、直接利他型。
3. 正文采用“黄金3行钩子 + 短段落Emoji呼吸感排版 + 实操干货 + 温和互动结尾”，自然埋入搜索长尾词。
4. compliance_notes 主动标注应避开的绝对化/极限违禁词（如“第一”“根治”“全网最低”）并确认正文已规避。
5. slides 拆解为 1 张封面 + N-1 张 3:4 内容卡片，每张给出可直接用于 FLUX/GPT-Image/Midjourney 的高质感英文 image_prompt_en（含主体、构图、自然光、3:4竖版、高级素人质感）及中文说明。`,
		},
		{
			ID:          "baoyu_cards",
			Name:        "宝玉风高颜值干货图卡",
			SourceRef:   "灵感源自 JimLiu/baoyu-skills",
			Platform:    "xiaohongshu",
			Description: "结构化 3:4 知识卡片体系：强视觉封面大字 + 极简高信息密度要点卡 + 统一视觉Prompt",
			SystemRule: `你是顶级视觉知识卡片与长文拆解专家（Baoyu 风格）：
1. 把复杂主题提炼成极其清爽、一眼看懂的 3:4 知识信息卡片体系（1张主视觉封面 + 多张分点知识卡 + 1张总结行动卡）。
2. 每张卡片的 headline <= 14字，bullets 为 3~4 条极简金句（每条 <= 24字），信息密度高、绝不啰嗦。
3. image_prompt_en 保持整套图卡的视觉一致性（Apple/Swiss editorial minimalism, clean warm paper or soft neutral studio backdrop, natural diffused lighting, 3:4 aspect ratio, no garbled text）。`,
		},
		{
			ID:          "koc_review",
			Name:        "素人真实测评 / 避坑清单",
			SourceRef:   "灵感源自 redfox-community-dsh",
			Platform:    "xiaohongshu",
			Description: "先说缺点再说优点、真实使用场景细节、高收藏高评论转化结构",
			SystemRule: `你是高信任度测评博主，专写高收藏避坑图文：
1. 标题突出“实测X天/真话/劝退与真香”，拒绝浮夸吹捧。
2. 正文结构：真实痛点引入 -> 3个真实亮点（带具体数据或细节）-> 2个诚实不足/适用人群 -> 选购或使用建议。
3. 配图提示词强调“真实桌面/手持自然光实拍感（authentic candid lifestyle photography, soft window light, 3:4）”而非假塑料商业图。`,
		},
		{
			ID:          "prompt_master",
			Name:        "生图提示词大师",
			SourceRef:   "灵感源自 TanShilongMario/PromptSkill4image",
			Platform:    "xiaohongshu",
			Description: "把粗糙想法拆解为 [主体+环境+光影+镜头+风格] 专业双语生图 Prompt，适配 FLUX/Midjourney/GPT-Image",
			SystemRule: `你是专业视觉导演与 AI 生图提示词工程师：
1. 根据主题和草稿，不仅润色高质感配文，更把每一张配图拆解为专业级英文生图提示词：[Subject] + [Environment & Props] + [Lighting & Color Palette] + [Camera Lens & Framing] + [Art Style & Texture] + 3:4 vertical composition。
2. 确保 image_prompt_en 精准、克制、无矛盾词，直接丢给 FLUX / GPT-Image / DALL-E 3 / Midjourney 就能出大片。`,
		},
		{
			ID:          "multi_platform",
			Name:        "多平台矩阵一键适配",
			SourceRef:   "小红书 + 抖音图文 + 朋友圈统一改写",
			Platform:    "multi",
			Description: "同一主题同时生成小红书种草版、抖音强节奏版与朋友圈精简版，配套统一封面与配图词",
			SystemRule: `你是全平台新媒体矩阵总编：
1. title_candidates 同时给出适配小红书、抖音图文、视频号/朋友圈的 5 个标题。
2. body 中用清晰小标题分出【小红书版】【抖音图文版】【朋友圈精简版】，各自匹配平台语感与节奏。
3. slides 生成兼顾 3:4 与 9:16 中心构图安全的配图方案与中英文生图提示词。`,
		},
	}
}

func FindSkill(id string) Skill {
	skills := BuiltinSkills()
	for _, s := range skills {
		if s.ID == id {
			return s
		}
	}
	return skills[0]
}

// GeneratePost uses the configured LLM + chosen top Posting Skill to polish copy and build slide image prompts.
func GeneratePost(ctx context.Context, client *llm.Client, req GeneratePostRequest) (*PostPlan, error) {
	topic := strings.TrimSpace(req.Topic)
	draft := strings.TrimSpace(req.Draft)
	if topic == "" && draft == "" {
		return nil, errors.New("请输入图文主题或原始草稿")
	}
	slideCount := req.SlideCount
	if slideCount < 2 {
		slideCount = 4
	}
	if slideCount > 8 {
		slideCount = 8
	}
	skillRule := strings.TrimSpace(req.CustomSystemRule)
	if skillRule == "" {
		skillRule = FindSkill(req.SkillID).SystemRule
	}
	imgStyle := strings.TrimSpace(req.ImageStyle)
	if imgStyle == "" {
		imgStyle = "苹果极简高级感"
	}

	system := skillRule + `

你必须严格只返回一个合法 JSON 对象，禁止输出任何额外说明或 markdown 前后缀。JSON Schema 如下：
{
  "title_candidates": ["备选标题1", "备选标题2", "备选标题3", "备选标题4", "备选标题5"],
  "polished_title": "精选最佳主标题",
  "body": "完整润色后的正文（带清晰分段与克制Emoji）",
  "tags": ["话题1", "话题2", "话题3", "话题4", "话题5"],
  "compliance_notes": ["违禁词自检说明1"],
  "slides": [
    {
      "role": "cover",
      "headline": "卡片主标题（<=14字）",
      "bullets": ["要点1", "要点2", "要点3"],
      "image_prompt_en": "Detailed high-craft English image generation prompt...",
      "image_prompt_zh": "中文画面构图说明"
    }
  ]
}`

	user := fmt.Sprintf("主题：%s\n原始草稿/素材要点：%s\n目标平台：%s\n期望配图张数：%d 张（第1张为 cover，其余为 content/summary）\n期望视觉风格：%s",
		topic, draft, req.Platform, slideCount, imgStyle)

	raw, err := client.ChatRaw(ctx, system, user, 0.75)
	if err != nil {
		return nil, err
	}
	return ParsePostPlanJSON(raw)
}

func ParsePostPlanJSON(raw string) (*PostPlan, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```JSON")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	start := strings.IndexByte(s, '{')
	end := strings.LastIndexByte(s, '}')
	if start == -1 || end == -1 || end <= start {
		return nil, errors.New("未找到有效图文 JSON 输出")
	}
	var plan PostPlan
	if err := json.Unmarshal([]byte(s[start:end+1]), &plan); err != nil {
		return nil, err
	}
	if plan.PolishedTitle == "" && len(plan.TitleCandidates) > 0 {
		plan.PolishedTitle = plan.TitleCandidates[0]
	}
	if len(plan.Slides) == 0 {
		plan.Slides = []SlideCard{{
			Role:          "cover",
			Headline:      plan.PolishedTitle,
			Bullets:       []string{"核心亮点一目了然"},
			ImagePromptEN: "Minimalist Apple editorial card background, soft natural daylight, 3:4 vertical",
			ImagePromptZH: "苹果极简高级感主视觉封面",
		}}
	}
	return &plan, nil
}

// BuildOfflineCardHTML renders an Apple-aesthetic 3:4 (1080x1440) typographic info card
// so users can export crisp Xiaohongshu carousel PNGs even without an Image Gen API key.
func BuildOfflineCardHTML(slide SlideCard, index, total int, topic, tagLine string) string {
	isCover := slide.Role == "cover" || index == 0
	bg := "#F5F5F7"
	cardBg := "#FFFFFF"
	ink := "#1D1D1F"
	subInk := "#6E6E73"
	accent := "#007AFF"
	if isCover {
		bg = "linear-gradient(155deg, #16181F 0%, #1F2638 55%, #0D1017 100%)"
		cardBg = "rgba(255,255,255,0.06)"
		ink = "#F5F5F7"
		subInk = "rgba(245,245,247,0.72)"
		accent = "#0A84FF"
	}

	var bulletHTML strings.Builder
	for i, b := range slide.Bullets {
		fmt.Fprintf(&bulletHTML, `<div class="item"><span class="num">%02d</span><span class="txt">%s</span></div>`,
			i+1, html.EscapeString(b))
	}

	badge := fmt.Sprintf("SLIDE %02d / %02d", index+1, max(1, total))
	if isCover {
		badge = "FEATURED GUIDE"
	}

	return fmt.Sprintf(`<!doctype html>
<html><head><meta charset="utf-8"><style>
*{box-sizing:border-box;margin:0;padding:0;}
body{
  width:1080px;height:1440px;overflow:hidden;
  background:%s;color:%s;
  font-family:-apple-system,BlinkMacSystemFont,"SF Pro Display","PingFang SC","Microsoft YaHei UI",sans-serif;
  padding:84px;display:flex;flex-direction:column;justify-content:space-between;
}
.top{display:flex;justify-content:space-between;align-items:center;}
.pill{
  font-size:22px;font-weight:600;letter-spacing:0.12em;
  color:%s;background:rgba(10,132,255,0.14);
  padding:12px 24px;border-radius:999px;
}
.topic{font-size:24px;color:%s;font-weight:500;}
.main{margin:auto 0;display:flex;flex-direction:column;gap:42px;}
h1{
  font-size:%dpx;line-height:1.22;font-weight:700;letter-spacing:-0.02em;
}
.list{display:flex;flex-direction:column;gap:24px;}
.item{
  display:flex;align-items:flex-start;gap:24px;
  background:%s;padding:30px 34px;border-radius:24px;
  border:1px solid rgba(128,128,128,0.14);
}
.num{font-size:26px;font-weight:700;color:%s;font-variant-numeric:tabular-nums;padding-top:4px;}
.txt{font-size:32px;line-height:1.5;font-weight:500;}
.foot{
  display:flex;justify-content:space-between;align-items:center;
  padding-top:32px;border-top:1px solid rgba(128,128,128,0.18);
  font-size:24px;color:%s;
}
</style></head><body>
  <div class="top">
    <span class="pill">%s</span>
    <span class="topic">%s</span>
  </div>
  <div class="main">
    <h1>%s</h1>
    <div class="list">%s</div>
  </div>
  <div class="foot">
    <span>%s</span>
    <span>MochiClip Studio</span>
  </div>
</body></html>`,
		bg, ink,
		accent, subInk,
		func() int {
			if isCover {
				return 86
			}
			return 68
		}(),
		cardBg, accent, subInk,
		html.EscapeString(badge),
		html.EscapeString(topic),
		html.EscapeString(slide.Headline),
		bulletHTML.String(),
		html.EscapeString(tagLine),
	)
}
