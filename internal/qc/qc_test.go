package qc

import "testing"

func TestTextSimilarityAndEvaluate(t *testing.T) {
	exp := "别再五点硬撑早起了！真正的精力管理只需要这一步。"
	act := "别再5点硬撑早起了真正的精力管理只需要这1步"
	sim := TextSimilarity(exp, act)
	if sim < 0.85 {
		t.Fatalf("expected high similarity, got %v", sim)
	}
	rep := &Report{
		ExpectedChars:  len([]rune(NormalizeText(exp))),
		ActualChars:    len([]rune(NormalizeText(act))),
		DurationSec:    12.2,
		ExpectedDurSec: 12.0,
		HasAudio:       true,
		Similarity:     sim,
		Threshold:      0.72,
	}
	Evaluate(rep)
	if rep.Status != "PASS" {
		t.Fatalf("expected PASS, got %s (%v)", rep.Status, rep.Reasons)
	}

	bad := &Report{
		ExpectedChars:  20,
		ActualChars:    10,
		DurationSec:    15.0,
		ExpectedDurSec: 10.0,
		HasAudio:       true,
		Similarity:     0.42,
		Threshold:      0.72,
	}
	Evaluate(bad)
	if bad.Status != "FAIL" || len(bad.Reasons) < 2 {
		t.Fatalf("expected FAIL with >=2 reasons, got %+v", bad)
	}
}
