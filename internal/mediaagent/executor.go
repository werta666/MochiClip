package mediaagent

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"mochiclip/internal/llm"
	"mochiclip/internal/store"
)

// CallbackHub hosts a lightweight localhost webhook server so async_callback APIs
// can push task completion payloads directly into MochiClip.
type CallbackHub struct {
	once    sync.Once
	initErr error
	baseURL string
	server  *http.Server

	mu     sync.Mutex
	waiter map[string]chan []byte
}

func NewCallbackHub() *CallbackHub {
	return &CallbackHub{waiter: make(map[string]chan []byte)}
}

func (h *CallbackHub) ensureStarted() error {
	h.once.Do(func() {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			h.initErr = err
			return
		}
		h.baseURL = "http://" + ln.Addr().String() + "/webhook/media"
		mux := http.NewServeMux()
		mux.HandleFunc("/webhook/media/", func(w http.ResponseWriter, r *http.Request) {
			token := strings.TrimPrefix(r.URL.Path, "/webhook/media/")
			body, _ := io.ReadAll(io.LimitReader(r.Body, 8<<20))
			h.mu.Lock()
			ch := h.waiter[token]
			h.mu.Unlock()
			if ch != nil {
				select {
				case ch <- body:
				default:
				}
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		})
		h.server = &http.Server{Handler: mux}
		go func() { _ = h.server.Serve(ln) }()
	})
	return h.initErr
}

func (h *CallbackHub) BaseURL() string {
	if err := h.ensureStarted(); err != nil {
		return ""
	}
	return h.baseURL
}

func (h *CallbackHub) Register(token string) (string, <-chan []byte, func(), error) {
	if err := h.ensureStarted(); err != nil {
		return "", nil, func() {}, err
	}
	if token == "" {
		token = uuid.NewString()[:12]
	}
	ch := make(chan []byte, 1)
	h.mu.Lock()
	h.waiter[token] = ch
	h.mu.Unlock()
	unregister := func() {
		h.mu.Lock()
		delete(h.waiter, token)
		h.mu.Unlock()
	}
	return h.baseURL + "/" + token, ch, unregister, nil
}

func (h *CallbackHub) Close() {
	if h.server != nil {
		_ = h.server.Close()
	}
}

// ExecuteResult describes the outcome of a single model invocation.
type ExecuteResult struct {
	FilePath      string `json:"filePath"`
	TaskID        string `json:"taskID"`
	AssembledJSON string `json:"assembledJSON"`
	UsedAgent     bool   `json:"usedAgent"`
	ElapsedMs     int64  `json:"elapsedMs"`
}

// Executor runs any configured MediaModel (sync, async_poll, or async_callback).
type Executor struct {
	LLMClient   *llm.Client
	CallbackHub *CallbackHub
	HTTPClient  *http.Client
}

func NewExecutor(llmClient *llm.Client, hub *CallbackHub) *Executor {
	return &Executor{
		LLMClient:   llmClient,
		CallbackHub: hub,
		HTTPClient:  &http.Client{Timeout: 300 * time.Second},
	}
}

type extractedResponse struct {
	TaskID    string
	Status    string
	Progress  string
	OutputURL string
	B64Data   string
	ErrorMsg  string
}

type responseMapping struct {
	TaskIDPath    string `json:"taskIdPath"`
	StatusPath    string `json:"statusPath"`
	OutputURLPath string `json:"outputUrlPath"`
	B64Path       string `json:"b64Path"`
	ErrorPath     string `json:"errorPath"`
}

