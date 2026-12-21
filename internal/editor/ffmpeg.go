package editor

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type MediaEnv struct {
	FFmpegFound        bool     `json:"ffmpegFound"`
	FFmpegPath         string   `json:"ffmpegPath"`
	FFprobeFound       bool     `json:"ffprobeFound"`
	FFprobePath        string   `json:"ffprobePath"`
	AvailableEncoders  []string `json:"availableEncoders"`
	RecommendedEncoder string   `json:"recommendedEncoder"`
	VersionLine        string   `json:"versionLine"`
}

type MaterialItem struct {
	LocalPath string
	IsImage   bool
	Duration  float64
}

type ClipSegment struct {
	MaterialPath string
	IsImage      bool
	DurationSec  float64
}

type RenderRequest struct {
	FFmpegPath    string
	FFprobePath   string
	Encoder       string // h264_nvenc | h264_qsv | h264_amf | libx264 | auto
	WorkDir       string // Must contain SubtitleFile as basename (e.g. "subtitles.ass")
	VoicePath     string
	BGMPath       string
	BGMVolume     float64
	SubtitleFile  string  // Relative basename inside WorkDir (e.g. "subtitles.ass")
	Transition    string  // none | fade | dissolve | slideleft | wipeleft | zoomin
	TransitionDur float64 // e.g. 0.4
	Clips         []ClipSegment
	DurationSec   float64
	Width         int
	Height        int
	OutputPath    string
	ThumbPath     string
}

type RenderResult struct {
	OutputPath  string
	ThumbPath   string
	DurationSec float64
	EncoderUsed string
}

// DetectEnvironment locates ffmpeg/ffprobe binaries and probes real hardware encoders.
func DetectEnvironment(configuredFFmpeg, configuredFFprobe string) MediaEnv {
	env := MediaEnv{
		RecommendedEncoder: "libx264",
	}

	ff := findBinary(configuredFFmpeg, "ffmpeg")
	if ff != "" {
		env.FFmpegFound = true
		env.FFmpegPath = ff
		env.VersionLine = readVersionLine(ff)
		env.AvailableEncoders = probeEncoders(ff)
		if len(env.AvailableEncoders) > 0 {
			env.RecommendedEncoder = env.AvailableEncoders[0]
		}
	}

	fp := findBinary(configuredFFprobe, "ffprobe")
	if fp == "" && ff != "" {
		sibling := filepath.Join(filepath.Dir(ff), binaryName("ffprobe"))
		if isFile(sibling) {
			fp = sibling
		}
	}
	if fp != "" {
		env.FFprobeFound = true
		env.FFprobePath = fp
	}
	return env
}

func binaryName(base string) string {
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(base), ".exe") {
		return base + ".exe"
	}
	return base
}

func findBinary(configured, base string) string {
	if p := strings.TrimSpace(configured); p != "" && isFile(p) {
		return p
	}
	name := binaryName(base)
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		for _, cand := range []string{
			filepath.Join(exeDir, "bin", name),
			filepath.Join(exeDir, "..", "..", "bin", name),
		} {
			if isFile(cand) {
				if abs, aErr := filepath.Abs(cand); aErr == nil {
					return abs
				}
				return cand
			}
		}
	}
	if cwd, err := os.Getwd(); err == nil {
		for _, cand := range []string{
			filepath.Join(cwd, "bin", name),
			filepath.Join(cwd, "..", "..", "bin", name),
		} {
			if isFile(cand) {
				if abs, aErr := filepath.Abs(cand); aErr == nil {
					return abs
				}
				return cand
			}
		}
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	if p, err := exec.LookPath(base); err == nil {
		return p
	}
	return ""
}

func isFile(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func readVersionLine(ffmpegPath string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, ffmpegPath, "-version")
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	line, _, _ := strings.Cut(string(out), "\n")
	return strings.TrimSpace(line)
}

