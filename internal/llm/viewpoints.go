package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// ViewpointItemDraft represents one viral viewpoint entry inside a categorized group.
type ViewpointItemDraft struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Hook    string `json:"hook"`
	Trivia  string `json:"trivia"`
}

// ViewpointGroup represents a categorized section such as "A 基础养狗常识".
type ViewpointGroup struct {
	Label string               `json:"label"`
	Items []ViewpointItemDraft `json:"items"`
}

// ViewpointLibraryDraft matches the structured Markdown viewpoint library format.
type ViewpointLibraryDraft struct {
	Name        string           `json:"name"`
	Positioning string           `json:"positioning"`
	Boundaries  string           `json:"boundaries"`
	ItemFormat  string           `json:"itemFormat"`
	Description string           `json:"description"`
	Groups      []ViewpointGroup `json:"groups"`
}

// GenerateViewpointsRequest configures batch viewpoint generation via LLM.
type GenerateViewpointsRequest struct {
	Topic       string   `json:"topic"`
	Positioning string   `json:"positioning"`
	Boundaries  string   `json:"boundaries"`
	ItemFormat  string   `json:"itemFormat"`
	GroupLabels []string `json:"groupLabels"`
	CountPerGrp int      `json:"countPerGroup"`
	ExtraPrompt string   `json:"extraPrompt"`
}

var (
	mdNumberedRe = regexp.MustCompile(`^\d+[.、)）]\s*(.+)$`)
	mdBulletRe   = regexp.MustCompile(`^[-*•]\s+(.+)$`)
	mdHeadingRe  = regexp.MustCompile(`^(#{1,3})\s+(.+)$`)
)

// GenerateViewpoints generates a categorized viral viewpoint library in JSON format.
func (c *Client) GenerateViewpoints(ctx context.Context, req GenerateViewpointsRequest) (*ViewpointLibraryDraft, error) {
	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		return nil, errors.New("观点库主题不能为空")
	}
	count := req.CountPerGrp
	if count <= 0 {
		count = 8
	}
	if count > 30 {
		count = 30
	}
	itemFormat := strings.TrimSpace(req.ItemFormat)
	if itemFormat == "" {
		itemFormat = "一句话观点——钩子/冷知识"
	}
	groupsText := "请按内容价值划分为 A/B/C 三大类（例如：A 基础高频常识、B 反常识避坑与纠偏、C 进阶实操与冷知识）。"
	if len(req.GroupLabels) > 0 {
		cleaned := make([]string, 0, len(req.GroupLabels))
		for _, g := range req.GroupLabels {
			if t := strings.TrimSpace(g); t != "" {
				cleaned = append(cleaned, t)
			}
		}
		if len(cleaned) > 0 {
			groupsText = "请严格使用以下分组标签：" + strings.Join(cleaned, "、") + "。"
		}
	}

	system := `你是资深短视频选题策划与爆款观点库主理人。请输出一套可直接用于批量生产短视频的分类观点库。
只返回一个严格合法的 JSON 对象，不要任何解释、Markdown 代码围栏或多余文字：
{
  "name": "观点库名称（如：小狗开饭啦 观点库）",
  "positioning": "账号定位（一句话明确人设、受众与核心价值）",
  "boundaries": "内容边界（明确只讲什么、绝不碰什么红线）",
  "itemFormat": "一句话观点——钩子/冷知识",
  "description": "使用说明或选题节奏建议",
  "groups": [
    {
      "label": "A 基础常识",
      "items": [
        {
          "title": "短标题（<=16字）",
          "content": "一句话核心观点（可直接作视频选题/开头）",
          "hook": "反常识钩子或情绪痛点（接在破折号——后）",
          "trivia": "可验证的冷知识/数据/原理补充"
        }
      ]
    }
  ]
}
写作要求：
1. 每条观点必须具体、反直觉、有信息差，严禁空洞鸡汤和教科书废话。
2. content 简明有力，hook 自带停滑效果，trivia 提供让人愿意点赞收藏的硬核细节。
3. 条目风格统一为「一句话观点——钩子/冷知识」。`

	var b strings.Builder
	fmt.Fprintf(&b, "主题/账号：%s\n", topic)
	if p := strings.TrimSpace(req.Positioning); p != "" {
		fmt.Fprintf(&b, "账号定位：%s\n", p)
	}
	if bd := strings.TrimSpace(req.Boundaries); bd != "" {
		fmt.Fprintf(&b, "内容边界：%s\n", bd)
	}
	fmt.Fprintf(&b, "条目格式：%s\n", itemFormat)
	fmt.Fprintf(&b, "分组要求：%s\n", groupsText)
	fmt.Fprintf(&b, "每组数量：%d 条\n", count)
	if ex := strings.TrimSpace(req.ExtraPrompt); ex != "" {
		fmt.Fprintf(&b, "额外要求：%s\n", ex)
	}

	raw, err := c.chat(ctx, system, b.String(), 0.75)
	if err != nil {
		return nil, err
	}
	draft, err := ParseViewpointsJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("解析观点库 JSON 失败: %w", err)
	}
	if draft.Name == "" {
		draft.Name = topic + " 观点库"
	}
	if draft.ItemFormat == "" {
		draft.ItemFormat = itemFormat
	}
	return draft, nil
}

