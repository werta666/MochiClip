package tts

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGenerateSecMSGECV2Vector(t *testing.T) {
	const want = "2CD23A2CA0B2595A-F3C846C370E05F9CC83ACC5F995C5F5D87A4D0F14CE8936A0F902E64099E38A2"
	got := GenerateSecMSGECV2(1700000000)
	if got != want {
		t.Fatalf("token mismatch:\n want: %s\n  got: %s", want, got)
	}
}

func TestEdgeTTSV2_LiveSynthesis(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	out := filepath.Join(t.TempDir(), "xiaoxiao.mp3")
	res, err := Synthesize(ctx, SynthesizeOptions{
		Provider:             "edge",
		Text:                 "你好，这是 MochiClip 内置的微软 Edge 免费神经语音实时合成测试！",
		Voice:                "zh-CN-XiaoxiaoNeural",
		Rate:                 "+0%",
		Pitch:                "+0Hz",
		EdgeChromiumVersion:  "143.0.3650.75",
		OutPath:              out,
		AllowOfflineFallback: false,
	})
	if err != nil {
		t.Fatalf("Edge-TTS v2 live synthesis failed: %v", err)
	}
	if res.ProviderUsed != "edge" {
		t.Fatalf("expected providerUsed=edge, got %s", res.ProviderUsed)
	}
	info, err := os.Stat(res.AudioPath)
	if err != nil || info.Size() < 4000 {
		t.Fatalf("expected MP3 > 4KB, got info=%+v err=%v", info, err)
	}
	t.Logf("PASS LIVE Edge-TTS v2: %s size=%d bytes dur=%.2fs cues=%d", res.AudioPath, info.Size(), res.DurationSec, len(res.Cues))
}
