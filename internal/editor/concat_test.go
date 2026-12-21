package editor

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestConcatAndExtractLastFrame_MixedAudio(t *testing.T) {
	env := DetectEnvironment("", "")
	if !env.FFmpegFound || !env.FFprobeFound {
		t.Skip("ffmpeg/ffprobe not available")
	}
	tmp := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// Clip 1: video WITH audio; Clip 2: silent video WITHOUT audio track.
	clip1 := filepath.Join(tmp, "clip1.mp4")
	clip2 := filepath.Join(tmp, "clip2.mp4")
	for _, args := range [][]string{
		{"-y", "-f", "lavfi", "-i", "color=c=0x1D4ED8:s=360x640:d=1.4:r=30", "-f", "lavfi", "-i", "sine=frequency=440:duration=1.4", "-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest", clip1},
		{"-y", "-f", "lavfi", "-i", "color=c=0x0F766E:s=360x640:d=1.4:r=30", "-c:v", "libx264", "-pix_fmt", "yuv420p", clip2},
	} {
		if out, err := exec.CommandContext(ctx, env.FFmpegPath, args...).CombinedOutput(); err != nil {
			t.Fatalf("synth clip failed: %v %s", err, string(out))
		}
	}

	framePNG := filepath.Join(tmp, "last.png")
	if err := ExtractLastFrame(ctx, env.FFmpegPath, clip1, framePNG); err != nil {
		t.Fatalf("ExtractLastFrame failed: %v", err)
	}
	if info, err := os.Stat(framePNG); err != nil || info.Size() == 0 {
		t.Fatalf("expected non-empty PNG frame, got info=%+v err=%v", info, err)
	}

	outMP4 := filepath.Join(tmp, "joined.mp4")
	res, err := ConcatVideoClips(ctx, ConcatRequest{
		FFmpegPath:         env.FFmpegPath,
		FFprobePath:        env.FFprobePath,
		Encoder:            "libx264",
		WorkDir:            tmp,
		ClipPaths:          []string{clip1, clip2},
		Width:              360,
		Height:             640,
		Transition:         "fade",
		TransitionDur:      0.3,
		AudioFusionEnabled: false,
		OutputPath:         outMP4,
		ThumbPath:          filepath.Join(tmp, "thumb.jpg"),
	}, nil)
	if err != nil {
		t.Fatalf("ConcatVideoClips (mixed audio + xfade) failed: %v", err)
	}
	dur, err := ProbeDuration(ctx, env.FFprobePath, res.OutputPath)
	if err != nil || dur < 2.0 || dur > 3.1 {
		t.Fatalf("unexpected concatenated duration: %.2fs err=%v", dur, err)
	}
	if !HasAudioStream(ctx, env.FFprobePath, res.OutputPath) {
		t.Fatalf("expected concatenated MP4 to retain audio stream")
	}
}

func TestConcatVideoClips_VoiceFusionSpeedFit(t *testing.T) {
	env := DetectEnvironment("", "")
	if !env.FFmpegFound || !env.FFprobeFound {
		t.Skip("ffmpeg/ffprobe not available")
	}
	tmp := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	clip1 := filepath.Join(tmp, "s1.mp4")
	clip2 := filepath.Join(tmp, "s2.mp4")
	voice := filepath.Join(tmp, "voice.wav")
	for _, args := range [][]string{
		{"-y", "-f", "lavfi", "-i", "color=c=0x2563EB:s=360x640:d=1.4:r=30", "-c:v", "libx264", "-pix_fmt", "yuv420p", clip1},
		{"-y", "-f", "lavfi", "-i", "color=c=0x16A34A:s=360x640:d=1.4:r=30", "-c:v", "libx264", "-pix_fmt", "yuv420p", clip2},
		{"-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=3.4", voice},
	} {
		if out, err := exec.CommandContext(ctx, env.FFmpegPath, args...).CombinedOutput(); err != nil {
			t.Fatalf("synth media failed: %v %s", err, string(out))
		}
	}

	outMP4 := filepath.Join(tmp, "fused.mp4")
	res, err := ConcatVideoClips(ctx, ConcatRequest{
		FFmpegPath:          env.FFmpegPath,
		FFprobePath:         env.FFprobePath,
		Encoder:             "libx264",
		WorkDir:             tmp,
		ClipPaths:           []string{clip1, clip2},
		TargetClipDurations: []float64{1.6, 1.8},
		Width:               360,
		Height:              640,
		Transition:          "fade",
		TransitionDur:       0.3,
		AudioFusionEnabled:  true,
		VoicePath:           voice,
		OutputPath:          outMP4,
	}, nil)
	if err != nil {
		t.Fatalf("ConcatVideoClips voice fusion speed-fit failed: %v", err)
	}
	dur, err := ProbeDuration(ctx, env.FFprobePath, res.OutputPath)
	if err != nil || dur < 3.1 || dur > 3.7 {
		t.Fatalf("expected fused MP4 ~3.4s, got %.2fs err=%v", dur, err)
	}
}
