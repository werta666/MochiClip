package pipeline

import (
	"context"
	"encoding/json"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mochiclip/internal/editor"
	"mochiclip/internal/postskill"
	"mochiclip/internal/stock"
	"mochiclip/internal/store"
	"mochiclip/internal/tts"
	"mochiclip/internal/webrender"
)

func requireRealFFmpeg(t *testing.T) editor.MediaEnv {
	t.Helper()
	env := editor.DetectEnvironment("", "")
	if !env.FFmpegFound || !env.FFprobeFound {
		t.Fatalf("expected portable ffmpeg/ffprobe in bin/ or PATH, got %+v", env)
	}
	return env
}

func TestE2E_TTS_EdgeAndLocalSAPI(t *testing.T) {
	env := requireRealFFmpeg(t)
	tmp := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	// 1. Test Windows local SAPI offline TTS (must always succeed offline!)
	sapiRes, err := tts.Synthesize(ctx, tts.SynthesizeOptions{
		Provider: "local_sapi",
		Text:     "你好，这是本地离线语音自动合成测试。",
		Voice:    "Microsoft Huihui Desktop",
		OutPath:  filepath.Join(tmp, "sapi.mp3"),
		ProbeDuration: func(p string) (float64, error) {
			return editor.ProbeDuration(ctx, env.FFprobePath, p)
		},
	})
	if err != nil {
		t.Fatalf("local_sapi TTS failed: %v", err)
	}
	if sapiRes.DurationSec < 0.8 {
		t.Fatalf("expected SAPI duration >= 0.8s, got %.2fs", sapiRes.DurationSec)
	}
	t.Logf("PASS local_sapi: path=%s dur=%.2fs cues=%d", sapiRes.AudioPath, sapiRes.DurationSec, len(sapiRes.Cues))

	// 2. Test Edge-TTS with automatic offline fallback
	edgeRes, err := tts.Synthesize(ctx, tts.SynthesizeOptions{
		Provider:             "edge",
		Text:                 "早起一小时，让专注成为你的核心竞争力。",
		Voice:                "zh-CN-XiaoxiaoNeural",
		Rate:                 "+0%",
		EdgeChromiumVersion:  "143.0.3650.75",
		OutPath:              filepath.Join(tmp, "edge.mp3"),
		AllowOfflineFallback: true,
		ProbeDuration: func(p string) (float64, error) {
			return editor.ProbeDuration(ctx, env.FFprobePath, p)
		},
	})
	if err != nil {
		t.Fatalf("edge TTS (with fallback) failed: %v", err)
	}
	t.Logf("PASS edge(providerUsed=%s, note=%q): dur=%.2fs cues=%d", edgeRes.ProviderUsed, edgeRes.FallbackNote, edgeRes.DurationSec, len(edgeRes.Cues))
}

func TestE2E_AutoEdit_TrimSilence(t *testing.T) {
	env := requireRealFFmpeg(t)
	tmp := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Synthesize 1.2s tone + 2.2s complete silence + 1.2s tone = 4.6s total.
	rawAudio := filepath.Join(tmp, "with_silence.wav")
	cmd := exec.CommandContext(ctx, env.FFmpegPath,
		"-y", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=1.2",
		"-f", "lavfi", "-i", "anullsrc=r=44100:cl=mono:d=2.2",
		"-f", "lavfi", "-i", "sine=frequency=520:duration=1.2",
		"-filter_complex", "[0:a][1:a][2:a]concat=n=3:v=0:a=1[a]",
		"-map", "[a]", rawAudio,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("create synthetic audio failed: %v %s", err, string(out))
	}

	trimmed := filepath.Join(tmp, "trimmed.m4a")
	res, err := editor.TrimSilence(ctx, env.FFmpegPath, env.FFprobePath, rawAudio, trimmed, -32, 0.55, 0.15)
	if err != nil {
		t.Fatalf("TrimSilence failed: %v", err)
	}
	if res.CutsCount < 1 || res.SavedSec < 1.4 {
		t.Fatalf("expected >=1.4s silence trimmed, got %+v", res)
	}
	t.Logf("PASS TrimSilence: orig=%.2fs -> trimmed=%.2fs (saved=%.2fs, cuts=%d)",
		res.OriginalDuration, res.TrimmedDuration, res.SavedSec, res.CutsCount)
}

