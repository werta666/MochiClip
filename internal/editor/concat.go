package editor

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type ConcatRequest struct {
	FFmpegPath         string
	FFprobePath        string
	Encoder            string
	WorkDir            string
	ClipPaths           []string
	TargetClipDurations []float64 // Optional desired duration per clip for gentle speed-fit during voice fusion
	Width               int
	Height             int
	Transition         string
	TransitionDur      float64
	AudioFusionEnabled bool
	VoicePath          string
	BGMPath            string
	BGMVolume          float64
	SubtitleFile       string // Relative basename inside WorkDir
	OutputPath         string
	ThumbPath          string
}

// ExtractLastFrame captures the final frame of a video clip as a PNG (for shot-to-shot continuity).
func ExtractLastFrame(ctx context.Context, ffmpegPath, videoPath, outPNG string) error {
	if strings.TrimSpace(ffmpegPath) == "" {
		return errors.New("未找到 FFmpeg")
	}
	if strings.TrimSpace(videoPath) == "" {
		return errors.New("缺少源视频路径")
	}
	if err := os.MkdirAll(filepath.Dir(outPNG), 0o755); err != nil {
		return err
	}
	run := func(args []string) error {
		cmd := exec.CommandContext(ctx, ffmpegPath, args...)
		hideWindow(cmd)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
		}
		return nil
	}
	err := run([]string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-sseof", "-0.15", "-i", videoPath,
		"-update", "1", "-frames:v", "1", "-q:v", "2", outPNG,
	})
	if err == nil {
		if info, sErr := os.Stat(outPNG); sErr == nil && info.Size() > 0 {
			return nil
		}
	}
	return run([]string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", videoPath,
		"-update", "1", "-frames:v", "1", "-q:v", "2", outPNG,
	})
}

// HasAudioStream checks whether mediaPath contains at least one audio stream via ffprobe.
func HasAudioStream(ctx context.Context, ffprobePath, mediaPath string) bool {
	if strings.TrimSpace(ffprobePath) == "" || strings.TrimSpace(mediaPath) == "" {
		return false
	}
	cmd := exec.CommandContext(ctx, ffprobePath,
		"-v", "error",
		"-select_streams", "a",
		"-show_entries", "stream=index",
		"-of", "csv=p=0",
		mediaPath,
	)
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) != ""
}

