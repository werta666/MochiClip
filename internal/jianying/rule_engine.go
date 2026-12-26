package jianying

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// EditRule defines deterministic, reusable Jianying Pro automated editing rules.
type EditRule struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Description        string  `json:"description"`
	Width              int     `json:"width"`
	Height             int     `json:"height"`
	FPS                float64 `json:"fps"`
	TailPadSec         float64 `json:"tailPadSec"`
	GapMs              int     `json:"gapMs"`
	MinClipSec         float64 `json:"minClipSec"`
	MaxClipSec         float64 `json:"maxClipSec"`
	VoiceRate          string  `json:"voiceRate"`
	BGMPath            string  `json:"bgmPath"`
	BGMVolume          float64 `json:"bgmVolume"`
	CloudMusicID       string  `json:"cloudMusicID"`
	CloudTextStyleID   string  `json:"cloudTextStyleID"`
	SubtitleFontSize   float64 `json:"subtitleFontSize"`
	SubtitleColor      string  `json:"subtitleColor"`
	BorderColor        string  `json:"borderColor"`
	BorderWidth        float64 `json:"borderWidth"`
	SubtitlePosY       float64 `json:"subtitlePosY"`
	MaxCharsPerLine    int     `json:"maxCharsPerLine"`
	TitleEnabled       bool    `json:"titleEnabled"`
	TitleFontSize      float64 `json:"titleFontSize"`
	TitleColor         string  `json:"titleColor"`
	TitlePosY          float64 `json:"titlePosY"`
	DisclaimerEnabled  bool    `json:"disclaimerEnabled"`
	DisclaimerText     string  `json:"disclaimerText"`
	DisclaimerFontSize float64 `json:"disclaimerFontSize"`
	DisclaimerPosY     float64 `json:"disclaimerPosY"`
	IsBuiltin          bool    `json:"isBuiltin"`
}

// DefaultEditRules returns 3 ready-to-use automated Jianying rule presets.
func DefaultEditRules() []EditRule {
	return []EditRule{
		{
			ID:                 "rule-vertical-viral",
			Name:               "竖屏爆款口播规则",
			Description:        "1080×1920 竖屏快节奏口播，白字黑边安全区字幕，每镜 2.5–4.5s，句间停顿 160ms",
			Width:              1080,
			Height:             1920,
			FPS:                30,
			TailPadSec:         0.6,
			GapMs:              160,
			MinClipSec:         2.5,
			MaxClipSec:         4.5,
			VoiceRate:          "+10%",
			BGMVolume:          0.18,
			SubtitleFontSize:   6.0,
			SubtitleColor:      "#FFFFFF",
			BorderColor:        "#000000",
			BorderWidth:        40,
			SubtitlePosY:       -0.58,
			MaxCharsPerLine:    16,
			TitleEnabled:       true,
			TitleFontSize:      8.5,
			TitleColor:         "#FFDE00",
			TitlePosY:          0.62,
			DisclaimerEnabled:  false,
			DisclaimerText:     "仅供娱乐，理性参考",
			DisclaimerFontSize: 3.5,
			DisclaimerPosY:     0.86,
			IsBuiltin:          true,
		},
		{
			ID:                 "rule-horizontal-emotion",
			Name:               "横屏情感电影规则",
			Description:        "1920×1080 横屏情感/叙事，黄字黑边宽屏字幕，节奏舒缓 4–7s/镜，尾帧保留 1s",
			Width:              1920,
			Height:             1080,
			FPS:                30,
			TailPadSec:         1.0,
			GapMs:              220,
			MinClipSec:         4.0,
			MaxClipSec:         7.0,
			VoiceRate:          "+0%",
			BGMVolume:          0.22,
			SubtitleFontSize:   5.5,
			SubtitleColor:      "#FFDE00",
			BorderColor:        "#000000",
			BorderWidth:        42,
			SubtitlePosY:       -0.72,
			MaxCharsPerLine:    22,
			TitleEnabled:       true,
			TitleFontSize:      9.0,
			TitleColor:         "#FFFFFF",
			TitlePosY:          0.66,
			DisclaimerEnabled:  true,
			DisclaimerText:     "观点仅供参考，请理性看待",
			DisclaimerFontSize: 3.2,
			DisclaimerPosY:     0.88,
			IsBuiltin:          true,
		},
		{
			ID:                 "rule-tarot-1440",
			Name:               "4:3 知识/三牌卡规则",
			Description:        "1440×1080 30fps（对齐 params.json 规范）：顶部金黄大标题 + 暖红白边字幕 + 底部/顶部免责角标",
			Width:              1440,
			Height:             1080,
			FPS:                30,
			TailPadSec:         1.0,
			GapMs:              180,
			MinClipSec:         3.5,
			MaxClipSec:         6.0,
			VoiceRate:          "+0%",
			BGMVolume:          0.16,
			SubtitleFontSize:   6.0,
			SubtitleColor:      "#AB4A37",
			BorderColor:        "#FFFFFF",
			BorderWidth:        36,
			SubtitlePosY:       -0.72,
			MaxCharsPerLine:    18,
			TitleEnabled:       true,
			TitleFontSize:      9.5,
			TitleColor:         "#FFD34D",
			TitlePosY:          0.68,
			DisclaimerEnabled:  true,
			DisclaimerText:     "仅供娱乐，理性参考",
			DisclaimerFontSize: 3.2,
			DisclaimerPosY:     0.88,
			IsBuiltin:          true,
		},
	}
}

