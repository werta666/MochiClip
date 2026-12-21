package mcpserver

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const (
	// ProtocolVersion is the MCP specification version implemented by this server.
	ProtocolVersion = "2024-11-05"
)

// ServerInfo describes the server metadata returned during MCP initialize.
type ServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Backend is the clean adapter interface implemented by the desktop app bridge
// with zero circular dependencies.
type Backend interface {
	GetStatus(ctx context.Context) (any, error)
	ListSkills(ctx context.Context, args json.RawMessage) (any, error)
	SaveSkill(ctx context.Context, args json.RawMessage) (any, error)
	ListTemplates(ctx context.Context) (any, error)
	GenerateScript(ctx context.Context, args json.RawMessage) (any, error)
	StartVideoRender(ctx context.Context, args json.RawMessage) (any, error)
	ListHistory(ctx context.Context, args json.RawMessage) (any, error)
	ListVideos(ctx context.Context, args json.RawMessage) (any, error)
	EvaluateViralScore(ctx context.Context, args json.RawMessage) (any, error)
	AutoOptimizeViral(ctx context.Context, args json.RawMessage) (any, error)
	AnalyzeVideo(ctx context.Context, args json.RawMessage) (any, error)
	ListViewpointLibraries(ctx context.Context) (any, error)
	GenerateViewpoints(ctx context.Context, args json.RawMessage) (any, error)
	ListASRJobs(ctx context.Context, args json.RawMessage) (any, error)
	StartASRJob(ctx context.Context, args json.RawMessage) (any, error)
	ListJianyingDrafts(ctx context.Context, args json.RawMessage) (any, error)
	InspectJianyingDraft(ctx context.Context, args json.RawMessage) (any, error)
	ExportJianyingDraft(ctx context.Context, args json.RawMessage) (any, error)
	ListHotTrends(ctx context.Context, args json.RawMessage) (any, error)
	DownloadHotVideo(ctx context.Context, args json.RawMessage) (any, error)
	ListAccounts(ctx context.Context) (any, error)
	CreatePublishJob(ctx context.Context, args json.RawMessage) (any, error)
}

// Server serves MochiClip tools over MCP stdio and localhost Streamable HTTP.
type Server struct {
	backend Backend
	info    ServerInfo
	logger  *log.Logger
	tools   []Tool
}

// New constructs a Server using the given Backend. Logs always go to stderr so
// stdio JSON-RPC framing on stdout stays spotless.
func New(backend Backend, info ServerInfo) *Server {
	if strings.TrimSpace(info.Name) == "" {
		info.Name = "mochiclip"
	}
	if strings.TrimSpace(info.Version) == "" {
		info.Version = "1.0.0"
	}
	return &Server{
		backend: backend,
		info:    info,
		logger:  log.New(os.Stderr, "[mochi-mcp] ", log.LstdFlags),
		tools:   ToolDefinitions(),
	}
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type callToolParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type callToolResult struct {
	Content []contentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

// ServeStdio reads newline-delimited JSON-RPC 2.0 requests from r and writes
// JSON-RPC responses strictly to w (never writing logs to w).
func (s *Server) ServeStdio(ctx context.Context, r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	enc := json.NewEncoder(w)

	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		resp := s.HandleJSON(ctx, []byte(line))
		if resp == nil {
			continue // notification
		}
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// HTTPHandler returns an http.Handler serving:
//   - POST /mcp (Streamable HTTP JSON-RPC 2.0)
//   - GET /mcp/health (liveness check)
//
// CORS is strictly restricted to localhost / 127.0.0.1 / [::1] origins.
func (s *Server) HTTPHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp/health", func(w http.ResponseWriter, r *http.Request) {
		if !applyLocalhostCORS(w, r) {
			http.Error(w, "forbidden origin", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":              true,
			"name":            s.info.Name,
			"version":         s.info.Version,
			"protocolVersion": ProtocolVersion,
			"toolCount":       len(s.tools),
		})
	})

	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if !applyLocalhostCORS(w, r) {
			http.Error(w, "forbidden origin", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
		if err != nil {
			http.Error(w, "read body failed", http.StatusBadRequest)
			return
		}
		resp := s.HandleJSON(r.Context(), body)
		if resp == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})
	return mux
}

func applyLocalhostCORS(w http.ResponseWriter, r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	if !isLocalhostOrigin(origin) {
		return false
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Vary", "Origin")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept, Mcp-Session-Id")
	return true
}

func isLocalhostOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "127.0.0.1" || host == "localhost" || host == "::1"
}

