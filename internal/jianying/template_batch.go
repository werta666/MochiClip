package jianying

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CloneTemplateRequest clones a plaintext Jianying template draft, preserving its visual tracks,
// effects, transitions, and text styling while replacing narration script, voiceover, and optional BGM.
type CloneTemplateRequest struct {
	TemplateDir      string  `json:"templateDir"`
	RootDir          string  `json:"rootDir"`
	DraftName        string  `json:"draftName"`
	ScriptText       string  `json:"scriptText"`
	VoiceAudioPath   string  `json:"voiceAudioPath"`
	VoiceDurationSec float64 `json:"voiceDurationSec"`
	BGMPath          string  `json:"bgmPath"`
	BGMVolume        float64 `json:"bgmVolume"`
	GapMs            int     `json:"gapMs"`
	FFprobePath      string  `json:"ffprobePath"`
	Overwrite        bool    `json:"overwrite"`
}

// CloneFromTemplate creates a new draft folder cloned from a plaintext template draft.
func CloneFromTemplate(req CloneTemplateRequest) (*ExportDraftResult, error) {
	tplDir := strings.TrimSpace(req.TemplateDir)
	if tplDir == "" {
		return nil, errors.New("模板草稿目录不能为空")
	}
	contentSrc := findDraftContentPath(tplDir)
	if contentSrc == "" {
		return nil, fmt.Errorf("模板草稿缺少 draft_info.json/draft_content.json: %s", tplDir)
	}
	raw, err := os.ReadFile(contentSrc)
	if err != nil {
		return nil, err
	}
	plain, _, err := DecryptDraftBytes(raw)
	if err != nil {
		return nil, fmt.Errorf("模板草稿为高版本加密格式，暂不支持直接克隆，请改选明文草稿模板: %w", err)
	}

	var doc map[string]any
	if err := json.Unmarshal(plain, &doc); err != nil {
		return nil, fmt.Errorf("解析模板草稿 JSON 失败: %w", err)
	}

	root := strings.TrimSpace(req.RootDir)
	if root == "" {
		root = filepath.Dir(tplDir)
	}
	name := sanitizeDraftName(req.DraftName)
	if name == "" {
		name = sanitizeDraftName(filepath.Base(tplDir)) + "_" + time.Now().Format("0102_150405")
	}
	dstDir := filepath.Join(root, name)
	if _, statErr := os.Stat(dstDir); statErr == nil && !req.Overwrite {
		return nil, fmt.Errorf("目标草稿已存在: %s", dstDir)
	}
	if err := copyDraftDir(tplDir, dstDir); err != nil {
		return nil, fmt.Errorf("复制模板目录失败: %w", err)
	}

	// Determine target duration from voice audio or script estimate.
	durSec := req.VoiceDurationSec
	absVoice := ""
	if strings.TrimSpace(req.VoiceAudioPath) != "" {
		absVoice, _ = filepath.Abs(req.VoiceAudioPath)
		if durSec <= 0 && req.FFprobePath != "" {
			if d, pErr := probeDurationSec(req.FFprobePath, absVoice); pErr == nil && d > 0 {
				durSec = d
			}
		}
	}
	script := strings.TrimSpace(req.ScriptText)
	if durSec <= 0 {
		if script != "" {
			durSec = estimateTextDurationSec(script)
		} else if d, ok := doc["duration"].(float64); ok && d > 0 {
			durSec = d / MicrosecondsPerSec
		} else {
			durSec = 10
		}
	}
	durUs := secToUs(durSec)

	mats, _ := doc["materials"].(map[string]any)
	if mats == nil {
		mats = map[string]any{}
		doc["materials"] = mats
	}
	rawTracks, _ := doc["tracks"].([]any)
	tracks := make([]map[string]any, 0, len(rawTracks))
	for _, rt := range rawTracks {
		if tm, ok := rt.(map[string]any); ok {
			tracks = append(tracks, tm)
		}
	}

	// 1. Replace text/subtitle track using template's first text style & segment geometry.
	subCount := 0
	if script != "" {
		lines := splitParagraphLines(script)
		gap := max(0, req.GapMs)
		totalMs := int64(durSec * 1000)
		usableMs := totalMs
		if gap > 0 && len(lines) > 1 {
			reserve := int64(gap * (len(lines) - 1))
			if reserve < totalMs/3 {
				usableMs = totalMs - reserve
			}
		}
		subs := splitLinesProportionalMs(lines, 0, usableMs)
		subCount = len(subs)

		// Find best template text track (most segments).
		textTrackIdx := -1
		maxTextSegs := -1
		for i, tm := range tracks {
			if asString(tm["type"]) == "text" {
				segs, _ := tm["segments"].([]any)
				if len(segs) > maxTextSegs {
					maxTextSegs = len(segs)
					textTrackIdx = i
				}
			}
		}

		// Capture template text material & segment prototypes.
		rawTexts, _ := mats["texts"].([]any)
		var protoTextMat map[string]any
		var protoTextSeg map[string]any
		if textTrackIdx >= 0 {
			if segs, ok := tracks[textTrackIdx]["segments"].([]any); ok && len(segs) > 0 {
				if sm, ok := segs[0].(map[string]any); ok {
					protoTextSeg = sm
					refMatID := asString(sm["material_id"])
					for _, rt := range rawTexts {
						if tm, ok := rt.(map[string]any); ok && asString(tm["id"]) == refMatID {
							protoTextMat = tm
							break
						}
					}
				}
			}
		}
		if protoTextMat == nil && len(rawTexts) > 0 {
			if tm, ok := rawTexts[0].(map[string]any); ok {
				protoTextMat = tm
			}
		}

		newTexts := make([]any, 0, len(subs))
		newSegs := make([]any, 0, len(subs))
		for _, sub := range subs {
			matID := newID()
			var mat map[string]any
			if protoTextMat != nil {
				mat = cloneMap(protoTextMat)
				mat["id"] = matID
				mat["content"] = replaceTextContent(protoTextMat["content"], sub.Text)
			} else {
				mat = buildTextMaterial(matID, sub.Text)
			}
			newTexts = append(newTexts, mat)

			startUs := secToUs(sub.StartSec)
			segDurUs := max(100_000, secToUs(sub.EndSec-sub.StartSec))
			var seg map[string]any
			if protoTextSeg != nil {
				seg = cloneMap(protoTextSeg)
				seg["id"] = newID()
				seg["material_id"] = matID
				seg["target_timerange"] = map[string]any{"start": startUs, "duration": segDurUs}
			} else {
				seg = map[string]any{
					"id":               newID(),
					"material_id":      matID,
					"target_timerange": map[string]any{"start": startUs, "duration": segDurUs},
					"render_index":     14000,
					"visible":          true,
				}
			}
			newSegs = append(newSegs, seg)
		}

		mats["texts"] = newTexts
		if textTrackIdx >= 0 {
			tracks[textTrackIdx]["segments"] = newSegs
		} else {
			tracks = append(tracks, map[string]any{
				"attribute":       0,
				"flag":            0,
				"id":              newID(),
				"is_default_name": false,
				"name":            "字幕",
				"segments":        newSegs,
				"type":            "text",
			})
		}
	}

	// Ensure audios & speeds arrays exist.
	audioMats, _ := mats["audios"].([]any)
	speedMats, _ := mats["speeds"].([]any)
	newSpeed := func() string {
		sid := newID()
		speedMats = append(speedMats, map[string]any{
			"curve_speed": nil, "id": sid, "mode": 0, "speed": 1.0, "type": "speed",
		})
		return sid
	}

	// 2. Replace/attach voiceover track if provided.
	if absVoice != "" {
		matID := newID()
		audioMats = append(audioMats, buildAudioMaterial(matID, filepath.Base(absVoice), absVoice, durUs))
		voiceSeg := buildMediaSegment(matID, newSpeed(), 0, durUs, 0, 1.0, 0)
		replaced := false
		for _, tm := range tracks {
			if asString(tm["type"]) == "audio" && (strings.Contains(asString(tm["name"]), "配音") || strings.Contains(strings.ToLower(asString(tm["name"])), "voice")) {
				tm["segments"] = []any{voiceSeg}
				replaced = true
				break
			}
		}
		if !replaced {
			tracks = append(tracks, map[string]any{
				"attribute":       0,
				"flag":            0,
				"id":              newID(),
				"is_default_name": false,
				"name":            "配音",
				"segments":        []any{voiceSeg},
				"type":            "audio",
			})
		}
	}

	// 3. Optional BGM track override.
	if strings.TrimSpace(req.BGMPath) != "" {
		absBGM, _ := filepath.Abs(req.BGMPath)
		bgmVol := req.BGMVolume
		if bgmVol <= 0 {
			bgmVol = 0.22
		}
		matID := newID()
		audioMats = append(audioMats, buildAudioMaterial(matID, filepath.Base(absBGM), absBGM, durUs))
		bgmSeg := buildMediaSegment(matID, newSpeed(), 0, durUs, 0, bgmVol, 0)
		replaced := false
		for _, tm := range tracks {
			if asString(tm["type"]) == "audio" && strings.Contains(strings.ToLower(asString(tm["name"])), "bgm") {
				tm["segments"] = []any{bgmSeg}
				replaced = true
				break
			}
		}
		if !replaced {
			tracks = append(tracks, map[string]any{
				"attribute":       0,
				"flag":            0,
				"id":              newID(),
				"is_default_name": false,
				"name":            "BGM",
				"segments":        []any{bgmSeg},
				"type":            "audio",
			})
		}
	}

	mats["audios"] = audioMats
	mats["speeds"] = speedMats
	doc["duration"] = durUs
	doc["id"] = newID()

	rawTracksOut := make([]any, len(tracks))
	totalSegs := 0
	for i, tm := range tracks {
		segs, _ := tm["segments"].([]any)
		totalSegs += len(segs)
		rawTracksOut[i] = tm
	}
	doc["tracks"] = rawTracksOut

	outBytes, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	infoPath := filepath.Join(dstDir, "draft_info.json")
	contentPath := filepath.Join(dstDir, "draft_content.json")
	if err := os.WriteFile(infoPath, outBytes, 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(contentPath, outBytes, 0o644); err != nil {
		return nil, err
	}

	// Update draft_meta_info.json cleanly if present.
	metaPath := filepath.Join(dstDir, "draft_meta_info.json")
	nowUs := time.Now().UnixMicro()
	metaDoc := map[string]any{}
	if mb, mErr := os.ReadFile(metaPath); mErr == nil {
		if plainMeta, _, dErr := DecryptDraftBytes(mb); dErr == nil {
			_ = json.Unmarshal(plainMeta, &metaDoc)
		}
	}
	metaDoc["draft_id"] = newID()
	metaDoc["draft_name"] = name
	metaDoc["draft_fold_path"] = dstDir
	metaDoc["tm_duration"] = durUs
	metaDoc["tm_draft_create"] = nowUs
	metaDoc["tm_draft_modified"] = nowUs
	if mbOut, mErr := json.MarshalIndent(metaDoc, "", "  "); mErr == nil {
		_ = os.WriteFile(metaPath, mbOut, 0o644)
	}

	return &ExportDraftResult{
		DraftName:     name,
		DraftPath:     dstDir,
		InfoPath:      infoPath,
		ContentPath:   contentPath,
		MetaPath:      metaPath,
		DurationSec:   float64(durUs) / MicrosecondsPerSec,
		TrackCount:    len(tracks),
		SegmentCount:  totalSegs,
		SubtitleCount: subCount,
	}, nil
}

func buildTextMaterial(id, text string) map[string]any {
	content, _ := json.Marshal(map[string]any{
		"text": text,
		"styles": []map[string]any{
			{
				"fill":  map[string]any{"alpha": 1.0, "content": map[string]any{"solid": map[string]any{"color": []float64{1, 1, 1}}}},
				"range": []int{0, len([]rune(text))},
				"size":  5.0,
			},
		},
	})
	return map[string]any{
		"id":      id,
		"type":    "subtitle",
		"content": string(content),
	}
}

func cloneMap(src map[string]any) map[string]any {
	b, _ := json.Marshal(src)
	var dst map[string]any
	_ = json.Unmarshal(b, &dst)
	if dst == nil {
		dst = map[string]any{}
	}
	return dst
}

func copyDraftDir(src, dst string) error {
	_ = os.RemoveAll(dst)
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if strings.HasSuffix(rel, ".mochi.bak") || strings.EqualFold(filepath.Base(rel), ".locked") {
			return nil
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode().Perm())
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			_ = out.Close()
			return err
		}
		return out.Close()
	})
}
