package mediaagent

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"mochiclip/internal/llm"
	"mochiclip/internal/store"
)

func TestMobileSizesAndParseSize(t *testing.T) {
	sizes := MobileSizes()
	if len(sizes) < 8 {
		t.Fatalf("expected >=8 mobile size presets, got %d", len(sizes))
	}
	cases := []struct {
		raw  string
		w, h int
		ar   string
	}{
		{"1080x1920", 1080, 1920, "9:16"},
		{"720x1280", 720, 1280, "9:16"},
		{"1080x1440", 1080, 1440, "3:4"},
		{"768*1024", 768, 1024, "3:4"},
		{"1080x1350", 1080, 1350, "4:5"},
		{"1024×1536", 1024, 1536, "2:3"},
		{"1280x720", 1280, 720, "16:9"},
	}
	for _, tc := range cases {
		w, h, ar := ParseSize(tc.raw)
		if w != tc.w || h != tc.h || ar != tc.ar {
			t.Fatalf("ParseSize(%q) = (%d,%d,%q), want (%d,%d,%q)", tc.raw, w, h, ar, tc.w, tc.h, tc.ar)
		}
	}
}

func TestStoreMediaModelsSeedAndCRUD(t *testing.T) {
	tmp := t.TempDir()
	st, err := store.Open(tmp)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	imgs, err := st.ListMediaModels("image")
	if err != nil || len(imgs) < 3 {
		t.Fatalf("expected >=3 seeded image models, got len=%d err=%v", len(imgs), err)
	}
	vids, err := st.ListMediaModels("video")
	if err != nil || len(vids) < 3 {
		t.Fatalf("expected >=3 seeded video models, got len=%d err=%v", len(vids), err)
	}

	custom := store.MediaModel{
		ID:                  "vid-custom-test",
		Name:                "Custom Test Video",
		Kind:                "video",
		Vendor:              "custom",
		Enabled:             true,
		IsDefault:           true,
		ExecMode:            "async_callback",
		SubmitURL:           "https://example.com/submit",
		PollIntervalSec:     3,
		PollTimeoutSec:      180,
		DefaultSize:         "1080x1920",
		DefaultDurationSec:  7,
		RequestTemplateJSON: `{"prompt":"{{prompt}}","duration":{{duration}}}`,
		UseLLMAgent:         true,
	}
	if err := st.UpsertMediaModel(custom); err != nil {
		t.Fatalf("UpsertMediaModel: %v", err)
	}
	def, err := st.GetDefaultMediaModel("video")
	if err != nil || def.ID != "vid-custom-test" {
		t.Fatalf("expected default vid-custom-test, got %+v err=%v", def, err)
	}
	if err := st.SetDefaultMediaModel(vids[0].ID); err != nil {
		t.Fatalf("SetDefaultMediaModel: %v", err)
	}
	def, _ = st.GetDefaultMediaModel("video")
	if def.ID != vids[0].ID {
		t.Fatalf("expected switched default %s, got %s", vids[0].ID, def.ID)
	}
	if err := st.DeleteMediaModel("vid-custom-test"); err != nil {
		t.Fatalf("DeleteMediaModel: %v", err)
	}
}

