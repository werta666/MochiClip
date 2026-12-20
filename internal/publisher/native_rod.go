package publisher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/go-rod/stealth"

	"mochiclip/internal/webrender"
)

// NativeRodPublisher drives local Chrome/Edge directly via go-rod + stealth
// with isolated persistent UserDataDir profiles per account (zero Python dependency).
type NativeRodPublisher struct {
	DataDir     string
	BrowserPath string
	Headless    bool
	ProxyURL    string

	mu                 sync.Mutex
	profileLocks       map[string]*sync.Mutex
	checkURLOverride   map[string]string
	analyticsOverrides map[string][3]string
}

func NewNativeRodPublisher(dataDir, browserPath string, headless bool, proxyURL string) *NativeRodPublisher {
	return &NativeRodPublisher{
		DataDir:            dataDir,
		BrowserPath:        strings.TrimSpace(browserPath),
		Headless:           headless,
		ProxyURL:           strings.TrimSpace(proxyURL),
		profileLocks:       make(map[string]*sync.Mutex),
		checkURLOverride:   make(map[string]string),
		analyticsOverrides: make(map[string][3]string),
	}
}

func (n *NativeRodPublisher) UpdateConfig(browserPath string, headless bool, proxyURL string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.BrowserPath = strings.TrimSpace(browserPath)
	n.Headless = headless
	n.ProxyURL = strings.TrimSpace(proxyURL)
}

func (n *NativeRodPublisher) Name() string { return "native_rod" }

func (n *NativeRodPublisher) browserCandidates() []string {
	seen := make(map[string]bool)
	var out []string
	add := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		if info, err := os.Stat(p); err != nil || info.IsDir() {
			return
		}
		key := strings.ToLower(filepath.Clean(p))
		if !seen[key] {
			seen[key] = true
			out = append(out, p)
		}
	}
	add(n.BrowserPath)
	for _, c := range webrender.BrowserCandidates() {
		add(c)
	}
	return out
}

func (n *NativeRodPublisher) resolveBrowser() string {
	cands := n.browserCandidates()
	if len(cands) > 0 {
		return cands[0]
	}
	return ""
}

func (n *NativeRodPublisher) profileDir(accountID string) string {
	safe := strings.TrimSpace(accountID)
	if safe == "" {
		safe = "default"
	}
	return filepath.Join(n.DataDir, "profiles", safe)
}

func (n *NativeRodPublisher) lockProfile(accountID string) func() {
	n.mu.Lock()
	m, ok := n.profileLocks[accountID]
	if !ok {
		m = &sync.Mutex{}
		n.profileLocks[accountID] = m
	}
	n.mu.Unlock()
	m.Lock()
	return m.Unlock
}

func (n *NativeRodPublisher) CheckSetup(_ context.Context) SetupStatus {
	bin := n.resolveBrowser()
	if bin == "" {
		return SetupStatus{
			Ready:   false,
			Backend: n.Name(),
			Message: "未检测到 Chrome 或 Edge 浏览器，请在偏好设置指定浏览器路径",
		}
	}
	return SetupStatus{
		Ready:       true,
		Backend:     n.Name(),
		BrowserPath: bin,
		Message:     fmt.Sprintf("原生浏览器自动化已就绪（%s · 零 Python 依赖 · 独立账号隔离）", filepath.Base(bin)),
	}
}

func (n *NativeRodPublisher) launchBrowser(ctx context.Context, profileDir string, headless bool) (*rod.Browser, func(), error) {
	cands := n.browserCandidates()
	if len(cands) == 0 {
		return nil, nil, errors.New("未找到 Chrome 或 Edge 浏览器")
	}
	if err := os.MkdirAll(profileDir, 0o755); err != nil {
		return nil, nil, err
	}

	var lastErr error
	for _, bin := range cands {
		// IMPORTANT: Leakless(false) avoids Windows Defender false-positive blocks on leakless.exe.
		l := launcher.New().
			Bin(bin).
			UserDataDir(profileDir).
			Headless(headless).
			Leakless(false).
			Set("disable-blink-features", "AutomationControlled").
			Set("no-first-run").
			Set("no-default-browser-check").
			Set("window-size", "1180,820")

		if !headless {
			l = l.Delete("enable-automation")
		}
		if p := strings.TrimSpace(n.ProxyURL); p != "" {
			l = l.Proxy(p)
		}

		controlURL, err := l.Context(ctx).Launch()
		if err != nil {
			// Automatically fall back to next browser candidate (e.g. broken Chrome SxS -> healthy Edge/Chrome).
			lastErr = fmt.Errorf("%s: %w", bin, err)
			continue
		}

		browser := rod.New().ControlURL(controlURL).Context(ctx)
		if err := browser.Connect(); err != nil {
			l.Kill()
			lastErr = fmt.Errorf("%s CDP: %w", bin, err)
			continue
		}

		cleanup := func() {
			_ = browser.Close()
			l.Kill()
		}
		return browser, cleanup, nil
	}
	return nil, nil, fmt.Errorf("启动浏览器失败（已尝试 %d 个候选）: %w", len(cands), lastErr)
}