// RuleBuildRequest configures one automated Jianying draft generated strictly from an EditRule.
type RuleBuildRequest struct {
	Rule             EditRule `json:"rule"`
	RootDir          string   `json:"rootDir"`
	DraftName        string   `json:"draftName"`
	Title            string   `json:"title"`
	Script           string   `json:"script"`
	MediaPaths       []string `json:"mediaPaths"`
	VoiceAudioPath   string   `json:"voiceAudioPath"`
	VoiceDurationSec float64  `json:"voiceDurationSec"`
	BGMPath          string   `json:"bgmPath"`
	FFprobePath      string   `json:"ffprobePath"`
	Overwrite        bool     `json:"overwrite"`
}

// BuildDraftByRule generates a complete multi-track Jianying draft strictly following EditRule.
func BuildDraftByRule(req RuleBuildRequest) (*ExportDraftResult, error) {
	rule := req.Rule
	if rule.Width <= 0 {
		rule.Width = 1080
	}
	if rule.Height <= 0 {
		rule.Height = 1920
	}
	if rule.FPS <= 0 {
		rule.FPS = 30
	}
	if rule.GapMs <= 0 {
		rule.GapMs = 180
	}
	if rule.MinClipSec <= 0 {
		rule.MinClipSec = 2.5
	}
	if rule.MaxClipSec < rule.MinClipSec {
		rule.MaxClipSec = rule.MinClipSec + 2
	}
	if rule.MaxCharsPerLine <= 0 {
		rule.MaxCharsPerLine = 18
	}
	if rule.SubtitleFontSize <= 0 {
		rule.SubtitleFontSize = 5.5
	}
	if rule.SubtitleColor == "" {
		rule.SubtitleColor = "#FFFFFF"
	}
	if rule.BorderColor == "" {
		rule.BorderColor = "#000000"
	}

	root := strings.TrimSpace(req.RootDir)
	if root == "" {
		root = DetectDraftsRoot("")
	}
	if root == "" {
		return nil, errors.New("未找到剪映草稿根目录，请在设置中指定")
	}
	name := sanitizeDraftName(req.DraftName)
	if name == "" {
		name = "RuleDraft_" + time.Now().Format("0102_150405")
	}
	draftPath := filepath.Join(root, name)
	if _, err := os.Stat(draftPath); err == nil && !req.Overwrite {
		return nil, fmt.Errorf("draft already exists: %s", draftPath)
	}
	if err := os.MkdirAll(draftPath, 0o755); err != nil {
		return nil, err
	}

	// Determine voice/content duration.
	durSec := req.VoiceDurationSec
	absVoice := ""
	if strings.TrimSpace(req.VoiceAudioPath) != "" {
		absVoice, _ = filepath.Abs(req.VoiceAudioPath)
		if durSec <= 0 && req.FFprobePath != "" {
			if d, err := probeDurationSec(req.FFprobePath, absVoice); err == nil && d > 0 {
				durSec = d
			}
		}
	}
	script := strings.TrimSpace(req.Script)
	if durSec <= 0 {
		if script != "" {
			durSec = estimateTextDurationSec(script)
		} else {
			durSec = 10
		}
	}
	totalSec := durSec + max(0, rule.TailPadSec)
	totalUs := secToUs(totalSec)

	videoMats := []map[string]any{}
	audioMats := []map[string]any{}
	textMats := []map[string]any{}
	speedMats := []map[string]any{}
	tracks := []map[string]any{}
	metaVideos := []map[string]any{}
	metaAudios := []map[string]any{}

	newSpeed := func() string {
		sid := newID()
		speedMats = append(speedMats, map[string]any{"curve_speed": nil, "id": sid, "mode": 0, "speed": 1.0, "type": "speed"})
		return sid
	}
	totalSegs := 0

	// 1. Video / image track paced strictly by rule.MinClipSec..rule.MaxClipSec
	validMedia := make([]string, 0, len(req.MediaPaths))
	for _, mp := range req.MediaPaths {
		if p := strings.TrimSpace(mp); p != "" {
			validMedia = append(validMedia, p)
		}
	}
	if len(validMedia) > 0 {
		targetPerClip := (rule.MinClipSec + rule.MaxClipSec) / 2.0
		clipCount := int(math.Ceil(totalSec / targetPerClip))
		if clipCount < len(validMedia) {
			clipCount = len(validMedia)
		}
		clipDur := totalSec / float64(clipCount)
		if clipDur < rule.MinClipSec {
			clipDur = rule.MinClipSec
		}
		segs := make([]map[string]any, 0, clipCount)
		cursorUs := int64(0)
		for i := 0; i < clipCount && cursorUs < totalUs; i++ {
			srcPath := validMedia[i%len(validMedia)]
			absP, _ := filepath.Abs(srcPath)
			ext := strings.ToLower(filepath.Ext(absP))
			isImg := ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".webp"
			matType := "video"
			segDurUs := secToUs(clipDur)
			if cursorUs+segDurUs > totalUs {
				segDurUs = totalUs - cursorUs
			}
			matDurUs := segDurUs
			if isImg {
				matType = "photo"
				matDurUs = defaultPhotoDurUs
			}
			matID := newID()
			videoMats = append(videoMats, map[string]any{
				"audio_fade": nil, "category_id": "", "category_name": "local",
				"check_flag": 63487, "crop_ratio": "free", "crop_scale": 1.0,
				"duration": matDurUs, "height": rule.Height, "id": matID,
				"local_material_id": matID, "material_id": matID,
				"material_name": filepath.Base(absP), "media_path": "",
				"path": absP, "source_platform": 0, "team_id": "",
				"type": matType, "width": rule.Width,
			})
			metaVideos = append(metaVideos, map[string]any{"id": matID, "file_Path": absP, "duration": matDurUs, "metetype": matType})
			segs = append(segs, buildMediaSegment(matID, newSpeed(), cursorUs, segDurUs, 0, 1.0, 0))
			cursorUs += segDurUs
		}
		tracks = append(tracks, map[string]any{
			"attribute": 0, "flag": 0, "id": newID(), "is_default_name": false,
			"name": "视频", "segments": segs, "type": "video",
		})
		totalSegs += len(segs)
	}

	// 2. Voiceover audio track
	if absVoice != "" {
		vUs := secToUs(durSec)
		matID := newID()
		audioMats = append(audioMats, buildAudioMaterial(matID, filepath.Base(absVoice), absVoice, vUs))
		metaAudios = append(metaAudios, map[string]any{"id": matID, "file_Path": absVoice, "duration": vUs, "metetype": "music"})
		tracks = append(tracks, map[string]any{
			"attribute": 0, "flag": 0, "id": newID(), "is_default_name": false,
			"name": "配音", "segments": []map[string]any{buildMediaSegment(matID, newSpeed(), 0, vUs, 0, 1.0, 0)}, "type": "audio",
		})
		totalSegs++
	}

	// 3. BGM audio track
	bgmPath := strings.TrimSpace(req.BGMPath)
	if bgmPath == "" {
		bgmPath = strings.TrimSpace(rule.BGMPath)
	}
	if bgmPath != "" {
		absBGM, _ := filepath.Abs(bgmPath)
		vol := rule.BGMVolume
		if vol <= 0 {
			vol = 0.18
		}
		matID := newID()
		audioMats = append(audioMats, buildAudioMaterial(matID, filepath.Base(absBGM), absBGM, totalUs))
		metaAudios = append(metaAudios, map[string]any{"id": matID, "file_Path": absBGM, "duration": totalUs, "metetype": "music"})
		tracks = append(tracks, map[string]any{
			"attribute": 0, "flag": 0, "id": newID(), "is_default_name": false,
			"name": "BGM", "segments": []map[string]any{buildMediaSegment(matID, newSpeed(), 0, totalUs, 0, vol, 0)}, "type": "audio",
		})
		totalSegs++
	}

	// 4. Optional Title overlay track
	if rule.TitleEnabled && strings.TrimSpace(req.Title) != "" {
		matID := newID()
		textMats = append(textMats, buildStyledTextMaterial(matID, strings.TrimSpace(req.Title), rule.TitleFontSize, rule.TitleColor, "#000000", 30, rule.CloudTextStyleID))
		tracks = append(tracks, map[string]any{
			"attribute": 0, "flag": 0, "id": newID(), "is_default_name": false,
			"name": "标题",
			"segments": []map[string]any{
				{
					"id": newID(), "material_id": matID,
					"target_timerange": map[string]any{"start": int64(0), "duration": totalUs},
					"render_index":     15000,
					"clip":             map[string]any{"transform": map[string]any{"x": 0.0, "y": rule.TitlePosY}, "scale": map[string]any{"x": 1.0, "y": 1.0}},
				},
			},
			"type": "text",
		})
		totalSegs++
	}

	// 5. Optional Disclaimer corner track
	if rule.DisclaimerEnabled && strings.TrimSpace(rule.DisclaimerText) != "" {
		matID := newID()
		textMats = append(textMats, buildStyledTextMaterial(matID, strings.TrimSpace(rule.DisclaimerText), rule.DisclaimerFontSize, "#E8E8E8", "#000000", 12, ""))
		tracks = append(tracks, map[string]any{
			"attribute": 0, "flag": 0, "id": newID(), "is_default_name": false,
			"name": "免责声明",
			"segments": []map[string]any{
				{
					"id": newID(), "material_id": matID,
					"target_timerange": map[string]any{"start": int64(0), "duration": totalUs},
					"render_index":     14500,
					"clip":             map[string]any{"transform": map[string]any{"x": 0.55, "y": rule.DisclaimerPosY}, "scale": map[string]any{"x": 1.0, "y": 1.0}},
				},
			},
			"type": "text",
		})
		totalSegs++
	}

	// 6. Subtitle track wrapped by rule.MaxCharsPerLine & styled by EditRule
	subCount := 0
	if script != "" {
		lines := wrapScriptByMaxChars(script, rule.MaxCharsPerLine)
		subs := splitLinesProportionalMs(lines, 0, int64(durSec*1000))
		subCount = len(subs)
		subSegs := make([]map[string]any, 0, len(subs))
		for _, sub := range subs {
			matID := newID()
			textMats = append(textMats, buildStyledTextMaterial(matID, sub.Text, rule.SubtitleFontSize, rule.SubtitleColor, rule.BorderColor, rule.BorderWidth, rule.CloudTextStyleID))
			subSegs = append(subSegs, map[string]any{
				"id": newID(), "material_id": matID,
				"target_timerange": map[string]any{
					"start":    secToUs(sub.StartSec),
					"duration": max(100_000, secToUs(sub.EndSec-sub.StartSec)),
				},
				"render_index": 14000,
				"clip":         map[string]any{"transform": map[string]any{"x": 0.0, "y": rule.SubtitlePosY}, "scale": map[string]any{"x": 1.0, "y": 1.0}},
			})
		}
		tracks = append(tracks, map[string]any{
			"attribute": 0, "flag": 0, "id": newID(), "is_default_name": false,
			"name": "字幕", "segments": subSegs, "type": "text",
		})
		totalSegs += len(subSegs)
	}

	doc := map[string]any{
		"canvas_config": map[string]any{"height": rule.Height, "ratio": "original", "width": rule.Width},
		"color_space":   0,
		"duration":      totalUs,
		"fps":           rule.FPS,
		"id":            newID(),
		"materials": map[string]any{
			"audios": audioMats,
			"speeds": speedMats,
			"texts":  textMats,
			"videos": videoMats,
		},
		"platform": map[string]any{"app_id": 3704, "app_source": "lv", "app_version": "5.9.0", "os": "windows"},
		"tracks":   tracks,
	}
	if strings.TrimSpace(rule.CloudMusicID) != "" {
		doc["mochi_rule_cloud_music_id"] = strings.TrimSpace(rule.CloudMusicID)
	}

	outBytes, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	infoPath := filepath.Join(draftPath, "draft_info.json")
	contentPath := filepath.Join(draftPath, "draft_content.json")
	if err := os.WriteFile(infoPath, outBytes, 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(contentPath, outBytes, 0o644); err != nil {
		return nil, err
	}

	nowUs := time.Now().UnixMicro()
	metaDoc := map[string]any{
		"draft_id":          newID(),
		"draft_name":        name,
		"draft_fold_path":   draftPath,
		"draft_root_path":   root,
		"tm_draft_create":   nowUs,
		"tm_draft_modified": nowUs,
		"tm_duration":       totalUs,
		"draft_materials": []map[string]any{
			{"type": 0, "value": metaVideos},
			{"type": 1, "value": metaAudios},
		},
	}
	metaPath := filepath.Join(draftPath, "draft_meta_info.json")
	if mb, err := json.MarshalIndent(metaDoc, "", "  "); err == nil {
		_ = os.WriteFile(metaPath, mb, 0o644)
	}

	return &ExportDraftResult{
		DraftName:     name,
		DraftPath:     draftPath,
		InfoPath:      infoPath,
		ContentPath:   contentPath,
		MetaPath:      metaPath,
		DurationSec:   totalSec,
		TrackCount:    len(tracks),
		SegmentCount:  totalSegs,
		SubtitleCount: subCount,
	}, nil
}

func buildStyledTextMaterial(id, text string, size float64, colorHex, borderHex string, borderWidth float64, styleID string) map[string]any {
	r, g, b := hexToRGB01(colorHex)
	br, bg, bb := hexToRGB01(borderHex)
	if size <= 0 {
		size = 5.5
	}
	style := map[string]any{
		"fill":  map[string]any{"alpha": 1.0, "content": map[string]any{"solid": map[string]any{"color": []float64{r, g, b}}}},
		"range": []int{0, len([]rune(text))},
		"size":  size,
	}
	if borderWidth > 0 {
		style["strokes"] = []map[string]any{
			{"width": borderWidth / 100.0, "content": map[string]any{"solid": map[string]any{"color": []float64{br, bg, bb}}}},
		}
	}
	content, _ := json.Marshal(map[string]any{"text": text, "styles": []map[string]any{style}})
	mat := map[string]any{
		"id":           id,
		"type":         "subtitle",
		"content":      string(content),
		"border_alpha": 1.0,
		"border_color": borderHex,
		"border_width": borderWidth,
	}
	if s := strings.TrimSpace(styleID); s != "" {
		mat["style_id"] = s
	}
	return mat
}

func wrapScriptByMaxChars(script string, maxChars int) []string {
	if maxChars <= 0 {
		maxChars = 18
	}
	rawLines := splitParagraphLines(script)
	out := make([]string, 0, len(rawLines))
	for _, ln := range rawLines {
		runes := []rune(ln)
		if len(runes) <= maxChars {
			out = append(out, ln)
			continue
		}
		for len(runes) > 0 {
			take := maxChars
			if take > len(runes) {
				take = len(runes)
			}
			// Prefer cutting at Chinese/English punctuation near the end of slice.
			cut := take
			for i := take - 1; i >= maxChars/2 && i < len(runes); i-- {
				switch runes[i] {
				case '，', '。', '！', '？', '；', ',', '.', '!', '?', ';':
					cut = i + 1
					i = -1
				}
			}
			chunk := strings.TrimSpace(string(runes[:cut]))
			if chunk != "" {
				out = append(out, chunk)
			}
			runes = runes[cut:]
		}
	}
	return out
}

func hexToRGB01(hex string) (float64, float64, float64) {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) != 6 {
		return 1, 1, 1
	}
	r, err1 := strconv.ParseUint(s[0:2], 16, 8)
	g, err2 := strconv.ParseUint(s[2:4], 16, 8)
	b, err3 := strconv.ParseUint(s[4:6], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return 1, 1, 1
	}
	return float64(r) / 255.0, float64(g) / 255.0, float64(b) / 255.0
}
