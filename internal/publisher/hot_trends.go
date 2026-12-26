package publisher

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/proto"
)

const (
	douyinHotBillboardURL = "https://www.iesdouyin.com/web/api/v2/hotsearch/billboard/word/"
	douhotSquareURL       = "https://douhot.douyin.com/square/hotspot?active_tab=hotspot_all&platform=service_market"
)

// ErrDouhotNotLoggedIn indicates douhot.douyin.com requires a one-time login inside the account profile.
var ErrDouhotNotLoggedIn = errors.New("尚未登录抖音热点宝，请点击「登录热点宝」完成一次授权登录")

// DouhotStatus reports whether the selected Douyin profile is authorized on douhot.douyin.com.
type DouhotStatus struct {
	LoggedIn  bool   `json:"loggedIn"`
	Nickname  string `json:"nickname"`
	UpdatedAt string `json:"updatedAt"`
}

// FetchDouyinHotBillboard fetches Douyin's live public Hot Search billboard (50 items) over plain HTTP.
func FetchDouyinHotBillboard(ctx context.Context) ([]HotTrendData, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, douyinHotBillboardURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://www.douyin.com/")

	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("获取抖音热榜失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("抖音热榜接口返回状态 %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	return parseDouyinBillboardJSON(body)
}

func parseDouyinBillboardJSON(raw []byte) ([]HotTrendData, error) {
	var payload struct {
		WordList []struct {
			Word     string `json:"word"`
			HotValue int64  `json:"hot_value"`
			Label    int    `json:"label"`
			Position int    `json:"position"`
		} `json:"word_list"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("解析抖音热榜 JSON 失败: %w", err)
	}
	now := time.Now()
	nowStr := now.Format(time.RFC3339)
	timeText := now.Format("01-02 15:04")
	out := make([]HotTrendData, 0, len(payload.WordList))
	for i, w := range payload.WordList {
		title := strings.TrimSpace(w.Word)
		if title == "" {
			continue
		}
		rank := w.Position
		if rank <= 0 {
			rank = i + 1
		}
		out = append(out, HotTrendData{
			Source:    "douyin_hot",
			RankIdx:   rank,
			Title:     title,
			HotValue:  w.HotValue,
			Label:     douyinHotLabel(w.Label),
			BoardName: "抖音热搜总榜",
			TimeText:  timeText,
			TargetURL: "https://www.douyin.com/search/" + strings.ReplaceAll(title, " ", "%20"),
			FetchedAt: nowStr,
		})
	}
	return out, nil
}

func douyinHotLabel(code int) string {
	switch code {
	case 1:
		return "新"
	case 3:
		return "热"
	case 5:
		return "爆"
	case 8:
		return "首发"
	default:
		return ""
	}
}

// parseDouyinHotItems extracts Creator Center's featured hot videos (/select/hot/item/list/)
// strictly into HotTrendData so they never pollute the user's own works list.
func parseDouyinHotItems(raw []byte) []HotTrendData {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil
	}
	arr, ok := root["aweme_list"].([]any)
	if !ok || len(arr) == 0 {
		return nil
	}
	now := time.Now().Format(time.RFC3339)
	out := make([]HotTrendData, 0, len(arr))
	for i, elem := range arr {
		m, ok := elem.(map[string]any)
		if !ok {
			continue
		}
		title := firstStr(m, "desc", "item_title", "caption")
		if title == "" {
			continue
		}
		author := ""
		if au, ok := m["author"].(map[string]any); ok {
			author = firstStr(au, "nickname")
		}
		var likes int64
		if st, ok := m["statistics"].(map[string]any); ok {
			likes = firstInt(st, "digg_count", "like_count")
		}
		cover := firstURL(m, "Cover", "cover")
		if cover == "" {
			if vid, ok := m["video"].(map[string]any); ok {
				cover = firstURL(vid, "cover", "origin_cover")
			}
		}
		id := firstStr(m, "aweme_id", "id")
		target := ""
		if id != "" {
			target = "https://www.douyin.com/video/" + id
		}
		out = append(out, HotTrendData{
			Source:     "douyin_treasure",
			RankIdx:    i + 1,
			Title:      title,
			HotValue:   likes,
			Label:      "精选",
			BoardName:  "创作者中心精选",
			TimeText:   parseTimestamp(m["create_time"]),
			CoverURL:   cover,
			AuthorName: author,
			LikeCount:  likes,
			TargetURL:  target,
			FetchedAt:  now,
		})
	}
	return out
}

// LoginDouhot opens a visible Chrome window on the Douhot Hotspot Square using the account's isolated
// profile so the user can complete a one-time authorization login for douhot.douyin.com.
func (n *NativeRodPublisher) LoginDouhot(ctx context.Context, accountID, cookiePath string, onLog func(string)) (DouhotStatus, error) {
	logf := func(msg string) {
		if onLog != nil {
			onLog(msg)
		}
	}
	unlock := n.lockProfile(accountID)
	defer unlock()

	pDir := n.profileDir(accountID)
	logf("正在打开抖音热点宝登录窗口…")
	browser, cleanup, err := n.launchBrowser(ctx, pDir, false)
	if err != nil {
		return DouhotStatus{}, err
	}
	defer cleanup()

	page, err := newStealthPage(browser)
	if err != nil {
		return DouhotStatus{}, err
	}
	_ = loadCookies(page, cookiePath)
	_ = proto.NetworkEnable{}.Call(page)

	var (
		mu       sync.Mutex
		loggedIn bool
		nickname string
		pending  = make(map[proto.NetworkRequestID]bool)
	)
	stop := page.EachEvent(
		func(e *proto.NetworkResponseReceived) {
			if e == nil || e.Response == nil {
				return
			}
			if strings.Contains(strings.ToLower(e.Response.URL), "/douhot/v1/user/user_info") {
				mu.Lock()
				pending[e.RequestID] = true
				mu.Unlock()
			}
		},
		func(e *proto.NetworkLoadingFinished) {
			if e == nil {
				return
			}
			mu.Lock()
			ok := pending[e.RequestID]
			delete(pending, e.RequestID)
			mu.Unlock()
			if !ok {
				return
			}
			resp, err := proto.NetworkGetResponseBody{RequestID: e.RequestID}.Call(page)
			if err != nil || resp == nil || resp.Base64Encoded {
				return
			}
			var u struct {
				Code int `json:"code"`
				Data struct {
					Nickname string `json:"nickname"`
				} `json:"data"`
			}
			if json.Unmarshal([]byte(resp.Body), &u) == nil && u.Code == 0 {
				mu.Lock()
				loggedIn = true
				nickname = strings.TrimSpace(u.Data.Nickname)
				mu.Unlock()
			}
		},
	)
	go stop()

	if err := page.Navigate(douhotSquareURL); err != nil {
		return DouhotStatus{}, err
	}
	_ = page.WaitLoad()
	logf("请在弹出的浏览器中点击「确定」并完成抖音热点宝登录（最长等待 5 分钟）…")

	deadline := time.Now().Add(5 * time.Minute)
	ticker := time.NewTicker(1500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return DouhotStatus{}, ctx.Err()
		case <-ticker.C:
			if time.Now().After(deadline) {
				return DouhotStatus{}, errors.New("等待抖音热点宝登录超时（5 分钟）")
			}
			if _, err := page.Info(); err != nil {
				return DouhotStatus{}, errors.New("浏览器窗口已关闭，登录未完成")
			}
			mu.Lock()
			ok := loggedIn
			nn := nickname
			mu.Unlock()
			if ok {
				logf("抖音热点宝登录成功！正在保存凭证…")
				time.Sleep(1500 * time.Millisecond)
				_ = saveCookies(page, cookiePath)
				return DouhotStatus{
					LoggedIn:  true,
					Nickname:  nn,
					UpdatedAt: time.Now().Format(time.RFC3339),
				}, nil
			}
		}
	}
}

// SearchDouhotHotspot opens https://douhot.douyin.com/square/hotspot?active_tab=hotspot_all&platform=service_market,
// types keyword (when provided) into input.arco-input, presses Enter, and captures all real Douhot
// billboard responses (video_billboard, challenge_billboard, hot_search/query_list).
func (n *NativeRodPublisher) SearchDouhotHotspot(
	ctx context.Context,
	accountID, cookiePath, keyword string,
	onLog func(string),
) ([]HotTrendData, DouhotStatus, error) {
	logf := func(msg string) {
		if onLog != nil {
			onLog(msg)
		}
	}
	pDir := n.profileDir(accountID)
	if info, err := os.Stat(pDir); err != nil || !info.IsDir() {
		return nil, DouhotStatus{LoggedIn: false, UpdatedAt: time.Now().Format(time.RFC3339)}, ErrDouhotNotLoggedIn
	}
	unlock := n.lockProfile(accountID)
	defer unlock()

	runCtx, cancel := context.WithTimeout(ctx, 50*time.Second)
	defer cancel()

	kw := strings.TrimSpace(keyword)
	if kw != "" {
		logf(fmt.Sprintf("正在打开抖音热点宝广场并搜索「%s」…", kw))
	} else {
		logf("正在打开抖音热点宝广场获取榜单聚合…")
	}

	browser, cleanup, err := n.launchBrowser(runCtx, pDir, true)
	if err != nil {
		return nil, DouhotStatus{}, err
	}
	defer cleanup()

	page, err := newStealthPage(browser)
	if err != nil {
		return nil, DouhotStatus{}, err
	}
	_ = loadCookies(page, cookiePath)
	_ = proto.NetworkEnable{}.Call(page)

	var (
		mu          sync.Mutex
		pending     = make(map[proto.NetworkRequestID]string)
		bodies      []capturedBody
		notLoggedIn bool
		loggedIn    bool
		nickname    string
	)
	stop := page.EachEvent(
		func(e *proto.NetworkResponseReceived) {
			if e == nil || e.Response == nil || e.Response.Status < 200 || e.Response.Status >= 300 {
				return
			}
			u := e.Response.URL
			if strings.Contains(strings.ToLower(u), "douhot.douyin.com/douhot/") &&
				strings.Contains(strings.ToLower(e.Response.MIMEType), "json") {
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
			u, ok := pending[e.RequestID]
			delete(pending, e.RequestID)
			mu.Unlock()
			if !ok {
				return
			}
			resp, err := proto.NetworkGetResponseBody{RequestID: e.RequestID}.Call(page)
			if err != nil || resp == nil || resp.Base64Encoded || len(resp.Body) == 0 {
				return
			}
			if strings.Contains(strings.ToLower(u), "/user/user_info") {
				var usr struct {
					Code int `json:"code"`
					Data struct {
						Nickname string `json:"nickname"`
					} `json:"data"`
				}
				if json.Unmarshal([]byte(resp.Body), &usr) == nil {
					mu.Lock()
					if usr.Code == 0 {
						loggedIn = true
						nickname = strings.TrimSpace(usr.Data.Nickname)
					} else {
						notLoggedIn = true
					}
					mu.Unlock()
				}
				return
			}
			mu.Lock()
			bodies = append(bodies, capturedBody{url: u, body: []byte(resp.Body)})
			mu.Unlock()
		},
	)
	go stop()

	if err := page.Navigate(douhotSquareURL); err != nil {
		return nil, DouhotStatus{}, fmt.Errorf("打开抖音热点宝失败: %w", err)
	}
	_ = page.WaitLoad()
	humanSleep(2600, 3400)

	// Wait up to 6s for Arco input to hydrate (also detects unauthenticated modal).
	for i := 0; i < 6; i++ {
		mu.Lock()
		nli, li := notLoggedIn, loggedIn
		mu.Unlock()
		if nli {
			return nil, DouhotStatus{LoggedIn: false, UpdatedAt: time.Now().Format(time.RFC3339)}, ErrDouhotNotLoggedIn
		}
		if res, eErr := page.Eval(`() => document.querySelectorAll('input.arco-input').length`); eErr == nil && res.Value.Int() > 0 && li {
			break
		}
		time.Sleep(800 * time.Millisecond)
	}

	mu.Lock()
	needLogin := notLoggedIn
	status := DouhotStatus{LoggedIn: loggedIn, Nickname: nickname, UpdatedAt: time.Now().Format(time.RFC3339)}
	mu.Unlock()
	if !needLogin {
		if txt, tErr := page.Eval(`() => (document.body?.innerText || '').slice(0, 600)`); tErr == nil {
			if strings.Contains(txt.Value.Str(), "尚未登录抖音热点宝") {
				needLogin = true
			}
		}
	}
	if needLogin {
		status.LoggedIn = false
		return nil, status, ErrDouhotNotLoggedIn
	}

	if kw != "" {
		el, err := page.Timeout(8 * time.Second).Element(`input.arco-input, input[placeholder*="大家都在搜"], input[placeholder*="搜索"], input[type="text"]`)
		if err != nil || el == nil {
			return nil, status, errors.New("未在抖音热点宝页面找到搜索框，可能页面已改版或未完全加载")
		}
		_ = el.Click("left", 1)
		_ = el.SelectAllText()
		_ = el.Input(kw)
		humanSleep(300, 500)
		// Clear BOTH in-flight pending requests and initial default-page payloads right before pressing Enter.
		mu.Lock()
		pending = make(map[proto.NetworkRequestID]string)
		bodies = nil
		mu.Unlock()
		_ = page.Keyboard.Press(input.Enter)
		humanSleep(4000, 5000)
	}

	select {
	case <-runCtx.Done():
	case <-time.After(500 * time.Millisecond):
	}

	mu.Lock()
	snapshot := append([]capturedBody(nil), bodies...)
	mu.Unlock()

	var items []HotTrendData
	seen := make(map[string]bool)
	seqByPath := make(map[string]int)
	for _, cb := range snapshot {
		baseKey := strings.ToLower(cb.url)
		if idx := strings.Index(baseKey, "?"); idx > 0 {
			baseKey = baseKey[:idx]
		}
		seq := seqByPath[baseKey]
		seqByPath[baseKey] = seq + 1

		for _, it := range parseDouhotCapturedJSON(cb.url, cb.body, seq) {
			key := strings.TrimSpace(it.Title) + "\x00" + it.BoardName
			if key == "\x00" || seen[key] {
				continue
			}
			seen[key] = true
			items = append(items, it)
		}
	}
	for i := range items {
		items[i].RankIdx = i + 1
	}

	_ = saveCookies(page, cookiePath)
	if len(items) == 0 {
		return nil, status, errors.New("未捕获到抖音热点宝列表数据；请确认热点宝已登录或换一个关键词重试")
	}
	logf(fmt.Sprintf("已从抖音热点宝获取 %d 条热点（涵盖视频榜 / 话题榜 / 搜索榜）", len(items)))
	return items, status, nil
}

// parseDouhotCapturedJSON parses the exact live douhot.douyin.com API envelopes:
// - /douhot/v1/dashboard/hot_search/query_list -> data.search_list[]
// - /douhot/v1/material/challenge_billboard    -> data.objs[]
// - /douhot/v1/material/video_billboard        -> data.objs[]
func parseDouhotCapturedJSON(reqURL string, raw []byte, seqIdx int) []HotTrendData {
	lu := strings.ToLower(reqURL)
	if strings.Contains(lu, "/user/") || strings.Contains(lu, "/common/") ||
		strings.Contains(lu, "content_tag") || strings.Contains(lu, "subscribe") {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var root map[string]any
	if err := dec.Decode(&root); err != nil {
		return nil
	}
	if code := firstInt(root, "code"); code != 0 {
		return nil
	}
	data, _ := root["data"].(map[string]any)
	if data == nil {
		return nil
	}
	now := time.Now().Format(time.RFC3339)
	var out []HotTrendData

	// 1. 搜索榜 / 飙升搜索榜
	if strings.Contains(lu, "hot_search/query_list") {
		board := "搜索榜"
		if seqIdx >= 1 || strings.Contains(lu, "rise") || strings.Contains(lu, "surge") {
			board = "飙升搜索榜"
		}
		if arr, ok := data["search_list"].([]any); ok {
			for _, elem := range arr {
				m, ok := elem.(map[string]any)
				if !ok {
					continue
				}
				kw := firstStr(m, "key_word", "word")
				if kw == "" {
					continue
				}
				out = append(out, HotTrendData{
					Source:    "douyin_treasure",
					Title:     kw,
					HotValue:  firstInt(m, "search_score", "hot_value"),
					Label:     "搜索",
					BoardName: board,
					TimeText:  lastTrendDate(m),
					TargetURL: "https://www.douyin.com/search/" + strings.ReplaceAll(kw, " ", "%20"),
					FetchedAt: now,
				})
			}
		}
		return out
	}

	// 2. 话题榜 / 飙升话题榜
	if strings.Contains(lu, "challenge_billboard") {
		board := "话题榜"
		if seqIdx >= 1 {
			board = "飙升话题榜"
		}
		if arr, ok := data["objs"].([]any); ok {
			for _, elem := range arr {
				m, ok := elem.(map[string]any)
				if !ok {
					continue
				}
				name := firstStr(m, "challenge_name", "name")
				if name == "" {
					continue
				}
				timeText := lastTrendDate(m)
				if timeText == "" {
					timeText = parseTimestamp(m["create_time"])
				}
				cid := firstStr(m, "challenge_id", "id")
				target := "https://www.douyin.com/search/" + strings.ReplaceAll(name, " ", "%20")
				if cid != "" {
					target = "https://www.douyin.com/hashtag/" + cid
				}
				out = append(out, HotTrendData{
					Source:    "douyin_treasure",
					Title:     "#" + strings.TrimPrefix(name, "#"),
					HotValue:  firstInt(m, "score", "play_cnt"),
					Label:     "话题",
					BoardName: board,
					TimeText:  timeText,
					CoverURL:  firstURL(m, "cover_url"),
					TargetURL: target,
					FetchedAt: now,
				})
			}
		}
		return out
	}

	// 3. 视频榜（5 类子榜：视频总榜 / 低粉爆款 / 高完播率 / 高涨粉率 / 高点赞率）
	if strings.Contains(lu, "video_billboard") {
		board := inferVideoBillboardName(lu, seqIdx)
		if arr, ok := data["objs"].([]any); ok {
			for _, elem := range arr {
				m, ok := elem.(map[string]any)
				if !ok {
					continue
				}
				title := firstStr(m, "item_title", "title", "desc")
				if title == "" {
					continue
				}
				timeText := parseTimestamp(m["publish_time"])
				if timeText == "" {
					timeText = lastTrendDate(m)
				}
				id := firstStr(m, "item_id", "aweme_id")
				target := firstStr(m, "item_url", "url")
				// Prefer stable Douyin video share URL over expiring signed CDN stream URLs.
				if id != "" && (target == "" || IsDirectVideoURL(target)) {
					target = "https://www.douyin.com/video/" + id
				}
				out = append(out, HotTrendData{
					Source:     "douyin_treasure",
					Title:      title,
					HotValue:   firstInt(m, "play_cnt", "score"),
					Label:      "视频",
					BoardName:  board,
					TimeText:   timeText,
					CoverURL:   firstURL(m, "item_cover_url", "cover_url"),
					AuthorName: firstStr(m, "nick_name", "author_name"),
					LikeCount:  firstInt(m, "digg_count", "like_count", "play_cnt"),
					TargetURL:  target,
					FetchedAt:  now,
				})
			}
		}
		return out
	}

	// Generic fallback for any future /douhot/v1/ list endpoint
	for _, key := range []string{"list", "objs", "items", "word_list", "search_list"} {
		if arr, ok := data[key].([]any); ok {
			for _, elem := range arr {
				if m, ok := elem.(map[string]any); ok {
					if it, ok := parseDouhotItem(m, inferDouhotBoard(lu), now); ok {
						out = append(out, it)
					}
				}
			}
		}
	}
	return out
}

func inferVideoBillboardName(lowerURL string, seqIdx int) string {
	switch {
	case strings.Contains(lowerURL, "low_fan") || strings.Contains(lowerURL, "lowfan"):
		return "低粉爆款榜"
	case strings.Contains(lowerURL, "complete") || strings.Contains(lowerURL, "finish"):
		return "高完播率榜"
	case strings.Contains(lowerURL, "fans") || strings.Contains(lowerURL, "follow"):
		return "高涨粉率榜"
	case strings.Contains(lowerURL, "like") || strings.Contains(lowerURL, "digg"):
		return "高点赞率榜"
	}
	names := []string{"视频总榜", "低粉爆款榜", "高完播率榜", "高涨粉率榜", "高点赞率榜"}
	if seqIdx >= 0 && seqIdx < len(names) {
		return names[seqIdx]
	}
	return "视频榜"
}

func lastTrendDate(m map[string]any) string {
	arr, ok := m["trends"].([]any)
	if !ok || len(arr) == 0 {
		return ""
	}
	last, ok := arr[len(arr)-1].(map[string]any)
	if !ok {
		return ""
	}
	d := firstStr(last, "date")
	if len(d) == 8 && !strings.Contains(d, "-") {
		return d[:4] + "-" + d[4:6] + "-" + d[6:8]
	}
	return d
}

func inferDouhotBoard(lowerURL string) string {
	switch {
	case strings.Contains(lowerURL, "rising") || strings.Contains(lowerURL, "rise"):
		return "上升榜"
	case strings.Contains(lowerURL, "challenge"):
		return "挑战榜"
	case strings.Contains(lowerURL, "video_billboard") || strings.Contains(lowerURL, "material"):
		return "爆款视频榜"
	case strings.Contains(lowerURL, "search"):
		return "热点搜索"
	case strings.Contains(lowerURL, "city") || strings.Contains(lowerURL, "local"):
		return "同城榜"
	case strings.Contains(lowerURL, "grass") || strings.Contains(lowerURL, "commerce") || strings.Contains(lowerURL, "种草"):
		return "种草榜"
	default:
		return "综合热榜"
	}
}

func parseDouhotItem(m map[string]any, defaultBoard, fetchedAt string) (HotTrendData, bool) {
	title := firstStr(m, "sentence", "word", "title", "topic_name", "hot_word", "desc", "name")
	if title == "" || len([]rune(title)) < 2 {
		return HotTrendData{}, false
	}
	heat := firstInt(m, "hot_value", "heat", "hot_score", "score", "play_cnt", "view_count", "vv", "digg_count", "like_count")
	hasMarker := false
	for _, k := range []string{"sentence", "word", "sentence_id", "hot_value", "board_name", "billboard_type"} {
		if _, ok := m[k]; ok {
			hasMarker = true
			break
		}
	}
	if heat == 0 && !hasMarker {
		return HotTrendData{}, false
	}
	board := firstStr(m, "board_name", "billboard_name", "list_name", "category_name", "sub_type_name")
	if board == "" {
		board = defaultBoard
	}
	label := firstStr(m, "label_name", "tag_name", "hot_tag")
	if label == "" {
		if lc := firstInt(m, "label"); lc > 0 {
			label = douyinHotLabel(int(lc))
		}
	}
	timeText := ""
	for _, tk := range []string{"event_time", "publish_time", "create_time", "update_time", "on_board_time", "date"} {
		if ts := parseTimestamp(m[tk]); ts != "" {
			timeText = ts
			break
		}
	}
	if timeText == "" {
		timeText = time.Now().Format("2006-01-02 15:04")
	}
	cover := firstURL(m, "word_cover", "cover_url", "cover", "head_img", "pic_url")
	author := firstStr(m, "author_name", "nickname", "user_name")
	if au, ok := m["author"].(map[string]any); ok && author == "" {
		author = firstStr(au, "nickname", "name")
	}
	likes := firstInt(m, "digg_count", "like_count")
	target := firstStr(m, "url", "link", "share_url")
	if target == "" {
		if id := firstStr(m, "aweme_id", "item_id"); id != "" {
			target = "https://www.douyin.com/video/" + id
		} else {
			target = "https://www.douyin.com/search/" + strings.ReplaceAll(title, " ", "%20")
		}
	}
	return HotTrendData{
		Source:     "douyin_treasure",
		Title:      title,
		HotValue:   heat,
		Label:      label,
		BoardName:  board,
		TimeText:   timeText,
		CoverURL:   cover,
		AuthorName: author,
		LikeCount:  likes,
		TargetURL:  target,
		FetchedAt:  fetchedAt,
	}, true
}
