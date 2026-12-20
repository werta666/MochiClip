package publisher

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-rod/rod/lib/proto"
)

func TestPlatformRegistry_All15PlatformsAndAliases(t *testing.T) {
	plats := SupportedPlatforms()
	if len(plats) != 15 {
		t.Fatalf("expected 15 platforms, got %d", len(plats))
	}
	seen := make(map[string]bool)
	for _, p := range plats {
		if p.ID == "" || p.Name == "" || p.LoginURL == "" || p.CheckURL == "" {
			t.Fatalf("incomplete platform spec: %+v", p)
		}
		if seen[p.ID] {
			t.Fatalf("duplicate platform id: %s", p.ID)
		}
		seen[p.ID] = true
		if !p.SupportsVideo && !p.SupportsImages {
			t.Fatalf("platform %s must support video or images", p.ID)
		}
	}

	aliases := map[string]string{
		"xhs": "xiaohongshu",
		"ks":  "kuaishou",
		"tk":  "tiktok",
		"wx":  "tencent",
		"bili": "bilibili",
		"bjh": "baijiahao",
		"yt":  "youtube",
	}
	for alias, want := range aliases {
		if got := NormalizePlatform(alias); got != want {
			t.Fatalf("NormalizePlatform(%q) = %q, want %q", alias, got, want)
		}
	}
}

func TestNativeRod_RealOnlineCheckAuthAndStealthSmoke(t *testing.T) {
	tmp := t.TempDir()
	pub := NewNativeRodPublisher(tmp, "", true, "")
	st := pub.CheckSetup(context.Background())
	if !st.Ready {
		t.Skipf("no browser available: %s", st.Message)
	}
	t.Logf("CheckSetup OK: %s (%s)", st.Message, st.BrowserPath)

	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "sessionid", Value: "valid_token_999", Path: "/"})
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html><body>
			<div class="Nav_avatar">User</div>
			<input id="f" type="file" />
			<div id="out"></div>
			<script>
				document.getElementById('f').addEventListener('change', (e) => {
					document.getElementById('out').textContent = e.target.files[0]?.name || '';
				});
			</script>
		</body></html>`))
	})
	mux.HandleFunc("/expired", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login", http.StatusFound)
	})
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html><body><div>请扫码登录</div></body></html>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// 1. Stealth + file input smoke test
	browser, cleanup, err := pub.launchBrowser(ctx, pub.profileDir("acc-smoke"), true)
	if err != nil {
		t.Fatalf("launchBrowser failed (Leakless=false): %v", err)
	}
	page, err := newStealthPage(browser)
	if err != nil {
		cleanup()
		t.Fatalf("newStealthPage failed: %v", err)
	}
	if err := page.Navigate(srv.URL + "/ok"); err != nil {
		cleanup()
		t.Fatalf("Navigate failed: %v", err)
	}
	_ = page.WaitLoad()

	wd, err := page.Eval(`() => navigator.webdriver`)
	if err != nil || wd.Value.Bool() {
		cleanup()
		t.Fatalf("expected navigator.webdriver to be falsy under stealth, got err=%v val=%v", err, wd)
	}

	sample := filepath.Join(tmp, "demo.txt")
	_ = os.WriteFile(sample, []byte("hello"), 0o644)
	if err := setFileInput(ctx, page, []string{`input[type="file"]`}, []string{sample}, 5*time.Second); err != nil {
		cleanup()
		t.Fatalf("setFileInput failed: %v", err)
	}
	outText, _ := page.MustElement(`#out`).Text()
	if outText != "demo.txt" {
		cleanup()
		t.Fatalf("expected demo.txt, got %q", outText)
	}
	cleanup()

	// 2. Real online CheckAuth: valid dashboard -> returns true & writes refreshed cookies
	cookieFile := filepath.Join(tmp, "cookies", "weibo_acc-ok.json")
	_ = os.MkdirAll(filepath.Dir(cookieFile), 0o755)
	_ = os.WriteFile(cookieFile, []byte(`[{"name":"seed","value":"1","domain":"127.0.0.1","path":"/"}]`), 0o600)

	pub.mu.Lock()
	pub.checkURLOverride["weibo"] = srv.URL + "/ok"
	pub.mu.Unlock()

	ok, msg, err := pub.CheckAuth(ctx, "acc-ok", "weibo", cookieFile)
	if err != nil || !ok {
		t.Fatalf("expected online CheckAuth ok=true, got ok=%v msg=%q err=%v", ok, msg, err)
	}
	raw, _ := os.ReadFile(cookieFile)
	var saved []*proto.NetworkCookie
	if err := json.Unmarshal(raw, &saved); err != nil || len(saved) == 0 {
		t.Fatalf("expected refreshed cookies saved to disk, got len=%d err=%v", len(saved), err)
	}
	t.Logf("PASS CheckAuth online valid: %s (cookies=%d)", msg, len(saved))

	// 3. Real online CheckAuth: redirected to /login -> returns false
	pub.mu.Lock()
	pub.checkURLOverride["weibo"] = srv.URL + "/expired"
	pub.mu.Unlock()

	ok, msg, err = pub.CheckAuth(ctx, "acc-ok", "weibo", cookieFile)
	if err != nil || ok {
		t.Fatalf("expected online CheckAuth ok=false on /login redirect, got ok=%v msg=%q err=%v", ok, msg, err)
	}
	t.Logf("PASS CheckAuth online expired: %s", msg)
}

func TestBrowserCandidatesAndLaunchFallback(t *testing.T) {
	tmp := t.TempDir()
	broken := filepath.Join(tmp, "broken-chrome.exe")
	if err := os.WriteFile(broken, []byte("not-a-valid-pe-binary"), 0o755); err != nil {
		t.Fatalf("write fake browser: %v", err)
	}
	pub := NewNativeRodPublisher(tmp, broken, true, "")
	cands := pub.browserCandidates()
	if len(cands) < 2 {
		t.Skipf("need at least 1 real system browser alongside broken stub, got %v", cands)
	}
	if cands[0] != broken {
		t.Fatalf("expected custom path first, got %v", cands)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, cleanup, err := pub.launchBrowser(ctx, pub.profileDir("fallback-test"), true)
	if err != nil {
		t.Fatalf("expected launchBrowser to fall back past broken stub, got err: %v", err)
	}
	cleanup()
}
