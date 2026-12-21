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

type StaticVideoRequest struct {
	FFmpegPath   string
	FFprobePath  string
	Encoder      string
	WorkDir      string
	ImagePath    string
	VoicePath    string
	BGMPath      string
	BGMVolume    float64
	SubtitleFile string // relative basename in WorkDir
	Style        string // clean_static | ken_burns | vinyl_wave
	DurationSec  float64
	Width        int
	Height       int
	OutputPath   string
	ThumbPath    string
}

// RenderStaticAudioVideo composes Mode 4 (static or random image + audio + optional waveform + subtitles).
func RenderStaticAudioVideo(ctx context.Context, req StaticVideoRequest, onProgress func(pct float64, stage string)) (*RenderResult, error) {
	if strings.TrimSpace(req.FFmpegPath) == "" {
		return nil, errors.New("未找到 FFmpeg")
	}
	if strings.TrimSpace(req.ImagePath) == "" {
		return nil, errors.New("缺少背景图片")
	}
	w, h := req.Width, req.Height
	if w <= 0 {
		w = 1080
	}
	if h <= 0 {
		h = 1920
	}
	if err := os.MkdirAll(filepath.Dir(req.OutputPath), 0o755); err != nil {
		return nil, err
	}
	if req.WorkDir != "" {
		_ = os.MkdirAll(req.WorkDir, 0o755)
	}

	enc := strings.TrimSpace(req.Encoder)
	if enc == "" || enc == "auto" {
		env := DetectEnvironment(req.FFmpegPath, req.FFprobePath)
		enc = env.RecommendedEncoder
	}

	args := []string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-loop", "1", "-t", fmt.Sprintf("%.3f", req.DurationSec), "-i", req.ImagePath,
		"-i", req.VoicePath,
	}
	bgmIdx := -1
	if strings.TrimSpace(req.BGMPath) != "" {
		bgmIdx = 2
		args = append(args, "-stream_loop", "-1", "-i", req.BGMPath)
	}

	var filters []string
	frames := max(1, int(req.DurationSec*30+0.5))
	style := strings.ToLower(strings.TrimSpace(req.Style))

	switch style {
	case "vinyl_wave":
		// Blurred atmospheric backdrop + crisp centered artwork card + live FFmpeg audio waveform.
		cardW := int(float64(w) * 0.78)
		cardH := cardW
		if w > h {
			cardH = int(float64(h) * 0.62)
			cardW = cardH
		}
		waveW := int(float64(w) * 0.72)
		waveH := 110
		cardY := int(float64(h)*0.16)
		waveY := cardY + cardH + 44
		if w > h {
			cardY = int(float64(h) * 0.12)
			waveY = cardY + cardH + 24
			waveH = 80
		}

		filters = append(filters,
			fmt.Sprintf("[0:v]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,boxblur=24:4,eq=brightness=-0.16:saturation=1.15,setsar=1[bg]", w, h, w, h),
			fmt.Sprintf("[0:v]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,setsar=1[card]", cardW, cardH, cardW, cardH),
			fmt.Sprintf("[1:a]showwaves=s=%dx%d:mode=cline:rate=30:colors=0xFFFFFF@0.88:scale=sqrt[wave]", waveW, waveH),
			fmt.Sprintf("[bg][card]overlay=(W-w)/2:%d[tmp1]", cardY),
			fmt.Sprintf("[tmp1][wave]overlay=(W-w)/2:%d:shortest=1[vbase]", waveY),
		)
	case "ken_burns":
		filters = append(filters,
			fmt.Sprintf("[0:v]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,setsar=1,zoompan=z='min(zoom+0.0005,1.10)':d=%d:s=%dx%d:fps=30,trim=duration=%.3f,setpts=PTS-STARTPTS[vbase]",
				w, h, w, h, frames, w, h, req.DurationSec),
		)
	default:
		filters = append(filters,
			fmt.Sprintf("[0:v]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,setsar=1,fps=30,trim=duration=%.3f,setpts=PTS-STARTPTS[vbase]",
				w, h, w, h, req.DurationSec),
		)
	}

	vOut := "[vbase]"
	if sub := strings.TrimSpace(req.SubtitleFile); sub != "" {
		filters = append(filters, fmt.Sprintf("[vbase]ass=%s[vout]", filepath.Base(sub)))
		vOut = "[vout]"
	}

	aOut := "[va]"
	if bgmIdx >= 0 {
		vol := req.BGMVolume
		if vol <= 0 || vol > 1 {
			vol = 0.28
		}
		fadeStart := max(0, req.DurationSec-2.0)
		filters = append(filters,
			"[1:a]dynaudnorm=f=150:g=15,asplit=2[va_mix][va_sc]",
			fmt.Sprintf("[%d:a]volume=%.2f,afade=t=out:st=%.2f:d=2.0[ba]", bgmIdx, vol, fadeStart),
			"[ba][va_sc]sidechaincompress=threshold=0.08:ratio=2.5:attack=60:release=350[bduck]",
			"[va_mix][bduck]amix=inputs=2:duration=first:dropout_transition=2:normalize=0,alimiter=limit=0.95[aout]",
		)
		aOut = "[aout]"
	} else {
		filters = append(filters, "[1:a]dynaudnorm=f=150:g=15[va]")
	}

	args = append(args,
		"-filter_complex", strings.Join(filters, ";"),
		"-map", vOut,
		"-map", aOut,
		"-t", fmt.Sprintf("%.3f", req.DurationSec),
	)
	args = append(args, encoderArgs(enc)...)
	args = append(args,
		"-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "192k",
		"-movflags", "+faststart",
		req.OutputPath,
	)

	if onProgress != nil {
		onProgress(0.2, fmt.Sprintf("正在合成静态音频视频 (%s)…", enc))
	}
	cmd := exec.CommandContext(ctx, req.FFmpegPath, args...)
	if req.WorkDir != "" {
		cmd.Dir = req.WorkDir
	}
	hideWindow(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("静态音频视频渲染失败: %w %s", err, strings.TrimSpace(stderr.String()))
	}

	if strings.TrimSpace(req.ThumbPath) != "" {
		_ = extractThumb(ctx, req.FFmpegPath, req.OutputPath, req.ThumbPath, req.DurationSec*0.15)
	}
	if onProgress != nil {
		onProgress(1.0, "静态音频视频完成")
	}
	return &RenderResult{
		OutputPath:  req.OutputPath,
		ThumbPath:   req.ThumbPath,
		DurationSec: req.DurationSec,
		EncoderUsed: enc,
	}, nil
}
