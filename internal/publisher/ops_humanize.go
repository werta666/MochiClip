package publisher

import (
	"math"
	"math/rand"
	"sort"
	"time"
)

// Point represents a 2D viewport coordinate for human-like mouse trajectories.
type Point struct {
	X float64
	Y float64
}

// BezierMousePath generates a smooth cubic Bezier curve with subtle jitter,
// mirroring humanize.py for safer anti-bot automation.
func BezierMousePath(start, end Point, steps int) []Point {
	if steps < 4 {
		steps = 12
	}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	dx := end.X - start.X
	dy := end.Y - start.Y
	ctrl1 := Point{
		X: start.X + dx*0.28 + (rng.Float64()-0.5)*math.Max(18, math.Abs(dx)*0.18),
		Y: start.Y + dy*0.18 + (rng.Float64()-0.5)*math.Max(18, math.Abs(dy)*0.18),
	}
	ctrl2 := Point{
		X: start.X + dx*0.72 + (rng.Float64()-0.5)*math.Max(18, math.Abs(dx)*0.18),
		Y: start.Y + dy*0.82 + (rng.Float64()-0.5)*math.Max(18, math.Abs(dy)*0.18),
	}
	pts := make([]Point, 0, steps+1)
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		u := 1 - t
		x := u*u*u*start.X + 3*u*u*t*ctrl1.X + 3*u*t*t*ctrl2.X + t*t*t*end.X
		y := u*u*u*start.Y + 3*u*u*t*ctrl1.Y + 3*u*t*t*ctrl2.Y + t*t*t*end.Y
		pts = append(pts, Point{X: math.Round(x*10) / 10, Y: math.Round(y*10) / 10})
	}
	return pts
}

// SliderDragSteps generates ease-out slider X offsets with slight overshoot & pullback
// (matching verify_guard.py / humanize.py).
func SliderDragSteps(distance float64) []float64 {
	if distance <= 2 {
		return []float64{distance}
	}
	overshoot := math.Min(10, distance*0.04)
	steps := []float64{}
	pos := 0.0
	target := distance + overshoot
	for pos < target {
		remain := target - pos
		step := math.Max(2.5, remain*0.24)
		pos += step
		if pos > target {
			pos = target
		}
		steps = append(steps, math.Round(pos*10)/10)
	}
	// Smooth pullback onto exact distance.
	steps = append(steps, math.Round((distance+overshoot*0.4)*10)/10)
	steps = append(steps, math.Round(distance*10)/10)
	return steps
}

// OpsWorkInput is a minimal projection of a synced account work for post-publish ops.
type OpsWorkInput struct {
	WorkID       string  `json:"workID"`
	Title        string  `json:"title"`
	PlayCount    int64   `json:"playCount"`
	LikeCount    int64   `json:"likeCount"`
	FinishRate   float64 `json:"finishRate"`
	BounceRate2s float64 `json:"bounceRate2s"`
	PublishedAt  string  `json:"publishedAt"`
	ShareURL     string  `json:"shareURL"`
}

// OpsRecommendation lists actionable post-publish ops mirroring dy_pin_top3/ks_pin_top3/ks_delete_low.
type OpsRecommendation struct {
	MedianPlays int64          `json:"medianPlays"`
	Top3Pin     []OpsWorkInput `json:"top3Pin"`
	LowPerform  []OpsWorkInput `json:"lowPerform"`
	RemakeHook  []OpsWorkInput `json:"remakeHook"`
}

// ComputeOpsRecommendations flags TOP3 pin+cover candidates, low-play cleanup candidates,
// and high-bounce videos worth re-hooking.
func ComputeOpsRecommendations(works []OpsWorkInput) OpsRecommendation {
	out := OpsRecommendation{
		Top3Pin:    []OpsWorkInput{},
		LowPerform: []OpsWorkInput{},
		RemakeHook: []OpsWorkInput{},
	}
	if len(works) == 0 {
		return out
	}
	sorted := append([]OpsWorkInput(nil), works...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].PlayCount > sorted[j].PlayCount })

	plays := make([]int64, len(sorted))
	for i, w := range sorted {
		plays[i] = w.PlayCount
	}
	out.MedianPlays = plays[len(plays)/2]

	topN := 3
	if len(sorted) < topN {
		topN = len(sorted)
	}
	out.Top3Pin = sorted[:topN]

	lowThreshold := int64(math.Max(200, float64(out.MedianPlays)*0.25))
	for _, w := range sorted {
		if w.PlayCount < lowThreshold {
			out.LowPerform = append(out.LowPerform, w)
		}
		if w.BounceRate2s >= 55 || (w.FinishRate > 0 && w.FinishRate < 12) {
			out.RemakeHook = append(out.RemakeHook, w)
		}
	}
	return out
}
