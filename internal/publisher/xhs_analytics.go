package publisher

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

const (
	xhsHomeURL  = "https://creator.xiaohongshu.com/new/home"
	xhsNotesURL = "https://creator.xiaohongshu.com/new/note-manager"
	xhsStatsURL = "https://creator.xiaohongshu.com/statistics/account"
)

func fetchXHSAnalytics(
	ctx context.Context,
	page *rod.Page,
	overrides [3]string,
	logf func(string),
) (*AnalyticsResult, error) {
	homeURL, notesURL, statsURL := xhsHomeURL, xhsNotesURL, xhsStatsURL
	if strings.TrimSpace(overrides[0]) != "" {
		homeURL = overrides[0]
	}
	if strings.TrimSpace(overrides[1]) != "" {
		notesURL = overrides[1]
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
	stop := page.EachEvent(
		func(e *proto.NetworkResponseReceived) {
			if e == nil || e.Response == nil || e.Response.Status < 200 || e.Response.Status >= 300 {
				return
			}
			u := e.Response.URL
			if !isXHSEndpoint(u) {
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
			delete(pending, e.RequestID)
			mu.Unlock()
			if !ok {
				return
			}
			resp, err := proto.NetworkGetResponseBody{RequestID: e.RequestID}.Call(page)
			if err != nil || resp == nil || resp.Base64Encoded || len(resp.Body) == 0 {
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
	go stop()

	spec, _ := GetPlatform("xiaohongshu")
	logf("正在打开小红书创作服务平台首页…")
	if err := page.Navigate(homeURL); err != nil {
		return nil, fmt.Errorf("打开小红书创作中心失败: %w", err)
	}
	_ = page.WaitLoad()
	humanSleep(2400, 3400)
	if err := checkLoginRedirect(page, spec); err != nil {
		return nil, ErrAuthExpired
	}

	logf("正在采集小红书笔记管理列表…")
	if err := page.Navigate(notesURL); err != nil {
		return nil, fmt.Errorf("打开小红书笔记管理页失败: %w", err)
	}
	_ = page.WaitLoad()
	humanSleep(2400, 3400)
	if err := checkLoginRedirect(page, spec); err != nil {
		return nil, ErrAuthExpired
	}
	_, _ = page.Eval(`() => window.scrollBy(0, 600)`)
	humanSleep(1200, 1800)

	logf("正在同步小红书账号数据概览…")
	if err := page.Navigate(statsURL); err == nil {
		_ = page.WaitLoad()
		humanSleep(1800, 2600)
	}
	select {
	case <-ctx.Done():
	case <-time.After(600 * time.Millisecond):
	}

	mu.Lock()
	snapshot := append([]capturedBody(nil), bodies...)
	mu.Unlock()

	res := &AnalyticsResult{
		Works:    []AccountWorkData{},
		HotItems: []HotTrendData{},
		Warnings: []string{},
	}
	workMap := make(map[string]AccountWorkData)
	for _, cb := range snapshot {
		parseXHSCapturedJSON(cb.url, cb.body, &res.Snapshot, workMap)
	}
	for _, w := range workMap {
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
		for _, w := range res.Works {
			res.Snapshot.RecentPlayCount += w.PlayCount
			res.Snapshot.RecentLikeCount += w.LikeCount
			res.Snapshot.RecentCommentCount += w.CommentCount
			res.Snapshot.RecentShareCount += w.ShareCount
		}
	}
	if res.Snapshot.Nickname == "" && len(res.Works) == 0 && res.Snapshot.FollowerCount == 0 {
		res.Warnings = append(res.Warnings, "未捕获到小红书创作者数据接口；请确认已在发布中心扫码登录，或联系更新最新接口规则")
	}
	logf(fmt.Sprintf("小红书同步完成：账号 %s，捕获笔记 %d 条", fallbackLabel(res.Snapshot.Nickname), len(res.Works)))
	return res, nil
}

func isXHSEndpoint(u string) bool {
	lu := strings.ToLower(u)
	if !strings.Contains(lu, "xiaohongshu.com") {
		return false
	}
	return strings.Contains(lu, "/user/info") ||
		strings.Contains(lu, "/note/user/posted") ||
		strings.Contains(lu, "/note/manager") ||
		strings.Contains(lu, "/data/overview") ||
		strings.Contains(lu, "/statistics/") ||
		strings.Contains(lu, "/galaxy/creator/")
}

func parseXHSCapturedJSON(url string, raw []byte, snap *AccountSnapshotData, works map[string]AccountWorkData) {
	lu := strings.ToLower(url)
	if !isXHSEndpoint(lu) {
		return
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var root map[string]any
	if err := dec.Decode(&root); err != nil {
		return
	}
	data := root
	if sub, ok := root["data"].(map[string]any); ok {
		data = sub
	}

	// Profile detection
	u := data
	for _, k := range []string{"user_info", "user", "basic_info"} {
		if sub, ok := data[k].(map[string]any); ok {
			u = sub
			break
		}
	}
	if strings.Contains(lu, "/user/info") || strings.Contains(lu, "account") {
		if v := firstStr(u, "nickname", "user_name", "name"); v != "" && snap.Nickname == "" {
			snap.Nickname = v
		}
		if v := firstStr(u, "red_id", "unique_id", "user_id"); v != "" && snap.UniqueID == "" {
			snap.UniqueID = v
		}
		if v := firstURL(u, "imageb", "avatar", "images", "avatar_url"); v != "" && snap.AvatarURL == "" {
			snap.AvatarURL = v
		}
		if v := firstStr(u, "desc", "signature"); v != "" && snap.Signature == "" && len([]rune(v)) <= 200 {
			snap.Signature = v
		}
		snap.FollowerCount = maxInt(snap.FollowerCount, firstInt(u, "fans_count", "follower_count", "fans"))
		snap.FollowingCount = maxInt(snap.FollowingCount, firstInt(u, "follow_count", "following_count", "follows"))
		snap.TotalLiked = maxInt(snap.TotalLiked, firstInt(u, "liked_count", "interaction_count", "likes"))
		snap.WorkCount = maxInt(snap.WorkCount, firstInt(u, "notes_count", "note_count", "work_count"))
	}

	// Overview stats
	if strings.Contains(lu, "overview") || strings.Contains(lu, "statistics") || strings.Contains(lu, "data") {
		snap.RecentPlayCount = maxInt(snap.RecentPlayCount, firstInt(data, "view_count", "imp_count", "read_count", "views"))
		snap.RecentLikeCount = maxInt(snap.RecentLikeCount, firstInt(data, "like_count", "likes", "liked_count"))
		snap.RecentCommentCount = maxInt(snap.RecentCommentCount, firstInt(data, "comment_count", "comments"))
		snap.RecentShareCount = maxInt(snap.RecentShareCount, firstInt(data, "share_count", "shares"))
		snap.ProfileVisits = maxInt(snap.ProfileVisits, firstInt(data, "profile_visit_count", "home_visit_count", "homepage_views"))
		if n := firstInt(data, "fans_rise_count", "net_fans", "new_fans_count"); n != 0 && snap.RecentFansDelta == 0 {
			snap.RecentFansDelta = n
		}
	}

	// Notes list extraction
	for _, key := range []string{"notes", "note_list", "items", "list"} {
		arr, ok := data[key].([]any)
		if !ok {
			continue
		}
		for _, elem := range arr {
			it, ok := elem.(map[string]any)
			if !ok {
				continue
			}
			id := firstStr(it, "id", "note_id", "noteId")
			if id == "" || len(id) < 4 {
				continue
			}
			title := firstStr(it, "display_title", "title", "desc")
			if title == "" {
				continue
			}
			w := AccountWorkData{
				WorkID:       id,
				Title:        title,
				CoverURL:     firstURL(it, "cover", "images_list", "cover_url"),
				PublishedAt:  parseTimestamp(it["time"]),
				StatusText:   parseXHSNoteStatus(it),
				PlayCount:    firstInt(it, "view_count", "read_count", "views", "imp_count"),
				LikeCount:    firstInt(it, "likes", "like_count", "liked_count"),
				CommentCount: firstInt(it, "comments_count", "comment_count", "comments"),
				ShareCount:   firstInt(it, "shared_count", "share_count", "shares"),
				CollectCount: firstInt(it, "collected_count", "collect_count", "collects"),
				CoverShow:    firstInt(it, "imp_count", "expose_count"),
			}
			if w.PublishedAt == "" {
				w.PublishedAt = parseTimestamp(it["create_time"])
			}
			if img, ok := it["cover"].(map[string]any); ok && w.CoverURL == "" {
				w.CoverURL = firstURL(img, "url", "url_default", "info_list")
			}
			if prev, exists := works[w.WorkID]; exists {
				works[w.WorkID] = mergeWork(prev, w)
			} else {
				works[w.WorkID] = w
			}
		}
	}
}

func parseXHSNoteStatus(m map[string]any) string {
	if s := firstStr(m, "audit_status_desc", "status_text"); s != "" {
		return s
	}
	if level := firstInt(m, "level"); level == 4 {
		return "私密"
	}
	return "已发布"
}
