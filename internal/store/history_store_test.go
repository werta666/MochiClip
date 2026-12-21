package store

import (
	"path/filepath"
	"testing"
)

func TestCreationHistoryAndVideoAnalysisCRUD(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	err = st.UpsertCreationHistory(CreationHistoryRow{
		ID:          "hist-1",
		Mode:        "web_anim",
		Title:       "友情拼贴",
		Status:      "draft",
		ProgressPct: 10,
		PayloadJSON: `{"topic":"友情"}`,
	})
	if err != nil {
		t.Fatalf("upsert history: %v", err)
	}
	if err := st.UpdateCreationHistoryStatus("hist-1", "completed", 100, "完成", "vid-1", "a.mp4", "t.jpg"); err != nil {
		t.Fatalf("update status: %v", err)
	}
	list, err := st.ListCreationHistory("completed", "web_anim", 20)
	if err != nil || len(list) != 1 || list[0].OutputVideoID != "vid-1" {
		t.Fatalf("unexpected history list: %+v err=%v", list, err)
	}
	if err := st.DeleteCreationHistory("hist-1"); err != nil {
		t.Fatalf("delete history: %v", err)
	}

	err = st.UpsertVideoAnalysis(VideoAnalysisRow{
		ID:            "ana-1",
		SourcePath:    "ref.mp4",
		Title:         "爆款拆解",
		RemakeEnabled: true,
		RemakeTopic:   "咖啡馆创业",
		PayloadJSON:   `{"id":"ana-1"}`,
	})
	if err != nil {
		t.Fatalf("upsert analysis: %v", err)
	}
	analyses, err := st.ListVideoAnalyses(20)
	if err != nil || len(analyses) != 1 || !analyses[0].RemakeEnabled {
		t.Fatalf("unexpected analyses: %+v err=%v", analyses, err)
	}
	if err := st.DeleteVideoAnalysis("ana-1"); err != nil {
		t.Fatalf("delete analysis: %v", err)
	}
}
