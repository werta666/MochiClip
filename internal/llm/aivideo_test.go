package llm

import "testing"

func TestParseAIVideoPlanJSON_Normalization(t *testing.T) {
	raw := "```json\n" + `{
  "style_bible": "Warm felt stop-motion miniature style",
  "script": "",
  "douyin_title": "毛毡小城的一天",
  "douyin_tags": ["治愈", "定格动画"],
  "assets": [
    {"id": "a1", "name": "小猫主角", "kind": "character", "prompt": "Cute felt cat, soft light", "needed": true},
    {"id": "a2", "name": "空提示词资产", "kind": "prop", "prompt": "  "}
  ],
  "shots": [
    {"id": "s1", "narration": "清晨的小猫醒来了。", "keyframe_prompt": "Static wide shot of felt cat on bed", "video_prompt": "Felt cat wakes up", "duration_sec": 1, "ref_asset_ids": ["a1", "missing"], "continuity_from_prev": true},
    {"id": "s2", "narration": "它推开窗看阳光。", "video_prompt": "Cat opens window", "duration_sec": 99, "ref_asset_ids": ["a1"], "continuity_from_prev": true, "continuity_reason": "同场景连续动作"}
  ]
}` + "\n```"

	plan, err := ParseAIVideoPlanJSON(raw, 3, 10, 5)
	if err != nil {
		t.Fatalf("ParseAIVideoPlanJSON failed: %v", err)
	}
	if len(plan.Assets) != 1 || plan.Assets[0].ID != "a1" {
		t.Fatalf("expected 1 valid asset, got %+v", plan.Assets)
	}
	if len(plan.Shots) != 2 {
		t.Fatalf("expected 2 shots, got %d", len(plan.Shots))
	}
	if plan.Shots[0].ContinuityFromPrev {
		t.Fatalf("first shot must never have continuityFromPrev=true")
	}
	if plan.Shots[0].DurationSec != 3 {
		t.Fatalf("expected shot 0 duration clamped to min 3, got %d", plan.Shots[0].DurationSec)
	}
	if plan.Shots[1].DurationSec != 10 {
		t.Fatalf("expected shot 1 duration clamped to max 10, got %d", plan.Shots[1].DurationSec)
	}
	if !plan.Shots[1].ContinuityFromPrev {
		t.Fatalf("expected shot 1 continuityFromPrev=true")
	}
	if len(plan.Shots[0].RefAssetIDs) != 1 || plan.Shots[0].RefAssetIDs[0] != "a1" {
		t.Fatalf("expected unknown asset ref stripped, got %+v", plan.Shots[0].RefAssetIDs)
	}
	if plan.Shots[0].KeyframePrompt != "Static wide shot of felt cat on bed" {
		t.Fatalf("expected shot 0 keyframePrompt preserved, got %q", plan.Shots[0].KeyframePrompt)
	}
	if plan.Shots[1].KeyframePrompt != "Cat opens window" {
		t.Fatalf("expected shot 1 keyframePrompt fallback to video_prompt, got %q", plan.Shots[1].KeyframePrompt)
	}
	if plan.Script == "" {
		t.Fatalf("expected script synthesized from shot narrations")
	}
}
