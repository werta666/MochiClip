package editor

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type SilenceTrimResult struct {
	OutputPath       string      `json:"outputPath"`
	OriginalDuration float64     `json:"originalDuration"`
	TrimmedDuration  float64     `json:"trimmedDuration"`
	SavedSec         float64     `json:"savedSec"`
	CutsCount        int         `json:"cutsCount"`
	KeptRanges       []TimeRange `json:"keptRanges"`
}

// TimeRange represents a half-open [Start, End] span in seconds on the original audio timeline.
type TimeRange struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

var (
	reSilenceStart = regexp.MustCompile(`silence_start:\s*([0-9.]+)`)
	reSilenceEnd   = regexp.MustCompile(`silence_end:\s*([0-9.]+)`)
)

// TrimSilence detects dead-air pauses (>= minSilenceSec below noiseDB) via FFmpeg silencedetect
// and collapses them down to keepPauseSec (e.g. 0.15s) for punchy short-video pacing.
func TrimSilence(ctx context.Context, ffmpegPath, ffprobePath, inputAudio, outputAudio string, noiseDB float64, minSilenceSec, keepPauseSec float64) (*SilenceTrimResult, error) {
	if noiseDB == 0 {
		noiseDB = -32
	}
	if minSilenceSec <= 0 {
		minSilenceSec = 0.55
	}
	if keepPauseSec < 0 {
		keepPauseSec = 0.15
	}

	origDur, err := ProbeDuration(ctx, ffprobePath, inputAudio)
	if err != nil || origDur <= 0 {
		return nil, fmt.Errorf("无法读取音频时长: %w", err)
	}

	// Step 1: Detect silence intervals.
	detectCmd := exec.CommandContext(ctx, ffmpegPath,
		"-hide_banner", "-i", inputAudio,
		"-af", fmt.Sprintf("silencedetect=noise=%.0fdB:d=%.2f", noiseDB, minSilenceSec),
		"-f", "null", "-",
	)
	hideWindow(detectCmd)
	var stderr bytes.Buffer
	detectCmd.Stderr = &stderr
	if err := detectCmd.Run(); err != nil {
		return nil, fmt.Errorf("silencedetect 执行失败: %w", err)
	}

	silences := parseSilenceIntervals(stderr.String(), origDur)
	keepSegs := buildKeepSegments(silences, origDur, keepPauseSec)
	if len(silences) == 0 || len(keepSegs) == 0 {
		// Nothing long enough to trim; copy/re-encode cleanly to outputAudio.
		return &SilenceTrimResult{
			OutputPath:       inputAudio,
			OriginalDuration: origDur,
			TrimmedDuration:  origDur,
			SavedSec:         0,
			CutsCount:        0,
		}, nil
	}

	// Step 2: Build atrim + asetpts + concat filtergraph.
	var filters []string
	var concatInputs strings.Builder
	for i, seg := range keepSegs {
		filters = append(filters, fmt.Sprintf("[0:a]atrim=start=%.3f:end=%.3f,asetpts=PTS-STARTPTS[a%d]", seg.Start, seg.End, i))
		fmt.Fprintf(&concatInputs, "[a%d]", i)
	}
	if len(keepSegs) == 1 {
		filters = append(filters, "[a0]anull[aout]")
	} else {
		filters = append(filters, fmt.Sprintf("%sconcat=n=%d:v=0:a=1[aout]", concatInputs.String(), len(keepSegs)))
	}

	trimCmd := exec.CommandContext(ctx, ffmpegPath,
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", inputAudio,
		"-filter_complex", strings.Join(filters, ";"),
		"-map", "[aout]",
		"-c:a", "aac", "-b:a", "192k",
		outputAudio,
	)
	hideWindow(trimCmd)
	var trimErr bytes.Buffer
	trimCmd.Stderr = &trimErr
	if err := trimCmd.Run(); err != nil {
		return nil, fmt.Errorf("自动裁剪静音失败: %w %s", err, strings.TrimSpace(trimErr.String()))
	}

	newDur, err := ProbeDuration(ctx, ffprobePath, outputAudio)
	if err != nil || newDur <= 0 {
		newDur = sumIntervals(keepSegs)
	}
	saved := origDur - newDur
	if saved < 0 {
		saved = 0
	}
	return &SilenceTrimResult{
		OutputPath:       outputAudio,
		OriginalDuration: origDur,
		TrimmedDuration:  newDur,
		SavedSec:         saved,
		CutsCount:        len(silences),
		KeptRanges:       keepSegs,
	}, nil
}

func parseSilenceIntervals(logText string, totalDur float64) []TimeRange {
	var out []TimeRange
	curStart := -1.0
	for _, line := range strings.Split(logText, "\n") {
		if m := reSilenceStart.FindStringSubmatch(line); len(m) == 2 {
			if v, err := strconv.ParseFloat(m[1], 64); err == nil {
				curStart = v
			}
		}
		if m := reSilenceEnd.FindStringSubmatch(line); len(m) == 2 && curStart >= 0 {
			if v, err := strconv.ParseFloat(m[1], 64); err == nil {
				if v > curStart {
					out = append(out, TimeRange{Start: curStart, End: v})
				}
				curStart = -1
			}
		}
	}
	if curStart >= 0 && curStart < totalDur {
		out = append(out, TimeRange{Start: curStart, End: totalDur})
	}
	return out
}

func buildKeepSegments(silences []TimeRange, totalDur, keepPause float64) []TimeRange {
	if len(silences) == 0 {
		return []TimeRange{{Start: 0, End: totalDur}}
	}
	var keep []TimeRange
	cursor := 0.0
	halfPause := keepPause / 2.0

	for _, s := range silences {
		// Retain a tiny lead-out pause into the silence for natural cadence.
		segEnd := s.Start + halfPause
		if segEnd > s.End {
			segEnd = s.End
		}
		if segEnd-cursor > 0.06 {
			keep = append(keep, TimeRange{Start: cursor, End: segEnd})
		}
		nextStart := s.End - halfPause
		if nextStart < segEnd {
			nextStart = s.End
		}
		cursor = nextStart
	}
	if totalDur-cursor > 0.06 {
		keep = append(keep, TimeRange{Start: cursor, End: totalDur})
	}
	return keep
}

func sumIntervals(list []TimeRange) float64 {
	var s float64
	for _, iv := range list {
		s += iv.End - iv.Start
	}
	return s
}
