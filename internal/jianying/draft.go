package jianying

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	// MicrosecondsPerSec converts seconds to Jianying Pro timeline units (microseconds).
	MicrosecondsPerSec = 1_000_000
	defaultPhotoDurUs  = int64(10_800_000_000) // 3 hours, matches pyJianYingDraft convention
	defaultGapMs       = 180
	defaultBorderWidth = 40.0
)

var draftContentFilenames = []string{"draft_info.json", "draft_content.json"}

// DraftSummary is a compact listing entry for a Jianying Pro draft folder.
type DraftSummary struct {
	Name         string `json:"name"`
	Path         string `json:"path"`
	ContentPath  string `json:"contentPath"`
	ModifiedAt   string `json:"modifiedAt"`
	IsEncrypted  bool   `json:"isEncrypted"`
	TrackCount   int    `json:"trackCount"`
	SegmentCount int    `json:"segmentCount"`
	DurationSec  float64 `json:"durationSec"`
}

// TrackSummary describes one track inside a draft.
type TrackSummary struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	SegmentCount int    `json:"segmentCount"`
}

// DraftTextItem describes one editable text/subtitle entry in materials.texts.
type DraftTextItem struct {
	Index      int    `json:"index"`
	MaterialID string `json:"materialID"`
	Text       string `json:"text"`
	Type       string `json:"type"`
}

// DraftInspection is the detailed result of InspectDraft.
type DraftInspection struct {
	Name           string            `json:"name"`
	Path           string            `json:"path"`
	ContentPath    string            `json:"contentPath"`
	MetaPath       string            `json:"metaPath"`
	IsEncrypted    bool              `json:"isEncrypted"`
	Decrypted      bool              `json:"decrypted"`
	Warning        string            `json:"warning,omitempty"`
	TrackCount     int               `json:"trackCount"`
	SegmentCount   int               `json:"segmentCount"`
	DurationSec    float64           `json:"durationSec"`
	Tracks         []TrackSummary    `json:"tracks"`
	MaterialCounts map[string]int    `json:"materialCounts"`
	Texts          []DraftTextItem   `json:"texts"`
	Content        json.RawMessage   `json:"content,omitempty"`
	Meta           json.RawMessage   `json:"meta,omitempty"`
}

// TextEdit identifies a text material to update inside a Jianying draft.
type TextEdit struct {
	MaterialID string `json:"materialID"`
	Index      int    `json:"index"`
	Text       string `json:"text"`
}