func probeEncoders(ffmpegPath string) []string {
	candidates := []string{"h264_nvenc", "h264_qsv", "h264_amf", "h264_videotoolbox", "libx264"}
	var okList []string
	for _, enc := range candidates {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		cmd := exec.CommandContext(ctx, ffmpegPath,
			"-hide_banner", "-loglevel", "error",
			"-f", "lavfi", "-i", "color=c=black:s=128x128:d=0.1:r=30",
			"-c:v", enc, "-f", "null", "-",
		)
		hideWindow(cmd)
		err := cmd.Run()
		cancel()
		if err == nil {
			okList = append(okList, enc)
		}
	}
	if len(okList) == 0 {
		okList = []string{"libx264"}
	}
	return okList
}

// ProbeDuration queries exact media duration in seconds via ffprobe.
func ProbeDuration(ctx context.Context, ffprobePath, mediaPath string) (float64, error) {
	if strings.TrimSpace(ffprobePath) == "" {
		return 0, errors.New("ffprobe not available")
	}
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

// PlanClips divides totalDuration into crisp 3-5s shots cycling smoothly across materials.
func PlanClips(totalDuration float64, materials []MaterialItem, maxClipSec float64) []ClipSegment {
	if totalDuration <= 0 || len(materials) == 0 {
		return nil
	}
	if maxClipSec <= 0 {
		maxClipSec = 4.5
	}
	var segments []ClipSegment
	remaining := totalDuration
	idx := 0
	for remaining > 0.05 {
		m := materials[idx%len(materials)]
		segDur := maxClipSec
		if remaining < segDur {
			segDur = remaining
		}
		if segDur < 1.2 && len(segments) > 0 {
			segments[len(segments)-1].DurationSec += segDur
			break
		}
		segments = append(segments, ClipSegment{
			MaterialPath: m.LocalPath,
			IsImage:      m.IsImage,
			DurationSec:  segDur,
		})
		remaining -= segDur
		idx++
	}
	return segments
}

// PlanClipsByScenes binds scene-specific materials 1-to-1 proportionally to scene duration hints.
func PlanClipsByScenes(totalDuration float64, sceneWeights []float64, materials []MaterialItem) []ClipSegment {
	if len(sceneWeights) == 0 || len(materials) == 0 || totalDuration <= 0 {
		return PlanClips(totalDuration, materials, 4.5)
	}
	var sum float64
	for _, w := range sceneWeights {
		if w <= 0 {
			w = 4.0
		}
		sum += w
	}
	segs := make([]ClipSegment, 0, len(sceneWeights))
	allocated := 0.0
	for i, w := range sceneWeights {
		if w <= 0 {
			w = 4.0
		}
		d := totalDuration * (w / sum)
		if i == len(sceneWeights)-1 {
			d = totalDuration - allocated
		}
		if d < 0.8 {
			d = 0.8
		}
		allocated += d
		m := materials[i%len(materials)]
		segs = append(segs, ClipSegment{
			MaterialPath: m.LocalPath,
			IsImage:      m.IsImage,
			DurationSec:  d,
		})
	}
	return segs
}

func validTransition(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "fade", "dissolve", "slideleft", "wipeleft", "zoomin":
		return strings.ToLower(strings.TrimSpace(t))
	default:
		return "none"
	}
}

