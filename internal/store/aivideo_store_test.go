package store

import "testing"

func TestAIVideoProjectCRUD(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer st.Close()

	if err := st.UpsertAIVideoProject("p1", "雨夜小猫", `{"projectID":"p1","topic":"雨夜小猫"}`); err != nil {
		t.Fatalf("Upsert p1 failed: %v", err)
	}
	if err := st.UpsertAIVideoProject("p2", "海边日落", `{"projectID":"p2","topic":"海边日落"}`); err != nil {
		t.Fatalf("Upsert p2 failed: %v", err)
	}
	list, err := st.ListAIVideoProjects(10)
	if err != nil || len(list) != 2 {
		t.Fatalf("expected 2 projects, got %d err=%v", len(list), err)
	}
	if list[0].ID != "p2" {
		t.Fatalf("expected most recently updated p2 first, got %s", list[0].ID)
	}
	if err := st.UpsertAIVideoProject("p1", "雨夜小猫 v2", `{"projectID":"p1","topic":"雨夜小猫 v2"}`); err != nil {
		t.Fatalf("Update p1 failed: %v", err)
	}
	list, err = st.ListAIVideoProjects(10)
	if err != nil || list[0].ID != "p1" || list[0].Topic != "雨夜小猫 v2" {
		t.Fatalf("expected updated p1 first, got %+v err=%v", list, err)
	}
	if err := st.DeleteAIVideoProject("p1"); err != nil {
		t.Fatalf("Delete p1 failed: %v", err)
	}
	list, err = st.ListAIVideoProjects(10)
	if err != nil || len(list) != 1 || list[0].ID != "p2" {
		t.Fatalf("expected only p2 left, got %+v err=%v", list, err)
	}
}
