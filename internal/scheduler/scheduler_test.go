package scheduler

import (
	"math/rand"
	"testing"
	"time"

	"mochiclip/internal/store"
)

func TestRandomDelaySecBounds(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	for range 100 {
		d := RandomDelaySec(r, 30, 90)
		if d < 30 || d > 90 {
			t.Fatalf("delay out of bounds: %d", d)
		}
	}
	if d := RandomDelaySec(r, 60, 20); d != 60 {
		t.Fatalf("expected clamp to min 60, got %d", d)
	}
}

func TestIsJobDue(t *testing.T) {
	now := time.Date(2026, 12, 20, 20, 0, 0, 0, time.UTC)

	if !IsJobDue(store.PublishJob{Status: "pending"}, now) {
		t.Fatal("pending immediate job must be due")
	}
	if IsJobDue(store.PublishJob{Status: "scheduled", ScheduledAt: now.Add(time.Hour).Format(time.RFC3339)}, now) {
		t.Fatal("future scheduled job must not be due")
	}
	if !IsJobDue(store.PublishJob{Status: "scheduled", ScheduledAt: now.Add(-time.Minute).Format(time.RFC3339)}, now) {
		t.Fatal("past scheduled job must be due")
	}
	if IsJobDue(store.PublishJob{Status: "success"}, now) {
		t.Fatal("completed job must not be due")
	}
}