func newStealthPage(browser *rod.Browser) (*rod.Page, error) {
	return stealth.Page(browser)
}

func saveCookies(page *rod.Page, cookiePath string) error {
	if strings.TrimSpace(cookiePath) == "" {
		return nil
	}
	res, err := proto.NetworkGetAllCookies{}.Call(page)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(cookiePath), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(res.Cookies, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(cookiePath, b, 0o600)
}

func loadCookies(page *rod.Page, cookiePath string) error {
	if strings.TrimSpace(cookiePath) == "" {
		return nil
	}
	raw, err := os.ReadFile(cookiePath)
	if err != nil || len(raw) < 4 {
		return nil
	}
	var cookies []*proto.NetworkCookie
	if err := json.Unmarshal(raw, &cookies); err != nil {
		return nil
	}
	params := make([]*proto.NetworkCookieParam, 0, len(cookies))
	for _, c := range cookies {
		params = append(params, &proto.NetworkCookieParam{
			Name:     c.Name,
			Value:    c.Value,
			Domain:   c.Domain,
			Path:     c.Path,
			Secure:   c.Secure,
			HTTPOnly: c.HTTPOnly,
			SameSite: c.SameSite,
			Expires:  c.Expires,
		})
	}
	if len(params) == 0 {
		return nil
	}
	return proto.NetworkSetCookies{Cookies: params}.Call(page)
}

func captureScreenshot(page *rod.Page, outPath string) {
	if strings.TrimSpace(outPath) == "" || page == nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(outPath), 0o755)
	if data, err := page.Screenshot(true, nil); err == nil {
		_ = os.WriteFile(outPath, data, 0o644)
	}
}

func cookieMap(page *rod.Page) map[string]string {
	m := make(map[string]string)
	res, err := proto.NetworkGetAllCookies{}.Call(page)
	if err != nil {
		return m
	}
	for _, c := range res.Cookies {
		if c.Value != "" {
			m[c.Name] = c.Value
		}
	}
	return m
}

func normalizePlatform(p string) string {
	return NormalizePlatform(p)
}

// Login launches a visible Chrome window isolated to accountID, opens the platform creator login page,
// polls until login succeeds (or user closes the window / 5m timeout), and persists both profile & cookie JSON.
func (n *NativeRodPublisher) Login(ctx context.Context, accountID, platform, cookiePath string, onLog func(string)) error {
	logf := func(msg string) {
		if onLog != nil {
			onLog(msg)
		}
	}
	unlock := n.lockProfile(accountID)
	defer unlock()

	spec, _ := GetPlatform(platform)
	pDir := n.profileDir(accountID)

	logf(fmt.Sprintf("正在启动本机浏览器，打开 %s 登录页…", spec.Name))
	browser, cleanup, err := n.launchBrowser(ctx, pDir, false)
	if err != nil {
		logf("启动失败：" + err.Error())
		return err
	}
	defer cleanup()

	page, err := newStealthPage(browser)
	if err != nil {
		return err
	}
	_ = loadCookies(page, cookiePath)
	if err := page.Navigate(spec.LoginURL); err != nil {
		logf("页面加载失败：" + err.Error())
		return fmt.Errorf("打开 %s 失败: %w", spec.Name, err)
	}
	_ = page.WaitLoad()

	logf(fmt.Sprintf("请在弹出的浏览器窗口中登录 %s（最长等待 5 分钟）…", spec.Name))
	// Give SPA redirects / login modals a short grace period before polling auth state.
	time.Sleep(3 * time.Second)

	deadline := time.Now().Add(5 * time.Minute)
	ticker := time.NewTicker(1500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if time.Now().After(deadline) {
				return errors.New("等待扫码登录超时（5 分钟）")
			}
			if _, err := page.Info(); err != nil {
				return errors.New("浏览器窗口已关闭，扫码登录未完成")
			}
			if isPageLoggedIn(page, spec) {
				logf("检测到登录成功！正在同步账号凭证…")
				time.Sleep(2500 * time.Millisecond)
				if err := saveCookies(page, cookiePath); err != nil {
					logf("保存 Cookie 备份失败（Profile 已持久化）：" + err.Error())
				} else {
					logf(fmt.Sprintf("%s 登录成功！已保存独立 Profile 与 Cookie 凭证", spec.Name))
				}
				return nil
			}
		}
	}
}