func TestE2E_Mode1_SemanticMix_Xfade_Ducking_Subtitles(t *testing.T) {
	env := requireRealFFmpeg(t)
	tmp := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Semantic scoring sanity check
	sGood := stock.ScoreMaterial(stock.Material{Width: 1080, Height: 1920, Duration: 6, Keyword: "morning coffee"}, true, 4.0, []string{"morning coffee"}, false)
	sBad := stock.ScoreMaterial(stock.Material{Width: 1920, Height: 1080, Duration: 1, Keyword: "random car"}, true, 4.0, []string{"morning coffee"}, true)
	if sGood <= sBad+40 {
		t.Fatalf("expected semantic portrait clip to strongly outrank mismatched duplicate: good=%d bad=%d", sGood, sBad)
	}

	// Build 2 synthetic clips, voice, and BGM
	clip1 := filepath.Join(tmp, "clip1.mp4")
	clip2 := filepath.Join(tmp, "clip2.mp4")
	voice := filepath.Join(tmp, "voice.wav")
	bgm := filepath.Join(tmp, "bgm.wav")
	for _, spec := range []struct {
		out  string
		args []string
	}{
		{clip1, []string{"-y", "-f", "lavfi", "-i", "color=c=0x1E3A8A:s=720x1280:d=4:r=30", "-c:v", "libx264", "-pix_fmt", "yuv420p", clip1}},
		{clip2, []string{"-y", "-f", "lavfi", "-i", "color=c=0x0F766E:s=720x1280:d=4:r=30", "-c:v", "libx264", "-pix_fmt", "yuv420p", clip2}},
		{voice, []string{"-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=4.5", voice}},
		{bgm, []string{"-y", "-f", "lavfi", "-i", "sine=frequency=220:duration=5.0", bgm}},
	} {
		if out, err := exec.CommandContext(ctx, env.FFmpegPath, spec.args...).CombinedOutput(); err != nil {
			t.Fatalf("synth %s failed: %v %s", spec.out, err, string(out))
		}
	}

	cues := tts.AllocateCues("这是自动转场与人声闪避测试。第二句验证字幕烧录。", 4.5)
	ass := tts.BuildASS(cues, tts.DefaultSubtitleStyle("Microsoft YaHei"), 720, 1280)
	if err := os.WriteFile(filepath.Join(tmp, "subtitles.ass"), []byte(ass), 0o644); err != nil {
		t.Fatal(err)
	}

	outMP4 := filepath.Join(tmp, "mode1.mp4")
	outThumb := filepath.Join(tmp, "mode1.jpg")
	res, err := editor.RenderVideo(ctx, editor.RenderRequest{
		FFmpegPath:    env.FFmpegPath,
		FFprobePath:   env.FFprobePath,
		Encoder:       "libx264",
		WorkDir:       tmp,
		VoicePath:     voice,
		BGMPath:       bgm,
		BGMVolume:     0.15,
		SubtitleFile:  "subtitles.ass",
		Transition:    "fade",
		TransitionDur: 0.4,
		Clips: []editor.ClipSegment{
			{MaterialPath: clip1, DurationSec: 2.25},
			{MaterialPath: clip2, DurationSec: 2.25},
		},
		DurationSec: 4.5,
		Width:       720,
		Height:      1280,
		OutputPath:  outMP4,
		ThumbPath:   outThumb,
	}, nil)
	if err != nil {
		t.Fatalf("Mode 1 RenderVideo failed: %v", err)
	}
	dur, err := editor.ProbeDuration(ctx, env.FFprobePath, res.OutputPath)
	if err != nil || dur < 4.0 || dur > 5.0 {
		t.Fatalf("unexpected Mode 1 MP4 duration: %.2fs err=%v", dur, err)
	}
	if _, err := os.Stat(outThumb); err != nil {
		t.Fatalf("expected thumbnail jpg, got %v", err)
	}
	t.Logf("PASS Mode 1 (xfade+ducking+ASS): %s dur=%.2fs", outMP4, dur)
}