// ParseViewpointsJSON strips optional code fences and validates a ViewpointLibraryDraft JSON object.
func ParseViewpointsJSON(raw string) (*ViewpointLibraryDraft, error) {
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

	var draft ViewpointLibraryDraft
	if err := json.Unmarshal([]byte(s), &draft); err != nil {
		return nil, err
	}
	draft.Name = strings.TrimSpace(draft.Name)
	draft.Positioning = strings.TrimSpace(draft.Positioning)
	draft.Boundaries = strings.TrimSpace(draft.Boundaries)
	draft.ItemFormat = strings.TrimSpace(draft.ItemFormat)
	draft.Description = strings.TrimSpace(draft.Description)

	cleanedGroups := make([]ViewpointGroup, 0, len(draft.Groups))
	for _, g := range draft.Groups {
		label := strings.TrimSpace(g.Label)
		if label == "" {
			label = "默认分组"
		}
		items := make([]ViewpointItemDraft, 0, len(g.Items))
		for _, it := range g.Items {
			it.Title = strings.TrimSpace(it.Title)
			it.Content = strings.TrimSpace(it.Content)
			it.Hook = strings.TrimSpace(it.Hook)
			it.Trivia = strings.TrimSpace(it.Trivia)
			if it.Content == "" && it.Title != "" {
				it.Content = it.Title
			}
			if it.Title == "" && it.Content != "" {
				it.Title = truncateRunesSimple(it.Content, 18)
			}
			if it.Content == "" {
				continue
			}
			items = append(items, it)
		}
		if len(items) > 0 {
			cleanedGroups = append(cleanedGroups, ViewpointGroup{Label: label, Items: items})
		}
	}
	if len(cleanedGroups) == 0 {
		return nil, errors.New("观点库结果缺少有效条目")
	}
	draft.Groups = cleanedGroups
	return &draft, nil
}

