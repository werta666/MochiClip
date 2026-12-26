package jianying

import (
	"bufio"
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// CloudAssetItem describes an entry imported from Jianying cloud CSV catalogs
// (cloud_music_library.csv, cloud_sound_effects.csv, cloud_text_styles.csv).
type CloudAssetItem struct {
	Kind        string  `json:"kind"` // music | sfx | text_style
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	DurationSec float64 `json:"durationSec"`
	Categories  string  `json:"categories"`
	URL         string  `json:"url"`
}

// CloudLibrarySnapshot holds parsed catalogs and source directory info.
type CloudLibrarySnapshot struct {
	SourceDir  string           `json:"sourceDir"`
	Found      bool             `json:"found"`
	Music      []CloudAssetItem `json:"music"`
	SFX        []CloudAssetItem `json:"sfx"`
	TextStyles []CloudAssetItem `json:"textStyles"`
}

// DetectCloudLibraryDir probes configured or standard Jianying skill data folders.
func DetectCloudLibraryDir(configured string) string {
	candidates := []string{}
	if c := strings.TrimSpace(configured); c != "" {
		candidates = append(candidates, c, filepath.Join(c, "技能", "jianying-editor", "data"), filepath.Join(c, "data"))
	}
	candidates = append(candidates,
		`E:\BaiduNetdiskDownload\AI自动化视频工作流_引擎脚本\技能\jianying-editor\data`,
		`D:\AI自动化视频工作流_引擎脚本\技能\jianying-editor\data`,
		`C:\AI自动化视频工作流_引擎脚本\技能\jianying-editor\data`,
	)
	for _, dir := range candidates {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			if fileExistsLocal(filepath.Join(dir, "cloud_music_library.csv")) ||
				fileExistsLocal(filepath.Join(dir, "cloud_text_styles.csv")) ||
				fileExistsLocal(filepath.Join(dir, "cloud_sound_effects.csv")) {
				return dir
			}
		}
	}
	return ""
}

// LoadCloudLibraries reads music, sound-effect, and flower-text CSV catalogs from dir.
func LoadCloudLibraries(configuredDir string) CloudLibrarySnapshot {
	dir := DetectCloudLibraryDir(configuredDir)
	snap := CloudLibrarySnapshot{
		SourceDir:  dir,
		Found:      dir != "",
		Music:      []CloudAssetItem{},
		SFX:        []CloudAssetItem{},
		TextStyles: []CloudAssetItem{},
	}
	if dir == "" {
		return snap
	}
	snap.Music = parseCloudCSV(filepath.Join(dir, "cloud_music_library.csv"), "music")
	snap.SFX = parseCloudCSV(filepath.Join(dir, "cloud_sound_effects.csv"), "sfx")
	snap.TextStyles = parseCloudCSV(filepath.Join(dir, "cloud_text_styles.csv"), "text_style")
	return snap
}

func parseCloudCSV(path, kind string) []CloudAssetItem {
	f, err := os.Open(path)
	if err != nil {
		return []CloudAssetItem{}
	}
	defer f.Close()

	// Strip leading comment lines starting with '#'.
	var cleanLines []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		ln := sc.Text()
		if strings.HasPrefix(strings.TrimSpace(ln), "#") || strings.TrimSpace(ln) == "" {
			continue
		}
		cleanLines = append(cleanLines, ln)
	}
	if len(cleanLines) < 2 {
		return []CloudAssetItem{}
	}

	r := csv.NewReader(strings.NewReader(strings.Join(cleanLines, "\n")))
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return []CloudAssetItem{}
	}
	col := make(map[string]int, len(header))
	for i, h := range header {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	get := func(rec []string, keys ...string) string {
		for _, k := range keys {
			if idx, ok := col[k]; ok && idx < len(rec) {
				return strings.TrimSpace(rec[idx])
			}
		}
		return ""
	}

	out := make([]CloudAssetItem, 0, len(cleanLines)-1)
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil || len(rec) == 0 {
			continue
		}
		id := get(rec, "music_id", "effect_id", "style_id", "id")
		title := get(rec, "title", "name_hint", "name")
		if id == "" || title == "" {
			continue
		}
		dur, _ := strconv.ParseFloat(get(rec, "duration_s", "duration"), 64)
		out = append(out, CloudAssetItem{
			Kind:        kind,
			ID:          id,
			Title:       title,
			DurationSec: dur,
			Categories:  get(rec, "categories", "category"),
			URL:         get(rec, "url"),
		})
	}
	return out
}

func fileExistsLocal(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
