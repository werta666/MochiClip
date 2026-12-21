package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExportAndParseViewpointsMarkdownRoundTrip(t *testing.T) {
	orig := ViewpointLibraryDraft{
		Name:        "小狗开饭啦 观点库",
		Positioning: "科学养狗干货，帮新手避坑省钱",
		Boundaries:  "不贩卖焦虑，不替代兽医处方",
		ItemFormat:  "一句话观点——钩子/冷知识",
		Description: "每周更新 3 条，覆盖基础与纠偏。",
		Groups: []ViewpointGroup{
			{
				Label: "A 基础养狗常识",
				Items: []ViewpointItemDraft{
					{
						Title:   "成年犬别总吃泡软狗粮",
						Content: "成年犬长期吃泡软狗粮反而伤牙",
						Hook:    "90%新手以为是在心疼狗狗",
						Trivia:  "适当啃咬干粮可减缓牙垢堆积",
					},
					{
						Title:   "换粮要七天过渡",
						Content: "突然换粮最容易软便拉稀",
						Hook:    "不是粮不好，是你换太快了",
					},
				},
			},
			{
				Label: "B 选粮避坑",
				Items: []ViewpointItemDraft{
					{
						Title:   "别只看粗蛋白数值",
						Content: "选粮只看粗蛋白容易交智商税",
						Trivia:  "动物性原料占比更关键",
					},
				},
			},
		},
	}

	md := ExportViewpointsMarkdown(orig)
	if !strings.Contains(md, "# 小狗开饭啦 观点库") || !strings.Contains(md, "## A 基础养狗常识") {
		t.Fatalf("unexpected markdown output:\n%s", md)
	}

	parsed, err := ParseViewpointsMarkdown(md)
	if err != nil {
		t.Fatalf("parse markdown: %v", err)
	}
	if parsed.Name != orig.Name || parsed.Positioning != orig.Positioning || parsed.Boundaries != orig.Boundaries {
		t.Fatalf("header mismatch: %+v", parsed)
	}
	if len(parsed.Groups) != 2 || len(parsed.Groups[0].Items) != 2 || len(parsed.Groups[1].Items) != 1 {
		t.Fatalf("groups mismatch: %+v", parsed.Groups)
	}
	first := parsed.Groups[0].Items[0]
	if first.Content != "成年犬长期吃泡软狗粮反而伤牙" || first.Hook != "90%新手以为是在心疼狗狗" || first.Trivia != "适当啃咬干粮可减缓牙垢堆积" {
		t.Fatalf("first item mismatch: %+v", first)
	}
	third := parsed.Groups[1].Items[0]
	if third.Content != "选粮只看粗蛋白容易交智商税" || third.Trivia != "动物性原料占比更关键" {
		t.Fatalf("third item mismatch: %+v", third)
	}
}

func TestParseViewpointsMarkdownPlainListFallback(t *testing.T) {
	md := `
- 每天早晚遛狗不是为了排便，是为了消耗探索欲
- 狗子舔你嘴角有时是在安抚你
`
	parsed, err := ParseViewpointsMarkdown(md)
	if err != nil {
		t.Fatalf("parse plain markdown: %v", err)
	}
	if len(parsed.Groups) != 1 || len(parsed.Groups[0].Items) != 2 {
		t.Fatalf("unexpected plain parse result: %+v", parsed)
	}
	if parsed.Groups[0].Label != "默认分组" {
		t.Fatalf("expected 默认分组, got %q", parsed.Groups[0].Label)
	}
}

func TestGenerateViewpointsMockLLM(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		respObj := map[string]any{
			"name":        "咖啡馆运营观点库",
			"positioning": "帮独立咖啡店主理人提升复购",
			"boundaries":  "不讲虚的加盟暴富故事",
			"itemFormat":  "一句话观点——钩子/冷知识",
			"groups": []map[string]any{
				{
					"label": "A 客流与选址",
					"items": []map[string]any{
						{
							"title":   "转角店不一定是好铺",
							"content": "盲目抢转角店可能只买了过路曝光",
							"hook":    "看人流不如看停留时长",
							"trivia":  "写字楼大堂侧门转化率往往高于主街",
						},
					},
				},
			},
		}
		b, _ := json.Marshal(respObj)
		content := "```json\n" + string(b) + "\n```"
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": content}},
			},
		})
	}))
	defer srv.Close()

	cli := NewClient(Config{BaseURL: srv.URL + "/v1", Model: "mock-model"})
	draft, err := cli.GenerateViewpoints(context.Background(), GenerateViewpointsRequest{
		Topic:       "咖啡馆运营",
		CountPerGrp: 3,
	})
	if err != nil {
		t.Fatalf("generate viewpoints: %v", err)
	}
	if draft.Name != "咖啡馆运营观点库" || len(draft.Groups) != 1 || len(draft.Groups[0].Items) != 1 {
		t.Fatalf("unexpected draft: %+v", draft)
	}
}
