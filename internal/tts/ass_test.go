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