// CheckAuth performs a real headless browser check against the platform creator page using the
// account's persistent Profile and cookie JSON backup. Refreshes cookies on disk when valid.
func (n *NativeRodPublisher) CheckAuth(ctx context.Context, accountID, platform, cookiePath string) (bool, string, error) {
	spec, _ := GetPlatform(platform)
	pDir := n.profileDir(accountID)

	cookieExists := false
	if strings.TrimSpace(cookiePath) != "" {
		if info, err := os.Stat(cookiePath); err == nil && info.Size() >= 4 {
			cookieExists = true
		}
	}
	profileExists := false
	if info, err := os.Stat(pDir); err == nil && info.IsDir() {
		profileExists = true
	}
	if !cookieExists && !profileExists {
		return false, "未找到登录凭证，请点击扫码登录", nil
	}

	unlock := n.lockProfile(accountID)
	defer unlock()

	checkURL := spec.CheckURL
	n.mu.Lock()
	if ov := n.checkURLOverride[spec.ID]; ov != "" {
		checkURL = ov
	}
	n.mu.Unlock()

	checkCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	browser, cleanup, err := n.launchBrowser(checkCtx, pDir, true)
	if err != nil {
		return false, "无法启动浏览器进行凭证核验: " + err.Error(), err
	}
	defer cleanup()

	page, err := newStealthPage(browser)
	if err != nil {
		return false, "创建校验页面失败: " + err.Error(), err
	}
	_ = loadCookies(page, cookiePath)
	if err := page.Navigate(checkURL); err != nil {
		return false, fmt.Sprintf("%s 核验页访问失败: %s", spec.Name, err.Error()), nil
	}
	_ = page.WaitLoad()
	// Allow client-side SPA routers / login modals to settle before checking auth state.
	time.Sleep(2500 * time.Millisecond)

	if isPageLoggedIn(page, spec) {
		_ = saveCookies(page, cookiePath)
		return true, fmt.Sprintf("%s 在线核验通过（登录态有效，凭证已同步）", spec.Name), nil
	}
	return false, fmt.Sprintf("%s 登录态已失效或被跳转登录页，请点击重新扫码", spec.Name), nil
}

// Publish dispatches to the native automation flow for any registered platform.
func (n *NativeRodPublisher) Publish(ctx context.Context, req PublishRequest, onLog func(string)) error {
	logf := func(msg string) {
		if onLog != nil {
			onLog(msg)
		}
	}
	unlock := n.lockProfile(req.AccountID)
	defer unlock()

	spec, _ := GetPlatform(req.Platform)
	pDir := n.profileDir(req.AccountID)

	browser, cleanup, err := n.launchBrowser(ctx, pDir, n.Headless)
	if err != nil {
		return err
	}
	defer cleanup()

	page, err := newStealthPage(browser)
	if err != nil {
		return err
	}
	_ = loadCookies(page, req.CookiePath)

	var pubErr error
	switch spec.ID {
	case "douyin":
		pubErr = publishDouyin(ctx, page, req, logf)
	case "xiaohongshu":
		pubErr = publishXiaohongshu(ctx, page, req, logf)
	case "tencent":
		pubErr = publishTencent(ctx, page, req, logf)
	case "kuaishou":
		pubErr = publishKuaishou(ctx, page, req, logf)
	case "bilibili":
		pubErr = publishBilibili(ctx, page, req, logf)
	case "baijiahao":
		pubErr = publishBaijiahao(ctx, page, req, logf)
	case "zhihu":
		pubErr = publishZhihu(ctx, page, req, logf)
	case "weibo":
		pubErr = publishWeibo(ctx, page, req, logf)
	case "dayu":
		pubErr = publishDayu(ctx, page, req, logf)
	case "alipay":
		pubErr = publishAlipay(ctx, page, req, logf)
	case "hupu":
		pubErr = publishHupu(ctx, page, req, logf)
	case "wechat":
		pubErr = publishWechatMP(ctx, page, req, logf)
	case "xueqiu":
		pubErr = publishXueqiu(ctx, page, req, logf)
	case "tiktok":
		pubErr = publishTikTok(ctx, page, req, logf)
	case "youtube":
		pubErr = publishYouTube(ctx, page, req, logf)
	default:
		pubErr = fmt.Errorf("暂不支持的平台: %s", spec.ID)
	}
	if pubErr != nil {
		captureScreenshot(page, req.ScreenshotPath)
		return pubErr
	}
	_ = saveCookies(page, req.CookiePath)
	return nil
}

func humanSleep(minMS, maxMS int) {
	if maxMS <= minMS {
		time.Sleep(time.Duration(minMS) * time.Millisecond)
		return
	}
	time.Sleep(time.Duration(minMS+rand.Intn(maxMS-minMS)) * time.Millisecond)
}

func pressEnter(page *rod.Page) {
	_ = page.Keyboard.Press(input.Enter)
}

func truncateRunes(s string, maxLen int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= maxLen {
		return string(r)
	}
	return string(r[:maxLen])
}
