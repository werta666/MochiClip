package publisher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod/lib/proto"
)

const (
	douyinUA       = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	douyinMobileUA = "Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1"
)

// DouyinDownloadRequest configures a Douyin/Douhot video download.
type DouyinDownloadRequest struct {
	TargetURL  string
	CookiePath string
	DestDir    string
	TitleHint  string
	AccountID  string
	OnLog      func(string)
}

// DouyinDownloadResult summarizes a completed video download.
type DouyinDownloadResult struct {
	FilePath    string `json:"filePath"`
	FileName    string `json:"fileName"`
	SourceURL   string `json:"sourceURL"`
	ResolvedURL string `json:"resolvedURL"`
	SizeBytes   int64  `json:"sizeBytes"`
	AwemeID     string `json:"awemeID"`
}

var (
	firstHTTPURLRe = regexp.MustCompile(`https?://[^\s"'<>]+`)
	awemePathIDRe  = regexp.MustCompile(`/(?:video|note)/(\d{8,24})`)
	awemeQueryIDRe = regexp.MustCompile(`(?:modal_id|aweme_id|item_id|video_id|vid)=(\d{8,24})`)
	routerDataRe   = regexp.MustCompile(`window\._ROUTER_DATA\s*=\s*(\{.+?\})\s*;?\s*</script>`)
	invalidFileRe  = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]+`)
	multiSpaceRe   = regexp.MustCompile(`[\s_]+`)
)

// ExtractURLFromText extracts the first http/https URL from a share snippet or raw link.
func ExtractURLFromText(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	m := firstHTTPURLRe.FindString(s)
	if m == "" {
		return s
	}
	return strings.TrimRight(m, ".,;，。；)）]】")
}

// StripDouyinWatermark converts Douyin watermarked playback URLs (/playwm/) to non-watermark (/play/).
func StripDouyinWatermark(videoURL string) string {
	u := strings.TrimSpace(videoURL)
	if u == "" {
		return ""
	}
	if strings.Contains(u, "/playwm/") {
		u = strings.Replace(u, "/playwm/", "/play/", 1)
	} else if strings.Contains(u, "playwm") {
		u = strings.Replace(u, "playwm", "play", 1)
	}
	return u
}

// IsDirectVideoURL reports whether raw points directly to a playable/downloadable video stream.
func IsDirectVideoURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	lowerPath := strings.ToLower(u.Path)
	for _, ext := range []string{".mp4", ".mov", ".webm", ".m4v"} {
		if strings.HasSuffix(lowerPath, ext) {
			return true
		}
	}
	lowerFull := strings.ToLower(raw)
	for _, marker := range []string{
		"/aweme/v1/play",
		"/aweme/v1/playwm",
		"mime_type=video_mp4",
		"douyinvod.com",
		"bytevod.com",
		"zjcdn.com/video",
		"ixigua.com/video",
	} {
		if strings.Contains(lowerFull, marker) {
			return true
		}
	}
	return false
}

// ExtractAwemeID extracts a numeric Douyin aweme/video ID from a URL when present.
func ExtractAwemeID(raw string) string {
	if m := awemePathIDRe.FindStringSubmatch(raw); len(m) == 2 {
		return m[1]
	}
	if m := awemeQueryIDRe.FindStringSubmatch(raw); len(m) == 2 {
		return m[1]
	}
	return ""
}

// SafeDouyinFilename creates a Windows/POSIX-safe `<slug>_<id>.mp4` filename.
func SafeDouyinFilename(title, awemeID string) string {
	slug := strings.TrimSpace(title)
	if idx := strings.Index(slug, "#"); idx > 0 {
		slug = strings.TrimSpace(slug[:idx])
	}
	slug = invalidFileRe.ReplaceAllString(slug, "_")
	slug = multiSpaceRe.ReplaceAllString(slug, "_")
	slug = strings.Trim(slug, "._- ")
	runes := []rune(slug)
	if len(runes) > 36 {
		slug = strings.Trim(string(runes[:36]), "._- ")
	}
	if slug == "" {
		slug = "douyin"
	}
	id := strings.TrimSpace(awemeID)
	if id != "" {
		id = invalidFileRe.ReplaceAllString(id, "")
	}
	if id == "" {
		id = time.Now().Format("20060102_150405")
	}
	return fmt.Sprintf("%s_%s.mp4", slug, id)
}

// ExtractPlayURLFromAwemeJSON inspects a Douyin aweme detail/list JSON payload and returns
// the best playback URL (preferring watermark-free URLs), title, and aweme ID.
func ExtractPlayURLFromAwemeJSON(raw []byte) (playURL, title, awemeID string) {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return "", "", ""
	}
	var item map[string]any
	if det, ok := root["aweme_detail"].(map[string]any); ok {
		item = det
	} else if list, ok := root["aweme_list"].([]any); ok && len(list) > 0 {
		if first, ok := list[0].(map[string]any); ok {
			item = first
		}
	} else if data, ok := root["data"].(map[string]any); ok {
		if det, ok := data["aweme_detail"].(map[string]any); ok {
			item = det
		} else if list, ok := data["aweme_list"].([]any); ok && len(list) > 0 {
			if first, ok := list[0].(map[string]any); ok {
				item = first
			}
		} else if _, hasVid := data["video"]; hasVid {
			item = data
		}
	} else if _, hasVid := root["video"]; hasVid {
		item = root
	}
	if item == nil {
		return "", "", ""
	}
	awemeID = firstStr(item, "aweme_id", "id")
	title = firstStr(item, "desc", "item_title", "caption")

	vid, ok := item["video"].(map[string]any)
	if !ok {
		return "", title, awemeID
	}
	for _, field := range []string{"play_addr", "play_addr_h264", "play_addr_265", "download_addr"} {
		if u := pickURLList(vid[field]); u != "" {
			return StripDouyinWatermark(u), title, awemeID
		}
	}
	return "", title, awemeID
}

// ParseSharePageHTML extracts watermark-free play URL, title, and aweme ID from iesdouyin mobile share page HTML.
func ParseSharePageHTML(html string) (playURL, title, awemeID string) {
	m := routerDataRe.FindStringSubmatch(html)
	if len(m) < 2 {
		return "", "", ""
	}
	var root map[string]any
	if err := json.Unmarshal([]byte(m[1]), &root); err != nil {
		return "", "", ""
	}
	loader, _ := root["loaderData"].(map[string]any)
	for _, v := range loader {
		vm, ok := v.(map[string]any)
		if !ok {
			continue
		}
		infoRes, _ := vm["videoInfoRes"].(map[string]any)
		if infoRes == nil {
			continue
		}
		items, _ := infoRes["item_list"].([]any)
		if len(items) == 0 {
			continue
		}
		b, err := json.Marshal(map[string]any{"aweme_list": items})
		if err != nil {
			continue
		}
		u, t, id := ExtractPlayURLFromAwemeJSON(b)
		if u != "" {
			return u, t, id
		}
	}
	return "", "", ""
}

// ResolveShortDouyinLink follows redirects on short links (e.g. v.douyin.com) using a mobile UA.
func ResolveShortDouyinLink(ctx context.Context, rawURL string) string {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return rawURL
	}
	req.Header.Set("User-Agent", douyinMobileUA)
	resp, err := client.Do(req)
	if err != nil {
		return rawURL
	}
	_ = resp.Body.Close()
	if resp.Request != nil && resp.Request.URL != nil {
		return resp.Request.URL.String()
	}
	return rawURL
}

// ResolveViaSharePage fetches https://www.iesdouyin.com/share/video/<awemeID>/ without login
// and extracts a fresh watermark-free playback URL.
func ResolveViaSharePage(ctx context.Context, awemeID string) (playURL, title string, err error) {
	id := strings.TrimSpace(awemeID)
	if id == "" {
		return "", "", errors.New("缺少视频 ID")
	}
	shareURL := "https://www.iesdouyin.com/share/video/" + id + "/"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, shareURL, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", douyinMobileUA)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("分享页解析 HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", "", err
	}
	u, t, _ := ParseSharePageHTML(string(body))
	if u == "" {
		return "", t, errors.New("分享页未解析到有效无水印播放地址")
	}
	return u, t, nil
}

func pickURLList(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}
	list, ok := m["url_list"].([]any)
	if !ok {
		return ""
	}
	fallback := ""
	for _, elem := range list {
		s, ok := elem.(string)
		if !ok {
			continue
		}
		s = strings.TrimSpace(s)
		if s == "" || !strings.HasPrefix(s, "http") {
			continue
		}
		if fallback == "" {
			fallback = s
		}
		if !strings.Contains(s, "/playwm/") {
			return s
		}
	}
	return fallback
}

// DownloadDirectVideo streams a direct video URL to destPath with smart Douyin/Douhot header fallbacks
// (retries different Referer/Origin/Cookie combinations on HTTP 403/401) and atomic rename.
func DownloadDirectVideo(ctx context.Context, videoURL, destPath, cookieHeader string) (int64, error) {
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return 0, err
	}
	type headerProfile struct {
		referer string
		origin  string
		cookie  string
	}
	c := strings.TrimSpace(cookieHeader)
	profiles := []headerProfile{
		{referer: "https://www.douyin.com/", origin: "https://www.douyin.com", cookie: c},
		{referer: "https://douhot.douyin.com/", origin: "https://douhot.douyin.com", cookie: c},
		{referer: "https://www.iesdouyin.com/", origin: "", cookie: ""},
		{referer: "", origin: "", cookie: ""},
	}
	client := &http.Client{Timeout: 4 * time.Minute}
	var lastErr error
	for _, prof := range profiles {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, videoURL, nil)
		if err != nil {
			return 0, err
		}
		req.Header.Set("User-Agent", douyinUA)
		req.Header.Set("Accept", "*/*")
		req.Header.Set("Accept-Encoding", "identity")
		req.Header.Set("Sec-Fetch-Dest", "video")
		req.Header.Set("Sec-Fetch-Mode", "no-cors")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		if prof.referer != "" {
			req.Header.Set("Referer", prof.referer)
		}
		if prof.origin != "" {
			req.Header.Set("Origin", prof.origin)
		}
		if prof.cookie != "" {
			req.Header.Set("Cookie", prof.cookie)
		}

		resp, err := client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("下载视频失败: %w", err)
			continue
		}
		if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized {
			_ = resp.Body.Close()
			lastErr = fmt.Errorf("下载视频 HTTP %d", resp.StatusCode)
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			_ = resp.Body.Close()
			return 0, fmt.Errorf("下载视频 HTTP %d", resp.StatusCode)
		}
		ct := strings.ToLower(resp.Header.Get("Content-Type"))
		if strings.Contains(ct, "text/html") || strings.Contains(ct, "application/json") {
			_ = resp.Body.Close()
			lastErr = fmt.Errorf("视频链接返回非媒体内容 (%s)", ct)
			continue
		}

		partPath := destPath + ".part"
		f, err := os.Create(partPath)
		if err != nil {
			_ = resp.Body.Close()
			return 0, err
		}
		n, copyErr := io.Copy(f, resp.Body)
		_ = resp.Body.Close()
		closeErr := f.Close()
		if copyErr != nil || closeErr != nil {
			_ = os.Remove(partPath)
			if copyErr != nil {
				return 0, fmt.Errorf("写入视频流失败: %w", copyErr)
			}
			return 0, closeErr
		}
		if n == 0 {
			_ = os.Remove(partPath)
			return 0, errors.New("下载视频文件为空")
		}
		if err := os.Rename(partPath, destPath); err != nil {
			_ = os.Remove(partPath)
			return 0, err
		}
		return n, nil
	}
	if lastErr != nil {
		return 0, lastErr
	}
	return 0, errors.New("下载视频失败")
}

// DownloadDouyinVideo downloads a Douyin/Douhot video either directly (if targetURL is a video stream)
// or via headless Rod intercepting aweme detail JSON / play_addr / <video src>, preferring watermark-free URLs.
func (n *NativeRodPublisher) DownloadDouyinVideo(ctx context.Context, req DouyinDownloadRequest) (*DouyinDownloadResult, error) {
	logf := func(msg string) {
		if req.OnLog != nil {
			req.OnLog(msg)
		}
	}
	target := ExtractURLFromText(req.TargetURL)
	if target == "" {
		return nil, errors.New("视频链接不能为空")
	}
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		return nil, fmt.Errorf("无效的视频链接: %s", target)
	}
	destDir := strings.TrimSpace(req.DestDir)
	if destDir == "" {
		destDir = filepath.Join(n.DataDir, "ai_gallery", "douyin_hot")
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return nil, err
	}

	// Resolve short share links (v.douyin.com) first without launching a browser.
	if strings.Contains(strings.ToLower(target), "v.douyin.com") {
		logf("正在解析抖音短链接获取分享视频地址...")
		if resolved := ResolveShortDouyinLink(ctx, target); resolved != "" {
			target = resolved
		}
	}

	awemeID := ExtractAwemeID(target)
	cookieHeader := cookieFileHeader(req.CookiePath)
	isDirect := IsDirectVideoURL(target)

	// Fast path 1: direct video stream URL.
	if isDirect {
		cleanURL := StripDouyinWatermark(target)
		fileName := SafeDouyinFilename(req.TitleHint, awemeID)
		destPath := filepath.Join(destDir, fileName)
		logf("检测到直链视频，正在无水印下载...")
		size, err := DownloadDirectVideo(ctx, cleanURL, destPath, cookieHeader)
		resolved := cleanURL
		if err != nil && cleanURL != target {
			size, err = DownloadDirectVideo(ctx, target, destPath, cookieHeader)
			resolved = target
		}
		if err == nil {
			return &DouyinDownloadResult{
				FilePath:    destPath,
				FileName:    fileName,
				SourceURL:   target,
				ResolvedURL: resolved,
				SizeBytes:   size,
				AwemeID:     awemeID,
			}, nil
		}
		// Never navigate headless Chrome to an expiring signed CDN URL (causes ERR_HTTP_RESPONSE_CODE_FAILURE).
		if awemeID == "" {
			return nil, fmt.Errorf("直链已失效且缺少视频 ID（%v），请点击「获取当前广场」刷新后再下载，或直接粘贴抖音分享口令", err)
		}
		logf("直链已过期或被拦截，正在通过分享页解析无水印地址...")
		target = "https://www.douyin.com/video/" + awemeID
		isDirect = false
	}

	// Fast path 2: official mobile share page parser (iesdouyin.com/share/video/<id>/, no login needed).
	if awemeID != "" {
		logf("正在通过抖音分享页解析无水印视频...")
		if playURL, shareTitle, sErr := ResolveViaSharePage(ctx, awemeID); sErr == nil && playURL != "" {
			title := strings.TrimSpace(req.TitleHint)
			if title == "" {
				title = shareTitle
			}
			fileName := SafeDouyinFilename(title, awemeID)
			destPath := filepath.Join(destDir, fileName)
			logf("分享页解析成功，正在下载 " + fileName + "...")
			if size, dErr := DownloadDirectVideo(ctx, playURL, destPath, cookieHeader); dErr == nil {
				logf("下载完成")
				return &DouyinDownloadResult{
					FilePath:    destPath,
					FileName:    fileName,
					SourceURL:   target,
					ResolvedURL: playURL,
					SizeBytes:   size,
					AwemeID:     awemeID,
				}, nil
			}
		}
	}

	// Never launch Chrome navigation against a raw direct CDN URL.
	if isDirect {
		return nil, errors.New("无法下载过期视频直链，请刷新热点列表或粘贴抖音分享链接")
	}

	// Headless Rod resolution path reusing NativeRodPublisher browser setup.
	var pDir string
	if acc := strings.TrimSpace(req.AccountID); acc != "" {
		unlock := n.lockProfile(acc)
		defer unlock()
		pDir = n.profileDir(acc)
	} else {
		tmpProfile, err := os.MkdirTemp("", "mochiclip-dl-*")
		if err != nil {
			return nil, err
		}
		defer func() { _ = os.RemoveAll(tmpProfile) }()
		pDir = tmpProfile
	}

	runCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	logf("正在启动无头浏览器解析视频地址...")
	browser, cleanup, err := n.launchBrowser(runCtx, pDir, true)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	page, err := newStealthPage(browser)
	if err != nil {
		return nil, err
	}
	_ = loadCookies(page, req.CookiePath)
	_ = proto.NetworkEnable{}.Call(page)

	var (
		mu          sync.Mutex
		pending     = make(map[proto.NetworkRequestID]string)
		foundURL    string
		rawFallback string
		foundTitle  = strings.TrimSpace(req.TitleHint)
		foundID     = awemeID
	)
	stop := page.EachEvent(
		func(e *proto.NetworkResponseReceived) {
			if e == nil || e.Response == nil {
				return
			}
			u := e.Response.URL
			lu := strings.ToLower(u)
			if strings.Contains(lu, "/aweme/v1/play") || (strings.Contains(lu, "douyinvod.com") && strings.Contains(strings.ToLower(e.Response.MIMEType), "video")) {
				mu.Lock()
				if rawFallback == "" {
					rawFallback = u
				}
				if foundURL == "" {
					foundURL = StripDouyinWatermark(u)
				}
				mu.Unlock()
				return
			}
			if e.Response.Status >= 200 && e.Response.Status < 300 &&
				strings.Contains(strings.ToLower(e.Response.MIMEType), "json") &&
				(strings.Contains(lu, "aweme/detail") || strings.Contains(lu, "aweme/v1/web/aweme") || strings.Contains(lu, "iteminfo")) {
				mu.Lock()
				pending[e.RequestID] = u
				mu.Unlock()
			}
		},
		func(e *proto.NetworkLoadingFinished) {
			if e == nil {
				return
			}
			mu.Lock()
			_, ok := pending[e.RequestID]
			delete(pending, e.RequestID)
			mu.Unlock()
			if !ok {
				return
			}
			resp, err := proto.NetworkGetResponseBody{RequestID: e.RequestID}.Call(page)
			if err != nil || resp == nil || resp.Base64Encoded || len(resp.Body) == 0 {
				return
			}
			playURL, title, id := ExtractPlayURLFromAwemeJSON([]byte(resp.Body))
			if playURL != "" {
				mu.Lock()
				if foundURL == "" {
					foundURL = playURL
				}
				if foundTitle == "" && title != "" {
					foundTitle = title
				}
				if foundID == "" && id != "" {
					foundID = id
				}
				mu.Unlock()
			}
		},
	)
	go stop()

	if err := page.Navigate(target); err != nil {
		return nil, fmt.Errorf("打开视频页面失败: %w", err)
	}
	_ = page.WaitLoad()

	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		u := foundURL
		mu.Unlock()
		if u != "" {
			break
		}
		if res, evalErr := page.Eval(`() => {
			const v = document.querySelector('video');
			if (!v) return '';
			if (v.currentSrc && v.currentSrc.startsWith('http')) return v.currentSrc;
			if (v.src && v.src.startsWith('http')) return v.src;
			const s = v.querySelector('source');
			return (s && s.src && s.src.startsWith('http')) ? s.src : '';
		}`); evalErr == nil && res != nil {
			src := strings.TrimSpace(res.Value.Str())
			if src != "" {
				mu.Lock()
				rawFallback = src
				foundURL = StripDouyinWatermark(src)
				mu.Unlock()
				break
			}
		}
		time.Sleep(500 * time.Millisecond)
	}

	if foundID == "" {
		if info, infoErr := page.Info(); infoErr == nil && info != nil {
			foundID = ExtractAwemeID(info.URL)
		}
	}
	if hdr := pageCookieHeader(page); hdr != "" {
		cookieHeader = hdr
	}

	mu.Lock()
	resolved := foundURL
	fallback := rawFallback
	title := foundTitle
	id := foundID
	mu.Unlock()

	if resolved == "" && fallback == "" {
		return nil, errors.New("未能解析到视频流地址（可能触发验证或需要登录 Cookie）")
	}
	if resolved == "" {
		resolved = fallback
	}

	fileName := SafeDouyinFilename(title, id)
	destPath := filepath.Join(destDir, fileName)
	logf("正在下载视频到 " + fileName + "...")

	size, err := DownloadDirectVideo(ctx, resolved, destPath, cookieHeader)
	if err != nil && fallback != "" && fallback != resolved {
		size, err = DownloadDirectVideo(ctx, fallback, destPath, cookieHeader)
		resolved = fallback
	}
	if err != nil {
		return nil, err
	}
	logf("下载完成")
	return &DouyinDownloadResult{
		FilePath:    destPath,
		FileName:    fileName,
		SourceURL:   target,
		ResolvedURL: resolved,
		SizeBytes:   size,
		AwemeID:     id,
	}, nil
}

func cookieFileHeader(cookiePath string) string {
	if strings.TrimSpace(cookiePath) == "" {
		return ""
	}
	raw, err := os.ReadFile(cookiePath)
	if err != nil || len(raw) < 4 {
		return ""
	}
	var cookies []*proto.NetworkCookie
	if err := json.Unmarshal(raw, &cookies); err != nil {
		return ""
	}
	parts := make([]string, 0, len(cookies))
	for _, c := range cookies {
		if c.Name != "" && c.Value != "" && strings.Contains(strings.ToLower(c.Domain), "douyin") {
			parts = append(parts, c.Name+"="+c.Value)
		}
	}
	return strings.Join(parts, "; ")
}

func pageCookieHeader(page interface{ Cookies([]string) ([]*proto.NetworkCookie, error) }) string {
	res, err := page.Cookies(nil)
	if err != nil {
		return ""
	}
	parts := make([]string, 0, len(res))
	for _, c := range res {
		if c.Name != "" && c.Value != "" {
			parts = append(parts, c.Name+"="+c.Value)
		}
	}
	return strings.Join(parts, "; ")
}
