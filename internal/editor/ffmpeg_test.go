package editor

import (
	"math"
	"strings"
	"testing"
)

func TestPlanClipsCoversExactDuration(t *testing.T) {
	mats := []MaterialItem{
		{LocalPath: "a.mp4"},
		{LocalPath: "b.jpg", IsImage: true},
	}
	segs := PlanClips(15.0, mats, 4.0)
	if len(segs) == 0 {
		t.Fatal("expected non-empty segments")
	}
	var sum float64
	for _, s := range segs {
		sum += s.DurationSec
	}
	if math.Abs(sum-15.0) > 0.01 {
		t.Fatalf("expected total 15.0, got %.4f", sum)
	}
	if segs[0].MaterialPath == segs[1].MaterialPath {
		t.Fatalf("expected clips to rotate materials, got %+v", segs)
	}
}

func TestBuildFFmpegArgsUsesRelativeASS(t *testing.T) {
	req := RenderRequest{
		WorkDir:      `C:\Users\demo\work`,
		VoicePath:    `C:\Users\demo\work\voice.mp3`,
		BGMPath:      `C:\music\bgm.mp3`,
		BGMVolume:    0.15,
		SubtitleFile: `C:\Users\demo\work\subtitles.ass`,
		DurationSec:  12.0,
		Width:        1080,
		Height:       1920,
		OutputPath:   `C:\Users\demo\out.mp4`,
		Clips: []ClipSegment{
			{MaterialPath: `C:\mat\1.mp4`, DurationSec: 6.0},
			{MaterialPath: `C:\mat\2.jpg`, IsImage: true, DurationSec: 6.0},
		},
	}
	args := BuildFFmpegArgs(req, "libx264")
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "ass=subtitles.ass") {
		t.Fatalf("expected relative ass=subtitles.ass in filter_complex, got: %s", joined)
	}
	if strings.Contains(joined, `ass=C:\`) {
		t.Fatalf("must not embed raw Windows path in ass filter: %s", joined)
	}
	if !strings.Contains(joined, "concat=n=2:v=1:a=0") {
		t.Fatalf("expected concat filter in args: %s", joined)
	}
	if !strings.Contains(joined, "zoompan=") {
		t.Fatalf("expected Ken Burns zoompan for image clip: %s", joined)
	}
	if !strings.Contains(joined, "normalize=0") || !strings.Contains(joined, "alimiter=limit=0.95") {
		t.Fatalf("expected BGM amix normalize=0 and alimiter=limit=0.95 in args: %s", joined)
	}
}
