package analyzer

import "testing"

func TestParseFFprobeAndSceneAndVolume(t *testing.T) {
	probeRaw := []byte(`{
		"format": {"duration": "12.40"},
		"streams": [
			{"codec_type": "video", "width": 1080, "height": 1920, "avg_frame_rate": "30000/1001"},
			{"codec_type": "audio"}
		]
	}`)
	tel, err := ParseFFprobeJSON(probeRaw)
	if err != nil {
		t.Fatalf("parse ffprobe: %v", err)
	}
	if tel.Aspect != "9:16" || !tel.HasAudio || tel.Width != 1080 || tel.Height != 1920 {
		t.Fatalf("unexpected tel: %+v", tel)
	}

	stderr := `
[Parsed_showinfo_1] n:0 pts_time:1.25 pos:123
[Parsed_showinfo_1] n:1 pts_time:1.40 pos:124
[Parsed_showinfo_1] n:2 pts_time:2.80 pos:125
[Parsed_showinfo_1] n:3 pts_time:6.50 pos:126
mean_volume: -16.4 dB
silence_duration: 1.24
silence_duration: 0.62
`
	cuts, f3, shots, avg := ParseSceneCuts(stderr, 12.4)
	if len(cuts) != 3 || f3 != 2 || shots != 4 || avg <= 0 {
		t.Fatalf("unexpected cuts: cuts=%v f3=%d shots=%d avg=%v", cuts, f3, shots, avg)
	}
	vol, sil := ParseVolumeAndSilence(stderr, 12.4)
	if vol != -16.4 || sil < 0.14 || sil > 0.16 {
		t.Fatalf("unexpected audio stats: vol=%v sil=%v", vol, sil)
	}
}

func TestParseAnalysisJSONWithRemake(t *testing.T) {
	raw := "```json\n" + `{
		"breakdown": {
			"title": "测试爆款",
			"transcript": "三秒教你省一半时间",
			"hook3sAnalysis": "直击痛点",
			"narrativeFormula": "钩子-干货-CTA",
			"contentHighlights": ["快节奏"],
			"visualStyleTraits": ["竖屏特写"],
			"editingPacingTraits": ["2秒一切"],
			"bgmMood": "轻快鼓点",
			"viralReasons": ["收藏价值高"],
			"emotionCurve": "先抑后扬",
			"shots": [{"index":1,"startSec":0,"endSec":3,"durationSec":3,"beatRole":"hook","visualDesc":"特写"}]
		},
		"cloneBlueprint": {
			"sourceDNA": {"hookFormula":"数字痛点","recommendedMode":"ai_video"},
			"remake": {"topic":"咖啡创业","aspect":"9:16","targetDurationSec":15,"fullScript":"新文案","shots":[{"narration":"开场","videoPrompt":"cafe close up"}]}
		}
	}` + "\n```"
	out, err := ParseAnalysisJSON(raw, true)
	if err != nil {
		t.Fatalf("parse analysis json: %v", err)
	}
	if out.Breakdown.Title != "测试爆款" || out.CloneBlueprint == nil {
		t.Fatalf("unexpected parsed output: %+v", out)
	}
	if out.CloneBlueprint.SchemaVersion != "mochi-clone/1.0" || len(out.CloneBlueprint.Remake.Shots) != 1 {
		t.Fatalf("unexpected clone blueprint: %+v", out.CloneBlueprint)
	}
}
