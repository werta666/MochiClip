package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type AIVideoPlanRequest struct {
	Topic                  string `json:"topic"`
	Language               string `json:"language"`
	TargetDurationSec      int    `json:"targetDurationSec"`
	ClipDurationSec        int    `json:"clipDurationSec"`
	MinClipDurationSec     int    `json:"minClipDurationSec"`
	MaxClipDurationSec     int    `json:"maxClipDurationSec"`
	CopySkillRule          string `json:"copySkillRule"`
	StyleSkillName         string `json:"styleSkillName"`
	StyleSkillInstructions string `json:"styleSkillInstructions"`
	AudioFusionEnabled     bool   `json:"audioFusionEnabled"`
	CustomPrompt           string `json:"customPrompt"`
}

type AIVideoAsset struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Kind   string `json:"kind"` // character | scene | prop
	Prompt string `json:"prompt"`
	Needed bool   `json:"needed"`
}

type AIVideoShot struct {
	ID                 string   `json:"id"`
	Index              int      `json:"index"`
	Narration          string   `json:"narration"`
	KeyframePrompt     string   `json:"keyframePrompt"`
	VideoPrompt        string   `json:"videoPrompt"`
	DurationSec        int      `json:"durationSec"`
	RefAssetIDs        []string `json:"refAssetIDs"`
	AudioPrompt        string   `json:"audioPrompt"`
	ContinuityFromPrev bool     `json:"continuityFromPrev"`
	ContinuityReason   string   `json:"continuityReason"`
	Enabled            bool     `json:"enabled"`
}

type AIVideoPlan struct {
	StyleBible  string         `json:"styleBible"`
	Script      string         `json:"script"`
	DouyinTitle string         `json:"douyinTitle"`
	DouyinTags  []string       `json:"douyinTags"`
	XHSTitle    string         `json:"xhsTitle"`
	XHSTags     []string       `json:"xhsTags"`
	Assets      []AIVideoAsset `json:"assets"`
	Shots       []AIVideoShot  `json:"shots"`
}

