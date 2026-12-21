package tts

import (
	"strings"
	"testing"
)

func TestBuildASSSafeZones(t *testing.T) {
	cues := AllocateCues("每天早起一小时，让你的效率翻倍。坚持三十天试试看！", 10.0)
	if len(cues) < 2 {
		t.Fatalf("expected >=2 cues, got %d", len(cues))
	}
	if cues[len(cues)-1].EndSec != 10.0 {
		t.Fatalf("expected last cue to end at 10.0, got %f", cues[len(cues)-1].EndSec)
	}

	style := DefaultSubtitleStyle("Microsoft YaHei")
	style.SafeZone = "douyin"
	assDY := BuildASS(cues, style, 1080, 1920)
	if !strings.Contains(assDY, "PlayResX: 1080") || !strings.Contains(assDY, "PlayResY: 1920") {
		t.Fatalf("missing resolution header in ASS:\n%s", assDY)
	}
	if !strings.Contains(assDY, ",160,") && !strings.Contains(assDY, ",159,") {
		t.Fatalf("expected douyin right safe-zone margin in ASS:\n%s", assDY)
	}

	style.SafeZone = "xiaohongshu"
	assXHS := BuildASS(cues, style, 1080, 1920)
	if !strings.Contains(assXHS, ",360,") {
		t.Fatalf("expected xiaohongshu bottom safe-zone margin (360) in ASS:\n%s", assXHS)
	}
}

func TestWrapCaptionCJK(t *testing.T) {
	wrapped := WrapCaption("这是一段超过十四字的中文测试字幕用来验证自动换行效果", 14)
	if !strings.Contains(wrapped, `\N`) {
		t.Fatalf("expected line break in wrapped CJK caption: %q", wrapped)
	}
}

func TestRemapCuesMatchesKeptSegments(t *testing.T) {
	orig := []SubtitleCue{
		{StartSec: 0.2, EndSec: 1.8, Text: "第一句"},
		{StartSec: 3.1, EndSec: 4.5, Text: "第二句"},
		{StartSec: 6.0, EndSec: 7.2, Text: "第三句"},
	}
	// Removed [2.0, 3.0] (1.0s) and [4.6, 5.6] (1.0s).
	kept := []TimeRange{
		{Start: 0.0, End: 2.0},
		{Start: 3.0, End: 4.6},
		{Start: 5.6, End: 8.0},
	}
	got := RemapCues(orig, kept, 6.0)
	if len(got) != 3 {
		t.Fatalf("expected 3 remapped cues, got %d", len(got))
	}
	if got[0].StartSec != 0.2 || got[0].EndSec != 1.8 {
		t.Fatalf("unexpected cue 0: %+v", got[0])
	}
	if got[1].StartSec < 2.09 || got[1].StartSec > 2.11 || got[1].EndSec < 3.49 || got[1].EndSec > 3.51 {
		t.Fatalf("unexpected cue 1: %+v", got[1])
	}
	if got[2].StartSec < 3.99 || got[2].StartSec > 4.01 || got[2].EndSec < 5.19 || got[2].EndSec > 5.21 {
		t.Fatalf("unexpected cue 2: %+v", got[2])
	}
}

func TestAllocateCuesAddsPauseGap(t *testing.T) {
	cues := AllocateCues("你好世界。再见朋友。", 10.0)
	if len(cues) != 2 {
		t.Fatalf("expected 2 cues, got %d", len(cues))
	}
	if cues[1].StartSec <= cues[0].EndSec {
		t.Fatalf("expected breath pause gap between sentences, got %+v -> %+v", cues[0], cues[1])
	}
	if cues[1].EndSec != 10.0 {
		t.Fatalf("expected last cue to end at 10.0, got %f", cues[1].EndSec)
	}
}
