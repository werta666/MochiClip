package llm

import "testing"

func TestParseScriptPlanJSON(t *testing.T) {
	raw := "好的，这是你的脚本：\n```json\n{\n  \"script\": \"第一句。第二句。\",\n  \"scenes\": [\n    {\"text\": \"第一句。\", \"visual_keywords\": [\"morning coffee\"], \"duration_hint_sec\": 4},\n    {\"text\": \"第二句。\", \"visual_keywords\": [\"desk work\"], \"duration_hint_sec\": 4}\n  ],\n  \"douyin_title\": \"自律早起指南\",\n  \"douyin_tags\": [\"自律\", \"效率\"],\n  \"xhs_title\": \"坚持早起30天\",\n  \"xhs_body\": \"分享我的早起流程。\",\n  \"xhs_tags\": [\"早起\", \"成长\"]\n}\n```\n希望喜欢！"

	plan, err := ParseScriptPlanJSON(raw)
	if err != nil {
		t.Fatalf("ParseScriptPlanJSON failed: %v", err)
	}
	if plan.Script != "第一句。第二句。" {
		t.Fatalf("unexpected script: %q", plan.Script)
	}
	if len(plan.Scenes) != 2 || plan.Scenes[0].VisualKeywords[0] != "morning coffee" {
		t.Fatalf("unexpected scenes: %+v", plan.Scenes)
	}
	if plan.DouyinTitle != "自律早起指南" || plan.XHSTitle != "坚持早起30天" {
		t.Fatalf("unexpected titles: %+v", plan)
	}
}

func TestParseScriptPlanJSONInvalid(t *testing.T) {
	if _, err := ParseScriptPlanJSON("not json at all"); err == nil {
		t.Fatal("expected error for non-JSON text")
	}
}
