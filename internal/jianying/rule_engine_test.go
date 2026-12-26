package jianying

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildDraftByRuleAndCloudCSV(t *testing.T) {
	root := t.TempDir()
	rules := DefaultEditRules()
	if len(rules) < 3 {
		t.Fatalf("expected >=3 default rules")
	}

	res, err := BuildDraftByRule(RuleBuildRequest{
		Rule:             rules[2], // 4:3 rule
		RootDir:          root,
		DraftName:        "RuleTest_01",
		Title:            "测试标题",
		Script:           "这是一段超过十八个字用来验证自动断句换行逻辑的短视频口播文案，结尾记得点赞收藏。",
		MediaPaths:       []string{filepath.Join(root, "bg.jpg")},
		VoiceDurationSec: 12.0,
		Overwrite:        true,
	})
	if err != nil {
		t.Fatalf("BuildDraftByRule failed: %v", err)
	}
	if res.SubtitleCount < 2 || res.TrackCount < 4 {
		t.Fatalf("unexpected rule build stats: %+v", res)
	}
	ins, err := InspectDraft(res.DraftPath)
	if err != nil {
		t.Fatalf("InspectDraft rule draft failed: %v", err)
	}
	if len(ins.Texts) < 4 {
		t.Fatalf("expected title + disclaimer + wrapped subtitles, got %d texts", len(ins.Texts))
	}

	// Test CSV parser with comment header.
	csvPath := filepath.Join(root, "cloud_text_styles.csv")
	_ = os.WriteFile(csvPath, []byte("# comment\nstyle_id,name_hint,categories\n7351316503771368713,红色花字1,local\n"), 0o644)
	items := parseCloudCSV(csvPath, "text_style")
	if len(items) != 1 || items[0].ID != "7351316503771368713" || items[0].Title != "红色花字1" {
		t.Fatalf("unexpected csv items: %+v", items)
	}
}
