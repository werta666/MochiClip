package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestComputeViralMetricsAndParse(t *testing.T) {
	req := ViralEvalRequest{
		Topic:             "早起效率",
		Script:            "别再傻傻早起了！90%的人都在做无用功，用这三个方法立刻翻倍专注力。",
		TargetDurationSec: 15,
		Shots: []ViralShotInput{
			{Index: 1, Narration: "别再傻傻早起了！", DurationSec: 3},
			{Index: 2, Narration: "90%的人都在做无用功", DurationSec: 6},
			{Index: 3, Narration: "用这三个方法", DurationSec: 6},
		},
	}
	m := ComputeViralMetrics(req)
	if m.TotalChars == 0 || m.ShotCount != 3 || m.AvgShotSec != 5 {
		t.Fatalf("unexpected metrics: %+v", m)
	}
	raw := "```json\n{\"overallScore\":50,\"dimensions\":[{\"key\":\"hook_3s\",\"name\":\"钩子\",\"score\":90},{\"key\":\"pacing_density\",\"name\":\"节奏\",\"score\":80},{\"key\":\"emotion_arc\",\"name\":\"情绪\",\"score\":85},{\"key\":\"save_share_trigger\",\"name\":\"收藏\",\"score\":75},{\"key\":\"visual_audio_fit\",\"name\":\"视听\",\"score\":120}],\"summary\":\"好\",\"fatalFlaws\":[],\"actionableFixes\":[]}\n```"
	rep, err := ParseViralScoreJSON(raw, m)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if rep.OverallScore < 80 || rep.OverallScore > 90 {
		t.Fatalf("expected weighted score ~85, got %d", rep.OverallScore)
	}
	if rep.PredictedTier == "" {
		t.Fatal("missing tier")
	}
	if rep.PredictedCompletionRate <= 0 || rep.PredictedCompletionRate >= 100 {
		t.Fatalf("invalid predictedCompletionRate: %v", rep.PredictedCompletionRate)
	}
	if rep.Predicted5sBounceRate <= 0 || rep.Predicted5sBounceRate >= 100 {
		t.Fatalf("invalid predicted5sBounceRate: %v", rep.Predicted5sBounceRate)
	}
	if len(rep.RetentionCurve) < 3 {
		t.Fatalf("expected retention curve points, got %d", len(rep.RetentionCurve))
	}
	for i := 1; i < len(rep.RetentionCurve); i++ {
		if rep.RetentionCurve[i].Retention > rep.RetentionCurve[i-1].Retention {
			t.Fatalf("retention curve not monotonic at %d: %+v", i, rep.RetentionCurve)
		}
	}
}

func TestAutoOptimizeViralLoop(t *testing.T) {
	step := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		step++
		var reply string
		switch step {
		case 1:
			reply = `{"summary":"初版钩子弱","dimensions":[{"key":"hook_3s","name":"钩子","score":55},{"key":"pacing_density","name":"节奏","score":65},{"key":"emotion_arc","name":"情绪","score":60},{"key":"save_share_trigger","name":"收藏","score":60},{"key":"visual_audio_fit","name":"视听","score":65}],"fatalFlaws":["开头平淡"],"actionableFixes":["结果前置"]}`
		case 2:
			reply = `{"changesSummary":"强化黄金3秒冲突钩子","title":"99%的人都搞反了早起","tags":["效率"],"script":"别再五点硬撑早起了！真正的精力管理只需要这一步，收藏慢慢看。","shots":[]}`
		default:
			reply = `{"summary":"已达标","dimensions":[{"key":"hook_3s","name":"钩子","score":90},{"key":"pacing_density","name":"节奏","score":88},{"key":"emotion_arc","name":"情绪","score":85},{"key":"save_share_trigger","name":"收藏","score":86},{"key":"visual_audio_fit","name":"视听","score":84}],"fatalFlaws":[],"actionableFixes":[]}`
		}
		resp := map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"role": "assistant", "content": reply}},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := NewClient(Config{BaseURL: srv.URL, APIKey: "k", Model: "m"})
	res, err := c.AutoOptimizeViralLoop(context.Background(), ViralOptimizeRequest{
		ViralEvalRequest: ViralEvalRequest{
			Topic:             "早起效率",
			Title:             "早起心得",
			Script:            "今天给大家聊聊早起。",
			TargetDurationSec: 15,
		},
		TargetScore: 85,
		MaxRounds:   3,
	})
	if err != nil {
		t.Fatalf("loop failed: %v", err)
	}
	if !res.ReachedTarget || len(res.Rounds) != 2 || res.FinalScore <= res.InitialScore {
		t.Fatalf("unexpected optimize result: %+v", res)
	}
	if !strings.Contains(res.BestScript, "收藏") {
		t.Fatalf("expected rewritten script, got %q", res.BestScript)
	}
}
