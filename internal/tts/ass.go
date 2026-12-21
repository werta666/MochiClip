package tts

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

type SubtitleCue struct {
	StartSec float64 `json:"startSec"`
	EndSec   float64 `json:"endSec"`
	Text     string  `json:"text"`
}

type SubtitleStyle struct {
	FontName     string `json:"fontName"`
	FontSize     int    `json:"fontSize"`
	PrimaryColor string `json:"primaryColor"` // Hex #RRGGBB
	OutlineColor string `json:"outlineColor"` // Hex #RRGGBB
	OutlineWidth int    `json:"outlineWidth"`
	SafeZone     string `json:"safeZone"` // none | douyin | xiaohongshu
}

// DefaultSubtitleStyle returns clean high-contrast styling tuned for mobile short video.
func DefaultSubtitleStyle(fontName string) SubtitleStyle {
	if strings.TrimSpace(fontName) == "" {
		fontName = "Microsoft YaHei"
	}
	return SubtitleStyle{
		FontName:     fontName,
		FontSize:     64,
		PrimaryColor: "#FFFFFF",
		OutlineColor: "#000000",
		OutlineWidth: 4,
		SafeZone:     "douyin",
	}
}

// SplitIntoSentences splits narration text into readable subtitle segments.
func SplitIntoSentences(text string) []string {
	var out []string
	var cur strings.Builder

	flush := func() {
		s := strings.TrimSpace(cur.String())
		cur.Reset()
		if s != "" {
			out = append(out, s)
		}
	}

	for _, r := range text {
		switch r {
		case '。', '！', '？', '；', '\n', '\r', '!', '?', ';':
			if r != '\n' && r != '\r' {
				cur.WriteRune(r)
			}
			flush()
		case '，', ',':
			cur.WriteRune(r)
			// Break long clauses at commas so each caption stays punchy.
			if utf8.RuneCountInString(cur.String()) >= 12 {
				flush()
			}
		default:
			cur.WriteRune(r)
		}
	}
	flush()

	// Further split any extra-long sentence without punctuation.
	var final []string
	for _, s := range out {
		final = append(final, splitLongClause(s, 22)...)
	}
	return final
}

func splitLongClause(s string, maxRunes int) []string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return []string{s}
	}
	var out []string
	for len(runes) > maxRunes {
		cut := maxRunes
		// Prefer breaking on ASCII whitespace if near the limit.
		for i := maxRunes; i >= maxRunes-8 && i > 0; i-- {
			if unicode.IsSpace(runes[i]) {
				cut = i
				break
			}
		}
		part := strings.TrimSpace(string(runes[:cut]))
		if part != "" {
			out = append(out, part)
		}
		runes = runes[cut:]
	}
	if rest := strings.TrimSpace(string(runes)); rest != "" {
		out = append(out, rest)
	}
	return out
}

// TimeRange represents a kept [Start, End] span in seconds on the original audio timeline.
type TimeRange struct {
	Start float64
	End   float64
}

// AllocateCues distributes totalDuration across sentences using spoken-syllable and punctuation-pause weights.
func AllocateCues(text string, totalDuration float64) []SubtitleCue {
	sentences := SplitIntoSentences(text)
	if len(sentences) == 0 || totalDuration <= 0 {
		return nil
	}
	speakWeights := make([]float64, len(sentences))
	pauseWeights := make([]float64, len(sentences))
	var sum float64
	for i, s := range sentences {
		sw, pw := cueWeights(s)
		if i == len(sentences)-1 {
			pw = 0
		}
		speakWeights[i] = sw
		pauseWeights[i] = pw
		sum += sw + pw
	}

	cues := make([]SubtitleCue, 0, len(sentences))
	cursor := 0.0
	for i, s := range sentences {
		totalW := speakWeights[i] + pauseWeights[i]
		slotDur := totalDuration * (totalW / sum)
		speakDur := slotDur * (speakWeights[i] / totalW)
		end := cursor + speakDur
		if i == len(sentences)-1 {
			end = totalDuration
		}
		// Trim trailing punctuation for cleaner short-video captions.
		display := strings.TrimRight(s, "。，,；;.")
		if display == "" {
			display = s
		}
		cues = append(cues, SubtitleCue{
			StartSec: cursor,
			EndSec:   end,
			Text:     display,
		})
		cursor += slotDur
	}
	return cues
}

// RemapCues projects original word-level cue timestamps onto the trimmed timeline defined by kept ranges.
func RemapCues(cues []SubtitleCue, kept []TimeRange, trimmedDur float64) []SubtitleCue {
	if len(cues) == 0 || len(kept) == 0 {
		return cues
	}
	offsets := make([]float64, len(kept))
	totalKept := 0.0
	for i, seg := range kept {
		offsets[i] = totalKept
		if seg.End > seg.Start {
			totalKept += seg.End - seg.Start
		}
	}
	mapTime := func(t float64) float64 {
		if t <= kept[0].Start {
			return 0
		}
		for i, seg := range kept {
			if t <= seg.End {
				if t < seg.Start {
					return offsets[i]
				}
				return offsets[i] + (t - seg.Start)
			}
		}
		return totalKept
	}

	limit := totalKept
	if trimmedDur > 0 && trimmedDur < limit {
		limit = trimmedDur
	}
	out := make([]SubtitleCue, 0, len(cues))
	for _, c := range cues {
		s := mapTime(c.StartSec)
		e := mapTime(c.EndSec)
		if s > limit {
			s = limit
		}
		if e > limit {
			e = limit
		}
		if e <= s+0.04 {
			e = min(limit, s+0.08)
		}
		if e <= s {
			continue
		}
		out = append(out, SubtitleCue{
			StartSec: s,
			EndSec:   e,
			Text:     c.Text,
		})
	}
	return out
}

