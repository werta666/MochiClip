package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stubBackend struct {
	lastTool string
	lastArgs json.RawMessage
	fail     bool
}

func (b *stubBackend) rec(name string, args json.RawMessage) (any, error) {
	b.lastTool = name
	b.lastArgs = args
	if b.fail {
		return nil, errors.New("backend boom")
	}
	return map[string]any{"tool": name, "ok": true}, nil
}

func (b *stubBackend) GetStatus(ctx context.Context) (any, error) {
	return b.rec("mochi_get_status", nil)
}
func (b *stubBackend) ListSkills(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_list_skills", a)
}
func (b *stubBackend) SaveSkill(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_save_skill", a)
}
func (b *stubBackend) ListTemplates(ctx context.Context) (any, error) {
	return b.rec("mochi_list_templates", nil)
}
func (b *stubBackend) GenerateScript(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_generate_script", a)
}
func (b *stubBackend) StartVideoRender(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_start_video_render", a)
}
func (b *stubBackend) ListHistory(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_list_history", a)
}
func (b *stubBackend) ListVideos(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_list_videos", a)
}
func (b *stubBackend) EvaluateViralScore(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_evaluate_viral_score", a)
}
func (b *stubBackend) AutoOptimizeViral(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_auto_optimize_viral", a)
}
func (b *stubBackend) AnalyzeVideo(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_analyze_video", a)
}
func (b *stubBackend) ListViewpointLibraries(ctx context.Context) (any, error) {
	return b.rec("mochi_list_viewpoint_libraries", nil)
}
func (b *stubBackend) GenerateViewpoints(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_generate_viewpoints", a)
}
func (b *stubBackend) ListASRJobs(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_list_asr_jobs", a)
}
func (b *stubBackend) StartASRJob(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_start_asr_job", a)
}
func (b *stubBackend) ListJianyingDrafts(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_list_jianying_drafts", a)
}
func (b *stubBackend) InspectJianyingDraft(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_inspect_jianying_draft", a)
}
func (b *stubBackend) ExportJianyingDraft(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_export_jianying_draft", a)
}
func (b *stubBackend) ListHotTrends(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_list_hot_trends", a)
}
func (b *stubBackend) DownloadHotVideo(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_download_hot_video", a)
}
func (b *stubBackend) ListAccounts(ctx context.Context) (any, error) {
	return b.rec("mochi_list_accounts", nil)
}
func (b *stubBackend) CreatePublishJob(ctx context.Context, a json.RawMessage) (any, error) {
	return b.rec("mochi_create_publish_job", a)
}

func TestStdioPipe(t *testing.T) {
	b := &stubBackend{}
	srv := New(b, ServerInfo{Name: "mochiclip", Version: "0.1.0"})

	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"mochi_list_jianying_drafts","arguments":{"rootDir":"C:/drafts"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"no_such_tool"}}`,
		`not json`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := srv.ServeStdio(context.Background(), strings.NewReader(in), &out); err != nil {
		t.Fatalf("ServeStdio failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 5 { // notification produces no output
		t.Fatalf("expected 5 response lines, got %d:\n%s", len(lines), out.String())
	}

	// Check initialize
	var initResp rpcResponse
	_ = json.Unmarshal([]byte(lines[0]), &initResp)
	initMap := initResp.Result.(map[string]any)
	if initMap["protocolVersion"] != ProtocolVersion {
		t.Fatalf("unexpected protocolVersion: %v", initMap["protocolVersion"])
	}

	// Check tools/list has all 22 tools
	var listResp rpcResponse
	_ = json.Unmarshal([]byte(lines[1]), &listResp)
	tools := listResp.Result.(map[string]any)["tools"].([]any)
	if len(tools) != 22 {
		t.Fatalf("expected 22 tools, got %d", len(tools))
	}

	// Check tools/call success
	if b.lastTool != "mochi_list_jianying_drafts" {
		t.Fatalf("expected backend call mochi_list_jianying_drafts, got %s", b.lastTool)
	}
	var callResp rpcResponse
	_ = json.Unmarshal([]byte(lines[2]), &callResp)
	if !strings.Contains(lines[2], "mochi_list_jianying_drafts") {
		t.Fatalf("unexpected call response: %s", lines[2])
	}

	// Check unknown tool reports isError:true
	if !strings.Contains(lines[3], `"isError":true`) {
		t.Fatalf("expected isError:true for unknown tool, got %s", lines[3])
	}

	// Check parse error code -32700
	var parseResp rpcResponse
	_ = json.Unmarshal([]byte(lines[4]), &parseResp)
	if parseResp.Error == nil || parseResp.Error.Code != -32700 {
		t.Fatalf("expected -32700 parse error, got %s", lines[4])
	}
}

func TestHTTPHandler(t *testing.T) {
	b := &stubBackend{}
	srv := New(b, ServerInfo{Name: "mochiclip", Version: "0.2.0"})
	ts := httptest.NewServer(srv.HTTPHandler())
	defer ts.Close()

	// Health check
	resp, err := http.Get(ts.URL + "/mcp/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health status=%d", resp.StatusCode)
	}

	// Reject external Origin CORS
	reqBad, _ := http.NewRequest(http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	reqBad.Header.Set("Origin", "https://evil.example.com")
	respBad, err := http.DefaultClient.Do(reqBad)
	if err != nil {
		t.Fatal(err)
	}
	respBad.Body.Close()
	if respBad.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for external origin, got %d", respBad.StatusCode)
	}

	// Allow localhost Origin + initialize + tools/list + tools/call
	for _, body := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"mochi_get_status"}}`,
	} {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/mcp", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://127.0.0.1:5173")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("POST /mcp status=%d body=%s", res.StatusCode, body)
		}
		if res.Header.Get("Access-Control-Allow-Origin") != "http://127.0.0.1:5173" {
			t.Fatalf("missing localhost CORS header: %v", res.Header)
		}
		if out["error"] != nil {
			t.Fatalf("unexpected JSON-RPC error: %+v", out["error"])
		}
	}
}
