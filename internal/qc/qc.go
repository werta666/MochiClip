package qc

import (
	"math"
	"strings"
	"unicode"
)

// Report holds automated video quality-check metrics (duration + ASR similarity).
type Report struct {
	VideoID          string   `json:"videoID"`
	VideoPath        string   `json:"videoPath"`
	ExpectedChars    int      `json:"expectedChars"`
	ActualChars      int      `json:"actualChars"`
	DurationSec      float64  `json:"durationSec"`
	ExpectedDurSec   float64  `json:"expectedDurSec"`
	DurationDeltaSec float64  `json:"durationDeltaSec"`
	Width            int      `json:"width"`
	Height           int      `json:"height"`
	HasAudio         bool     `json:"hasAudio"`
	Similarity       float64  `json:"similarity"`
	Threshold        float64  `json:"threshold"`
	ASRTranscript    string   `json:"asrTranscript"`
	Status           string   `json:"status"` // PASS | FAIL | WARN
	Reasons          []string `json:"reasons"`
}

// NormalizeText keeps only letters, digits, and CJK characters in lowercase so punctuation
// differences between script and ASR do not artificially penalize similarity.
func NormalizeText(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || (r >= 0x4E00 && r <= 0x9FFF) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// TextSimilarity computes a [0, 1] rune-level similarity score (2*LCS / (|a|+|b|)).
// Semantics closely match Python difflib.SequenceMatcher ratio used in weekly_qc_sample3.py.
func TextSimilarity(expected, actual string) float64 {
	a := []rune(NormalizeText(expected))
	b := []rune(NormalizeText(actual))
	if len(a) == 0 && len(b) == 0 {
		return 1.0
	}
	if len(a) == 0 || len(b) == 0 {
		return 0.0
	}
	// Cap very long transcripts to keep O(n*m) memory/CPU tiny.
	if len(a) > 1200 {
		a = a[:1200]
	}
	if len(b) > 1200 {
		b = b[:1200]
	}
	prev := make([]int, len(b)+1)
	curr := make([]int, len(b)+1)
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				curr[j] = prev[j-1] + 1
			} else if prev[j] >= curr[j-1] {
				curr[j] = prev[j]
			} else {
				curr[j] = curr[j-1]
			}
		}
		prev, curr = curr, prev
		clear(curr)
	}
	lcs := prev[len(b)]
	return math.Round((2.0*float64(lcs)/float64(len(a)+len(b)))*10000) / 10000
}

// Evaluate applies standard QC thresholds (duration delta <= 1.5s, ASR similarity >= threshold).
func Evaluate(r *Report) {
	if r.Threshold <= 0 {
		r.Threshold = 0.72
	}
	r.Reasons = []string{}
	r.DurationDeltaSec = math.Round(math.Abs(r.DurationSec-r.ExpectedDurSec)*1000) / 1000

	if r.DurationSec <= 0.1 {
		r.Reasons = append(r.Reasons, "成片时长异常（≤0.1s）")
	}
	if !r.HasAudio {
		r.Reasons = append(r.Reasons, "成片缺少音轨")
	}
	if r.ExpectedDurSec > 0 && r.DurationDeltaSec > 1.5 {
		r.Reasons = append(r.Reasons, "成片与预期时长差超过 1.5s")
	}
	if r.ExpectedChars > 0 && r.ActualChars > 0 && r.Similarity < r.Threshold {
		r.Reasons = append(r.Reasons, "ASR 回读文案相似度低于阈值")
	}
	switch {
	case len(r.Reasons) > 0:
		r.Status = "FAIL"
	case r.ActualChars == 0 && r.ExpectedChars > 0:
		r.Status = "WARN"
		r.Reasons = append(r.Reasons, "未执行 ASR 回读（仅完成物理时长与音轨检测）")
	default:
		r.Status = "PASS"
	}
}
