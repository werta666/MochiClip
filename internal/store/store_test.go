package store

import (
	"testing"
	"time"
)

func TestStoreRoundtrip(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()

	// Settings
	cfg, err := s.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings default: %v", err)
	}
	cfg.LLMModel = "gpt-4o-mini"
	cfg.PexelsAPIKey = "px-123"
	if err := s.SaveSettings(cfg); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	got, err := s.GetSettings()
	if err != nil || got.LLMModel != "gpt-4o-mini" || got.PexelsAPIKey != "px-123" {
		t.Fatalf("settings mismatch: %+v err=%v", got, err)
	}

	// Videos
	v := VideoRecord{
		ID:          "vid-1",
		Topic:       "早起习惯",
		Script:      "每天早起一小时",
		DouyinTitle: "早起改变了我的生活",
		DurationSec: 32.5,
		Width:       1080,
		Height:      1920,
		Aspect:      "9:16",
		Status:      "ready",
	}
	if err := s.UpsertVideo(v); err != nil {
		t.Fatalf("UpsertVideo: %v", err)
	}
	if err := s.UpdateVideoCopy("vid-1", "新标题", `["效率"]`, "小红书标题", "正文", `["自律"]`); err != nil {
		t.Fatalf("UpdateVideoCopy: %v", err)
	}
	vGot, err := s.GetVideo("vid-1")
	if err != nil || vGot.DouyinTitle != "新标题" || vGot.XHSTitle != "小红书标题" {
		t.Fatalf("GetVideo mismatch: %+v err=%v", vGot, err)
	}
	list, err := s.ListVideos()
	if err != nil || len(list) != 1 {
		t.Fatalf("ListVideos len=%d err=%v", len(list), err)
	}

	// Accounts
	acc := AccountRecord{
		ID:       "acc-1",
		Platform: "douyin",
		Name:     "测试号",
		Status:   "online",
	}
	if err := s.UpsertAccount(acc); err != nil {
		t.Fatalf("UpsertAccount: %v", err)
	}
	accs, err := s.ListAccounts()
	if err != nil || len(accs) != 1 || accs[0].Name != "测试号" {
		t.Fatalf("ListAccounts mismatch: %+v err=%v", accs, err)
	}

	// Publish jobs
	job := PublishJob{
		ID:        "job-1",
		VideoID:   "vid-1",
		AccountID: "acc-1",
		Platform:  "douyin",
		Mode:      "video",
		Title:     "新标题",
		Status:    "pending",
	}
	if err := s.UpsertPublishJob(job); err != nil {
		t.Fatalf("UpsertPublishJob: %v", err)
	}
	if err := s.UpdatePublishJobStatus("job-1", "success", "ok", "", ""); err != nil {
		t.Fatalf("UpdatePublishJobStatus: %v", err)
	}
	cnt, err := s.CountTodaySuccessByAccount("acc-1", time.Now())
	if err != nil || cnt != 1 {
		t.Fatalf("CountTodaySuccessByAccount cnt=%d err=%v", cnt, err)
	}

	if err := s.DeleteVideo("vid-1"); err != nil {
		t.Fatalf("DeleteVideo: %v", err)
	}
	if err := s.DeleteAccount("acc-1"); err != nil {
		t.Fatalf("DeleteAccount: %v", err)
	}

	// Templates (auto-seeded + CRUD)
	tpls, err := s.ListTemplates()
	if err != nil || len(tpls) < 6 {
		t.Fatalf("expected >=6 auto-seeded templates, got %d err=%v", len(tpls), err)
	}
	custom := VideoTemplate{
		ID:          "tpl-custom-1",
		Name:        "自定义测试模板",
		Category:    "自定义",
		Description: "用于测试模板 CRUD",
		Config:      TemplateConfig{TemplateMode: "web_anim", AnimStyle: "manim_board", Aspect: "9:16"},
	}
	if err := s.UpsertTemplate(custom); err != nil {
		t.Fatalf("UpsertTemplate: %v", err)
	}
	gotTpl, err := s.GetTemplate("tpl-custom-1")
	if err != nil || gotTpl.Config.AnimStyle != "manim_board" {
		t.Fatalf("GetTemplate mismatch: %+v err=%v", gotTpl, err)
	}
	if err := s.DeleteTemplate("tpl-custom-1"); err != nil {
		t.Fatalf("DeleteTemplate: %v", err)
	}

	// Copy Skills (auto-seeded + CRUD)
	csks, err := s.ListCopySkills()
	if err != nil || len(csks) < 7 {
		t.Fatalf("expected >=7 auto-seeded copy skills, got %d err=%v", len(csks), err)
	}
	cs := CopySkill{
		ID:          "copy-test-1",
		Name:        "测试口播 Skill",
		Category:    "短视频口播",
		Description: "单元测试",
		SystemRule:  "只讲结论，每句不超过12字。",
	}
	if err := s.UpsertCopySkill(cs); err != nil {
		t.Fatalf("UpsertCopySkill: %v", err)
	}
	gotCS, err := s.GetCopySkill("copy-test-1")
	if err != nil || gotCS.SystemRule != cs.SystemRule || gotCS.Category != "短视频口播" {
		t.Fatalf("GetCopySkill mismatch: %+v err=%v", gotCS, err)
	}
	if err := s.DeleteCopySkill("copy-test-1"); err != nil {
		t.Fatalf("DeleteCopySkill: %v", err)
	}
}