func cueWeights(s string) (speak, pause float64) {
	for _, r := range s {
		if unicode.IsSpace(r) {
			continue
		}
		switch r {
		case '。', '！', '？', '；', '!', '?', ';':
			pause += 2.4
		case '，', ',':
			pause += 1.2
		case '、', '：', ':':
			pause += 0.7
		default:
			if unicode.IsPunct(r) {
				continue
			}
			switch {
			case r > 0x2E80:
				speak += 1.0
			case r >= '0' && r <= '9':
				speak += 0.95
			case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
				speak += 0.45
			default:
				speak += 0.7
			}
		}
	}
	if speak < 1.0 {
		speak = 1.0
	}
	return speak, pause
}

// SafeZoneMargins computes ASS MarginL, MarginR, MarginV matching platform UI overlays.
func SafeZoneMargins(safeZone string, width, height int) (marginL, marginR, marginV int) {
	if width <= 0 {
		width = 1080
	}
	if height <= 0 {
		height = 1920
	}
	portrait := height > width
	if !portrait {
		return width / 16, width / 16, height / 12
	}
	switch strings.ToLower(strings.TrimSpace(safeZone)) {
	case "douyin":
		// Avoid bottom ~22% caption/music bar and right ~15% interaction column.
		return int(float64(width) * 0.055), int(float64(width) * 0.148), int(float64(height) * 0.219)
	case "xiaohongshu":
		// Avoid bottom ~19% bar and right ~13% icons.
		return int(float64(width) * 0.055), int(float64(width) * 0.130), int(float64(height) * 0.188)
	default:
		return int(float64(width) * 0.055), int(float64(width) * 0.055), int(float64(height) * 0.0625)
	}
}

// WrapCaption inserts ASS line breaks (\N) so CJK/Latin lines never overflow video width.
func WrapCaption(text string, maxUnits float64) string {
	text = strings.TrimSpace(text)
	if text == "" || maxUnits <= 0 {
		return text
	}
	var lines []string
	var cur strings.Builder
	curUnits := 0.0

	for _, r := range text {
		u := 0.55
		if r > 0x2E80 { // CJK and full-width symbols
			u = 1.0
		}
		if curUnits+u > maxUnits && cur.Len() > 0 {
			lines = append(lines, strings.TrimSpace(cur.String()))
			cur.Reset()
			curUnits = 0
		}
		cur.WriteRune(r)
		curUnits += u
	}
	if cur.Len() > 0 {
		lines = append(lines, strings.TrimSpace(cur.String()))
	}
	return strings.Join(lines, `\N`)
}

// BuildASS creates an ASS v4+ subtitle file with safe-zone margins and crisp outlines.
func BuildASS(cues []SubtitleCue, style SubtitleStyle, width, height int) string {
	if width <= 0 {
		width = 1080
	}
	if height <= 0 {
		height = 1920
	}
	fontName := strings.TrimSpace(style.FontName)
	if fontName == "" {
		fontName = "Microsoft YaHei"
	}
	fontSize := style.FontSize
	if fontSize <= 0 {
		if height > width {
			fontSize = 64
		} else {
			fontSize = 48
		}
	}
	outlineW := style.OutlineWidth
	if outlineW < 0 {
		outlineW = 4
	}
	marginL, marginR, marginV := SafeZoneMargins(style.SafeZone, width, height)
	primary := hexToASSColor(style.PrimaryColor, "&H00FFFFFF")
	outline := hexToASSColor(style.OutlineColor, "&H00000000")

	var b strings.Builder
	b.WriteString("[Script Info]\n")
	b.WriteString("ScriptType: v4.00+\n")
	b.WriteString("WrapStyle: 0\n")
	b.WriteString("ScaledBorderAndShadow: yes\n")
	fmt.Fprintf(&b, "PlayResX: %d\n", width)
	fmt.Fprintf(&b, "PlayResY: %d\n\n", height)

	b.WriteString("[V4+ Styles]\n")
	b.WriteString("Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding\n")
	fmt.Fprintf(&b, "Style: Default,%s,%d,%s,&H000000FF,%s,&H80000000,-1,0,0,0,100,100,1,0,1,%d,1,2,%d,%d,%d,1\n\n",
		fontName, fontSize, primary, outline, outlineW, marginL, marginR, marginV)

	b.WriteString("[Events]\n")
	b.WriteString("Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\n")

	maxUnits := 14.0
	if width > height {
		maxUnits = 26.0
	}
	for _, c := range cues {
		text := sanitizeASSText(WrapCaption(c.Text, maxUnits))
		if text == "" {
			continue
		}
		fmt.Fprintf(&b, "Dialogue: 0,%s,%s,Default,,0,0,0,,%s\n",
			formatASSTime(c.StartSec), formatASSTime(c.EndSec), text)
	}
	return b.String()
}

func formatASSTime(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	totalCS := int(sec*100 + 0.5)
	h := totalCS / 360000
	m := (totalCS % 360000) / 6000
	s := (totalCS % 6000) / 100
	cs := totalCS % 100
	return fmt.Sprintf("%d:%02d:%02d.%02d", h, m, s, cs)
}

func hexToASSColor(hex, fallback string) string {
	h := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(h) != 6 {
		return fallback
	}
	r := h[0:2]
	g := h[2:4]
	b := h[4:6]
	return fmt.Sprintf("&H00%s%s%s", strings.ToUpper(b), strings.ToUpper(g), strings.ToUpper(r))
}

func sanitizeASSText(s string) string {
	s = strings.ReplaceAll(s, "{", "(")
	s = strings.ReplaceAll(s, "}", ")")
	return s
}
