package store

import (
	"testing"
)

func TestAppSettingsNewFieldsAndDefaults(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	def, err := st.GetSettings()
	if err != nil {
		t.Fatalf("get default settings: %v", err)
	}
	if def.ASREngine != "api" {
		t.Fatalf("expected ASREngine api, got %q", def.ASREngine)
	}
	if def.ASRModel != "FunAudioLLM/SenseVoiceSmall" {
		t.Fatalf("expected ASRModel FunAudioLLM/SenseVoiceSmall, got %q", def.ASRModel)
	}
	if def.MCPHTTPPort != 18765 {
		t.Fatalf("expected MCPHTTPPort 18765, got %d", def.MCPHTTPPort)
	}
	if def.MCPHTTPEnabled {
		t.Fatalf("expected MCPHTTPEnabled false by default")
	}

	def.JianyingDraftDir = `D:\JianyingPro Drafts`
	def.JianyingDeviceID = "dev-123"
	def.JianyingIID = "iid-456"
	def.ASREngine = "local_funasr"
	def.ASRAPIURL = "https://example.com/v1"
	def.ASRAPIKey = "sk-test"
	def.ASRModel = "whisper-1"
	def.ASRPythonPath = `C:\Python311\python.exe`
	def.MCPHTTPEnabled = true
	def.MCPHTTPPort = 19000
	if err := st.SaveSettings(def); err != nil {
		t.Fatalf("save settings: %v", err)
	}

	got, err := st.GetSettings()
	if err != nil {
		t.Fatalf("get saved settings: %v", err)
	}
	if got.JianyingDraftDir != `D:\JianyingPro Drafts` || got.JianyingDeviceID != "dev-123" || got.JianyingIID != "iid-456" {
		t.Fatalf("jianying settings mismatch: %+v", got)
	}
	if got.ASREngine != "local_funasr" || got.ASRAPIURL != "https://example.com/v1" || got.ASRAPIKey != "sk-test" || got.ASRModel != "whisper-1" || got.ASRPythonPath != `C:\Python311\python.exe` {
		t.Fatalf("asr settings mismatch: %+v", got)
	}
	if !got.MCPHTTPEnabled || got.MCPHTTPPort != 19000 {
		t.Fatalf("mcp settings mismatch: %+v", got)
	}

	// Simulate older persisted JSON missing new fields.
	if err := st.SetKV(settingsKey, `{"llmProvider":"deepseek"}`); err != nil {
		t.Fatalf("seed legacy settings: %v", err)
	}
	migrated, err := st.GetSettings()
	if err != nil {
		t.Fatalf("get migrated settings: %v", err)
	}
	if migrated.ASREngine != "api" || migrated.ASRModel != "FunAudioLLM/SenseVoiceSmall" || migrated.MCPHTTPPort != 18765 {
		t.Fatalf("legacy migration defaults missing: %+v", migrated)
	}
}

func TestViewpointLibrariesAndItemsCRUD(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	lib := ViewpointLibrary{
		ID:          "vp-lib-1",
		Name:        "小狗开饭啦 观点库",
		Positioning: "科学养狗干货账号",
		Boundaries:  "不卖惨、不替代兽医诊断",
		ItemFormat:  "一句话观点——钩子/冷知识",
		Description: "用于日常批量产出",
	}
	if err := st.UpsertViewpointLibrary(lib); err != nil {
		t.Fatalf("upsert library: %v", err)
	}

	items := []ViewpointItem{
		{
			ID:         "vp-1",
			LibraryID:  lib.ID,
			GroupLabel: "A 基础养狗常识",
			SortOrder:  1,
			Title:      "狗粮不用一直泡软",
			Content:    "成年犬长期吃泡软狗粮反而伤牙",
			Hook:       "很多铲屎官以为是在心疼狗",
			Trivia:     "干粮摩擦有助减少牙结石",
			Status:     "pending",
		},
		{
			ID:         "vp-2",
			LibraryID:  lib.ID,
			GroupLabel: "B 避坑误区",
			SortOrder:  1,
			Title:      "不能只看粗蛋白",
			Content:    "选狗粮只看蛋白比例容易踩雷",
			Hook:       "虚高蛋白可能是植物蛋白堆出来的",
			Status:     "pending",
		},
	}
	if err := st.BatchInsertViewpointItems(items); err != nil {
		t.Fatalf("batch insert items: %v", err)
	}

	if err := st.UpdateViewpointItemStatus("vp-1", "used", "vid-99"); err != nil {
		t.Fatalf("update status: %v", err)
	}

	libs, err := st.ListViewpointLibraries()
	if err != nil || len(libs) != 1 {
		t.Fatalf("list libraries: %+v err=%v", libs, err)
	}
	if libs[0].ItemCount != 2 || libs[0].UsedCount != 1 {
		t.Fatalf("expected count=2 used=1, got %+v", libs[0])
	}

	gotItem, err := st.GetViewpointItem("vp-1")
	if err != nil || gotItem.Status != "used" || gotItem.LinkedVideoID != "vid-99" {
		t.Fatalf("unexpected item: %+v err=%v", gotItem, err)
	}

	filtered, err := st.ListViewpointItems(lib.ID, "B 避坑误区", "pending")
	if err != nil || len(filtered) != 1 || filtered[0].ID != "vp-2" {
		t.Fatalf("filtered items mismatch: %+v err=%v", filtered, err)
	}

	if err := st.DeleteViewpointItem("vp-2"); err != nil {
		t.Fatalf("delete item: %v", err)
	}
	if err := st.DeleteViewpointLibrary(lib.ID); err != nil {
		t.Fatalf("delete library: %v", err)
	}
	rem, err := st.ListViewpointItems(lib.ID, "", "")
	if err != nil || len(rem) != 0 {
		t.Fatalf("expected cascade delete of items, got %+v err=%v", rem, err)
	}
}

func TestASRJobsCRUD(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	job := ASRJob{
		ID:         "asr-1",
		SourcePath: `C:\videos\demo.mp4`,
		FileName:   "demo.mp4",
		Engine:     "api",
		Model:      "FunAudioLLM/SenseVoiceSmall",
		Status:     "queued",
	}
	if err := st.UpsertASRJob(job); err != nil {
		t.Fatalf("upsert asr job: %v", err)
	}
	if err := st.UpdateASRJobStatus("asr-1", "running", 40, 0, "", "", "", "", ""); err != nil {
		t.Fatalf("update running: %v", err)
	}
	if err := st.UpdateASRJobStatus("asr-1", "completed", 100, 12.5, "你好世界", "1\n00:00:00,000 --> 00:00:02,000\n你好世界\n", "a.txt", "a.srt", ""); err != nil {
		t.Fatalf("update completed: %v", err)
	}

	got, err := st.GetASRJob("asr-1")
	if err != nil {
		t.Fatalf("get asr job: %v", err)
	}
	if got.Status != "completed" || got.ProgressPct != 100 || got.DurationSec != 12.5 || got.Transcript != "你好世界" || got.OutputSrtPath != "a.srt" {
		t.Fatalf("unexpected asr job: %+v", got)
	}

	list, err := st.ListASRJobs(10)
	if err != nil || len(list) != 1 {
		t.Fatalf("list asr jobs: %+v err=%v", list, err)
	}
	if err := st.DeleteASRJob("asr-1"); err != nil {
		t.Fatalf("delete asr job: %v", err)
	}
	after, err := st.ListASRJobs(10)
	if err != nil || len(after) != 0 {
		t.Fatalf("expected empty list after delete, got %+v err=%v", after, err)
	}
}
