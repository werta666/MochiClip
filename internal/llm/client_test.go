package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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

func TestEnhanceMediaPromptInjectsRuleAndPreservesMentions(t *testing.T) {
	var seenSystem string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		for _, m := range body.Messages {
			if m.Role == "system" {
				seenSystem = m.Content
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"将 @图片1 置于雨夜赛博街头，柔焦冷暖光"}}]}`))
	}))
	defer srv.Close()

	c := NewClient(Config{BaseURL: srv.URL, APIKey: "test-key", Model: "test-model"})
	// Empty rule returns prompt directly without network call.
	raw, err := c.EnhanceMediaPrompt(context.Background(), "image", "将 @图片1 放街头", "  ")
	if err != nil || raw != "将 @图片1 放街头" || seenSystem != "" {
		t.Fatalf("expected bypass on empty rule, got %q err=%v sys=%q", raw, err, seenSystem)
	}
	// Non-empty rule injects rule into system prompt and preserves @图片1.
	out, err := c.EnhanceMediaPrompt(context.Background(), "image", "将 @图片1 放街头", "胶片自然光规则ABC")
	if err != nil {
		t.Fatalf("EnhanceMediaPrompt failed: %v", err)
	}
	if !strings.Contains(seenSystem, "胶片自然光规则ABC") {
		t.Fatalf("system prompt missing rule: %q", seenSystem)
	}
	if !strings.Contains(out, "@图片1") {
		t.Fatalf("output dropped @图片1 mention: %q", out)
	}
}
