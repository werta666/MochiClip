package publisher

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod/lib/proto"
)

// CreatorVideoItem represents one video parsed from a Douyin creator profile.
type CreatorVideoItem struct {
	AwemeID      string  `json:"awemeID"`
	Title        string  `json:"title"`
	ShareURL     string  `json:"shareURL"`
	CoverURL     string  `json:"coverURL"`
	PlayURL      string  `json:"playURL"`
	LikeCount    int64   `json:"likeCount"`
	CommentCount int64   `json:"commentCount"`
	ShareCount   int64   `json:"shareCount"`
	DurationSec  float64 `json:"durationSec"`
	PublishedAt  int64   `json:"publishedAt"`
	AuthorName   string  `json:"authorName"`
}

// CreatorFetchRequest configures creator profile video list extraction.
type CreatorFetchRequest struct {
	ProfileURL string
	CookiePath string
	AccountID  string
	MaxItems   int
	OnLog      func(string)
}

// ParseCreatorPostListJSON parses Douyin /aweme/v1/web/aweme/post/ JSON responses
// into deduplicable CreatorVideoItem entries including real like counts.
func ParseCreatorPostListJSON(raw []byte) []CreatorVideoItem {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var root map[string]any
	if err := dec.Decode(&root); err != nil {
		return nil
	}
	arr, ok := root["aweme_list"].([]any)
	if !ok {
		return nil
	}
	out := make([]CreatorVideoItem, 0, len(arr))
	for _, elem := range arr {
		m, ok := elem.(map[string]any)
		if !ok {
			continue
		}
		awemeID := firstStr(m, "aweme_id", "id")
		if awemeID == "" {
			continue
		}
		title := firstStr(m, "desc", "item_title", "caption")
		authorName := ""
		if au, ok := m["author"].(map[string]any); ok {
			authorName = firstStr(au, "nickname", "unique_id")
		}
		var likes, comments, shares int64
		if st, ok := m["statistics"].(map[string]any); ok {
			likes = firstInt(st, "digg_count", "like_count")
			comments = firstInt(st, "comment_count")
			shares = firstInt(st, "share_count")
		}
		durSec := float64(firstInt(m, "duration")) / 1000.0
		coverURL := ""
		playURL := ""
		if vid, ok := m["video"].(map[string]any); ok {
			if durSec <= 0 {
				durSec = float64(firstInt(vid, "duration")) / 1000.0
			}
			coverURL = pickURLList(vid["cover"])
			if coverURL == "" {
				coverURL = pickURLList(vid["origin_cover"])
			}
			for _, field := range []string{"play_addr", "play_addr_h264", "download_addr"} {
				if u := pickURLList(vid[field]); u != "" {
					playURL = StripDouyinWatermark(u)
					break
				}
			}
		}
		pubAt := firstInt(m, "create_time")
		out = append(out, CreatorVideoItem{
			AwemeID:      awemeID,
			Title:        title,
			ShareURL:     "https://www.douyin.com/video/" + awemeID,
			CoverURL:     coverURL,
			PlayURL:      playURL,
			LikeCount:    likes,
			CommentCount: comments,
			ShareCount:   shares,
			DurationSec:  durSec,
			PublishedAt:  pubAt,
			AuthorName:   authorName,
		})
	}
	return out
}

// FetchCreatorVideos opens a Douyin creator profile in headless Rod reusing the logged-in
// account cookies/profile, scrolls to load posts, and intercepts /aweme/v1/web/aweme/post/.
func (n *NativeRodPublisher) FetchCreatorVideos(ctx context.Context, req CreatorFetchRequest) ([]CreatorVideoItem, error) {
	logf := func(msg string) {
		if req.OnLog != nil {
			req.OnLog(msg)
		}
	}
	target := ExtractURLFromText(req.ProfileURL)
	if target == "" {
		return nil, errors.New("请提供抖音博主主页链接")
	}
	if strings.Contains(strings.ToLower(target), "v.douyin.com") {
		logf("正在解析博主短链接...")
		target = ResolveShortDouyinLink(ctx, target)
	}
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		return nil, fmt.Errorf("无效的博主链接: %s", target)
	}
	maxItems := req.MaxItems
	if maxItems <= 0 {
		maxItems = 30
	}
	if maxItems > 80 {
		maxItems = 80
	}

	var pDir string
	if acc := strings.TrimSpace(req.AccountID); acc != "" {
		unlock := n.lockProfile(acc)
		defer unlock()
		pDir = n.profileDir(acc)
	} else {
		tmpProfile, err := os.MkdirTemp("", "mochiclip-creator-*")
		if err != nil {
			return nil, err
		}
		defer func() { _ = os.RemoveAll(tmpProfile) }()
		pDir = tmpProfile
	}

	runCtx, cancel := context.WithTimeout(ctx, 75*time.Second)
	defer cancel()

	logf("正在打开博主主页并监听作品列表接口...")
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
		mu      sync.Mutex
		pending = make(map[proto.NetworkRequestID]string)
		byID    = make(map[string]CreatorVideoItem)
	)
	stop := page.EachEvent(
		func(e *proto.NetworkResponseReceived) {
			if e == nil || e.Response == nil {
				return
			}
			lu := strings.ToLower(e.Response.URL)
			if e.Response.Status >= 200 && e.Response.Status < 300 &&
				strings.Contains(lu, "aweme/post") {
				mu.Lock()
				pending[e.RequestID] = e.Response.URL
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
			items := ParseCreatorPostListJSON([]byte(resp.Body))
			if len(items) == 0 {
				return
			}
			mu.Lock()
			for _, it := range items {
				byID[it.AwemeID] = it
			}
			mu.Unlock()
		},
	)
	go stop()

	if err := page.Navigate(target); err != nil {
		return nil, fmt.Errorf("打开博主主页失败: %w", err)
	}
	_ = page.WaitLoad()

	lastCount := 0
	stalled := 0
	for round := 0; round < 7; round++ {
		time.Sleep(2 * time.Second)
		mu.Lock()
		cnt := len(byID)
		mu.Unlock()
		logf(fmt.Sprintf("已获取 %d 条作品…", cnt))
		if cnt >= maxItems {
			break
		}
		if cnt == lastCount {
			stalled++
			if stalled >= 2 && cnt > 0 {
				break
			}
		} else {
			stalled = 0
			lastCount = cnt
		}
		_, _ = page.Eval(`() => window.scrollBy(0, Math.max(900, document.body.scrollHeight * 0.6))`)
	}

	mu.Lock()
	out := make([]CreatorVideoItem, 0, len(byID))
	for _, it := range byID {
		out = append(out, it)
	}
	mu.Unlock()

	sort.Slice(out, func(i, j int) bool { return out[i].LikeCount > out[j].LikeCount })
	if len(out) > maxItems {
		out = out[:maxItems]
	}
	if len(out) == 0 {
		return nil, errors.New("未采集到博主作品（请确认链接为有效抖音主页，或先在「发布中心」登录抖音账号后重试）")
	}
	return out, nil
}
