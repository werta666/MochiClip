package publisher

import (
	"math"
	"testing"
)

func TestBezierAndSliderAndOps(t *testing.T) {
	path := BezierMousePath(Point{0, 0}, Point{200, 120}, 16)
	if len(path) != 17 || math.Abs(path[len(path)-1].X-200) > 0.2 {
		t.Fatalf("unexpected bezier path: %+v", path)
	}
	steps := SliderDragSteps(150)
	if len(steps) < 5 || steps[len(steps)-1] != 150 {
		t.Fatalf("unexpected slider steps: %+v", steps)
	}
	works := []OpsWorkInput{
		{WorkID: "1", PlayCount: 50000, FinishRate: 38},
		{WorkID: "2", PlayCount: 12000, FinishRate: 24},
		{WorkID: "3", PlayCount: 8000, BounceRate2s: 62},
		{WorkID: "4", PlayCount: 120, FinishRate: 8},
	}
	rec := ComputeOpsRecommendations(works)
	if len(rec.Top3Pin) != 3 || rec.Top3Pin[0].WorkID != "1" {
		t.Fatalf("unexpected Top3Pin: %+v", rec.Top3Pin)
	}
	if len(rec.LowPerform) != 1 || rec.LowPerform[0].WorkID != "4" {
		t.Fatalf("unexpected LowPerform: %+v", rec.LowPerform)
	}
	if len(rec.RemakeHook) != 2 {
		t.Fatalf("unexpected RemakeHook: %+v", rec.RemakeHook)
	}
}