func TestAssemblePayload_LLMAgentAndFallback(t *testing.T) {
	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"vendor_model\":\"v2\",\"prompt_text\":\"sunrise desk\",\"ratio\":\"9:16\",\"seconds\":8,\"webhook\":\"https://cb.test/hook\"}"}}]}`))
	}))
	defer mockLLM.Close()

	lc := llm.NewClient(llm.Config{BaseURL: mockLLM.URL, APIKey: "k", Model: "mock"})
	model := store.MediaModel{
		Name:                "MockVendor",
		Kind:                "video",
		Vendor:              "custom",
		ExecMode:            "async_callback",
		DefaultSize:         "1080x1920",
		DefaultDurationSec:  5,
		UseLLMAgent:         true,
		RequestTemplateJSON: `{"vendor_model":"v2","prompt_text":"","ratio":"16:9","seconds":5,"webhook":""}`,
	}
	prev, err := AssemblePayload(context.Background(), lc, model, TaskInput{
		Prompt:      "sunrise desk",
		Size:        "1080x1920",
		DurationSec: 8,
		CallbackURL: "https://cb.test/hook",
	})
	if err != nil {
		t.Fatalf("AssemblePayload LLM failed: %v", err)
	}
	if !prev.UsedAgent || !strings.Contains(prev.AssembledJSON, `"seconds": 8`) || !strings.Contains(prev.AssembledJSON, `"ratio": "9:16"`) {
		t.Fatalf("unexpected LLM agent preview: %+v", prev)
	}

	// Deterministic fallback when UseLLMAgent is false
	model.UseLLMAgent = false
	model.RequestTemplateJSON = `{"model":"kling","prompt":"{{prompt}}","aspect_ratio":"{{aspect_ratio}}","duration":{{duration}},"callback_url":"{{callback_url}}"}`
	prev2, err := AssemblePayload(context.Background(), nil, model, TaskInput{
		Prompt:      `coffee "warm" morning`,
		Size:        "1080x1440",
		DurationSec: 6,
		CallbackURL: "",
	})
	if err != nil {
		t.Fatalf("AssemblePayload fallback failed: %v", err)
	}
	if prev2.UsedAgent || !strings.Contains(prev2.AssembledJSON, `"aspect_ratio": "3:4"`) || !strings.Contains(prev2.AssembledJSON, `"duration": 6`) {
		t.Fatalf("unexpected deterministic preview: %+v", prev2)
	}
	if strings.Contains(prev2.AssembledJSON, "callback_url") {
		t.Fatalf("expected empty callback_url to be omitted, got %s", prev2.AssembledJSON)
	}
}

func TestExecutor_SyncPollAndCallbackModes(t *testing.T) {
	tmp := t.TempDir()
	fakeMedia := []byte("FAKE_MEDIA_BYTES_123456")
	var pollCount int32

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/media.mp4":
			w.Header().Set("Content-Type", "video/mp4")
			_, _ = w.Write(fakeMedia)
		case "/sync-img":
			_, _ = w.Write([]byte(`{"data":[{"b64_json":"` + base64.StdEncoding.EncodeToString(fakeMedia) + `"}]}`))
		case "/poll-submit":
			_, _ = w.Write([]byte(`{"task_id":"task-poll-1","status":"pending"}`))
		case "/poll-status/task-poll-1":
			n := atomic.AddInt32(&pollCount, 1)
			if n < 2 {
				_, _ = w.Write([]byte(`{"status":"processing"}`))
				return
			}
			_, _ = w.Write([]byte(`{"status":"succeeded","video_url":"` + srv.URL + `/media.mp4"}`))
		case "/cb-submit":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			cbURL, _ := body["callback_url"].(string)
			go func() {
				time.Sleep(150 * time.Millisecond)
				payload := []byte(`{"status":"succeeded","video_url":"` + srv.URL + `/media.mp4"}`)
				_, _ = http.Post(cbURL, "application/json", bytes.NewReader(payload))
			}()
			_, _ = w.Write([]byte(`{"task_id":"task-cb-1","status":"queued"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	hub := NewCallbackHub()
	defer hub.Close()
	exec := NewExecutor(nil, hub)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// 1. Sync base64 image
	outSync := filepath.Join(tmp, "sync.png")
	res1, err := exec.Run(ctx, store.MediaModel{
		Name:                "SyncImg",
		Kind:                "image",
		ExecMode:            "sync",
		SubmitURL:           srv.URL + "/sync-img",
		DefaultSize:         "768x1024",
		RequestTemplateJSON: `{"prompt":"{{prompt}}","size":"{{size}}"}`,
	}, TaskInput{Prompt: "desk"}, outSync, nil)
	if err != nil {
		t.Fatalf("sync exec failed: %v", err)
	}
	if b, _ := os.ReadFile(res1.FilePath); string(b) != string(fakeMedia) {
		t.Fatalf("sync bytes mismatch")
	}

	// 2. Async poll video
	outPoll := filepath.Join(tmp, "poll.mp4")
	res2, err := exec.Run(ctx, store.MediaModel{
		Name:                "PollVid",
		Kind:                "video",
		ExecMode:            "async_poll",
		SubmitURL:           srv.URL + "/poll-submit",
		StatusURLTemplate:   srv.URL + "/poll-status/{{task_id}}",
		StatusMethod:        "GET",
		PollIntervalSec:     1,
		PollTimeoutSec:      20,
		DefaultSize:         "720x1280",
		DefaultDurationSec:  5,
		RequestTemplateJSON: `{"prompt":"{{prompt}}","duration":{{duration}}}`,
	}, TaskInput{Prompt: "waves", DurationSec: 6}, outPoll, nil)
	if err != nil {
		t.Fatalf("async_poll exec failed: %v", err)
	}
	if res2.TaskID != "task-poll-1" || atomic.LoadInt32(&pollCount) < 2 {
		t.Fatalf("expected >=2 polls for task-poll-1, got task=%s count=%d", res2.TaskID, pollCount)
	}
	if b, _ := os.ReadFile(res2.FilePath); string(b) != string(fakeMedia) {
		t.Fatalf("poll bytes mismatch")
	}

	// 3. Async callback video (local webhook hub)
	outCB := filepath.Join(tmp, "cb.mp4")
	res3, err := exec.Run(ctx, store.MediaModel{
		Name:                "CallbackVid",
		Kind:                "video",
		ExecMode:            "async_callback",
		SubmitURL:           srv.URL + "/cb-submit",
		PollIntervalSec:     5,
		PollTimeoutSec:      20,
		DefaultSize:         "1080x1920",
		DefaultDurationSec:  5,
		RequestTemplateJSON: `{"prompt":"{{prompt}}","callback_url":"{{callback_url}}"}`,
	}, TaskInput{Prompt: "rain"}, outCB, nil)
	if err != nil {
		t.Fatalf("async_callback exec failed: %v", err)
	}
	if res3.TaskID != "task-cb-1" || res3.ElapsedMs > 3000 {
		t.Fatalf("expected fast webhook completion (<3s), got task=%s elapsed=%dms", res3.TaskID, res3.ElapsedMs)
	}
	if b, _ := os.ReadFile(res3.FilePath); string(b) != string(fakeMedia) {
		t.Fatalf("callback bytes mismatch")
	}

	// 4. Grsai shape: replyType=async, results.0.url, progress, and violation error handling
	var grsaiPolls int32
	grsaiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/v1/api/generate":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["model"] == "bad-model" {
				_, _ = w.Write([]byte(`{"id":"v-1","status":"running"}`))
				return
			}
			_, _ = w.Write([]byte(`{"id":"g-1","status":"running"}`))
		case r.URL.Path == "/v1/api/result" && r.URL.Query().Get("id") == "g-1":
			if atomic.AddInt32(&grsaiPolls, 1) < 2 {
				_, _ = w.Write([]byte(`{"id":"g-1","status":"running","progress":40}`))
				return
			}
			_, _ = w.Write([]byte(`{"id":"g-1","status":"succeeded","results":[{"url":"` + srv.URL + `/media.mp4"}]}`))
		case r.URL.Path == "/v1/api/result" && r.URL.Query().Get("id") == "v-1":
			_, _ = w.Write([]byte(`{"id":"v-1","status":"violation","error":"policy violation"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer grsaiSrv.Close()

	var logs []string
	outGrsai := filepath.Join(tmp, "grsai.png")
	resG, err := exec.Run(ctx, store.MediaModel{
		Name:                "GrsaiImg",
		Kind:                "image",
		Vendor:              "grsai",
		ExecMode:            "async_poll",
		SubmitURL:           grsaiSrv.URL + "/v1/api/generate",
		StatusURLTemplate:   grsaiSrv.URL + "/v1/api/result?id={{task_id}}",
		StatusMethod:        "GET",
		PollIntervalSec:     1,
		PollTimeoutSec:      20,
		DefaultSize:         "1080x1440",
		RequestTemplateJSON: `{"model":"gpt-image-2.6","prompt":"{{prompt}}","aspectRatio":"{{aspect_ratio}}","quality":"auto","replyType":"async"}`,
	}, TaskInput{Prompt: "desk"}, outGrsai, func(m string) { logs = append(logs, m) })
	if err != nil {
		t.Fatalf("grsai async_poll failed: %v", err)
	}
	if resG.TaskID != "g-1" || !strings.Contains(strings.Join(logs, "\n"), "40%") {
		t.Fatalf("expected progress 40%% in logs, got task=%s logs=%v", resG.TaskID, logs)
	}
	_, errV := exec.Run(ctx, store.MediaModel{
		Name:                "GrsaiViolation",
		Kind:                "video",
		Vendor:              "grsai",
		ExecMode:            "async_poll",
		SubmitURL:           grsaiSrv.URL + "/v1/api/generate",
		StatusURLTemplate:   grsaiSrv.URL + "/v1/api/result?id={{task_id}}",
		StatusMethod:        "GET",
		PollIntervalSec:     1,
		PollTimeoutSec:      20,
		DefaultSize:         "720x1280",
		DefaultDurationSec:  2,
		RequestTemplateJSON: `{"model":"bad-model","prompt":"{{prompt}}","aspectRatio":"{{aspect_ratio}}","resolution":"480p","duration":{{duration}},"replyType":"async"}`,
	}, TaskInput{Prompt: "bad"}, filepath.Join(tmp, "viol.mp4"), nil)
	if errV == nil || !strings.Contains(errV.Error(), "violation") {
		t.Fatalf("expected violation error, got %v", errV)
	}
}

func TestStoreLLMModelsAndMediaAgentLink(t *testing.T) {
	tmp := t.TempDir()
	st, err := store.Open(tmp)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	baseList, err := st.ListLLMModels()
	if err != nil {
		t.Fatal(err)
	}
	baseCount := len(baseList)

	if err := st.UpsertLLMModel(store.LLMModel{
		ID: "llm-1", Name: "Primary", Provider: "custom",
		BaseURL: "http://example.com/v1", APIKey: "k1", Model: "m1",
		Enabled: true, IsDefault: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertLLMModel(store.LLMModel{
		ID: "llm-2", Name: "Fast", Provider: "custom",
		BaseURL: "http://example2.com/v1", APIKey: "k2", Model: "m2",
		Enabled: true, IsDefault: false,
	}); err != nil {
		t.Fatal(err)
	}
	list, err := st.ListLLMModels()
	if err != nil || len(list) != baseCount+2 {
		t.Fatalf("expected %d llm models, got %d err=%v", baseCount+2, len(list), err)
	}
	cfg, _ := st.GetSettings()
	if cfg.LLMModel != "m1" {
		t.Fatalf("expected AppSettings synced to default llm m1, got %q", cfg.LLMModel)
	}
	if err := st.SetDefaultLLMModel("llm-2"); err != nil {
		t.Fatal(err)
	}
	cfg, _ = st.GetSettings()
	if cfg.LLMModel != "m2" {
		t.Fatalf("expected AppSettings synced to new default m2, got %q", cfg.LLMModel)
	}
	// MediaModel persists agentLLMModelID
	if err := st.UpsertMediaModel(store.MediaModel{
		ID: "img-link", Name: "Linked", Kind: "image", ExecMode: "sync",
		SubmitURL: "https://example.com", Enabled: true, UseLLMAgent: true, AgentLLMModelID: "llm-1",
	}); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetMediaModel("img-link")
	if err != nil || got.AgentLLMModelID != "llm-1" {
		t.Fatalf("expected agentLLMModelID=llm-1, got %+v err=%v", got, err)
	}
}

func TestParseImageRefOrder(t *testing.T) {
	cases := []struct {
		prompt string
		total  int
		want   []int
	}{
		{"把@图片2放在@图片1右边，再参考@图片2", 3, []int{1, 0, 2}},
		{"参考@图3的色调", 3, []int{2, 0, 1}},
		{"blend @image2 with @IMAGE1 and @image9", 2, []int{1, 0}},
		{"纯文本无引用", 3, []int{0, 1, 2}},
		{"@图片1", 0, nil},
	}
	for _, tc := range cases {
		got := ParseImageRefOrder(tc.prompt, tc.total)
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("ParseImageRefOrder(%q, %d) = %v, want %v", tc.prompt, tc.total, got, tc.want)
		}
	}
}

func TestDurationClampingAndMultimodalTemplates(t *testing.T) {
	grsaiModel := store.MediaModel{
		Name:                "happywan-test",
		Kind:                "video",
		Vendor:              "grsai",
		DefaultSize:         "720x1280",
		DefaultDurationSec:  5,
		MinDurationSec:      2,
		MaxDurationSec:      45,
		UseLLMAgent:         false,
		RequestTemplateJSON: `{"model":"happywan","prompt":"{{prompt}}","aspectRatio":"{{aspect_ratio}}","duration":{{duration}},"images":[],"audios":[],"videos":[],"firstFrame":"","lastFrame":""}`,
	}

	// 1. Clamp above max + multi-ref Grsai videos mapped to [{"url":...}] + empty first/last omitted
	prevMulti, err := AssemblePayload(context.Background(), nil, grsaiModel, TaskInput{
		Prompt:      "camera pans slowly",
		DurationSec: 99,
		Images:      []string{"data:image/png;base64,IMG2", "data:image/png;base64,IMG1"},
		Videos:      []string{"data:video/mp4;base64,VID1"},
		Audios:      []string{"data:audio/mpeg;base64,AUD1"},
	})
	if err != nil {
		t.Fatalf("multi-ref assemble failed: %v", err)
	}
	var multiObj map[string]any
	if err := json.Unmarshal([]byte(prevMulti.AssembledJSON), &multiObj); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if multiObj["duration"] != float64(45) {
		t.Fatalf("expected duration clamped to 45, got %v", multiObj["duration"])
	}
	vids, ok := multiObj["videos"].([]any)
	if !ok || len(vids) != 1 {
		t.Fatalf("expected 1 video object, got %#v", multiObj["videos"])
	}
	if vObj, ok := vids[0].(map[string]any); !ok || vObj["url"] != "data:video/mp4;base64,VID1" {
		t.Fatalf("expected grsai video object {url:...}, got %#v", vids[0])
	}
	if _, hasFF := multiObj["firstFrame"]; hasFF {
		t.Fatalf("expected empty firstFrame omitted, got %s", prevMulti.AssembledJSON)
	}
	if _, hasLF := multiObj["lastFrame"]; hasLF {
		t.Fatalf("expected empty lastFrame omitted, got %s", prevMulti.AssembledJSON)
	}

	// 2. Clamp below min + firstLastMode omits images & audios (mutually exclusive on Grsai)
	prevFL, err := AssemblePayload(context.Background(), nil, grsaiModel, TaskInput{
		Prompt:        "smooth morph",
		DurationSec:   1,
		FirstLastMode: true,
		FirstFrame:    "data:image/png;base64,FIRST",
		LastFrame:     "data:image/png;base64,LAST",
		Images:        []string{"data:image/png;base64,SHOULD_DROP"},
		Audios:        []string{"data:audio/mpeg;base64,SHOULD_DROP"},
	})
	if err != nil {
		t.Fatalf("firstLastMode assemble failed: %v", err)
	}
	var flObj map[string]any
	if err := json.Unmarshal([]byte(prevFL.AssembledJSON), &flObj); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if flObj["duration"] != float64(2) {
		t.Fatalf("expected duration clamped to 2, got %v", flObj["duration"])
	}
	if _, hasImgs := flObj["images"]; hasImgs {
		t.Fatalf("expected images omitted in firstLastMode, got %s", prevFL.AssembledJSON)
	}
	if _, hasAuds := flObj["audios"]; hasAuds {
		t.Fatalf("expected audios omitted in firstLastMode, got %s", prevFL.AssembledJSON)
	}
	if _, hasVids := flObj["videos"]; hasVids {
		t.Fatalf("expected empty videos omitted, got %s", prevFL.AssembledJSON)
	}
	if flObj["firstFrame"] != "data:image/png;base64,FIRST" || flObj["lastFrame"] != "data:image/png;base64,LAST" {
		t.Fatalf("expected firstFrame/lastFrame populated, got %s", prevFL.AssembledJSON)
	}

	// 3. LLM Agent receives duration bounds and masks base64 data URIs
	var capturedUser string
	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		if msgs, ok := req["messages"].([]any); ok && len(msgs) > 1 {
			if m, ok := msgs[1].(map[string]any); ok {
				capturedUser, _ = m["content"].(string)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"model\":\"happywan\",\"prompt\":\"test\",\"duration\":10,\"images\":[\"__MEDIA_REF_IMG_0__\"],\"videos\":[{\"url\":\"__MEDIA_REF_VID_0__\"}]}"}}]}`))
	}))
	defer mockLLM.Close()

	grsaiModel.UseLLMAgent = true
	lc := llm.NewClient(llm.Config{BaseURL: mockLLM.URL, APIKey: "k", Model: "mock"})
	prevLLM, err := AssemblePayload(context.Background(), lc, grsaiModel, TaskInput{
		Prompt:      "test",
		DurationSec: 10,
		Images:      []string{"data:image/png;base64,REALIMG"},
		Videos:      []string{"data:video/mp4;base64,REALVID"},
	})
	if err != nil {
		t.Fatalf("LLM assemble failed: %v", err)
	}
	if strings.Contains(capturedUser, "REALIMG") || strings.Contains(capturedUser, "REALVID") {
		t.Fatalf("expected base64 masked in LLM prompt, got %s", capturedUser)
	}
	if !strings.Contains(capturedUser, "[2, 45]") {
		t.Fatalf("expected duration range [2, 45] in LLM prompt, got %s", capturedUser)
	}
	if !strings.Contains(prevLLM.AssembledJSON, "data:image/png;base64,REALIMG") || !strings.Contains(prevLLM.AssembledJSON, "data:video/mp4;base64,REALVID") {
		t.Fatalf("expected masked base64 restored in final JSON, got %s", prevLLM.AssembledJSON)
	}
}

