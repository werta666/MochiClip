package publisher

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

const (
	douyinHomeURL  = "https://creator.douyin.com/creator-micro/home"
	douyinWorksURL = "https://creator.douyin.com/creator-micro/content/manage"
	douyinStatsURL = "https://creator.douyin.com/creator-micro/data/stats/overview"
)

type capturedBody struct {
	url  string
	body []byte
}

func fetchDouyinAnalytics(
	ctx context.Context,
	page *rod.Page,
	overrides [3]string,
	logf func(string),
) (*AnalyticsResult, error) {
	homeURL := douyinHomeURL
	worksURL := douyinWorksURL
	statsURL := douyinStatsURL
	if strings.TrimSpace(overrides[0]) != "" {
		homeURL = overrides[0]
	}
	if strings.TrimSpace(overrides[1]) != "" {
		worksURL = overrides[1]
	}
	if strings.TrimSpace(overrides[2]) != "" {
		statsURL = overrides[2]
	}

	_ = proto.NetworkEnable{}.Call(page)

	var (
		mu      sync.Mutex
		pending = make(map[proto.NetworkRequestID]string)
		bodies  []capturedBody
	)

	stopListen := page.EachEvent(
		func(e *proto.NetworkResponseReceived) {
			if e == nil || e.Response == nil {
				return
			}
			u := e.Response.URL
			mime := strings.ToLower(e.Response.MIMEType)
			if e.Response.Status < 200 || e.Response.Status >= 300 {
				return
			}
			if !strings.Contains(mime, "json") && !isDouyinAnalyticsEndpoint(u) {
				return
			}
			if !isDouyinAnalyticsEndpoint(u) {
				return
			}
			mu.Lock()
			pending[e.RequestID] = u
			mu.Unlock()
		},
		func(e *proto.NetworkLoadingFinished) {
			if e == nil {
				return
			}
			mu.Lock()
			u, ok := pending[e.RequestID]
			if ok {
				delete(pending, e.RequestID)
			}
			mu.Unlock()
			if !ok {
				return
			}
			resp, err := proto.NetworkGetResponseBody{RequestID: e.RequestID}.Call(page)
			if err != nil || resp == nil || len(resp.Body) == 0 || resp.Base64Encoded {
				return
			}
			trimmed := strings.TrimSpace(resp.Body)
			if !strings.HasPrefix(trimmed, "{") && !strings.HasPrefix(trimmed, "[") {
				return
			}
			mu.Lock()
			bodies = append(bodies, capturedBody{url: u, body: []byte(trimmed)})
			mu.Unlock()
		},
	)
	go stopListen()

	spec, _ := GetPlatform("douyin")

	logf("正在打开抖音创作者首页采集账号信息…")
	if err := page.Navigate(homeURL); err != nil {
		return nil, fmt.Errorf("打开抖音创作者首页失败: %w", err)
	}
	_ = page.WaitLoad()
	humanSleep(2200, 3200)
	if err := checkLoginRedirect(page, spec); err != nil {
		return nil, ErrAuthExpired
	}

	logf("正在打开作品管理页采集本人作品数据…")
	if err := page.Navigate(worksURL); err != nil {
		return nil, fmt.Errorf("打开抖音作品管理页失败: %w", err)
	}
	_ = page.WaitLoad()
	humanSleep(2400, 3400)
	if err := checkLoginRedirect(page, spec); err != nil {
		return nil, ErrAuthExpired
	}
	_, _ = page.Eval(`() => window.scrollBy(0, 600)`)
	humanSleep(1200, 1800)

	logf("正在同步数据中心近期总览…")
	if err := page.Navigate(statsURL); err == nil {
		_ = page.WaitLoad()
		humanSleep(1800, 2600)
	}

	select {
	case <-ctx.Done():
	case <-time.After(600 * time.Millisecond):
	}

	mu.Lock()
	snapshot := make([]capturedBody, len(bodies))
	copy(snapshot, bodies)
	mu.Unlock()

	res := &AnalyticsResult{
		Works:    []AccountWorkData{},
		HotItems: []HotTrendData{},
		Warnings: []string{},
	}
	workMap := make(map[string]AccountWorkData)
	for _, cb := range snapshot {
		if strings.Contains(strings.ToLower(cb.url), "/select/hot/item/list") {
			if parsed := parseDouyinHotItems(cb.body); len(parsed) > len(res.HotItems) {
				res.HotItems = parsed
			}
			continue
		}
		parseDouyinCapturedJSON(cb.url, cb.body, &res.Snapshot, workMap)
	}

	// Secondary dedup guard: collapse any float64-rounded ID duplicates with identical (publishedAt, title).
	dedupByKey := make(map[string]AccountWorkData, len(workMap))
	for _, w := range workMap {
		if w.Title == "" || w.Title == "未命名作品" {
			// Skip bare stub rows when a titled record with identical timestamp exists.
			hasTitled := false
			for _, other := range workMap {
				if other.WorkID != w.WorkID && other.PublishedAt == w.PublishedAt && other.Title != "" && other.Title != "未命名作品" {
					hasTitled = true
					break
				}
			}
			if hasTitled {
				continue
			}
		}
		k := w.PublishedAt + "\x00" + w.Title
		if prev, exists := dedupByKey[k]; exists {
			// Prefer exact non-rounded ID (does not end in "000") and richer metrics.
			merged := mergeWork(prev, w)
			if strings.HasSuffix(prev.WorkID, "000") && !strings.HasSuffix(w.WorkID, "000") {
				merged.WorkID = w.WorkID
			} else if !strings.HasSuffix(prev.WorkID, "000") && strings.HasSuffix(w.WorkID, "000") {
				merged.WorkID = prev.WorkID
			}
			dedupByKey[k] = merged
		} else {
			dedupByKey[k] = w
		}
	}
	for _, w := range dedupByKey {
		res.Works = append(res.Works, w)
	}

	sort.Slice(res.Works, func(i, j int) bool {
		if res.Works[i].PublishedAt != res.Works[j].PublishedAt {
			return res.Works[i].PublishedAt > res.Works[j].PublishedAt
		}
		return res.Works[i].PlayCount > res.Works[j].PlayCount
	})

	if res.Snapshot.WorkCount == 0 && len(res.Works) > 0 {
		res.Snapshot.WorkCount = int64(len(res.Works))
	}
	if res.Snapshot.RecentPlayCount == 0 && len(res.Works) > 0 {
		var sumPlay, sumLike, sumCmt, sumShare int64
		for _, w := range res.Works {
			sumPlay += w.PlayCount
			sumLike += w.LikeCount
			sumCmt += w.CommentCount
			sumShare += w.ShareCount
		}
		if res.Snapshot.RecentPlayCount == 0 {
			res.Snapshot.RecentPlayCount = sumPlay
		}
		if res.Snapshot.RecentLikeCount == 0 {
			res.Snapshot.RecentLikeCount = sumLike
		}
		if res.Snapshot.RecentCommentCount == 0 {
			res.Snapshot.RecentCommentCount = sumCmt
		}
		if res.Snapshot.RecentShareCount == 0 {
			res.Snapshot.RecentShareCount = sumShare
		}
	}

	if res.Snapshot.Nickname == "" && len(res.Works) == 0 && res.Snapshot.FollowerCount == 0 {
		res.Warnings = append(res.Warnings, "未捕获到有效创作者 JSON 数据，可能是登录态异常、遇到验证码或抖音接口字段已调整")
	}
	logf(fmt.Sprintf("同步完成：账号 %s，捕获本人作品 %d 条", fallbackLabel(res.Snapshot.Nickname), len(res.Works)))
	return res, nil
}

