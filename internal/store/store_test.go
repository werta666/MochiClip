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

	// Account analytics cache (isolated per account + cascade delete)
	if err := s.UpsertAccount(AccountRecord{ID: "acc-dy-1", Platform: "douyin", Name: "抖音A", Status: "online"}); err != nil {
		t.Fatalf("UpsertAccount dy-1: %v", err)
	}
	if err := s.UpsertAccount(AccountRecord{ID: "acc-dy-2", Platform: "douyin", Name: "抖音B", Status: "online"}); err != nil {
		t.Fatalf("UpsertAccount dy-2: %v", err)
	}
	err = s.SaveAccountAnalytics(
		AccountSnapshot{AccountID: "acc-dy-1", Platform: "douyin", Nickname: "小明科技", FollowerCount: 12345, RecentPlayCount: 88800},
		[]AccountWork{{
			AccountID: "acc-dy-1", WorkID: "aw-1", Title: "第一条测试视频",
			PlayCount: 55000, LikeCount: 1200, FinishRate: 34.5, BounceRate2s: 42.1,
			FinishRate5s: 61.3, AvgViewProportion: 48.2, FanViewProportion: 21.5, CoverShow: 300, HomepageVisits: 12,
		}},
	)
	if err != nil {
		t.Fatalf("SaveAccountAnalytics dy-1: %v", err)
	}
	snap1, err := s.GetAccountSnapshot("acc-dy-1")
	if err != nil || snap1 == nil || snap1.Nickname != "小明科技" || snap1.FollowerCount != 12345 {
		t.Fatalf("GetAccountSnapshot dy-1 mismatch: %+v err=%v", snap1, err)
	}
	snap2, err := s.GetAccountSnapshot("acc-dy-2")
	if err != nil || snap2 != nil {
		t.Fatalf("expected nil snapshot for dy-2, got %+v err=%v", snap2, err)
	}
	works1, err := s.ListAccountWorks("acc-dy-1")
	if err != nil || len(works1) != 1 || works1[0].PlayCount != 55000 || works1[0].BounceRate2s != 42.1 || works1[0].FanViewProportion != 21.5 {
		t.Fatalf("ListAccountWorks dy-1 mismatch: %+v err=%v", works1, err)
	}
	if err := s.SaveAccountAIReport(AccountAIReport{AccountID: "acc-dy-1", ReportType: "account", ModelName: "mock", ContentJSON: `{"score":82}`}); err != nil {
		t.Fatalf("SaveAccountAIReport: %v", err)
	}
	reps, err := s.ListAccountAIReports("acc-dy-1")
	if err != nil || len(reps) != 1 || reps[0].ModelName != "mock" {
		t.Fatalf("ListAccountAIReports mismatch: %+v err=%v", reps, err)
	}
	if err := s.ReplaceHotTrends("douyin_hot", []HotTrendItem{{RankIdx: 1, Title: "热点测试", HotValue: 123456, Label: "爆"}}); err != nil {
		t.Fatalf("ReplaceHotTrends: %v", err)
	}
	hots, err := s.ListHotTrends("douyin_hot")
	if err != nil || len(hots) != 1 || hots[0].Title != "热点测试" {
		t.Fatalf("ListHotTrends mismatch: %+v err=%v", hots, err)
	}
	snapsAll, err := s.ListAccountSnapshots()
	if err != nil || len(snapsAll) != 1 {
		t.Fatalf("ListAccountSnapshots expected 1, got %d err=%v", len(snapsAll), err)
	}
	if err := s.DeleteAccount("acc-dy-1"); err != nil {
		t.Fatalf("DeleteAccount dy-1: %v", err)
	}
	if after, err := s.GetAccountSnapshot("acc-dy-1"); err != nil || after != nil {
		t.Fatalf("expected snapshot deleted with account, got %+v err=%v", after, err)
	}
	if afterW, err := s.ListAccountWorks("acc-dy-1"); err != nil || len(afterW) != 0 {
		t.Fatalf("expected works deleted with account, got %+v err=%v", afterW, err)
	}
	_ = s.DeleteAccount("acc-dy-2")
}
