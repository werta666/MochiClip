package animskill

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSyncListSaveDelete(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "skills", "web-anim")
	skills, err := List(dir)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(skills) < 6 {
		t.Fatalf("expected >=6 default GitHub web-anim skills, got %d", len(skills))
	}

	// Save custom skill
	saved, err := Save(dir, Skill{
		ID:           "my-neon-wave",
		Name:         "自定义霓虹波形",
		Source:       "user",
		Category:     "自定义",
		Description:  "测试自定义 Skill",
		Instructions: "Use neon lines synced to t.",
	})
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	if _, err := os.Stat(saved.FilePath); err != nil {
		t.Fatalf("expected saved md file: %v", err)
	}

	got, err := Get(dir, "my-neon-wave")
	if err != nil || got.Instructions != "Use neon lines synced to t." {
		t.Fatalf("Get mismatch: %+v err=%v", got, err)
	}

	if err := Delete(dir, "my-neon-wave"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
}