func TestE2E_Mode2_WebAnimationToMP4(t *testing.T) {
	env := requireRealFFmpeg(t)
	if webrender.FindBrowser() == "" {
		t.Skip("no Chrome/Edge installed")
	}
	tmp := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	voice := filepath.Join(tmp, "voice.wav")
	if out, err := exec.CommandContext(ctx, env.FFmpegPath, "-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=2.0", voice).CombinedOutput(); err != nil {
		t.Fatalf("synth voice failed: %v %s", err, string(out))
	}

	htmlStr := webrender.BuildPresetHTML("pixel_city", "像素夜景测试", []string{"第一帧测试", "第二帧测试"}, 360, 640)
	htmlPath := filepath.Join(tmp, "anim.html")
	if err := os.WriteFile(htmlPath, []byte(htmlStr), 0o644); err != nil {
		t.Fatal(err)
	}

	outMP4 := filepath.Join(tmp, "mode2_anim.mp4")
	outThumb := filepath.Join(tmp, "mode2_anim.jpg")
	err := webrender.RenderAnimationVideo(ctx, webrender.AnimationVideoRequest{
		FFmpegPath:  env.FFmpegPath,
		Encoder:     "libx264",
		WorkDir:     tmp,
		HTMLPath:    htmlPath,
		VoicePath:   voice,
		DurationSec: 2.0,
		Width:       360,
		Height:      640,
		FPS:         12,
		OutputPath:  outMP4,
		ThumbPath:   outThumb,
	}, nil)
	if err != nil {
		t.Fatalf("Mode 2 RenderAnimationVideo failed: %v", err)
	}
	dur, err := editor.ProbeDuration(ctx, env.FFprobePath, outMP4)
	if err != nil || dur < 1.6 {
		t.Fatalf("unexpected Mode 2 MP4 duration: %.2fs err=%v", dur, err)
	}
	t.Logf("PASS Mode 2 (Chrome CDP -> FFmpeg MP4): %s dur=%.2fs", outMP4, dur)
}