// PlanAIVideoStoryboard creates a consistent AI video storyboard with a unified style bible,
// optional reference assets (character/scene/prop), and per-shot continuity detection.
func (c *Client) PlanAIVideoStoryboard(ctx context.Context, req AIVideoPlanRequest) (*AIVideoPlan, error) {
	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		return nil, errors.New("主题不能为空")
	}
	targetDur := req.TargetDurationSec
	if targetDur <= 0 {
		targetDur = 20
	}
	minClip := req.MinClipDurationSec
	if minClip <= 0 {
		minClip = 2
	}
	maxClip := req.MaxClipDurationSec
	if maxClip < minClip {
		maxClip = max(minClip, 10)
	}
	clipDur := req.ClipDurationSec
	if clipDur <= 0 {
		clipDur = 5
	}
	if clipDur < minClip {
		clipDur = minClip
	}
	if clipDur > maxClip {
		clipDur = maxClip
	}
	shotCount := max(2, min(10, (targetDur+clipDur-1)/clipDur))
	lang := strings.TrimSpace(req.Language)
	if lang == "" {
		lang = "zh-CN"
	}

	system := `你是顶级 AI 短片导演与分镜策划。你必须只返回一个严格合法的 JSON 对象，不要包含解释或额外文字。
JSON 结构如下：
{
  "style_bible": "全片统一的视觉风格圣经（英文为主，含画风、色板、光影、镜头质感、主角特征锚点，所有资产与分镜都会严格沿用）",
  "script": "可选完整口播旁白（音频融合开启时可直接用于配音朗读）",
  "douyin_title": "抖音吸睛标题（<=28字）",
  "douyin_tags": ["标签1", "标签2", "标签3"],
  "xhs_title": "小红书标题（<=20字）",
  "xhs_tags": ["话题1", "话题2", "话题3"],
  "assets": [
    {
      "id": "asset-1",
      "name": "资产名称（如：主角小满定妆照）",
      "kind": "character",
      "prompt": "详细英文生图提示词，必须融合 style_bible，干净背景无文字",
      "needed": true
    }
  ],
  "shots": [
    {
      "id": "shot-1",
      "index": 1,
      "narration": "该分镜对应的口播句子或字幕（音频融合关闭时也可简写画面意境）",
      "keyframe_prompt": "英文静态首帧关键帧生图提示词：描述该镜开场第1帧的静态构图、景别、光影与人物姿态，融合 style_bible，无文字水印",
      "video_prompt": "详细英文视频生成提示词，必须融合 style_bible 与具体动作/运镜/光影，不要文字水印",
      "duration_sec": 5,
      "ref_asset_ids": ["asset-1"],
      "audio_prompt": "可选人物台词或环境音效提示（如没有则留空字符串）",
      "continuity_from_prev": false,
      "continuity_reason": "若为 true，简短说明为何必须衔接上一镜尾帧（如：同场景同动作连续推进）；首镜必须为 false"
    }
  ]
}
策划准则：
1. assets 按需规划：需要固定人物形象/标志性场景/核心道具时给出 1-4 个关键资产（kind 为 character / scene / prop）；若纯文生视频即可完成，assets 可返回空数组 []。
   - 若 kind 为 character，prompt 必须写成标准【棚拍角色定妆设定表（Character Sheet）】：正面与微侧半身展示、纯净中性单色棚拍背景（solid clean studio background）、清晰锁死五官发型服饰材质与配色锚点，禁止杂乱环境背景和文字，避免污染下游分镜。
2. 每个 shot 都必须给出 keyframe_prompt（开场第1帧静态构图）与 video_prompt（动态运动与运镜），方便先出低成本首帧图审核一致性后再图生视频。
3. continuity_from_prev 必须理性判断：只有下一镜是上一镜的连续动作、同一机位续写或直接转场衔接时才设为 true（系统会自动等待上一镜生成并抽取尾帧作首帧）；独立新镜头设为 false 以便高速并行生成。
4. 首镜 continuity_from_prev 必须为 false。`

	if rule := strings.TrimSpace(req.CopySkillRule); rule != "" {
		system += "\n\n【主题内容 / 文案 Skill 指导规则】\n" + rule
	}
	if styleRule := strings.TrimSpace(req.StyleSkillInstructions); styleRule != "" {
		system += "\n\n【全片艺术风格 Skill 锁（必须写入 style_bible 并贯穿每个 asset 和 shot）】\n" + styleRule
	}

	audioHint := "关闭（可不强依赖旁白，靠画面与可选 audio_prompt 表达）"
	if req.AudioFusionEnabled {
		audioHint = "开启（必须输出连贯流畅的 script 及每镜对应的 narration）"
	}
	user := fmt.Sprintf(
		"主题：%s\n语言：%s\n目标总时长：约 %d 秒\n单镜时长范围：%d-%d 秒（默认 %d 秒/镜）\n建议分镜数：%d 镜\n全局艺术风格名称：%s\n音频融合：%s\n额外要求：%s",
		topic, lang, targetDur, minClip, maxClip, clipDur, shotCount,
		strings.TrimSpace(req.StyleSkillName), audioHint, strings.TrimSpace(req.CustomPrompt),
	)

	raw, err := c.chat(ctx, system, user, 0.65)
	if err != nil {
		return nil, err
	}
	return ParseAIVideoPlanJSON(raw, minClip, maxClip, clipDur)
}

type rawAIVideoPlan struct {
	StyleBible  string   `json:"style_bible"`
	Script      string   `json:"script"`
	DouyinTitle string   `json:"douyin_title"`
	DouyinTags  []string `json:"douyin_tags"`
	XHSTitle    string   `json:"xhs_title"`
	XHSTags     []string `json:"xhs_tags"`
	Assets      []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Kind   string `json:"kind"`
		Prompt string `json:"prompt"`
		Needed *bool  `json:"needed"`
	} `json:"assets"`
	Shots []struct {
		ID                 string   `json:"id"`
		Index              int      `json:"index"`
		Narration          string   `json:"narration"`
		KeyframePrompt     string   `json:"keyframe_prompt"`
		VideoPrompt        string   `json:"video_prompt"`
		DurationSec        int      `json:"duration_sec"`
		RefAssetIDs        []string `json:"ref_asset_ids"`
		AudioPrompt        string   `json:"audio_prompt"`
		ContinuityFromPrev bool     `json:"continuity_from_prev"`
		ContinuityReason   string   `json:"continuity_reason"`
	} `json:"shots"`
}