// HandleJSON processes a single JSON-RPC 2.0 payload and returns nil for notifications.
func (s *Server) HandleJSON(ctx context.Context, payload []byte) *rpcResponse {
	var req rpcRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      json.RawMessage("null"),
			Error:   &rpcError{Code: -32700, Message: "parse error: " + err.Error()},
		}
	}
	if req.Method == "" {
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32600, Message: "invalid request: missing method"},
		}
	}

	// Notifications omit id (or explicitly carry null/empty).
	isNotification := len(req.ID) == 0 || string(req.ID) == "null"

	switch req.Method {
	case "initialize":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": ProtocolVersion,
				"capabilities": map[string]any{
					"tools": map[string]any{"listChanged": false},
				},
				"serverInfo": s.info,
			},
		}
	case "notifications/initialized", "notifications/cancelled":
		return nil
	case "ping":
		if isNotification {
			return nil
		}
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": s.tools},
		}
	case "tools/call":
		res := s.dispatchTool(ctx, req.Params)
		if isNotification {
			return nil
		}
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: res}
	default:
		if isNotification {
			return nil
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "method not found: " + req.Method},
		}
	}
}

func (s *Server) dispatchTool(ctx context.Context, paramsRaw json.RawMessage) callToolResult {
	var p callToolParams
	if err := json.Unmarshal(paramsRaw, &p); err != nil {
		return errorToolResult(fmt.Errorf("invalid tools/call params: %w", err))
	}
	if s.backend == nil {
		return errorToolResult(errors.New("MCP backend not initialized"))
	}
	args := p.Arguments
	if len(args) == 0 {
		args = json.RawMessage("{}")
	}

	var (
		out any
		err error
	)
	switch p.Name {
	case "mochi_get_status":
		out, err = s.backend.GetStatus(ctx)
	case "mochi_list_skills":
		out, err = s.backend.ListSkills(ctx, args)
	case "mochi_save_skill":
		out, err = s.backend.SaveSkill(ctx, args)
	case "mochi_list_templates":
		out, err = s.backend.ListTemplates(ctx)
	case "mochi_generate_script":
		out, err = s.backend.GenerateScript(ctx, args)
	case "mochi_start_video_render":
		out, err = s.backend.StartVideoRender(ctx, args)
	case "mochi_list_history":
		out, err = s.backend.ListHistory(ctx, args)
	case "mochi_list_videos":
		out, err = s.backend.ListVideos(ctx, args)
	case "mochi_evaluate_viral_score":
		out, err = s.backend.EvaluateViralScore(ctx, args)
	case "mochi_auto_optimize_viral":
		out, err = s.backend.AutoOptimizeViral(ctx, args)
	case "mochi_analyze_video":
		out, err = s.backend.AnalyzeVideo(ctx, args)
	case "mochi_list_viewpoint_libraries":
		out, err = s.backend.ListViewpointLibraries(ctx)
	case "mochi_generate_viewpoints":
		out, err = s.backend.GenerateViewpoints(ctx, args)
	case "mochi_list_asr_jobs":
		out, err = s.backend.ListASRJobs(ctx, args)
	case "mochi_start_asr_job":
		out, err = s.backend.StartASRJob(ctx, args)
	case "mochi_list_jianying_drafts":
		out, err = s.backend.ListJianyingDrafts(ctx, args)
	case "mochi_inspect_jianying_draft":
		out, err = s.backend.InspectJianyingDraft(ctx, args)
	case "mochi_export_jianying_draft":
		out, err = s.backend.ExportJianyingDraft(ctx, args)
	case "mochi_list_hot_trends":
		out, err = s.backend.ListHotTrends(ctx, args)
	case "mochi_download_hot_video":
		out, err = s.backend.DownloadHotVideo(ctx, args)
	case "mochi_list_accounts":
		out, err = s.backend.ListAccounts(ctx)
	case "mochi_create_publish_job":
		out, err = s.backend.CreatePublishJob(ctx, args)
	default:
		return errorToolResult(fmt.Errorf("unknown tool: %s", p.Name))
	}

	if err != nil {
		return errorToolResult(err)
	}
	b, mErr := json.MarshalIndent(out, "", "  ")
	if mErr != nil {
		return errorToolResult(mErr)
	}
	return callToolResult{
		Content: []contentBlock{{Type: "text", Text: string(b)}},
	}
}

func errorToolResult(err error) callToolResult {
	return callToolResult{
		Content: []contentBlock{{Type: "text", Text: err.Error()}},
		IsError: true,
	}
}