// ExportViewpointsMarkdown formats a viewpoint library in the structured Markdown style:
// # 名称 + > 定位/边界/格式 + ## A/B/C 分组 + 编号条目「一句话观点——钩子/冷知识」.
func ExportViewpointsMarkdown(lib ViewpointLibraryDraft) string {
	var b strings.Builder
	name := strings.TrimSpace(lib.Name)
	if name == "" {
		name = "观点库"
	}
	fmt.Fprintf(&b, "# %s\n\n", name)

	hasMeta := false
	if v := strings.TrimSpace(lib.Positioning); v != "" {
		fmt.Fprintf(&b, "> **账号定位**：%s\n", v)
		hasMeta = true
	}
	if v := strings.TrimSpace(lib.Boundaries); v != "" {
		fmt.Fprintf(&b, "> **内容边界**：%s\n", v)
		hasMeta = true
	}
	if v := strings.TrimSpace(lib.ItemFormat); v != "" {
		fmt.Fprintf(&b, "> **条目格式**：%s\n", v)
		hasMeta = true
	}
	if hasMeta {
		b.WriteByte('\n')
	}
	if desc := strings.TrimSpace(lib.Description); desc != "" {
		fmt.Fprintf(&b, "%s\n\n", desc)
	}

	for gi, g := range lib.Groups {
		label := strings.TrimSpace(g.Label)
		if label == "" {
			label = fmt.Sprintf("%c 分组", 'A'+gi)
		}
		fmt.Fprintf(&b, "## %s\n\n", label)
		for i, it := range g.Items {
			line := formatViewpointLine(it)
			if line == "" {
				continue
			}
			fmt.Fprintf(&b, "%d. %s\n", i+1, line)
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

func formatViewpointLine(it ViewpointItemDraft) string {
	content := strings.TrimSpace(it.Content)
	if content == "" {
		content = strings.TrimSpace(it.Title)
	}
	if content == "" {
		return ""
	}
	hook := strings.TrimSpace(it.Hook)
	trivia := strings.TrimSpace(it.Trivia)
	switch {
	case hook != "" && trivia != "":
		return fmt.Sprintf("%s——%s / 冷知识：%s", content, hook, trivia)
	case hook != "":
		return fmt.Sprintf("%s——%s", content, hook)
	case trivia != "":
		return fmt.Sprintf("%s——冷知识：%s", content, trivia)
	default:
		return content
	}
}

// ParseViewpointsMarkdown parses both structured viewpoint library Markdown (header metadata +
// ## A/B/C groups + numbered "观点——钩子 / 冷知识：..." items) and plain bullet/numbered lists.
func ParseViewpointsMarkdown(md string) (*ViewpointLibraryDraft, error) {
	text := strings.ReplaceAll(md, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")

	draft := &ViewpointLibraryDraft{}
	groupIdx := make(map[string]int)
	var currentGroup string
	var descLines []string
	seenGroup := false

	ensureGroup := func(label string) int {
		label = strings.TrimSpace(label)
		if label == "" {
			label = "默认分组"
		}
		if idx, ok := groupIdx[label]; ok {
			return idx
		}
		groupIdx[label] = len(draft.Groups)
		draft.Groups = append(draft.Groups, ViewpointGroup{Label: label})
		return groupIdx[label]
	}

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" || line == "---" || line == "***" {
			continue
		}

		// Metadata blockquote lines (> **账号定位**：... / > 定位：...)
		if strings.HasPrefix(line, ">") {
			metaLine := strings.TrimSpace(strings.TrimPrefix(line, ">"))
			if applyViewpointMeta(draft, metaLine) {
				continue
			}
			if !seenGroup {
				descLines = append(descLines, metaLine)
			}
			continue
		}

		// Headings (# Library Name, ## A Group, ### SubGroup)
		if m := mdHeadingRe.FindStringSubmatch(line); len(m) == 3 {
			level := len(m[1])
			title := strings.TrimSpace(m[2])
			if level == 1 && draft.Name == "" {
				draft.Name = title
				continue
			}
			if title != "" {
				currentGroup = title
				seenGroup = true
				ensureGroup(currentGroup)
			}
			continue
		}

		// Plain metadata key-value before groups
		if !seenGroup && applyViewpointMeta(draft, line) {
			continue
		}

		// Numbered or bullet item
		itemText := ""
		if m := mdNumberedRe.FindStringSubmatch(line); len(m) == 2 {
			itemText = strings.TrimSpace(m[1])
		} else if m := mdBulletRe.FindStringSubmatch(line); len(m) == 2 {
			itemText = strings.TrimSpace(m[1])
		}
		if itemText != "" {
			if !seenGroup {
				currentGroup = "默认分组"
				seenGroup = true
			}
			idx := ensureGroup(currentGroup)
			draft.Groups[idx].Items = append(draft.Groups[idx].Items, parseViewpointItemText(itemText))
			continue
		}

		if !seenGroup {
			descLines = append(descLines, line)
		}
	}

	// Remove empty groups (e.g. a section heading without items).
	nonEmpty := make([]ViewpointGroup, 0, len(draft.Groups))
	for _, g := range draft.Groups {
		if len(g.Items) > 0 {
			nonEmpty = append(nonEmpty, g)
		}
	}
	draft.Groups = nonEmpty
	draft.Description = strings.TrimSpace(strings.Join(descLines, "\n"))

	if len(draft.Groups) == 0 {
		return nil, errors.New("未在 Markdown 中解析到任何观点条目")
	}
	if draft.Name == "" {
		draft.Name = "导入观点库"
	}
	if draft.ItemFormat == "" {
		draft.ItemFormat = "一句话观点——钩子/冷知识"
	}
	return draft, nil
}

func applyViewpointMeta(d *ViewpointLibraryDraft, line string) bool {
	cleaned := strings.ReplaceAll(line, "**", "")
	cleaned = strings.TrimLeft(cleaned, "-*• ")
	for _, sep := range []string{"：", ":"} {
		idx := strings.Index(cleaned, sep)
		if idx <= 0 {
			continue
		}
		k := strings.TrimSpace(cleaned[:idx])
		v := strings.TrimSpace(cleaned[idx+len(sep):])
		switch k {
		case "账号定位", "定位":
			d.Positioning = v
			return true
		case "内容边界", "边界":
			d.Boundaries = v
			return true
		case "条目格式", "格式":
			d.ItemFormat = v
			return true
		case "名称", "库名":
			if d.Name == "" {
				d.Name = v
			}
			return true
		}
	}
	return false
}

func parseViewpointItemText(raw string) ViewpointItemDraft {
	s := strings.TrimSpace(raw)
	content := s
	hook := ""
	trivia := ""

	// Split primary viewpoint from hook/trivia on em-dash pair or double hyphen.
	for _, sep := range []string{"——", "—", " -- "} {
		if idx := strings.Index(s, sep); idx > 0 {
			content = strings.TrimSpace(s[:idx])
			tail := strings.TrimSpace(s[idx+len(sep):])
			hook, trivia = splitHookAndTrivia(tail)
			break
		}
	}
	if hook == "" && trivia == "" {
		if idx := strings.Index(s, "｜冷知识："); idx > 0 {
			content = strings.TrimSpace(s[:idx])
			trivia = strings.TrimSpace(s[idx+len("｜冷知识："):])
		} else if idx := strings.Index(s, "|冷知识:"); idx > 0 {
			content = strings.TrimSpace(s[:idx])
			trivia = strings.TrimSpace(s[idx+len("|冷知识:"):])
		}
	}

	content = strings.ReplaceAll(content, "**", "")
	content = strings.TrimSpace(content)
	hook = strings.TrimSpace(hook)
	trivia = strings.TrimSpace(trivia)

	return ViewpointItemDraft{
		Title:   truncateRunesSimple(content, 18),
		Content: content,
		Hook:    hook,
		Trivia:  trivia,
	}
}

func splitHookAndTrivia(tail string) (hook, trivia string) {
	tail = strings.TrimSpace(tail)
	if tail == "" {
		return "", ""
	}
	for _, marker := range []string{" / 冷知识：", "/冷知识：", "｜冷知识：", "|冷知识：", " / 冷知识:", "/冷知识:"} {
		if idx := strings.Index(tail, marker); idx >= 0 {
			return strings.TrimSpace(tail[:idx]), strings.TrimSpace(tail[idx+len(marker):])
		}
	}
	for _, prefix := range []string{"冷知识：", "冷知识:"} {
		if strings.HasPrefix(tail, prefix) {
			return "", strings.TrimSpace(strings.TrimPrefix(tail, prefix))
		}
	}
	return tail, ""
}

func truncateRunesSimple(s string, maxLen int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= maxLen {
		return string(r)
	}
	return string(r[:maxLen])
}