// ParseAIVideoPlanJSON parses and normalizes an AI video storyboard plan returned by the LLM.
func ParseAIVideoPlanJSON(raw string, minClip, maxClip, defaultClip int) (*AIVideoPlan, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```JSON")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)

	start := strings.IndexByte(s, '{')
	end := strings.LastIndexByte(s, '}')
	if start == -1 || end == -1 || end <= start {
		return nil, errors.New("未找到有效分镜 JSON 对象")
	}
	s = s[start : end+1]

	var rp rawAIVideoPlan
	if err := json.Unmarshal([]byte(s), &rp); err != nil {
		return nil, fmt.Errorf("解析分镜 JSON 失败: %w", err)
	}
	if len(rp.Shots) == 0 {
		return nil, errors.New("AI 返回的分镜列表为空")
	}
	if minClip <= 0 {
		minClip = 1
	}
	if maxClip < minClip {
		maxClip = max(minClip, 30)
	}
	if defaultClip < minClip || defaultClip > maxClip {
		defaultClip = minClip
	}

	plan := &AIVideoPlan{
		StyleBible:  strings.TrimSpace(rp.StyleBible),
		Script:      strings.TrimSpace(rp.Script),
		DouyinTitle: strings.TrimSpace(rp.DouyinTitle),
		DouyinTags:  rp.DouyinTags,
		XHSTitle:    strings.TrimSpace(rp.XHSTitle),
		XHSTags:     rp.XHSTags,
		Assets:      make([]AIVideoAsset, 0, len(rp.Assets)),
		Shots:       make([]AIVideoShot, 0, len(rp.Shots)),
	}

	assetIDs := make(map[string]bool)
	for i, a := range rp.Assets {
		prompt := strings.TrimSpace(a.Prompt)
		if prompt == "" {
			continue
		}
		id := strings.TrimSpace(a.ID)
		if id == "" {
			id = fmt.Sprintf("asset-%d", i+1)
		}
		kind := strings.ToLower(strings.TrimSpace(a.Kind))
		switch kind {
		case "character", "scene", "prop":
		default:
			kind = "scene"
		}
		needed := true
		if a.Needed != nil {
			needed = *a.Needed
		}
		name := strings.TrimSpace(a.Name)
		if name == "" {
			name = id
		}
		assetIDs[id] = true
		plan.Assets = append(plan.Assets, AIVideoAsset{
			ID:     id,
			Name:   name,
			Kind:   kind,
			Prompt: prompt,
			Needed: needed,
		})
	}

	var scriptParts []string
	for i, sh := range rp.Shots {
		vp := strings.TrimSpace(sh.VideoPrompt)
		if vp == "" {
			continue
		}
		id := strings.TrimSpace(sh.ID)
		if id == "" {
			id = fmt.Sprintf("shot-%d", i+1)
		}
		dur := sh.DurationSec
		if dur <= 0 {
			dur = defaultClip
		}
		if dur < minClip {
			dur = minClip
		}
		if dur > maxClip {
			dur = maxClip
		}
		validRefs := make([]string, 0, len(sh.RefAssetIDs))
		for _, rid := range sh.RefAssetIDs {
			rid = strings.TrimSpace(rid)
			if assetIDs[rid] {
				validRefs = append(validRefs, rid)
			}
		}
		cont := sh.ContinuityFromPrev
		reason := strings.TrimSpace(sh.ContinuityReason)
		if len(plan.Shots) == 0 {
			cont = false
			reason = ""
		}
		narr := strings.TrimSpace(sh.Narration)
		if narr != "" {
			scriptParts = append(scriptParts, narr)
		}
		kfPrompt := strings.TrimSpace(sh.KeyframePrompt)
		if kfPrompt == "" {
			kfPrompt = vp
		}
		plan.Shots = append(plan.Shots, AIVideoShot{
			ID:                 id,
			Index:              len(plan.Shots) + 1,
			Narration:          narr,
			KeyframePrompt:     kfPrompt,
			VideoPrompt:        vp,
			DurationSec:        dur,
			RefAssetIDs:        validRefs,
			AudioPrompt:        strings.TrimSpace(sh.AudioPrompt),
			ContinuityFromPrev: cont,
			ContinuityReason:   reason,
			Enabled:            true,
		})
	}
	if len(plan.Shots) == 0 {
		return nil, errors.New("AI 返回的分镜缺少有效 video_prompt")
	}
	if plan.Script == "" && len(scriptParts) > 0 {
		plan.Script = strings.Join(scriptParts, "")
	}
	return plan, nil
}