// DraftMediaClip represents a video or image segment on the main video track.
type DraftMediaClip struct {
	Path        string  `json:"path"`
	IsImage     bool    `json:"isImage"`
	DurationSec float64 `json:"durationSec"`
	StartSec    float64 `json:"startSec"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
}

// DraftAudioTrack represents a voiceover or BGM track entry.
type DraftAudioTrack struct {
	Path        string  `json:"path"`
	DurationSec float64 `json:"durationSec"`
	StartSec    float64 `json:"startSec"`
	Volume      float64 `json:"volume"`
	Name        string  `json:"name"`
}

// DraftSubtitleLine represents a timed subtitle line.
type DraftSubtitleLine struct {
	Text     string  `json:"text"`
	StartSec float64 `json:"startSec"`
	EndSec   float64 `json:"endSec"`
}

// DraftParagraph binds one narration paragraph to its audio block for 180ms-gap assembly
// and integer-ms proportional subtitle timing.
type DraftParagraph struct {
	Text        string  `json:"text"`
	AudioPath   string  `json:"audioPath"`
	DurationSec float64 `json:"durationSec"`
}

// ExportDraftRequest configures multi-track Jianying Pro draft creation.
type ExportDraftRequest struct {
	RootDir     string              `json:"rootDir"`
	DraftName   string              `json:"draftName"`
	Width       int                 `json:"width"`
	Height      int                 `json:"height"`
	FPS         float64             `json:"fps"`
	Overwrite   bool                `json:"overwrite"`
	GapMs       int                 `json:"gapMs"`
	VideoClips  []DraftMediaClip    `json:"videoClips"`
	VoiceAudio  *DraftAudioTrack    `json:"voiceAudio,omitempty"`
	BGMAudio    *DraftAudioTrack    `json:"bgmAudio,omitempty"`
	Paragraphs  []DraftParagraph    `json:"paragraphs,omitempty"`
	Subtitles   []DraftSubtitleLine `json:"subtitles,omitempty"`
	FFprobePath string              `json:"ffprobePath,omitempty"`
}

// ExportDraftResult reports created draft paths and summary stats.
type ExportDraftResult struct {
	DraftName     string  `json:"draftName"`
	DraftPath     string  `json:"draftPath"`
	InfoPath      string  `json:"infoPath"`
	ContentPath   string  `json:"contentPath"`
	MetaPath      string  `json:"metaPath"`
	DurationSec   float64 `json:"durationSec"`
	TrackCount    int     `json:"trackCount"`
	SegmentCount  int     `json:"segmentCount"`
	SubtitleCount int     `json:"subtitleCount"`
}

// DetectDraftsRoot returns the first existing Jianying Pro drafts directory,
// checking configuredDir first, then environment and standard OS locations.
func DetectDraftsRoot(configuredDir string) string {
	candidates := make([]string, 0, 6)
	if c := strings.TrimSpace(configuredDir); c != "" {
		candidates = append(candidates, c)
	}
	if env := strings.TrimSpace(os.Getenv("JY_PROJECTS_ROOT")); env != "" {
		candidates = append(candidates, env)
	}
	if runtime.GOOS == "darwin" {
		if home, err := os.UserHomeDir(); err == nil {
			candidates = append(candidates,
				filepath.Join(home, "Movies", "JianyingPro Drafts"),
				filepath.Join(home, "Movies", "JianyingPro", "User Data", "Projects", "com.lveditor.draft"),
				filepath.Join(home, "Library", "Containers", "com.lemon.lvpro", "Data", "Library", "Application Support", "JianyingPro", "User Data", "Projects", "com.lveditor.draft"),
				filepath.Join(home, "Library", "Application Support", "JianyingPro", "User Data", "Projects", "com.lveditor.draft"),
			)
		}
	} else {
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			candidates = append(candidates,
				filepath.Join(local, "JianyingPro", "User Data", "Projects", "com.lveditor.draft"),
			)
		}
		candidates = append(candidates, `M:\jianyinpro\JianyingPro Drafts`)
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			candidates = append(candidates,
				filepath.Join(local, "CapCut", "User Data", "Projects", "com.lveditor.draft"),
			)
		}
		if home := os.Getenv("USERPROFILE"); home != "" {
			candidates = append(candidates,
				filepath.Join(home, "AppData", "Local", "JianyingPro", "User Data", "Projects", "com.lveditor.draft"),
			)
		}
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			return p
		}
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return ""
}

func findDraftContentPath(draftPath string) string {
	for _, name := range draftContentFilenames {
		p := filepath.Join(draftPath, name)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

func allDraftContentPaths(draftPath string) []string {
	var paths []string
	for _, name := range draftContentFilenames {
		p := filepath.Join(draftPath, name)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			paths = append(paths, p)
		}
	}
	return paths
}

// ListDrafts scans root and returns Jianying Pro drafts sorted by modification time descending.
func ListDrafts(root string) ([]DraftSummary, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		root = DetectDraftsRoot("")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []DraftSummary{}, nil
		}
		return nil, err
	}

	type item struct {
		summary DraftSummary
		mtime   time.Time
	}
	items := make([]item, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(root, e.Name())
		contentPath := findDraftContentPath(dir)
		metaPath := filepath.Join(dir, "draft_meta_info.json")
		_, metaErr := os.Stat(metaPath)
		if contentPath == "" && metaErr != nil {
			continue
		}
		info, iErr := e.Info()
		mtime := time.Time{}
		if iErr == nil {
			mtime = info.ModTime()
		}
		s := DraftSummary{
			Name:        e.Name(),
			Path:        dir,
			ContentPath: contentPath,
			ModifiedAt:  mtime.Format(time.RFC3339),
		}
		if contentPath != "" {
			if raw, rErr := os.ReadFile(contentPath); rErr == nil {
				s.IsEncrypted = IsEncrypted(raw)
				if plain, _, dErr := DecryptDraftBytes(raw); dErr == nil {
					tracks, segCount, durUs, _, _ := parseContentSummary(plain)
					s.TrackCount = len(tracks)
					s.SegmentCount = segCount
					s.DurationSec = float64(durUs) / MicrosecondsPerSec
				}
			}
		}
		items = append(items, item{summary: s, mtime: mtime})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].mtime.After(items[j].mtime) })

	out := make([]DraftSummary, len(items))
	for i, it := range items {
		out[i] = it.summary
	}
	return out, nil
}

// InspectDraft reads and parses a Jianying draft folder, decrypting if supported.
// Unknown encryption schemes return structured info with a non-empty Warning instead of failing hard.
func InspectDraft(draftPath string) (*DraftInspection, error) {
	absPath, err := filepath.Abs(draftPath)
	if err != nil {
		return nil, err
	}
	contentPath := findDraftContentPath(absPath)
	metaPath := filepath.Join(absPath, "draft_meta_info.json")
	if contentPath == "" {
		if _, mErr := os.Stat(metaPath); mErr != nil {
			return nil, fmt.Errorf("draft not found (missing draft_info.json/draft_content.json): %s", absPath)
		}
	}

	res := &DraftInspection{
		Name:           filepath.Base(absPath),
		Path:           absPath,
		ContentPath:    contentPath,
		MetaPath:       metaPath,
		MaterialCounts: map[string]int{},
		Tracks:         []TrackSummary{},
		Texts:          []DraftTextItem{},
	}

	if contentPath != "" {
		raw, err := os.ReadFile(contentPath)
		if err != nil {
			return nil, err
		}
		plain, wasEnc, dErr := DecryptDraftBytes(raw)
		res.IsEncrypted = wasEnc
		if dErr != nil {
			res.Warning = dErr.Error()
		} else {
			res.Decrypted = wasEnc
			res.Content = json.RawMessage(plain)
			tracks, segCount, durUs, matCounts, texts := parseContentSummary(plain)
			res.Tracks = tracks
			res.TrackCount = len(tracks)
			res.SegmentCount = segCount
			res.DurationSec = float64(durUs) / MicrosecondsPerSec
			res.MaterialCounts = matCounts
			res.Texts = texts
		}
	}

	if metaRaw, mErr := os.ReadFile(metaPath); mErr == nil {
		if plainMeta, _, dErr := DecryptDraftBytes(metaRaw); dErr == nil {
			res.Meta = json.RawMessage(plainMeta)
		}
	}
	return res, nil
}

func parseContentSummary(plain []byte) ([]TrackSummary, int, int64, map[string]int, []DraftTextItem) {
	var doc map[string]any
	if err := json.Unmarshal(plain, &doc); err != nil {
		return nil, 0, 0, map[string]int{}, nil
	}

	var durUs int64
	if d, ok := doc["duration"].(float64); ok {
		durUs = int64(d)
	}

	tracks := []TrackSummary{}
	totalSegs := 0
	if rawTracks, ok := doc["tracks"].([]any); ok {
		for _, rt := range rawTracks {
			tm, ok := rt.(map[string]any)
			if !ok {
				continue
			}
			segs, _ := tm["segments"].([]any)
			totalSegs += len(segs)
			tracks = append(tracks, TrackSummary{
				ID:           asString(tm["id"]),
				Name:         asString(tm["name"]),
				Type:         asString(tm["type"]),
				SegmentCount: len(segs),
			})
		}
	}

	matCounts := map[string]int{}
	var texts []DraftTextItem
	if mats, ok := doc["materials"].(map[string]any); ok {
		for k, v := range mats {
			if arr, ok := v.([]any); ok {
				matCounts[k] = len(arr)
			}
		}
		if rawTexts, ok := mats["texts"].([]any); ok {
			for i, rt := range rawTexts {
				tm, ok := rt.(map[string]any)
				if !ok {
					continue
				}
				texts = append(texts, DraftTextItem{
					Index:      i,
					MaterialID: asString(tm["id"]),
					Text:       extractTextContent(tm["content"]),
					Type:       asString(tm["type"]),
				})
			}
		}
	}

	return tracks, totalSegs, durUs, matCounts, texts
}

func extractTextContent(v any) string {
	s, ok := v.(string)
	if !ok {
		return ""
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(s), &parsed); err == nil {
		if t, ok := parsed["text"].(string); ok {
			return t
		}
	}
	return s
}

func replaceTextContent(existing any, newText string) string {
	raw, _ := existing.(string)
	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err == nil {
		parsed["text"] = newText
		if styles, ok := parsed["styles"].([]any); ok && len(styles) > 0 {
			runeLen := utf8.RuneCountInString(newText)
			if sm, ok := styles[0].(map[string]any); ok {
				sm["range"] = []int{0, runeLen}
			}
		}
		b, err := json.Marshal(parsed)
		if err == nil {
			return string(b)
		}
	}
	b, _ := json.Marshal(map[string]any{"text": newText, "styles": []any{}})
	return string(b)
}

// UpdateDraftTexts backs up each content file to "<path>.mochi.bak", updates matching
// materials.texts entries, and writes back formatted plaintext JSON.
// Refuses to modify encrypted drafts with an unknown cipher.
func UpdateDraftTexts(draftPath string, edits []TextEdit) (int, string, error) {
	if len(edits) == 0 {
		return 0, "", errors.New("no text edits provided")
	}
	paths := allDraftContentPaths(draftPath)
	if len(paths) == 0 {
		return 0, "", fmt.Errorf("missing draft_info.json/draft_content.json in %s", draftPath)
	}

	// Pre-validate every file can be decoded before writing or backing up anything.
	decoded := make(map[string][]byte, len(paths))
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			return 0, "", err
		}
		plain, _, err := DecryptDraftBytes(raw)
		if err != nil {
			return 0, "", err
		}
		decoded[p] = plain
	}

	var primaryBackup string
	updated := 0
	for _, p := range paths {
		var doc map[string]any
		if err := json.Unmarshal(decoded[p], &doc); err != nil {
			return 0, "", err
		}
		mats, ok := doc["materials"].(map[string]any)
		if !ok {
			return 0, "", fmt.Errorf("draft %s missing materials object", p)
		}
		rawTexts, ok := mats["texts"].([]any)
		if !ok {
			return 0, "", fmt.Errorf("draft %s missing materials.texts array", p)
		}

		fileUpdates := 0
		for _, ed := range edits {
			if ed.MaterialID != "" {
				for _, rt := range rawTexts {
					tm, ok := rt.(map[string]any)
					if ok && asString(tm["id"]) == ed.MaterialID {
						tm["content"] = replaceTextContent(tm["content"], ed.Text)
						fileUpdates++
						break
					}
				}
			} else if ed.Index >= 0 && ed.Index < len(rawTexts) {
				if tm, ok := rawTexts[ed.Index].(map[string]any); ok {
					tm["content"] = replaceTextContent(tm["content"], ed.Text)
					fileUpdates++
				}
			}
		}
		if fileUpdates == 0 {
			continue
		}

		bak, err := BackupFile(p)
		if err != nil {
			return 0, "", err
		}
		if primaryBackup == "" {
			primaryBackup = bak
		}
		out, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return 0, "", err
		}
		if err := os.WriteFile(p, out, 0o644); err != nil {
			return 0, "", err
		}
		if fileUpdates > updated {
			updated = fileUpdates
		}
	}
	return updated, primaryBackup, nil
}

// ExportDraft creates a valid multi-track Jianying Pro draft folder containing
// draft_meta_info.json, draft_info.json, and draft_content.json.
func ExportDraft(req ExportDraftRequest) (*ExportDraftResult, error) {
	name := sanitizeDraftName(req.DraftName)
	if name == "" {
		name = "MochiClip_" + time.Now().Format("20060102_150405")
	}
	root := strings.TrimSpace(req.RootDir)
	if root == "" {
		root = DetectDraftsRoot("")
	}
	if root == "" {
		return nil, errors.New("no Jianying drafts root directory configured or detected")
	}
	draftPath := filepath.Join(root, name)
	if _, err := os.Stat(draftPath); err == nil && !req.Overwrite {
		return nil, fmt.Errorf("draft already exists: %s", draftPath)
	}
	if err := os.MkdirAll(draftPath, 0o755); err != nil {
		return nil, err
	}

	width := req.Width
	if width <= 0 {
		width = 1080
	}
	height := req.Height
	if height <= 0 {
		height = 1920
	}
	fps := req.FPS
	if fps <= 0 {
		fps = 30.0
	}
	gapMs := req.GapMs
	if gapMs <= 0 {
		gapMs = defaultGapMs
	}

	videoMats := []map[string]any{}
	audioMats := []map[string]any{}
	textMats := []map[string]any{}
	speedMats := []map[string]any{}
	tracks := []map[string]any{}

	metaVideos := []map[string]any{}
	metaAudios := []map[string]any{}

	var maxDurUs int64
	totalSegs := 0

	newSpeed := func() string {
		sid := newID()
		speedMats = append(speedMats, map[string]any{
			"curve_speed": nil,
			"id":          sid,
			"mode":        0,
			"speed":       1.0,
			"type":        "speed",
		})
		return sid
	}

	// 1. Video / image track
	if len(req.VideoClips) > 0 {
		segs := make([]map[string]any, 0, len(req.VideoClips))
		cursorUs := int64(0)
		for _, clip := range req.VideoClips {
			absClip, _ := filepath.Abs(clip.Path)
			durSec := clip.DurationSec
			if durSec <= 0 {
				if !clip.IsImage && req.FFprobePath != "" {
					if d, err := probeDurationSec(req.FFprobePath, absClip); err == nil && d > 0 {
						durSec = d
					}
				}
				if durSec <= 0 {
					durSec = 5.0
				}
			}
			durUs := secToUs(durSec)
			startUs := cursorUs
			if clip.StartSec > 0 && secToUs(clip.StartSec) >= cursorUs {
				startUs = secToUs(clip.StartSec)
			}
			cw, ch := clip.Width, clip.Height
			if cw <= 0 {
				cw = width
			}
			if ch <= 0 {
				ch = height
			}
			matType := "video"
			matDurUs := durUs
			if clip.IsImage {
				matType = "photo"
				matDurUs = defaultPhotoDurUs
			}
			matID := newID()
			videoMats = append(videoMats, map[string]any{
				"audio_fade":       nil,
				"category_id":      "",
				"category_name":    "local",
				"check_flag":       63487,
				"crop_ratio":       "free",
				"crop_scale":       1.0,
				"duration":         matDurUs,
				"height":           ch,
				"id":               matID,
				"local_material_id": matID,
				"material_id":      matID,
				"material_name":    filepath.Base(absClip),
				"media_path":       "",
				"path":             absClip,
				"source_platform":  0,
				"team_id":          "",
				"type":             matType,
				"width":            cw,
			})
			metaVideos = append(metaVideos, map[string]any{
				"id":        matID,
				"file_Path": absClip,
				"duration":  matDurUs,
				"metetype":  matType,
			})
			segs = append(segs, buildMediaSegment(matID, newSpeed(), startUs, durUs, 0, 1.0, 0))
			cursorUs = startUs + durUs
			if cursorUs > maxDurUs {
				maxDurUs = cursorUs
			}
		}
		tracks = append(tracks, map[string]any{
			"attribute":       0,
			"flag":            0,
			"id":              newID(),
			"is_default_name": false,
			"name":            "视频",
			"segments":        segs,
			"type":            "video",
		})
		totalSegs += len(segs)
	}

	// 2. Voice audio track (either paragraphs with 180ms gap or single VoiceAudio)
	var computedSubs []DraftSubtitleLine
	if len(req.Paragraphs) > 0 {
		voiceSegs := make([]map[string]any, 0, len(req.Paragraphs))
		cursorMs := int64(0)
		for idx, p := range req.Paragraphs {
			durSec := p.DurationSec
			absAudio := ""
			if strings.TrimSpace(p.AudioPath) != "" {
				absAudio, _ = filepath.Abs(p.AudioPath)
				if durSec <= 0 && req.FFprobePath != "" {
					if d, err := probeDurationSec(req.FFprobePath, absAudio); err == nil && d > 0 {
						durSec = d
					}
				}
			}
			if durSec <= 0 {
				durSec = estimateTextDurationSec(p.Text)
			}
			blockStartMs := cursorMs
			blockDurMs := int64(math.Round(durSec * 1000))
			if blockDurMs < 100 {
				blockDurMs = 100
			}
			blockEndMs := blockStartMs + blockDurMs

			if absAudio != "" {
				matID := newID()
				audioDurUs := blockDurMs * 1000
				audioMats = append(audioMats, buildAudioMaterial(matID, filepath.Base(absAudio), absAudio, audioDurUs))
				metaAudios = append(metaAudios, map[string]any{"id": matID, "file_Path": absAudio, "duration": audioDurUs, "metetype": "music"})
				voiceSegs = append(voiceSegs, buildMediaSegment(matID, newSpeed(), blockStartMs*1000, audioDurUs, 0, 1.0, 0))
			}

			lines := splitParagraphLines(p.Text)
			computedSubs = append(computedSubs, splitLinesProportionalMs(lines, blockStartMs, blockEndMs)...)

			cursorMs = blockEndMs
			if idx < len(req.Paragraphs)-1 {
				cursorMs += int64(gapMs)
			}
		}
		if len(voiceSegs) > 0 {
			tracks = append(tracks, map[string]any{
				"attribute":       0,
				"flag":            0,
				"id":              newID(),
				"is_default_name": false,
				"name":            "配音",
				"segments":        voiceSegs,
				"type":            "audio",
			})
			totalSegs += len(voiceSegs)
		}
		if cursorMs*1000 > maxDurUs {
			maxDurUs = cursorMs * 1000
		}
	} else if req.VoiceAudio != nil && strings.TrimSpace(req.VoiceAudio.Path) != "" {
		absVoice, _ := filepath.Abs(req.VoiceAudio.Path)
		durSec := req.VoiceAudio.DurationSec
		if durSec <= 0 && req.FFprobePath != "" {
			if d, err := probeDurationSec(req.FFprobePath, absVoice); err == nil && d > 0 {
				durSec = d
			}
		}
		if durSec <= 0 {
			durSec = 10.0
		}
		startUs := secToUs(max(0, req.VoiceAudio.StartSec))
		durUs := secToUs(durSec)
		vol := req.VoiceAudio.Volume
		if vol <= 0 {
			vol = 1.0
		}
		matID := newID()
		label := req.VoiceAudio.Name
		if label == "" {
			label = filepath.Base(absVoice)
		}
		audioMats = append(audioMats, buildAudioMaterial(matID, label, absVoice, durUs))
		metaAudios = append(metaAudios, map[string]any{"id": matID, "file_Path": absVoice, "duration": durUs, "metetype": "music"})
		tracks = append(tracks, map[string]any{
			"attribute":       0,
			"flag":            0,
			"id":              newID(),
			"is_default_name": false,
			"name":            "配音",
			"segments":        []map[string]any{buildMediaSegment(matID, newSpeed(), startUs, durUs, 0, vol, 0)},
			"type":            "audio",
		})
		totalSegs++
		if startUs+durUs > maxDurUs {
			maxDurUs = startUs + durUs
		}
	}

	// 3. Optional BGM audio track
	if req.BGMAudio != nil && strings.TrimSpace(req.BGMAudio.Path) != "" {
		absBGM, _ := filepath.Abs(req.BGMAudio.Path)
		durSec := req.BGMAudio.DurationSec
		if durSec <= 0 && req.FFprobePath != "" {
			if d, err := probeDurationSec(req.FFprobePath, absBGM); err == nil && d > 0 {
				durSec = d
			}
		}
		if durSec <= 0 {
			if maxDurUs > 0 {
				durSec = float64(maxDurUs) / MicrosecondsPerSec
			} else {
				durSec = 30.0
			}
		}
		durUs := secToUs(durSec)
		startUs := secToUs(max(0, req.BGMAudio.StartSec))
		vol := req.BGMAudio.Volume
		if vol <= 0 {
			vol = 0.25
		}
		matID := newID()
		label := req.BGMAudio.Name
		if label == "" {
			label = filepath.Base(absBGM)
		}
		audioMats = append(audioMats, buildAudioMaterial(matID, label, absBGM, durUs))
		metaAudios = append(metaAudios, map[string]any{"id": matID, "file_Path": absBGM, "duration": durUs, "metetype": "music"})
		tracks = append(tracks, map[string]any{
			"attribute":       0,
			"flag":            0,
			"id":              newID(),
			"is_default_name": false,
			"name":            "BGM",
			"segments":        []map[string]any{buildMediaSegment(matID, newSpeed(), startUs, durUs, 0, vol, 0)},
			"type":            "audio",
		})
		totalSegs++
		if startUs+durUs > maxDurUs {
			maxDurUs = startUs + durUs
		}
	}

	// 4. Subtitle track (white text + black border width 40)
	subs := req.Subtitles
	if len(subs) == 0 {
		subs = computedSubs
	}
	subCount := 0
	if len(subs) > 0 {
		subSegs := make([]map[string]any, 0, len(subs))
		var prevEndUs int64
		for _, ln := range subs {
			text := strings.TrimSpace(ln.Text)
			if text == "" {
				continue
			}
			startUs := secToUs(max(0, ln.StartSec))
			endUs := secToUs(max(ln.StartSec, ln.EndSec))
			if startUs < prevEndUs {
				startUs = prevEndUs
			}
			if endUs-startUs < 100_000 { // min 100ms
				endUs = startUs + 100_000
			}
			durUs := endUs - startUs

			matID := newID()
			textMats = append(textMats, buildSubtitleMaterial(matID, text))
			subSegs = append(subSegs, buildTextSegment(matID, newSpeed(), startUs, durUs))
			prevEndUs = endUs
			subCount++
			if endUs > maxDurUs {
				maxDurUs = endUs
			}
		}
		if len(subSegs) > 0 {
			tracks = append(tracks, map[string]any{
				"attribute":       0,
				"flag":            0,
				"id":              newID(),
				"is_default_name": false,
				"name":            "字幕",
				"segments":        subSegs,
				"type":            "text",
			})
			totalSegs += len(subSegs)
		}
	}

	nowSec := time.Now().Unix()
	nowUs := time.Now().UnixMicro()
	draftID := strings.ToUpper(uuid.NewString())

	draftContent := map[string]any{
		"canvas_config": map[string]any{
			"height": height,
			"ratio":  "original",
			"width":  width,
		},
		"color_space": 0,
		"config": map[string]any{
			"maintrack_adsorb": true,
			"subtitle_sync":    true,
		},
		"create_time": nowSec,
		"duration":    maxDurUs,
		"fps":         fps,
		"id":          draftID,
		"last_modified_platform": map[string]any{
			"app_id":      3704,
			"app_source":  "lv",
			"app_version": "5.9.0",
			"os":          "windows",
		},
		"platform": map[string]any{
			"app_id":      3704,
			"app_source":  "lv",
			"app_version": "5.9.0",
			"os":          "windows",
		},
		"materials": map[string]any{
			"audios": textOrEmptyAudios(audioMats),
			"images": []any{},
			"speeds": speedMats,
			"texts":  textMats,
			"videos": videoMats,
		},
		"name":                        name,
		"new_version":                 "110.0.0",
		"render_index_track_mode_on":  true,
		"source":                      "default",
		"tracks":                      tracks,
		"update_time":                 nowSec,
		"version":                     360000,
	}

	metaMaterials := []map[string]any{
		{"type": 0, "value": metaVideos},
		{"type": 1, "value": []any{}},
		{"type": 2, "value": []any{}},
		{"type": 3, "value": []any{}},
		{"type": 6, "value": metaAudios},
		{"type": 7, "value": []any{}},
		{"type": 8, "value": []any{}},
	}
	draftMeta := map[string]any{
		"draft_fold_path":         draftPath,
		"draft_id":                draftID,
		"draft_is_invisible":      false,
		"draft_materials":         metaMaterials,
		"draft_name":              name,
		"draft_root_path":         root,
		"tm_draft_cloud_modified": 0,
		"tm_draft_create":         nowUs,
		"tm_draft_modified":       nowUs,
		"tm_duration":             maxDurUs,
	}

	contentBytes, err := json.MarshalIndent(draftContent, "", "  ")
	if err != nil {
		return nil, err
	}
	metaBytes, err := json.MarshalIndent(draftMeta, "", "  ")
	if err != nil {
		return nil, err
	}

	infoPath := filepath.Join(draftPath, "draft_info.json")
	contentPath := filepath.Join(draftPath, "draft_content.json")
	metaPath := filepath.Join(draftPath, "draft_meta_info.json")

	if err := os.WriteFile(infoPath, contentBytes, 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(contentPath, contentBytes, 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(metaPath, metaBytes, 0o644); err != nil {
		return nil, err
	}

	return &ExportDraftResult{
		DraftName:     name,
		DraftPath:     draftPath,
		InfoPath:      infoPath,
		ContentPath:   contentPath,
		MetaPath:      metaPath,
		DurationSec:   float64(maxDurUs) / MicrosecondsPerSec,
		TrackCount:    len(tracks),
		SegmentCount:  totalSegs,
		SubtitleCount: subCount,
	}, nil
}

func textOrEmptyAudios(a []map[string]any) []map[string]any {
	if a == nil {
		return []map[string]any{}
	}
	return a
}

func buildAudioMaterial(id, name, absPath string, durUs int64) map[string]any {
	return map[string]any{
		"app_id":               0,
		"category_id":          "",
		"category_name":        "local",
		"check_flag":           3,
		"copyright_limit_type": "none",
		"duration":             durUs,
		"effect_id":            "",
		"formula_id":           "",
		"id":                   id,
		"local_material_id":    id,
		"music_id":             id,
		"name":                 name,
		"path":                 absPath,
		"source_platform":      0,
		"type":                 "extract_music",
		"wave_points":          []any{},
	}
}

func buildMediaSegment(matID, speedID string, startUs, durUs, srcStartUs int64, volume float64, renderIndex int) map[string]any {
	return map[string]any{
		"id":       newID(),
		"material_id": matID,
		"source_timerange": map[string]int64{
			"start":    srcStartUs,
			"duration": durUs,
		},
		"target_timerange": map[string]int64{
			"start":    startUs,
			"duration": durUs,
		},
		"speed":               1.0,
		"volume":              volume,
		"last_nonzero_volume": 1.0,
		"reverse":             false,
		"visible":             true,
		"render_index":        renderIndex,
		"track_render_index":  0,
		"track_attribute":     0,
		"extra_material_refs": []string{speedID},
		"common_keyframes":    []any{},
		"keyframe_refs":       []any{},
		"is_tone_modify":      false,
	}
}

// buildSubtitleMaterial produces white text (size 5.0) with solid black border width 40.0
// (mapped via Jianying's width/100*0.2 = 0.08 factor), matching jianying_voice_draft.py.
func buildSubtitleMaterial(id, text string) map[string]any {
	contentObj := map[string]any{
		"text": text,
		"styles": []map[string]any{
			{
				"fill": map[string]any{
					"alpha": 1.0,
					"content": map[string]any{
						"render_type": "solid",
						"solid": map[string]any{
							"alpha": 1.0,
							"color": []float64{1.0, 1.0, 1.0},
						},
					},
				},
				"range":     []int{0, utf8.RuneCountInString(text)},
				"size":      5.0,
				"bold":      false,
				"italic":    false,
				"underline": false,
				"strokes": []map[string]any{
					{
						"content": map[string]any{
							"solid": map[string]any{
								"alpha": 1.0,
								"color": []float64{0.0, 0.0, 0.0},
							},
						},
						"width": defaultBorderWidth / 100.0 * 0.2,
					},
				},
			},
		},
	}
	contentJSON, _ := json.Marshal(contentObj)
	return map[string]any{
		"id":                         id,
		"content":                    string(contentJSON),
		"typesetting":                0,
		"alignment":                  1,
		"letter_spacing":             0.0,
		"line_spacing":               0.02,
		"line_feed":                  1,
		"line_max_width":             0.82,
		"force_apply_line_max_width": false,
		"check_flag":                 15, // 7 base + 8 border
		"type":                       "subtitle",
		"global_alpha":               1.0,
	}
}

func buildTextSegment(matID, speedID string, startUs, durUs int64) map[string]any {
	return map[string]any{
		"id":               newID(),
		"material_id":      matID,
		"source_timerange": nil,
		"target_timerange": map[string]int64{
			"start":    startUs,
			"duration": durUs,
		},
		"clip": map[string]any{
			"alpha":     1.0,
			"flip":      map[string]bool{"horizontal": false, "vertical": false},
			"rotation":  0.0,
			"scale":     map[string]float64{"x": 1.0, "y": 1.0},
			"transform": map[string]float64{"x": 0.0, "y": -0.8},
		},
		"speed":               1.0,
		"volume":              1.0,
		"last_nonzero_volume": 1.0,
		"visible":             true,
		"render_index":        15000,
		"track_render_index":  0,
		"track_attribute":     0,
		"extra_material_refs": []string{speedID},
		"common_keyframes":    []any{},
		"keyframe_refs":       []any{},
	}
}

func splitParagraphLines(text string) []string {
	var lines []string
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if t := strings.TrimSpace(raw); t != "" {
			lines = append(lines, t)
		}
	}
	return lines
}

// splitLinesProportionalMs divides [blockStartMs, blockEndMs] across lines using
// integer milliseconds weighted by CJK/alphanumeric character counts, matching
// jianying_voice_draft.py (+2ms guard between adjacent lines, min 200ms except last,
// last line snapped to blockEndMs, min 100ms guard).
func splitLinesProportionalMs(lines []string, blockStartMs, blockEndMs int64) []DraftSubtitleLine {
	if len(lines) == 0 || blockEndMs <= blockStartMs {
		return nil
	}
	weights := make([]int, len(lines))
	totalW := 0
	for i, ln := range lines {
		w := 0
		for _, r := range ln {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || (r >= 0x4E00 && r <= 0x9FFF) {
				w++
			}
		}
		if w < 1 {
			w = 1
		}
		weights[i] = w
		totalW += w
	}

	out := make([]DraftSubtitleLine, 0, len(lines))
	prevEnd := blockStartMs
	cum := 0
	span := float64(blockEndMs - blockStartMs)
	for j, ln := range lines {
		cum += weights[j]
		endMs := blockEndMs
		if j < len(lines)-1 {
			endMs = blockStartMs + int64(math.Round(span*float64(cum)/float64(totalW)))
			if endMs < prevEnd+200 {
				endMs = prevEnd + 200
			}
		}
		if endMs > blockEndMs {
			endMs = blockEndMs
		}
		startMs := prevEnd
		if j > 0 {
			startMs = prevEnd + 2
		}
		if endMs-startMs < 100 {
			endMs = min(blockEndMs, startMs+100)
		}
		if endMs <= startMs {
			continue
		}
		out = append(out, DraftSubtitleLine{
			Text:     ln,
			StartSec: float64(startMs) / 1000.0,
			EndSec:   float64(endMs) / 1000.0,
		})
		prevEnd = endMs
	}
	return out
}

func estimateTextDurationSec(text string) float64 {
	n := 0
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || (r >= 0x4E00 && r <= 0x9FFF) {
			n++
		}
	}
	d := float64(n) / 4.2
	if d < 1.2 {
		return 1.2
	}
	return d
}

func probeDurationSec(ffprobePath, mediaPath string) (float64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, ffprobePath,
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		mediaPath,
	)
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return 0, err
	}
	return strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
}

var reBadDraftChars = regexp.MustCompile(`[\\/:*?"<>|]+`)

func sanitizeDraftName(name string) string {
	s := strings.TrimSpace(reBadDraftChars.ReplaceAllString(name, "_"))
	return strings.Trim(s, ". ")
}

func secToUs(sec float64) int64 {
	return int64(math.Round(sec * MicrosecondsPerSec))
}

func newID() string {
	return strings.ReplaceAll(uuid.NewString(), "-", "")
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}