func fallbackLabel(s string) string {
	if strings.TrimSpace(s) == "" {
		return "（未识别昵称）"
	}
	return s
}

// isDouyinAnalyticsEndpoint strictly allowlists real Douyin Creator Center own-account endpoints.
// Excludes hot/recommended feeds like /aweme/v1/web/douyin/select/hot/item/list/.
func isDouyinAnalyticsEndpoint(u string) bool {
	lu := strings.ToLower(u)
	return strings.Contains(lu, "/web/api/media/user/info") ||
		strings.Contains(lu, "/janus/douyin/creator/pc/work_list") ||
		strings.Contains(lu, "/janus/douyin/creator/data/overview/dashboard") ||
		strings.Contains(lu, "/aweme/janus/creator/data/overview/all") ||
		strings.Contains(lu, "/creator/data/overview") ||
		strings.Contains(lu, "/select/hot/item/list")
}

// parseDouyinCapturedJSON parses strictly allowlisted Creator Center endpoints using json.Number
// so 64-bit Douyin aweme/item IDs never lose precision.
func parseDouyinCapturedJSON(url string, raw []byte, snap *AccountSnapshotData, works map[string]AccountWorkData) {
	lu := strings.ToLower(url)
	if !isDouyinAnalyticsEndpoint(lu) {
		return
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var root any
	if err := dec.Decode(&root); err != nil {
		return
	}
	m, ok := root.(map[string]any)
	if !ok {
		return
	}

	switch {
	case strings.Contains(lu, "/web/api/media/user/info"):
		parseDouyinUserInfo(m, snap)
	case strings.Contains(lu, "/janus/douyin/creator/pc/work_list"):
		parseDouyinWorkList(m, works)
	case strings.Contains(lu, "/janus/douyin/creator/data/overview/dashboard") || strings.Contains(lu, "/creator/data/overview"):
		parseDouyinDashboardMetrics(m, snap)
	case strings.Contains(lu, "/aweme/janus/creator/data/overview/all"):
		parseDouyinOverviewAll(m, snap)
	}
}

func parseDouyinUserInfo(m map[string]any, snap *AccountSnapshotData) {
	u := m
	if sub, ok := m["user"].(map[string]any); ok {
		u = sub
	} else if sub, ok := m["user_info"].(map[string]any); ok {
		u = sub
	}
	if v := firstStr(u, "nickname", "nick_name", "screen_name"); v != "" {
		snap.Nickname = v
	}
	if v := firstStr(u, "unique_id", "short_id", "douyin_id"); v != "" {
		snap.UniqueID = v
	}
	if v := firstURL(u, "avatar_thumb", "avatar_medium", "avatar_larger", "avatar_url"); v != "" {
		snap.AvatarURL = v
	}
	if v := firstStr(u, "signature", "bio"); v != "" && len([]rune(v)) <= 200 {
		snap.Signature = v
	}
	if n := firstInt(u, "follower_count", "fans_count"); n > 0 {
		snap.FollowerCount = n
	}
	if n := firstInt(u, "following_count", "focus_count"); n > 0 {
		snap.FollowingCount = n
	}
	if n := firstInt(u, "total_favorited", "total_liked"); n > 0 {
		snap.TotalLiked = n
	}
	if n := firstInt(u, "aweme_count", "item_count"); n > 0 {
		snap.WorkCount = n
	}
}

// parseDouyinWorkList parses Creator Center's own-account /janus/douyin/creator/pc/work_list payload.
// Combines `items` (exact metrics including completion_rate, avg_view_second, view_count)
// with `aweme_list` (exact string aweme_id, private_status, share_url, cover/duration fallback).
func parseDouyinWorkList(m map[string]any, works map[string]AccountWorkData) {
	awemeByID := make(map[string]map[string]any)
	awemes, _ := m["aweme_list"].([]any)
	for _, elem := range awemes {
		if aw, ok := elem.(map[string]any); ok {
			if id := firstStr(aw, "aweme_id", "id"); id != "" {
				awemeByID[id] = aw
			}
		}
	}

	items, _ := m["items"].([]any)
	for i, elem := range items {
		it, ok := elem.(map[string]any)
		if !ok {
			continue
		}
		id := firstStr(it, "id", "aweme_id", "item_id")
		var aw map[string]any
		if id != "" {
			aw = awemeByID[id]
		}
		if aw == nil && i < len(awemes) {
			if cand, ok := awemes[i].(map[string]any); ok {
				if candID := firstStr(cand, "aweme_id"); candID != "" {
					// Recover exact string ID if `items[i].id` was rounded by JSON float64 serialization.
					if id == "" || strings.HasSuffix(id, "000") {
						id = candID
					}
					if candID == id {
						aw = cand
					}
				}
			}
		}
		if id == "" {
			continue
		}

		title := firstStr(it, "description", "title", "desc")
		if title == "" && aw != nil {
			title = firstStr(aw, "desc", "item_title", "caption")
		}
		if title == "" {
			title = "未命名作品"
		}

		w := AccountWorkData{
			WorkID:      id,
			Title:       strings.TrimSpace(title),
			CoverURL:    firstURL(it, "cover", "cover_url"),
			PublishedAt: parseTimestamp(it["create_time"]),
			StatusText:  "已发布",
		}
		if vi, ok := it["video_info"].(map[string]any); ok {
			dur := firstFloat(vi, "duration")
			if dur > 1000 {
				dur /= 1000
			}
			w.DurationSec = math.Round(dur*10) / 10
		}
		if mt, ok := it["metrics"].(map[string]any); ok {
			w.PlayCount = firstInt(mt, "view_count", "play_count", "vv")
			w.LikeCount = firstInt(mt, "like_count", "digg_count")
			w.CommentCount = firstInt(mt, "comment_count")
			w.ShareCount = firstInt(mt, "share_count")
			w.CollectCount = firstInt(mt, "favorite_count", "collect_count")
			fr := firstFloat(mt, "completion_rate", "finish_rate")
			if fr > 0 && fr <= 1 {
				fr *= 100
			}
			w.FinishRate = math.Round(fr*100) / 100
			fr5 := firstFloat(mt, "completion_rate_5s")
			if fr5 > 0 && fr5 <= 1 {
				fr5 *= 100
			}
			w.FinishRate5s = math.Round(fr5*100) / 100
			br2 := firstFloat(mt, "bounce_rate_2s")
			if br2 > 0 && br2 <= 1 {
				br2 *= 100
			}
			w.BounceRate2s = math.Round(br2*100) / 100
			avp := firstFloat(mt, "avg_view_proportion")
			if avp > 0 && avp <= 1 {
				avp *= 100
			}
			w.AvgViewProportion = math.Round(avp*100) / 100
			fvp := firstFloat(mt, "fan_view_proportion")
			if fvp > 0 && fvp <= 1 {
				fvp *= 100
			}
			w.FanViewProportion = math.Round(fvp*100) / 100
			w.CoverShow = firstInt(mt, "cover_show")
			w.HomepageVisits = firstInt(mt, "homepage_visit_count")
			w.AvgPlaySec = math.Round(firstFloat(mt, "avg_view_second", "avg_play_time")*10) / 10
		}

		if aw != nil {
			if w.CoverURL == "" {
				w.CoverURL = firstURL(aw, "Cover", "cover")
			}
			if w.ShareURL == "" {
				w.ShareURL = firstStr(aw, "share_url")
			}
			if w.PublishedAt == "" {
				w.PublishedAt = parseTimestamp(aw["create_time"])
			}
			if w.DurationSec == 0 {
				dur := firstFloat(aw, "duration")
				if dur == 0 {
					if vObj, ok := aw["video"].(map[string]any); ok {
						dur = firstFloat(vObj, "duration")
					}
				}
				if dur > 1000 {
					dur /= 1000
				}
				w.DurationSec = math.Round(dur*10) / 10
			}
			w.StatusText = parseWorkStatus(aw)
			if st, ok := aw["statistics"].(map[string]any); ok {
				w.PlayCount = maxInt(w.PlayCount, firstInt(st, "play_count", "view_count"))
				w.LikeCount = maxInt(w.LikeCount, firstInt(st, "digg_count", "like_count"))
				w.CommentCount = maxInt(w.CommentCount, firstInt(st, "comment_count"))
				w.ShareCount = maxInt(w.ShareCount, firstInt(st, "share_count"))
				w.CollectCount = maxInt(w.CollectCount, firstInt(st, "collect_count", "favorite_count"))
			}
		}

		if prev, exists := works[w.WorkID]; exists {
			works[w.WorkID] = mergeWork(prev, w)
		} else {
			works[w.WorkID] = w
		}
	}

	// Fallback: if a work_list variant only includes aweme_list without items.
	if len(items) == 0 && len(awemes) > 0 {
		for _, elem := range awemes {
			aw, ok := elem.(map[string]any)
			if !ok {
				continue
			}
			id := firstStr(aw, "aweme_id", "item_id", "id")
			if id == "" {
				continue
			}
			w := AccountWorkData{
				WorkID:      id,
				Title:       firstStr(aw, "desc", "item_title", "caption"),
				CoverURL:    firstURL(aw, "Cover", "cover"),
				ShareURL:    firstStr(aw, "share_url"),
				PublishedAt: parseTimestamp(aw["create_time"]),
				StatusText:  parseWorkStatus(aw),
			}
			if w.Title == "" {
				w.Title = "未命名作品"
			}
			if st, ok := aw["statistics"].(map[string]any); ok {
				w.PlayCount = firstInt(st, "play_count", "view_count")
				w.LikeCount = firstInt(st, "digg_count", "like_count")
				w.CommentCount = firstInt(st, "comment_count")
				w.ShareCount = firstInt(st, "share_count")
				w.CollectCount = firstInt(st, "collect_count", "favorite_count")
			}
			if prev, exists := works[w.WorkID]; exists {
				works[w.WorkID] = mergeWork(prev, w)
			} else {
				works[w.WorkID] = w
			}
		}
	}
}

func parseDouyinDashboardMetrics(m map[string]any, snap *AccountSnapshotData) {
	// Format 1: /janus/douyin/creator/data/overview/dashboard{,/fans}
	if arr, ok := m["metrics"].([]any); ok {
		for _, elem := range arr {
			mt, ok := elem.(map[string]any)
			if !ok {
				continue
			}
			name := firstStr(mt, "english_metric_name")
			val := firstInt(mt, "metric_value")
			switch name {
			case "play_cnt":
				snap.RecentPlayCount = maxInt(snap.RecentPlayCount, val)
			case "digg_cnt":
				snap.RecentLikeCount = maxInt(snap.RecentLikeCount, val)
			case "comment_cnt":
				snap.RecentCommentCount = maxInt(snap.RecentCommentCount, val)
			case "share_count", "share_cnt":
				snap.RecentShareCount = maxInt(snap.RecentShareCount, val)
			case "new_fans_cnt":
				if val != 0 {
					snap.RecentFansDelta = val
				}
			case "homepage_view_cnt":
				snap.ProfileVisits = maxInt(snap.ProfileVisits, val)
			case "total_fans_cnt":
				snap.FollowerCount = maxInt(snap.FollowerCount, val)
			}
		}
		return
	}
	// Format 2: flat data map (e.g. legacy / mocked overview response)
	data := m
	if sub, ok := m["data"].(map[string]any); ok {
		data = sub
	}
	snap.RecentPlayCount = maxInt(snap.RecentPlayCount, firstInt(data, "play_count", "vv", "play_cnt"))
	snap.RecentLikeCount = maxInt(snap.RecentLikeCount, firstInt(data, "digg_count", "like_count", "digg_cnt"))
	snap.RecentCommentCount = maxInt(snap.RecentCommentCount, firstInt(data, "comment_count", "comment_cnt"))
	snap.RecentShareCount = maxInt(snap.RecentShareCount, firstInt(data, "share_count", "share_cnt"))
	if n := firstInt(data, "follower_diff", "fans_incr", "new_fans_cnt"); n != 0 && snap.RecentFansDelta == 0 {
		snap.RecentFansDelta = n
	}
	snap.ProfileVisits = maxInt(snap.ProfileVisits, firstInt(data, "profile_uv", "homepage_view_cnt", "profile_visit_count"))
}

func parseDouyinOverviewAll(m map[string]any, snap *AccountSnapshotData) {
	data, ok := m["data"].(map[string]any)
	if !ok {
		return
	}
	pick := func(key string) int64 {
		if sub, ok := data[key].(map[string]any); ok {
			return firstInt(sub, "current_count")
		}
		return 0
	}
	snap.RecentPlayCount = maxInt(snap.RecentPlayCount, pick("play"))
	snap.RecentLikeCount = maxInt(snap.RecentLikeCount, pick("digg"))
	snap.RecentCommentCount = maxInt(snap.RecentCommentCount, pick("comment"))
	snap.RecentShareCount = maxInt(snap.RecentShareCount, pick("share"))
	if nf := pick("new_fans"); nf != 0 && snap.RecentFansDelta == 0 {
		snap.RecentFansDelta = nf
	}
	snap.ProfileVisits = maxInt(snap.ProfileVisits, pick("profile"))
}

func mergeWork(prev, next AccountWorkData) AccountWorkData {
	if prev.WorkID == "" {
		return next
	}
	if next.Title == "" || next.Title == "未命名作品" {
		next.Title = prev.Title
	}
	if next.CoverURL == "" {
		next.CoverURL = prev.CoverURL
	}
	if next.ShareURL == "" {
		next.ShareURL = prev.ShareURL
	}
	if next.PublishedAt == "" {
		next.PublishedAt = prev.PublishedAt
	}
	if next.DurationSec == 0 {
		next.DurationSec = prev.DurationSec
	}
	if next.StatusText == "" || next.StatusText == "已发布" && prev.StatusText != "" && prev.StatusText != "已发布" {
		next.StatusText = prev.StatusText
	}
	next.PlayCount = maxInt(prev.PlayCount, next.PlayCount)
	next.LikeCount = maxInt(prev.LikeCount, next.LikeCount)
	next.CommentCount = maxInt(prev.CommentCount, next.CommentCount)
	next.ShareCount = maxInt(prev.ShareCount, next.ShareCount)
	next.CollectCount = maxInt(prev.CollectCount, next.CollectCount)
	if next.FinishRate == 0 {
		next.FinishRate = prev.FinishRate
	}
	if next.FinishRate5s == 0 {
		next.FinishRate5s = prev.FinishRate5s
	}
	if next.BounceRate2s == 0 {
		next.BounceRate2s = prev.BounceRate2s
	}
	if next.AvgPlaySec == 0 {
		next.AvgPlaySec = prev.AvgPlaySec
	}
	if next.AvgViewProportion == 0 {
		next.AvgViewProportion = prev.AvgViewProportion
	}
	if next.FanViewProportion == 0 {
		next.FanViewProportion = prev.FanViewProportion
	}
	next.CoverShow = maxInt(prev.CoverShow, next.CoverShow)
	next.HomepageVisits = maxInt(prev.HomepageVisits, next.HomepageVisits)
	return next
}

func parseWorkStatus(m map[string]any) string {
	if s := firstStr(m, "status_text", "audit_status_text"); s != "" {
		return s
	}
	if st, ok := m["status"].(map[string]any); ok {
		if pv := firstInt(st, "private_status"); pv == 1 {
			return "私密"
		}
		if pv := firstInt(st, "private_status"); pv == 2 {
			return "好友可见"
		}
		if rv := firstInt(st, "is_reviewing"); rv == 1 {
			return "审核中"
		}
		if pr, ok := st["is_private"].(bool); ok && pr {
			return "私密"
		}
	}
	return "已发布"
}

func parseTimestamp(v any) string {
	switch t := v.(type) {
	case json.Number:
		if n, err := t.Int64(); err == nil && n > 0 {
			if n > 1e12 {
				n /= 1000
			}
			return time.Unix(n, 0).Format("2006-01-02 15:04")
		}
		return ""
	case float64:
		if t <= 0 {
			return ""
		}
		sec := int64(t)
		if sec > 1e12 {
			sec /= 1000
		}
		return time.Unix(sec, 0).Format("2006-01-02 15:04")
	case string:
		s := strings.TrimSpace(t)
		if s == "" {
			return ""
		}
		if n, err := strconv.ParseInt(s, 10, 64); err == nil && n > 1e8 {
			if n > 1e12 {
				n /= 1000
			}
			return time.Unix(n, 0).Format("2006-01-02 15:04")
		}
		return s
	default:
		return ""
	}
}

func firstStr(m map[string]any, keys ...string) string {
	for _, k := range keys {
		val, ok := m[k]
		if !ok || val == nil {
			continue
		}
		switch t := val.(type) {
		case string:
			if s := strings.TrimSpace(t); s != "" {
				return s
			}
		case json.Number:
			if s := strings.TrimSpace(t.String()); s != "" {
				return s
			}
		case float64:
			if t > 0 {
				return strconv.FormatInt(int64(t), 10)
			}
		}
	}
	return ""
}

func firstURL(m map[string]any, keys ...string) string {
	for _, k := range keys {
		val, ok := m[k]
		if !ok || val == nil {
			continue
		}
		switch t := val.(type) {
		case string:
			if strings.HasPrefix(t, "http") {
				return t
			}
		case map[string]any:
			if arr, ok := t["url_list"].([]any); ok {
				for _, item := range arr {
					if s, ok := item.(string); ok && strings.HasPrefix(s, "http") {
						return s
					}
				}
			}
		}
	}
	return ""
}

func firstInt(m map[string]any, keys ...string) int64 {
	for _, k := range keys {
		val, ok := m[k]
		if !ok || val == nil {
			continue
		}
		switch t := val.(type) {
		case json.Number:
			if n, err := t.Int64(); err == nil {
				return n
			}
			if f, err := t.Float64(); err == nil {
				return int64(f)
			}
		case float64:
			return int64(t)
		case string:
			s := strings.TrimSpace(t)
			if s == "" {
				continue
			}
			if n, err := strconv.ParseInt(s, 10, 64); err == nil {
				return n
			}
			if f, err := strconv.ParseFloat(s, 64); err == nil {
				return int64(f)
			}
		}
	}
	return 0
}

func firstFloat(m map[string]any, keys ...string) float64 {
	for _, k := range keys {
		val, ok := m[k]
		if !ok || val == nil {
			continue
		}
		switch t := val.(type) {
		case json.Number:
			if f, err := t.Float64(); err == nil {
				return f
			}
		case float64:
			return t
		case string:
			if f, err := strconv.ParseFloat(strings.TrimSpace(t), 64); err == nil {
				return f
			}
		}
	}
	return 0
}

func maxInt(a, b int64) int64 {
	if a >= b {
		return a
	}
	return b
}