func TestStoreAIGenMessagesCRUDAndDurationMigration(t *testing.T) {
	tmp := t.TempDir()
	st, err := store.Open(tmp)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	// Seeded video defaults have expected min/max duration bounds.
	wantBounds := map[string][2]int{
		"vid-siliconflow-wan":   {5, 5},
		"vid-kling-async":       {5, 10},
		"vid-seedance-callback": {4, 12},
	}
	vids, err := st.ListMediaModels("video")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range vids {
		if want, ok := wantBounds[v.ID]; ok {
			if v.MinDurationSec != want[0] || v.MaxDurationSec != want[1] {
				t.Fatalf("seeded %s bounds = [%d,%d], want %v", v.ID, v.MinDurationSec, v.MaxDurationSec, want)
			}
		}
	}

	// Custom happywan/grsai model with 0 bounds gets backfilled to [2, 45] on reopen; other video gets [2, 15].
	if err := st.UpsertMediaModel(store.MediaModel{
		ID: "vid-happywan-custom", Name: "HappyWan", Kind: "video", Vendor: "grsai",
		ExecMode: "async_poll", SubmitURL: "https://example.com", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertMediaModel(store.MediaModel{
		ID: "vid-other-zero", Name: "OtherZero", Kind: "video", Vendor: "custom",
		ExecMode: "async_poll", SubmitURL: "https://example.com", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	st, err = store.Open(tmp)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	hw, err := st.GetMediaModel("vid-happywan-custom")
	if err != nil || hw.MinDurationSec != 2 || hw.MaxDurationSec != 45 {
		t.Fatalf("expected happywan backfilled [2,45], got %+v err=%v", hw, err)
	}
	oz, err := st.GetMediaModel("vid-other-zero")
	if err != nil || oz.MinDurationSec != 2 || oz.MaxDurationSec != 15 {
		t.Fatalf("expected other video backfilled [2,15], got %+v err=%v", oz, err)
	}

	// AppSettings autoDownloadDir persistence + fallback helper
	cfg, err := st.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if store.ResolveAutoDownloadDir(tmp, cfg.AutoDownloadDir) != filepath.Join(tmp, "ai_gallery") {
		t.Fatalf("unexpected default gallery dir")
	}
	cfg.AutoDownloadDir = filepath.Join(tmp, "custom_gallery")
	if err := st.SaveSettings(cfg); err != nil {
		t.Fatal(err)
	}
	cfg2, _ := st.GetSettings()
	if store.ResolveAutoDownloadDir(tmp, cfg2.AutoDownloadDir) != filepath.Join(tmp, "custom_gallery") {
		t.Fatalf("unexpected custom gallery dir: %q", cfg2.AutoDownloadDir)
	}

	// AIGenMessage CRUD
	msg1 := store.AIGenMessage{
		ID: "gen-1", Mode: "image", ModelID: "m1", ModelName: "M1",
		Prompt: "cat", Size: "768x1024", Status: "running",
		InputRefsJSON: `[{"kind":"image","name":"a.png","path":"/tmp/a.png","order":1}]`,
		CreatedAt:     "2026-12-20T10:00:00Z",
	}
	msg2 := store.AIGenMessage{
		ID: "gen-2", Mode: "video", ModelID: "m2", ModelName: "M2",
		Prompt: "dog", Size: "720x1280", DurationSec: 8, FirstLastMode: true,
		Status: "succeeded", OutputPath: "/tmp/out.mp4", TaskID: "t-2",
		UsedAgent: true, ElapsedMs: 1234, CreatedAt: "2026-12-20T10:01:00Z",
	}
	if err := st.UpsertAIGenMessage(msg1); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertAIGenMessage(msg2); err != nil {
		t.Fatal(err)
	}
	msg1.Status = "succeeded"
	msg1.OutputPath = "/tmp/out.png"
	if err := st.UpsertAIGenMessage(msg1); err != nil {
		t.Fatal(err)
	}
	msgs, err := st.ListAIGenMessages(10)
	if err != nil || len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d err=%v", len(msgs), err)
	}
	if msgs[0].ID != "gen-1" || msgs[0].Status != "succeeded" || msgs[1].ID != "gen-2" || !msgs[1].FirstLastMode || !msgs[1].UsedAgent {
		t.Fatalf("unexpected messages: %+v", msgs)
	}
	if err := st.DeleteAIGenMessage("gen-1"); err != nil {
		t.Fatal(err)
	}
	msgs, _ = st.ListAIGenMessages(10)
	if len(msgs) != 1 || msgs[0].ID != "gen-2" {
		t.Fatalf("expected only gen-2 after delete, got %+v", msgs)
	}
	if err := st.ClearAIGenMessages(); err != nil {
		t.Fatal(err)
	}
	msgs, _ = st.ListAIGenMessages(10)
	if len(msgs) != 0 {
		t.Fatalf("expected 0 messages after clear, got %d", len(msgs))
	}
}