func TestE2E_Mode3_PostingSkillsAndOfflineCardPNG(t *testing.T) {
	skills := postskill.BuiltinSkills()
	if len(skills) < 5 {
		t.Fatalf("expected >=5 curated GitHub posting skills, got %d", len(skills))
	}
	if webrender.FindBrowser() == "" {
		t.Skip("no Chrome/Edge installed")
	}

	tmp := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	htmlStr := postskill.BuildOfflineCardHTML(postskill.SlideCard{
		Role:     "cover",
		Headline: "3个极简早起习惯",
		Bullets:  []string{"起床先喝温水", "前30分钟不看手机", "列3件今日核心任务"},
	}, 0, 4, "极简早起", "#自律 #早起")
	htmlPath := filepath.Join(tmp, "card.html")
	outPNG := filepath.Join(tmp, "card.png")
	if err := os.WriteFile(htmlPath, []byte(htmlStr), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := webrender.RenderHTMLToPNG(ctx, htmlPath, outPNG, 1080, 1440); err != nil {
		t.Fatalf("Mode 3 RenderHTMLToPNG failed: %v", err)
	}
	f, err := os.Open(outPNG)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, err := png.DecodeConfig(f)
	if err != nil || cfg.Width != 1080 || cfg.Height != 1440 {
		t.Fatalf("expected 1080x1440 PNG, got %dx%d err=%v", cfg.Width, cfg.Height, err)
	}
	t.Logf("PASS Mode 3 (3:4 Apple Card PNG): %s (%dx%d)", outPNG, cfg.Width, cfg.Height)
}

func TestE2E_Mode4_StaticAudioWaveformVideo(t *testing.T) {
	env := requireRealFFmpeg(t)
	tmp := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	imgPath := filepath.Join(tmp, "bg.png")
	voice := filepath.Join(tmp, "voice.wav")
	if out, err := exec.CommandContext(ctx, env.FFmpegPath, "-y", "-f", "lavfi", "-i", "color=c=0x2B3A67:s=720x1280:d=1", "-vframes", "1", imgPath).CombinedOutput(); err != nil {
		t.Fatalf("synth png failed: %v %s", err, string(out))
	}
	if out, err := exec.CommandContext(ctx, env.FFmpegPath, "-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=2.5", voice).CombinedOutput(); err != nil {
		t.Fatalf("synth voice failed: %v %s", err, string(out))
	}

	cues := tts.AllocateCues("静态背景搭配声波频谱测试。", 2.5)
	ass := tts.BuildASS(cues, tts.DefaultSubtitleStyle("Microsoft YaHei"), 720, 1280)
	_ = os.WriteFile(filepath.Join(tmp, "subtitles.ass"), []byte(ass), 0o644)

	outMP4 := filepath.Join(tmp, "mode4_static.mp4")
	res, err := editor.RenderStaticAudioVideo(ctx, editor.StaticVideoRequest{
		FFmpegPath:   env.FFmpegPath,
		FFprobePath:  env.FFprobePath,
		Encoder:      "libx264",
		WorkDir:      tmp,
		ImagePath:    imgPath,
		VoicePath:    voice,
		SubtitleFile: "subtitles.ass",
		Style:        "vinyl_wave",
		DurationSec:  2.5,
		Width:        720,
		Height:       1280,
		OutputPath:   outMP4,
		ThumbPath:    filepath.Join(tmp, "mode4.jpg"),
	}, nil)
	if err != nil {
		t.Fatalf("Mode 4 RenderStaticAudioVideo failed: %v", err)
	}
	dur, err := editor.ProbeDuration(ctx, env.FFprobePath, res.OutputPath)
	if err != nil || dur < 2.1 {
		t.Fatalf("unexpected Mode 4 MP4 duration: %.2fs err=%v", dur, err)
	}
	t.Logf("PASS Mode 4 (static+vinyl_wave+ASS): %s dur=%.2fs", outMP4, dur)
}

func TestE2E_All8AnimPresetsAndManimMP4(t *testing.T) {
	env := requireRealFFmpeg(t)
	presets := webrender.Presets()
	if len(presets) < 9 {
		t.Fatalf("expected 8 built-in presets + llm_custom, got %d", len(presets))
	}
	for _, p := range presets {
		if p.ID == "llm_custom" {
			continue
		}
		html := webrender.BuildPresetHTML(p.ID, "测试标题", []string{"第一句要点", "第二句要点", "第三句总结"}, 360, 640)
		if len(html) < 400 {
			t.Fatalf("preset %s generated unexpectedly short HTML", p.ID)
		}
	}
	if webrender.FindBrowser() == "" {
		t.Skip("no browser")
	}
	tmp := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	voice := filepath.Join(tmp, "v.wav")
	if out, err := exec.CommandContext(ctx, env.FFmpegPath, "-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=1.5", voice).CombinedOutput(); err != nil {
		t.Fatalf("synth voice: %v %s", err, string(out))
	}
	htmlPath := filepath.Join(tmp, "manim.html")
	_ = os.WriteFile(htmlPath, []byte(webrender.BuildPresetHTML("manim_board", "牛顿定律", []string{"惯性原理", "加速度", "反作用力"}, 360, 640)), 0o644)
	outMP4 := filepath.Join(tmp, "manim.mp4")
	if err := webrender.RenderAnimationVideo(ctx, webrender.AnimationVideoRequest{
		FFmpegPath: env.FFmpegPath, Encoder: "libx264", WorkDir: tmp, HTMLPath: htmlPath, VoicePath: voice,
		DurationSec: 1.5, Width: 360, Height: 640, FPS: 12, OutputPath: outMP4,
	}, nil); err != nil {
		t.Fatalf("manim_board render failed: %v", err)
	}
	dur, err := editor.ProbeDuration(ctx, env.FFprobePath, outMP4)
	if err != nil || dur < 1.2 {
		t.Fatalf("unexpected manim MP4 dur=%.2fs err=%v", dur, err)
	}
	t.Logf("PASS 8 presets + manim_board MP4: dur=%.2fs", dur)
}

func TestE2E_PipelineDedicatedOutputFolder(t *testing.T) {
	env := requireRealFFmpeg(t)
	tmp := t.TempDir()
	st, err := store.Open(tmp)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	cfg, err := st.GetSettings()
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	cfg.FFmpegPath = env.FFmpegPath
	cfg.FFprobePath = env.FFprobePath

	imgPath := filepath.Join(tmp, "bg.png")
	voicePath := filepath.Join(tmp, "in.wav")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, env.FFmpegPath, "-y", "-f", "lavfi", "-i", "color=c=0x1F2937:s=720x1280:d=1", "-vframes", "1", imgPath).CombinedOutput(); err != nil {
		t.Fatalf("synth bg: %v %s", err, string(out))
	}
	if out, err := exec.CommandContext(ctx, env.FFmpegPath, "-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=1.5", voicePath).CombinedOutput(); err != nil {
		t.Fatalf("synth voice: %v %s", err, string(out))
	}

	rec, err := Run(ctx, st, cfg, GenerateRequest{
		TemplateMode:      "static_audio",
		Topic:             "早起/复盘:测试?",
		Script:            "每天早起五分钟复盘今日任务。",
		AudioMode:         "file",
		ExternalAudioPath: voicePath,
		StaticStyle:       "clean_static",
		StaticImagePath:   imgPath,
		Aspect:            "9:16",
		SubtitleEnabled:   true,
	}, nil)
	if err != nil {
		t.Fatalf("pipeline.Run failed: %v", err)
	}

	outputsRoot := filepath.Clean(filepath.Join(tmp, "outputs"))
	vidDir := filepath.Clean(filepath.Dir(rec.VideoPath))
	if filepath.Dir(vidDir) != outputsRoot || vidDir == outputsRoot {
		t.Fatalf("expected video inside dedicated subfolder under outputs/, got %s", rec.VideoPath)
	}
	if strings.ContainsAny(filepath.Base(vidDir), `\/:*?"<>|`) {
		t.Fatalf("folder name contains forbidden Windows chars: %s", filepath.Base(vidDir))
	}
	for _, want := range []string{"video.mp4", "cover.jpg", "subtitles.ass", "voice.wav", "metadata.json"} {
		if _, err := os.Stat(filepath.Join(vidDir, want)); err != nil {
			t.Fatalf("expected %s in dedicated output folder %s: %v", want, vidDir, err)
		}
	}
	metaRaw, _ := os.ReadFile(filepath.Join(vidDir, "metadata.json"))
	var meta map[string]any
	if err := json.Unmarshal(metaRaw, &meta); err != nil || meta["id"] != rec.ID {
		t.Fatalf("invalid metadata.json: err=%v meta=%+v", err, meta)
	}
	workDir := filepath.Join(tmp, "work", rec.ID)
	if _, err := os.Stat(workDir); !os.IsNotExist(err) {
		t.Fatalf("expected scratch workDir %s to be cleaned up", workDir)
	}
	t.Logf("PASS dedicated folder: %s", vidDir)
}