// ConcatVideoClips joins ordered AI-generated video shots with optional transitions,
// optional TTS/external audio fusion, clear BGM ducking, and burned-in ASS subtitles.
func ConcatVideoClips(ctx context.Context, req ConcatRequest, onProgress func(pct float64, stage string)) (*RenderResult, error) {
	if strings.TrimSpace(req.FFmpegPath) == "" {
		return nil, errors.New("未找到 FFmpeg")
	}
	if len(req.ClipPaths) == 0 {
		return nil, errors.New("没有可拼接的分镜视频")
	}
	w, h := req.Width, req.Height
	if w <= 0 {
		w = 720
	}
	if h <= 0 {
		h = 1280
	}
	if err := os.MkdirAll(filepath.Dir(req.OutputPath), 0o755); err != nil {
		return nil, err
	}
	if req.WorkDir != "" {
		if err := os.MkdirAll(req.WorkDir, 0o755); err != nil {
			return nil, err
		}
	}

	enc := strings.TrimSpace(req.Encoder)
	if enc == "" || enc == "auto" {
		enc = DetectEnvironment(req.FFmpegPath, req.FFprobePath).RecommendedEncoder
	}

	clipDurs := make([]float64, len(req.ClipPaths))
	clipHasAudio := make([]bool, len(req.ClipPaths))
	totalClipDur := 0.0
	for i, cp := range req.ClipPaths {
		d, err := ProbeDuration(ctx, req.FFprobePath, cp)
		if err != nil || d <= 0 {
			d = 3.0
		}
		clipDurs[i] = d
		totalClipDur += d
		clipHasAudio[i] = HasAudioStream(ctx, req.FFprobePath, cp)
	}

	trans := validTransition(req.Transition)
	transDur := req.TransitionDur
	if transDur <= 0 {
		transDur = 0.35
	}
	useXfade := trans != "none" && len(req.ClipPaths) > 1
	if useXfade {
		for _, d := range clipDurs {
			if d <= transDur+0.3 {
				useXfade = false
				break
			}
		}
	}

	finalDur := totalClipDur
	if useXfade {
		finalDur = max(0.5, totalClipDur-transDur*float64(len(req.ClipPaths)-1))
	}
	useVoiceFusion := req.AudioFusionEnabled && strings.TrimSpace(req.VoicePath) != ""
	if useVoiceFusion {
		if vd, vErr := ProbeDuration(ctx, req.FFprobePath, req.VoicePath); vErr == nil && vd > 0 {
			finalDur = vd
		}
	}

	args := []string{"-y", "-hide_banner", "-loglevel", "error"}
	for _, cp := range req.ClipPaths {
		args = append(args, "-i", cp)
	}

	nextIdx := len(req.ClipPaths)
	voiceIdx := -1
	if useVoiceFusion {
		voiceIdx = nextIdx
		args = append(args, "-i", req.VoicePath)
		nextIdx++
	}
	bgmIdx := -1
	if strings.TrimSpace(req.BGMPath) != "" {
		bgmIdx = nextIdx
		args = append(args, "-stream_loop", "-1", "-i", req.BGMPath)
		nextIdx++
	}

	var filters []string
	var vConcat strings.Builder
	var aConcat strings.Builder
	speedFactors := make([]float64, len(req.ClipPaths))
	for i := range speedFactors {
		speedFactors[i] = 1.0
	}
	if useVoiceFusion && len(req.ClipPaths) > 0 && finalDur > 0 {
		desired := make([]float64, len(req.ClipPaths))
		useExplicit := len(req.TargetClipDurations) == len(req.ClipPaths)
		if useExplicit {
			for _, td := range req.TargetClipDurations {
				if td <= 0 {
					useExplicit = false
					break
				}
			}
		}
		var sumDesired float64
		for i := range req.ClipPaths {
			if useExplicit {
				desired[i] = req.TargetClipDurations[i]
			} else {
				desired[i] = clipDurs[i]
			}
			sumDesired += desired[i]
		}
		if sumDesired > 0 {
			for i := range req.ClipPaths {
				target := finalDur * (desired[i] / sumDesired)
				if useXfade && len(req.ClipPaths) > 1 {
					target += transDur * float64(len(req.ClipPaths)-1) / float64(len(req.ClipPaths))
				}
				f := target / max(0.2, clipDurs[i])
				if f < 0.75 {
					f = 0.75
				}
				if f > 1.35 {
					f = 1.35
				}
				speedFactors[i] = f
			}
		}
	}

	fittedTotal := 0.0
	for i := range req.ClipPaths {
		f := speedFactors[i]
		effDur := clipDurs[i] * f
		fittedTotal += effDur
		clipDurs[i] = effDur
	}
	if useXfade && len(req.ClipPaths) > 1 {
		fittedTotal -= transDur * float64(len(req.ClipPaths)-1)
	}

	for i := range req.ClipPaths {
		d := clipDurs[i]
		f := speedFactors[i]
		ptsExpr := "setpts=PTS-STARTPTS"
		if f < 0.97 || f > 1.03 {
			ptsExpr = fmt.Sprintf("setpts=%.4f*(PTS-STARTPTS)", f)
		}
		if useVoiceFusion && i == len(req.ClipPaths)-1 && finalDur > fittedTotal+0.05 {
			pad := finalDur - fittedTotal + 0.15
			filters = append(filters, fmt.Sprintf("[%d:v]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,setsar=1,fps=30,format=yuv420p,%s,tpad=stop_mode=clone:stop_duration=%.3f[v%d]",
				i, w, h, w, h, ptsExpr, pad, i))
			clipDurs[i] = d + pad
		} else {
			filters = append(filters, fmt.Sprintf("[%d:v]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,setsar=1,fps=30,format=yuv420p,%s[v%d]",
				i, w, h, w, h, ptsExpr, i))
		}
		fmt.Fprintf(&vConcat, "[v%d]", i)

		if !useVoiceFusion {
			if clipHasAudio[i] {
				filters = append(filters, fmt.Sprintf("[%d:a]aformat=sample_rates=44100:channel_layouts=stereo,atrim=duration=%.3f,asetpts=PTS-STARTPTS[a%d]", i, d, i))
			} else {
				filters = append(filters, fmt.Sprintf("anullsrc=r=44100:cl=stereo:d=%.3f[a%d]", d, i))
			}
			fmt.Fprintf(&aConcat, "[a%d]", i)
		}
	}

	if len(req.ClipPaths) == 1 {
		filters = append(filters, "[v0]null[vbase]")
	} else if useXfade {
		prevLabel := "[v0]"
		cumOffset := 0.0
		for i := 1; i < len(req.ClipPaths); i++ {
			cumOffset += clipDurs[i-1] - transDur
			if cumOffset < 0.05 {
				cumOffset = 0.05
			}
			outLabel := fmt.Sprintf("[vx%d]", i)
			if i == len(req.ClipPaths)-1 {
				outLabel = "[vbase]"
			}
			filters = append(filters, fmt.Sprintf("%s[v%d]xfade=transition=%s:duration=%.3f:offset=%.3f%s",
				prevLabel, i, trans, transDur, cumOffset, outLabel))
			prevLabel = outLabel
		}
	} else {
		filters = append(filters, fmt.Sprintf("%sconcat=n=%d:v=1:a=0[vbase]", vConcat.String(), len(req.ClipPaths)))
	}

	vOut := "[vbase]"
	if sub := strings.TrimSpace(req.SubtitleFile); sub != "" {
		filters = append(filters, fmt.Sprintf("[vbase]ass=%s[vout]", filepath.Base(sub)))
		vOut = "[vout]"
	}

	vol := req.BGMVolume
	if vol <= 0 || vol > 1 {
		vol = 0.28
	}
	fadeStart := max(0, finalDur-2.0)

	aOut := "[aout]"
	if useVoiceFusion {
		if bgmIdx >= 0 {
			filters = append(filters,
				fmt.Sprintf("[%d:a]dynaudnorm=f=150:g=15,asplit=2[va_mix][va_sc]", voiceIdx),
				fmt.Sprintf("[%d:a]volume=%.2f,afade=t=out:st=%.2f:d=2.0[ba]", bgmIdx, vol, fadeStart),
				"[ba][va_sc]sidechaincompress=threshold=0.08:ratio=2.5:attack=60:release=350[bduck]",
				"[va_mix][bduck]amix=inputs=2:duration=first:dropout_transition=2:normalize=0,alimiter=limit=0.95[aout]",
			)
		} else {
			filters = append(filters, fmt.Sprintf("[%d:a]dynaudnorm=f=150:g=15[aout]", voiceIdx))
		}
	} else {
		if len(req.ClipPaths) == 1 {
			filters = append(filters, "[a0]anull[anative]")
		} else if useXfade {
			prevA := "[a0]"
			for i := 1; i < len(req.ClipPaths); i++ {
				outA := fmt.Sprintf("[ax%d]", i)
				if i == len(req.ClipPaths)-1 {
					outA = "[anative]"
				}
				filters = append(filters, fmt.Sprintf("%s[a%d]acrossfade=d=%.3f:c1=tri:c2=tri%s", prevA, i, transDur, outA))
				prevA = outA
			}
		} else {
			filters = append(filters, fmt.Sprintf("%sconcat=n=%d:v=0:a=1[anative]", aConcat.String(), len(req.ClipPaths)))
		}
		if bgmIdx >= 0 {
			filters = append(filters,
				fmt.Sprintf("[%d:a]volume=%.2f,afade=t=out:st=%.2f:d=2.0[ba]", bgmIdx, vol, fadeStart),
				"[anative][ba]amix=inputs=2:duration=first:dropout_transition=2:normalize=0,alimiter=limit=0.95[aout]",
			)
		} else {
			aOut = "[anative]"
		}
	}

	args = append(args,
		"-filter_complex", strings.Join(filters, ";"),
		"-map", vOut,
		"-map", aOut,
		"-t", fmt.Sprintf("%.3f", finalDur),
	)
	args = append(args, encoderArgs(enc)...)
	args = append(args,
		"-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "192k",
		"-movflags", "+faststart",
		req.OutputPath,
	)

	if onProgress != nil {
		onProgress(0.25, fmt.Sprintf("正在拼接 %d 段分镜成片 (%s)…", len(req.ClipPaths), enc))
	}
	cmd := exec.CommandContext(ctx, req.FFmpegPath, args...)
	if req.WorkDir != "" {
		cmd.Dir = req.WorkDir
	}
	hideWindow(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("AI 视频拼接失败: %w %s", err, strings.TrimSpace(stderr.String()))
	}

	if strings.TrimSpace(req.ThumbPath) != "" {
		_ = extractThumb(ctx, req.FFmpegPath, req.OutputPath, req.ThumbPath, finalDur*0.15)
	}
	if onProgress != nil {
		onProgress(1.0, "拼接导出完成")
	}
	return &RenderResult{
		OutputPath:  req.OutputPath,
		ThumbPath:   req.ThumbPath,
		DurationSec: finalDur,
		EncoderUsed: enc,
	}, nil
}