// BuildFFmpegArgs constructs a single-pass FFmpeg command with real xfade transitions,
// voice loudness normalization, BGM sidechain auto-ducking, and relative ASS subtitle burn.
func BuildFFmpegArgs(req RenderRequest, encoder string) []string {
	w, h := req.Width, req.Height
	if w <= 0 {
		w = 1080
	}
	if h <= 0 {
		h = 1920
	}

	trans := validTransition(req.Transition)
	transDur := req.TransitionDur
	if transDur <= 0 {
		transDur = 0.4
	}
	useXfade := trans != "none" && len(req.Clips) > 1
	if useXfade {
		for _, c := range req.Clips {
			if c.DurationSec <= transDur+0.25 {
				useXfade = false
				break
			}
		}
	}

	args := []string{"-y", "-hide_banner", "-loglevel", "error"}

	// Input clips (pad non-final clips by transDur when xfade is active so total length matches audio).
	clipDurs := make([]float64, len(req.Clips))
	for i, seg := range req.Clips {
		d := seg.DurationSec
		if useXfade && i < len(req.Clips)-1 {
			d += transDur
		}
		clipDurs[i] = d
		if seg.IsImage {
			args = append(args, "-loop", "1", "-t", fmt.Sprintf("%.3f", d), "-i", seg.MaterialPath)
		} else {
			args = append(args, "-stream_loop", "-1", "-t", fmt.Sprintf("%.3f", d), "-i", seg.MaterialPath)
		}
	}

	voiceIdx := len(req.Clips)
	args = append(args, "-i", req.VoicePath)

	bgmIdx := -1
	if strings.TrimSpace(req.BGMPath) != "" {
		bgmIdx = voiceIdx + 1
		args = append(args, "-stream_loop", "-1", "-i", req.BGMPath)
	}

	var filters []string
	var concatInputs strings.Builder

	for i, seg := range req.Clips {
		d := clipDurs[i]
		frames := max(1, int(d*30+0.5))
		var vf string
		if seg.IsImage {
			vf = fmt.Sprintf("[%d:v]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,setsar=1,zoompan=z='min(zoom+0.0010,1.12)':d=%d:s=%dx%d:fps=30,format=yuv420p,trim=duration=%.3f,setpts=PTS-STARTPTS[v%d]",
				i, w, h, w, h, frames, w, h, d, i)
		} else {
			vf = fmt.Sprintf("[%d:v]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,setsar=1,fps=30,format=yuv420p,trim=duration=%.3f,setpts=PTS-STARTPTS[v%d]",
				i, w, h, w, h, d, i)
		}
		filters = append(filters, vf)
		fmt.Fprintf(&concatInputs, "[v%d]", i)
	}

	if len(req.Clips) == 1 {
		filters = append(filters, "[v0]null[vbase]")
	} else if useXfade {
		prevLabel := "[v0]"
		cumOffset := 0.0
		for i := 1; i < len(req.Clips); i++ {
			cumOffset += req.Clips[i-1].DurationSec
			offset := cumOffset
			outLabel := fmt.Sprintf("[vx%d]", i)
			if i == len(req.Clips)-1 {
				outLabel = "[vbase]"
			}
			filters = append(filters, fmt.Sprintf("%s[v%d]xfade=transition=%s:duration=%.3f:offset=%.3f%s",
				prevLabel, i, trans, transDur, offset, outLabel))
			prevLabel = outLabel
		}
	} else {
		filters = append(filters, fmt.Sprintf("%sconcat=n=%d:v=1:a=0[vbase]", concatInputs.String(), len(req.Clips)))
	}

	videoOut := "[vbase]"
	if sub := strings.TrimSpace(req.SubtitleFile); sub != "" {
		baseSub := filepath.Base(sub)
		filters = append(filters, fmt.Sprintf("[vbase]ass=%s[vout]", baseSub))
		videoOut = "[vout]"
	}

	audioOut := "[va]"
	if bgmIdx >= 0 {
		vol := req.BGMVolume
		if vol <= 0 || vol > 1 {
			vol = 0.28
		}
		fadeStart := max(0, req.DurationSec-2.0)
		filters = append(filters,
			fmt.Sprintf("[%d:a]dynaudnorm=f=150:g=15,asplit=2[va_mix][va_sc]", voiceIdx),
			fmt.Sprintf("[%d:a]volume=%.2f,afade=t=out:st=%.2f:d=2.0[ba]", bgmIdx, vol, fadeStart),
			"[ba][va_sc]sidechaincompress=threshold=0.08:ratio=2.5:attack=60:release=350[bduck]",
			"[va_mix][bduck]amix=inputs=2:duration=first:dropout_transition=2:normalize=0,alimiter=limit=0.95[aout]",
		)
		audioOut = "[aout]"
	} else {
		filters = append(filters, fmt.Sprintf("[%d:a]dynaudnorm=f=150:g=15[va]", voiceIdx))
	}

	args = append(args,
		"-filter_complex", strings.Join(filters, ";"),
		"-map", videoOut,
		"-map", audioOut,
		"-t", fmt.Sprintf("%.3f", req.DurationSec),
	)

	args = append(args, encoderArgs(encoder)...)
	args = append(args,
		"-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "192k",
		"-movflags", "+faststart",
		"-progress", "pipe:1", "-nostats",
		req.OutputPath,
	)
	return args
}