// Run assembles the request payload (via LLM Agent or deterministic template), submits it,
// waits on callback webhook and/or polling, and saves the generated image/video to outPath.
func (e *Executor) Run(ctx context.Context, model store.MediaModel, input TaskInput, outPath string, onLog func(string)) (*ExecuteResult, error) {
	start := time.Now()
	logf := func(msg string) {
		if onLog != nil {
			onLog(msg)
		}
	}

	submitURL := strings.TrimSpace(model.SubmitURL)
	if submitURL == "" {
		return nil, errors.New("模型未配置提交接口地址 (Submit URL)")
	}

	// Wire local webhook listener when using async_callback.
	var cbCh <-chan []byte
	unregister := func() {}
	effectiveCallback := strings.TrimSpace(input.CallbackURL)
	if effectiveCallback == "" {
		effectiveCallback = strings.TrimSpace(model.CallbackURL)
	}
	if e.CallbackHub != nil && model.ExecMode == "async_callback" {
		if effectiveCallback == "" {
			if url, ch, unreg, err := e.CallbackHub.Register(""); err == nil {
				effectiveCallback = url
				cbCh = ch
				unregister = unreg
				logf("已启动本机回调监听：" + effectiveCallback)
			}
		} else if base := e.CallbackHub.BaseURL(); base != "" && strings.HasPrefix(effectiveCallback, base+"/") {
			token := strings.TrimPrefix(effectiveCallback, base+"/")
			if _, ch, unreg, err := e.CallbackHub.Register(token); err == nil {
				cbCh = ch
				unregister = unreg
			}
		}
	}
	defer unregister()
	input.CallbackURL = effectiveCallback

	preview, err := AssemblePayload(ctx, e.LLMClient, model, input)
	if err != nil {
		return nil, err
	}
	logf(preview.Note)

	method := strings.ToUpper(strings.TrimSpace(model.SubmitMethod))
	if method == "" {
		method = http.MethodPost
	}
	raw, statusCode, err := e.doJSON(ctx, method, submitURL, model.APIKey, model.HeadersJSON, []byte(preview.AssembledJSON))
	if err != nil {
		return nil, fmt.Errorf("提交请求失败: %w", err)
	}
	if statusCode < 200 || statusCode >= 300 {
		return nil, fmt.Errorf("提交失败 HTTP %d: %s", statusCode, truncate(string(raw), 320))
	}

	res := extractResponse(raw, model.ResponseMappingJSON, model.Kind)
	if res.ErrorMsg != "" && res.OutputURL == "" && res.B64Data == "" && res.TaskID == "" {
		return nil, fmt.Errorf("接口返回错误: %s", res.ErrorMsg)
	}

	// Fast path: synchronous response with direct image/video URL or base64.
	if res.B64Data != "" || res.OutputURL != "" {
		if err := e.saveOutput(ctx, res, model.Kind, outPath); err != nil {
			return nil, err
		}
		return &ExecuteResult{
			FilePath:      outPath,
			TaskID:        res.TaskID,
			AssembledJSON: preview.AssembledJSON,
			UsedAgent:     preview.UsedAgent,
			ElapsedMs:     time.Since(start).Milliseconds(),
		}, nil
	}

	if res.TaskID == "" && model.ExecMode == "sync" {
		return nil, errors.New("同步接口未返回媒体链接、base64 或异步 task_id")
	}

	intervalSec := model.PollIntervalSec
	if intervalSec < 1 {
		intervalSec = 3
	}
	timeoutSec := model.PollTimeoutSec
	if timeoutSec < 15 {
		timeoutSec = 240
	}
	pollInterval := time.Duration(intervalSec) * time.Second
	deadline := time.Now().Add(time.Duration(timeoutSec) * time.Second)
	statusURLTmpl := strings.TrimSpace(model.StatusURLTemplate)
	statusMethod := strings.ToUpper(strings.TrimSpace(model.StatusMethod))
	if statusMethod == "" {
		statusMethod = http.MethodGet
	}

	logf(fmt.Sprintf("已提交异步任务 %s（轮询间隔 %ds · 超时 %ds）", res.TaskID, intervalSec, timeoutSec))

	attempt := 0
	for time.Now().Before(deadline) {
		var waitCh <-chan time.Time
		if statusURLTmpl != "" && res.TaskID != "" {
			waitCh = time.After(pollInterval)
		} else {
			waitCh = time.After(time.Until(deadline))
		}

		var bodyBytes []byte
		gotCallback := false
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case cbRaw := <-cbCh:
			bodyBytes = cbRaw
			gotCallback = true
			logf("收到异步回调通知，正在解析结果…")
		case <-waitCh:
			if statusURLTmpl == "" || res.TaskID == "" {
				continue
			}
			attempt++
			pollURL := strings.ReplaceAll(statusURLTmpl, "{{task_id}}", res.TaskID)
			var reqBody []byte
			if statusMethod != http.MethodGet && statusMethod != http.MethodHead {
				bt := strings.TrimSpace(model.StatusBodyTemplate)
				if bt == "" {
					bt = `{"requestId":"{{task_id}}"}`
				}
				reqBody = []byte(strings.ReplaceAll(bt, "{{task_id}}", jsonEscapeStringContent(res.TaskID)))
			}
			pRaw, pCode, pErr := e.doJSON(ctx, statusMethod, pollURL, model.APIKey, model.HeadersJSON, reqBody)
			if pErr != nil {
				logf(fmt.Sprintf("第 %d 次轮询网络波动：%s", attempt, pErr.Error()))
				continue
			}
			if pCode >= 400 && pCode < 500 && pCode != 429 {
				return nil, fmt.Errorf("轮询任务失败 HTTP %d: %s", pCode, truncate(string(pRaw), 260))
			}
			bodyBytes = pRaw
		}

		parsed := extractResponse(bodyBytes, model.ResponseMappingJSON, model.Kind)
		st := strings.ToLower(strings.TrimSpace(parsed.Status))
		if parsed.B64Data != "" || parsed.OutputURL != "" {
			if err := e.saveOutput(ctx, parsed, model.Kind, outPath); err != nil {
				return nil, err
			}
			return &ExecuteResult{
				FilePath:      outPath,
				TaskID:        res.TaskID,
				AssembledJSON: preview.AssembledJSON,
				UsedAgent:     preview.UsedAgent,
				ElapsedMs:     time.Since(start).Milliseconds(),
			}, nil
		}
		switch st {
		case "failed", "fail", "error", "cancelled", "canceled", "rejected", "violation":
			msg := parsed.ErrorMsg
			if msg == "" {
				msg = truncate(string(bodyBytes), 220)
			}
			return nil, fmt.Errorf("异步生成任务失败 (%s): %s", st, msg)
		case "succeed", "succeeded", "success", "completed", "done", "finished":
			return nil, errors.New("任务显示已完成，但未解析出媒体链接或 base64 数据")
		default:
			label := firstNonEmpty(st, "pending")
			if parsed.Progress != "" {
				label = fmt.Sprintf("%s (%s%%)", label, parsed.Progress)
			}
			if gotCallback {
				logf("回调状态：" + label)
			} else if attempt > 0 {
				logf(fmt.Sprintf("第 %d 次轮询状态：%s", attempt, label))
			}
		}
	}
	return nil, fmt.Errorf("异步任务超时（>%ds），task_id=%s", timeoutSec, res.TaskID)
}

