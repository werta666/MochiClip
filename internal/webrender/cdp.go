package webrender

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type AnimationVideoRequest struct {
	FFmpegPath   string
	Encoder      string
	WorkDir      string
	HTMLPath     string
	VoicePath    string
	BGMPath      string
	BGMVolume    float64
	SubtitleFile string // Relative basename inside WorkDir
	DurationSec  float64
	Width        int
	Height       int
	FPS          int
	OutputPath   string
	ThumbPath    string
}

// BrowserCandidates returns all existing Chrome/Edge executables in priority order.
func BrowserCandidates() []string {
	var raw []string
	switch runtime.GOOS {
	case "windows":
		pf := os.Getenv("ProgramFiles")
		pf86 := os.Getenv("ProgramFiles(x86)")
		local := os.Getenv("LOCALAPPDATA")
		raw = []string{
			filepath.Join(pf, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(pf86, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(local, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(pf86, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(pf, "Microsoft", "Edge", "Application", "msedge.exe"),
		}
	case "darwin":
		raw = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		}
	default:
		raw = []string{"google-chrome", "chromium", "chromium-browser", "microsoft-edge"}
	}
	seen := make(map[string]bool)
	var out []string
	for _, c := range raw {
		if c == "" {
			continue
		}
		found := ""
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			found = c
		} else if p, err := exec.LookPath(c); err == nil {
			found = p
		}
		if found != "" {
			key := strings.ToLower(filepath.Clean(found))
			if !seen[key] {
				seen[key] = true
				out = append(out, found)
			}
		}
	}
	return out
}

// FindBrowser locates installed Chrome or Edge on Windows/macOS/Linux.
func FindBrowser() string {
	cands := BrowserCandidates()
	if len(cands) > 0 {
		return cands[0]
	}
	return ""
}

type cdpSession struct {
	cmd     *exec.Cmd
	conn    *websocket.Conn
	userDir string
	nextID  int
}

func startCDP(ctx context.Context, width, height int) (*cdpSession, error) {
	browser := FindBrowser()
	if browser == "" {
		return nil, errors.New("未找到 Chrome 或 Edge 浏览器，无法渲染网页动画/图卡")
	}
	userDir, err := os.MkdirTemp("", "mochiclip-cdp-*")
	if err != nil {
		return nil, err
	}

	cmd := exec.CommandContext(ctx, browser,
		"--headless=new",
		"--disable-gpu",
		"--no-first-run",
		"--no-default-browser-check",
		"--hide-scrollbars",
		"--mute-audio",
		"--remote-debugging-port=0",
		fmt.Sprintf("--window-size=%d,%d", width, height),
		"--user-data-dir="+userDir,
		"about:blank",
	)
	hideWindow(cmd)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		_ = os.RemoveAll(userDir)
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(userDir)
		return nil, fmt.Errorf("启动无头浏览器失败: %w", err)
	}

	// Read DevTools listening port from stderr.
	wsBaseCh := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(stderr)
		for sc.Scan() {
			line := sc.Text()
			if idx := strings.Index(line, "ws://"); idx != -1 {
				wsBaseCh <- strings.TrimSpace(line[idx:])
				return
			}
		}
		close(wsBaseCh)
	}()

	var browserWS string
	select {
	case browserWS = <-wsBaseCh:
	case <-time.After(12 * time.Second):
		_ = cmd.Process.Kill()
		_ = os.RemoveAll(userDir)
		return nil, errors.New("等待 Chrome DevTools 端口超时")
	case <-ctx.Done():
		_ = cmd.Process.Kill()
		_ = os.RemoveAll(userDir)
		return nil, ctx.Err()
	}
	if browserWS == "" {
		_ = cmd.Process.Kill()
		_ = os.RemoveAll(userDir)
		return nil, errors.New("未能获取 Chrome DevTools WebSocket 地址")
	}

	// Query /json/list to connect directly to the first page target.
	hostPort := strings.TrimPrefix(browserWS, "ws://")
	if slash := strings.IndexByte(hostPort, '/'); slash != -1 {
		hostPort = hostPort[:slash]
	}

	var pageWS string
	for range 15 {
		resp, gErr := http.Get("http://" + hostPort + "/json/list")
		if gErr == nil {
			var targets []struct {
				Type                 string `json:"type"`
				WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&targets)
			resp.Body.Close()
			for _, t := range targets {
				if t.Type == "page" && t.WebSocketDebuggerURL != "" {
					pageWS = t.WebSocketDebuggerURL
					break
				}
			}
		}
		if pageWS != "" {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	if pageWS == "" {
		_ = cmd.Process.Kill()
		_ = os.RemoveAll(userDir)
		return nil, errors.New("未找到 Chrome 页面目标")
	}

	conn, _, err := websocket.DefaultDialer.DialContext(ctx, pageWS, nil)
	if err != nil {
		_ = cmd.Process.Kill()
		_ = os.RemoveAll(userDir)
		return nil, err
	}
	conn.SetReadLimit(32 << 20)

	sess := &cdpSession{cmd: cmd, conn: conn, userDir: userDir}
	_, _ = sess.call("Page.enable", nil)
	_, _ = sess.call("Runtime.enable", nil)
	_, err = sess.call("Emulation.setDeviceMetricsOverride", map[string]any{
		"width":             width,
		"height":            height,
		"deviceScaleFactor": 1,
		"mobile":            false,
	})
	if err != nil {
		sess.Close()
		return nil, err
	}
	return sess, nil
}

func (s *cdpSession) Close() {
	if s.conn != nil {
		_ = s.conn.Close()
	}
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
		_, _ = s.cmd.Process.Wait()
	}
	if s.userDir != "" {
		_ = os.RemoveAll(s.userDir)
	}
}

func (s *cdpSession) call(method string, params any) (json.RawMessage, error) {
	s.nextID++
	id := s.nextID
	req := map[string]any{"id": id, "method": method}
	if params != nil {
		req["params"] = params
	}
	if err := s.conn.WriteJSON(req); err != nil {
		return nil, err
	}
	_ = s.conn.SetReadDeadline(time.Now().Add(20 * time.Second))
	for {
		var msg struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := s.conn.ReadJSON(&msg); err != nil {
			return nil, err
		}
		if msg.ID != id {
			continue
		}
		if msg.Error != nil {
			return nil, errors.New(msg.Error.Message)
		}
		return msg.Result, nil
	}
}

func (s *cdpSession) navigateFile(absPath string) error {
	fileURL := "file:///" + filepath.ToSlash(absPath)
	_, err := s.call("Page.navigate", map[string]any{"url": fileURL})
	if err != nil {
		return err
	}
	// Wait until document.readyState === 'complete'
	for range 40 {
		res, err := s.call("Runtime.evaluate", map[string]any{
			"expression":    "document.readyState",
			"returnByValue": true,
		})
		if err == nil && strings.Contains(string(res), "complete") {
			time.Sleep(120 * time.Millisecond)
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}

func (s *cdpSession) capture(format string, quality int) ([]byte, error) {
	params := map[string]any{"format": format}
	if format == "jpeg" {
		params["quality"] = quality
	}
	res, err := s.call("Page.captureScreenshot", params)
	if err != nil {
		return nil, err
	}
	var out struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(res, &out); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(out.Data)
}

// RenderHTMLToPNG captures a single crisp PNG (used for Mode 3 3:4 Apple/Xiaohongshu info cards).
func RenderHTMLToPNG(ctx context.Context, htmlPath, outPNG string, width, height int) error {
	absHTML, err := filepath.Abs(htmlPath)
	if err != nil {
		return err
	}
	sess, err := startCDP(ctx, width, height)
	if err != nil {
		return err
	}
	defer sess.Close()

	if err := sess.navigateFile(absHTML); err != nil {
		return err
	}
	pngBytes, err := sess.capture("png", 100)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outPNG), 0o755); err != nil {
		return err
	}
	return os.WriteFile(outPNG, pngBytes, 0o644)
}

// RenderAnimationVideo deterministically drives window.__setTime(t, duration) frame-by-frame in headless Chrome,
// pipes raw JPEG frames into FFmpeg, mixes voice/BGM, burns ASS subtitles, and outputs a smooth MP4.
func RenderAnimationVideo(ctx context.Context, req AnimationVideoRequest, onProgress func(pct float64, msg string)) error {
	if strings.TrimSpace(req.FFmpegPath) == "" {
		return errors.New("未找到 FFmpeg")
	}
	absHTML, err := filepath.Abs(req.HTMLPath)
	if err != nil {
		return err
	}
	fps := req.FPS
	if fps <= 0 {
		fps = 24
	}
	w, h := req.Width, req.Height
	if w <= 0 {
		w = 720
	}
	if h <= 0 {
		h = 1280
	}
	if err := os.MkdirAll(filepath.Dir(req.OutputPath), 0o755); err != nil {
		return err
	}

	sess, err := startCDP(ctx, w, h)
	if err != nil {
		return err
	}
	defer sess.Close()

	if err := sess.navigateFile(absHTML); err != nil {
		return err
	}

	// Build FFmpeg command reading MJPEG frames from stdin (pipe:0).
	args := []string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-f", "image2pipe", "-vcodec", "mjpeg", "-framerate", fmt.Sprintf("%d", fps), "-i", "pipe:0",
		"-i", req.VoicePath,
	}
	bgmIdx := -1
	if strings.TrimSpace(req.BGMPath) != "" {
		bgmIdx = 2
		args = append(args, "-stream_loop", "-1", "-i", req.BGMPath)
	}

	var filters []string
	vOut := "[vbase]"
	filters = append(filters, fmt.Sprintf("[0:v]scale=%d:%d,setsar=1,format=yuv420p[vbase]", w, h))
	if sub := strings.TrimSpace(req.SubtitleFile); sub != "" {
		filters = append(filters, fmt.Sprintf("[vbase]ass=%s[vout]", filepath.Base(sub)))
		vOut = "[vout]"
	}

	aOut := "[va]"
	if bgmIdx >= 0 {
		vol := req.BGMVolume
		if vol <= 0 || vol > 1 {
			vol = 0.28
		}
		fadeStart := max(0, req.DurationSec-2.0)
		filters = append(filters,
			"[1:a]dynaudnorm=f=150:g=15,asplit=2[va_mix][va_sc]",
			fmt.Sprintf("[%d:a]volume=%.2f,afade=t=out:st=%.2f:d=2.0[ba]", bgmIdx, vol, fadeStart),
			"[ba][va_sc]sidechaincompress=threshold=0.08:ratio=2.5:attack=60:release=350[bduck]",
			"[va_mix][bduck]amix=inputs=2:duration=first:dropout_transition=2:normalize=0,alimiter=limit=0.95[aout]",
		)
		aOut = "[aout]"
	} else {
		filters = append(filters, "[1:a]dynaudnorm=f=150:g=15[va]")
	}

	enc := strings.TrimSpace(req.Encoder)
	if enc == "" || enc == "auto" {
		enc = "libx264"
	}

	args = append(args,
		"-filter_complex", strings.Join(filters, ";"),
		"-map", vOut,
		"-map", aOut,
		"-t", fmt.Sprintf("%.3f", req.DurationSec),
		"-c:v", enc,
	)
	if enc == "libx264" {
		args = append(args, "-preset", "veryfast", "-crf", "22")
	}
	args = append(args,
		"-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "192k",
		"-movflags", "+faststart",
		req.OutputPath,
	)

	ffCmd := exec.CommandContext(ctx, req.FFmpegPath, args...)
	if req.WorkDir != "" {
		ffCmd.Dir = req.WorkDir
	}
	hideWindow(ffCmd)
	stdin, err := ffCmd.StdinPipe()
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	ffCmd.Stderr = &stderr
	if err := ffCmd.Start(); err != nil {
		return err
	}

	totalFrames := max(1, int(req.DurationSec*float64(fps)+0.5))
	for frame := 0; frame < totalFrames; frame++ {
		if ctx.Err() != nil {
			_ = stdin.Close()
			_ = ffCmd.Wait()
			return ctx.Err()
		}
		t := float64(frame) / float64(fps)
		expr := fmt.Sprintf("if (typeof window.__setTime === 'function') { window.__setTime(%.4f, %.4f); }", t, req.DurationSec)
		_, _ = sess.call("Runtime.evaluate", map[string]any{"expression": expr})

		jpg, err := sess.capture("jpeg", 88)
		if err != nil {
			_ = stdin.Close()
			_ = ffCmd.Wait()
			return fmt.Errorf("截帧 #%d 失败: %w", frame, err)
		}
		if _, err := stdin.Write(jpg); err != nil {
			_ = stdin.Close()
			_ = ffCmd.Wait()
			return fmt.Errorf("写入帧流失败: %w", err)
		}
		if onProgress != nil && (frame%6 == 0 || frame == totalFrames-1) {
			pct := float64(frame+1) / float64(totalFrames)
			onProgress(pct, fmt.Sprintf("网页动画逐帧渲染 %d/%d (%dfps)", frame+1, totalFrames, fps))
		}
	}

	_ = stdin.Close()
	if err := ffCmd.Wait(); err != nil {
		return fmt.Errorf("网页动画封装 MP4 失败: %w %s", err, strings.TrimSpace(stderr.String()))
	}

	if strings.TrimSpace(req.ThumbPath) != "" {
		_ = os.MkdirAll(filepath.Dir(req.ThumbPath), 0o755)
		tCmd := exec.CommandContext(ctx, req.FFmpegPath,
			"-y", "-hide_banner", "-loglevel", "error",
			"-ss", fmt.Sprintf("%.2f", max(0.2, req.DurationSec*0.2)),
			"-i", req.OutputPath,
			"-vframes", "1", "-q:v", "2",
			req.ThumbPath,
		)
		hideWindow(tCmd)
		_ = tCmd.Run()
	}
	return nil
}