func encoderArgs(encoder string) []string {
	switch encoder {
	case "h264_nvenc":
		return []string{"-c:v", "h264_nvenc", "-preset", "p4", "-cq", "23"}
	case "h264_qsv":
		return []string{"-c:v", "h264_qsv", "-global_quality", "23"}
	case "h264_amf":
		return []string{"-c:v", "h264_amf", "-quality", "balanced", "-rc", "cqp", "-qp_i", "23", "-qp_p", "23"}
	case "h264_videotoolbox":
		return []string{"-c:v", "h264_videotoolbox", "-b:v", "6M"}
	default:
		return []string{"-c:v", "libx264", "-preset", "veryfast", "-crf", "22"}
	}
}

func extractThumb(ctx context.Context, ffmpegPath, videoPath, thumbPath string, seekSec float64) error {
	if err := os.MkdirAll(filepath.Dir(thumbPath), 0o755); err != nil {
		return err
	}
	if seekSec < 0.2 {
		seekSec = 0.2
	}
	tCmd := exec.CommandContext(ctx, ffmpegPath,
		"-y", "-hide_banner", "-loglevel", "error",
		"-ss", fmt.Sprintf("%.2f", seekSec),
		"-i", videoPath,
		"-vframes", "1", "-q:v", "2",
		thumbPath,
	)
	hideWindow(tCmd)
	return tCmd.Run()
}

// RenderVideo runs FFmpeg with live progress callbacks and extracts a poster thumbnail.
func RenderVideo(ctx context.Context, req RenderRequest, onProgress func(pct float64, stage string)) (*RenderResult, error) {
	if strings.TrimSpace(req.FFmpegPath) == "" {
		return nil, errors.New("未找到 FFmpeg，请在设置中一键下载或指定 ffmpeg.exe 路径")
	}
	if len(req.Clips) == 0 {
		return nil, errors.New("没有可用的视频分镜素材")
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
		env := DetectEnvironment(req.FFmpegPath, req.FFprobePath)
		enc = env.RecommendedEncoder
	}

	args := BuildFFmpegArgs(req, enc)
	cmd := exec.CommandContext(ctx, req.FFmpegPath, args...)
	if req.WorkDir != "" {
		cmd.Dir = req.WorkDir
	}
	hideWindow(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("启动 FFmpeg 失败: %w", err)
	}

	totalUs := req.DurationSec * 1_000_000
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if val, ok := strings.CutPrefix(line, "out_time_us="); ok && totalUs > 0 {
			if us, pErr := strconv.ParseFloat(val, 64); pErr == nil && onProgress != nil {
				pct := us / totalUs
				if pct < 0 {
					pct = 0
				}
				if pct > 0.99 {
					pct = 0.99
				}
				onProgress(pct, fmt.Sprintf("FFmpeg 自动剪辑合成中 (%s)", enc))
			}
		}
	}

	if err := cmd.Wait(); err != nil {
		msg := strings.TrimSpace(stderrBuf.String())
		if len(msg) > 400 {
			msg = msg[len(msg)-400:]
		}
		return nil, fmt.Errorf("FFmpeg 渲染失败: %w %s", err, msg)
	}

	if strings.TrimSpace(req.ThumbPath) != "" {
		_ = extractThumb(ctx, req.FFmpegPath, req.OutputPath, req.ThumbPath, req.DurationSec*0.15)
	}

	if onProgress != nil {
		onProgress(1.0, "渲染完成")
	}
	return &RenderResult{
		OutputPath:  req.OutputPath,
		ThumbPath:   req.ThumbPath,
		DurationSec: req.DurationSec,
		EncoderUsed: enc,
	}, nil
}