func (e *Executor) doJSON(ctx context.Context, method, rawURL, apiKey, headersJSON string, body []byte) ([]byte, int, error) {
	var bodyReader io.Reader
	if len(body) > 0 && method != http.MethodGet && method != http.MethodHead {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, bodyReader)
	if err != nil {
		return nil, 0, err
	}
	if len(body) > 0 && method != http.MethodGet && method != http.MethodHead {
		req.Header.Set("Content-Type", "application/json")
	}
	hasAuth := false
	if hj := strings.TrimSpace(headersJSON); hj != "" && hj != "{}" {
		var hdrs map[string]string
		if json.Unmarshal([]byte(hj), &hdrs) == nil {
			for k, v := range hdrs {
				req.Header.Set(k, v)
				if strings.EqualFold(k, "Authorization") {
					hasAuth = true
				}
			}
		}
	}
	if !hasAuth && strings.TrimSpace(apiKey) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiKey))
	}

	client := e.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 300 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 25<<20))
	return data, resp.StatusCode, err
}

func (e *Executor) saveOutput(ctx context.Context, res extractedResponse, kind, outPath string) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	if res.B64Data != "" {
		rawB64 := res.B64Data
		if idx := strings.Index(rawB64, ","); idx != -1 && strings.HasPrefix(rawB64, "data:") {
			rawB64 = rawB64[idx+1:]
		}
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(rawB64))
		if err != nil {
			return fmt.Errorf("解码 base64 媒体失败: %w", err)
		}
		return os.WriteFile(outPath, decoded, 0o644)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, res.OutputURL, nil)
	if err != nil {
		return err
	}
	client := e.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 300 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("下载生成媒体失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("下载媒体 HTTP %d", resp.StatusCode)
	}
	limit := int64(30 << 20)
	if kind == "video" {
		limit = 150 << 20
	}
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := io.Copy(f, io.LimitReader(resp.Body, limit)); err != nil {
		return err
	}
	return nil
}

func extractResponse(raw []byte, mappingJSON, kind string) extractedResponse {
	var out extractedResponse
	var root any
	if err := json.Unmarshal(raw, &root); err != nil {
		return out
	}
	var m responseMapping
	if strings.TrimSpace(mappingJSON) != "" && strings.TrimSpace(mappingJSON) != "{}" {
		_ = json.Unmarshal([]byte(mappingJSON), &m)
	}
	if m.TaskIDPath != "" {
		out.TaskID = asString(getByPath(root, m.TaskIDPath))
	}
	if m.StatusPath != "" {
		out.Status = asString(getByPath(root, m.StatusPath))
	}
	if m.OutputURLPath != "" {
		out.OutputURL = asString(getByPath(root, m.OutputURLPath))
	}
	if m.B64Path != "" {
		out.B64Data = asString(getByPath(root, m.B64Path))
	}
	if m.ErrorPath != "" {
		out.ErrorMsg = asString(getByPath(root, m.ErrorPath))
	}

	// Smart auto-detection fallbacks for common vendor response shapes.
	if out.TaskID == "" {
		for _, p := range []string{"task_id", "taskId", "requestId", "request_id", "id", "output.task_id", "data.task_id", "data.id"} {
			if s := asString(getByPath(root, p)); s != "" {
				out.TaskID = s
				break
			}
		}
	}
	if out.Status == "" {
		for _, p := range []string{"status", "task_status", "state", "output.task_status", "data.status", "data.task_status"} {
			if s := asString(getByPath(root, p)); s != "" {
				out.Status = s
				break
			}
		}
	}
	if out.Progress == "" {
		for _, p := range []string{"progress", "data.progress"} {
			if s := asString(getByPath(root, p)); s != "" {
				out.Progress = s
				break
			}
		}
	}
	if out.B64Data == "" {
		for _, p := range []string{"data.0.b64_json", "images.0.b64_json", "b64_json"} {
			if s := asString(getByPath(root, p)); s != "" {
				out.B64Data = s
				break
			}
		}
	}
	if out.OutputURL == "" {
		candidates := []string{
			"results.0.url",
			"results.videos.0.url",
			"data.task_result.videos.0.url",
			"content.video_url",
			"data.video_url",
			"video_url",
			"output.video_url",
			"data.0.url",
			"images.0.url",
			"output.results.0.url",
			"data.task_result.images.0.url",
			"url",
		}
		if kind != "video" {
			candidates = []string{
				"results.0.url",
				"data.0.url",
				"images.0.url",
				"output.results.0.url",
				"data.task_result.images.0.url",
				"results.images.0.url",
				"image_url",
				"url",
			}
		}
		for _, p := range candidates {
			if s := asString(getByPath(root, p)); strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
				out.OutputURL = s
				break
			}
		}
	}
	if out.ErrorMsg == "" {
		for _, p := range []string{"error.message", "reason", "message", "data.task_status_msg", "error"} {
			if s := asString(getByPath(root, p)); s != "" {
				out.ErrorMsg = s
				break
			}
		}
	}
	return out
}

func getByPath(node any, path string) any {
	cur := node
	for _, seg := range strings.Split(strings.TrimSpace(path), ".") {
		if seg == "" || cur == nil {
			return nil
		}
		switch v := cur.(type) {
		case map[string]any:
			cur = v[seg]
		case []any:
			idx, err := strconv.Atoi(seg)
			if err != nil || idx < 0 || idx >= len(v) {
				return nil
			}
			cur = v[idx]
		default:
			return nil
		}
	}
	return cur
}

func asString(v any) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	default:
		return ""
	}
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}
