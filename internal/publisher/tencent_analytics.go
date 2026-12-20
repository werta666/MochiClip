package publisher

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

const (
	tencentHomeURL  = "https://channels.weixin.qq.com/platform"
	tencentPostsURL = "https://channels.weixin.qq.com/platform/post/list"
	tencentStatsURL = "https://channels.weixin.qq.com/platform/statistic/finder"
)

func fetchTencentAnalytics(
	ctx context.Context,
	page *rod.Page,
	overrides [3]string,
	logf func(string),
) (*AnalyticsResult, error) {
	homeURL, postsURL, statsURL := tencentHomeURL, tencentPostsURL, tencentStatsURL
	if strings.TrimSpace(overrides[0]) != "" {
		homeURL = overrides[0]
	}
	if strings.TrimSpace(overrides[1]) != "" {
		postsURL = overrides[1]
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
			if !isTencentAnalyticsEndpoint(u) {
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

	spec, _ := GetPlatform("tencent")
	logf("正在打开微信视频号助手首页…")
	if err := page.Navigate(homeURL); err != nil {
		return nil, fmt.Errorf("打开视频号助手失败: %w", err)
	}
	_ = page.WaitLoad()
	humanSleep(2400, 3400)
	if err := checkLoginRedirect(page, spec); err != nil {
		return nil, ErrAuthExpired
	}

	logf("正在采集视频号内容列表…")
	if err := page.Navigate(postsURL); err != nil {
		return nil, fmt.Errorf("打开视频号作品页失败: %w", err)
	}
	_ = page.WaitLoad()
	humanSleep(2400, 3400)
	if err := checkLoginRedirect(page, spec); err != nil {
		return nil, ErrAuthExpired
	}
	_, _ = page.Eval(`() => window.scrollBy(0, 600)`)
	humanSleep(1200, 1800)

	logf("正在同步视频号数据中心…")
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
		parseTencentCapturedJSON(cb.url, cb.body, &res.Snapshot, workMap)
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
		res.Warnings = append(res.Warnings, "未捕获到视频号助手接口数据；请确认已在发布中心扫码登录，或联系更新最新接口规则")
	}
	logf(fmt.Sprintf("视频号同步完成：账号 %s，捕获动态 %d 条", fallbackLabel(res.Snapshot.Nickname), len(res.Works)))
	return res, nil
}

func isTencentAnalyticsEndpoint(u string) bool {
	lu := strings.ToLower(u)
	if !strings.Contains(lu, "channels.weixin.qq.com") {
		return false
	}
	return strings.Contains(lu, "/cgi-bin/mmfinderassistant-bin/auth/auth_data") ||
		strings.Contains(lu, "/cgi-bin/mmfinderassistant-bin/post/post_list") ||
		strings.Contains(lu, "/cgi-bin/mmfinderassistant-bin/statistic/") ||
		strings.Contains(lu, "/cgi-bin/mmfinderassistant-bin/finder/")
}

func parseTencentCapturedJSON(url string, raw []byte, snap *AccountSnapshotData, works map[string]AccountWorkData) {
	lu := strings.ToLower(url)
	if !isTencentAnalyticsEndpoint(lu) {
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

	// Profile from auth_data / finderUser
	if fu, ok := data["finderUser"].(map[string]any); ok {
		if v := firstStr(fu, "nickname"); v != "" {
			snap.Nickname = v
		}
		if v := firstStr(fu, "uniqId", "username"); v != "" {
			snap.UniqueID = v
		}
		if v := firstURL(fu, "headImgUrl"); v != "" {
			snap.AvatarURL = v
		}
		if v := firstStr(fu, "signature"); v != "" && len([]rune(v)) <= 200 {
			snap.Signature = v
		}
		snap.FollowerCount = maxInt(snap.FollowerCount, firstInt(fu, "fansCount"))
		snap.WorkCount = maxInt(snap.WorkCount, firstInt(fu, "feedsCount"))
	}

	// Statistic overview
	if strings.Contains(lu, "/statistic/") {
		snap.RecentPlayCount = maxInt(snap.RecentPlayCount, firstInt(data, "readCount", "browseCount", "playCount"))
		snap.RecentLikeCount = maxInt(snap.RecentLikeCount, firstInt(data, "likeCount", "thumbUpCount"))
		snap.RecentCommentCount = maxInt(snap.RecentCommentCount, firstInt(data, "commentCount"))
		snap.RecentShareCount = maxInt(snap.RecentShareCount, firstInt(data, "forwardCount", "shareCount"))
		if n := firstInt(data, "fansAddCount", "newFansCount"); n != 0 && snap.RecentFansDelta == 0 {
			snap.RecentFansDelta = n
		}
		snap.ProfileVisits = maxInt(snap.ProfileVisits, firstInt(data, "profileBrowseCount", "homepageVisitCount"))
	}

	// Posts list from post/post_list
	if arr, ok := data["list"].([]any); ok {
		for _, elem := range arr {
			it, ok := elem.(map[string]any)
			if !ok {
				continue
			}
			id := firstStr(it, "objectId", "id")
			if id == "" {
				continue
			}
			title := firstStr(it, "desc", "description")
			if desc, ok := it["desc"].(map[string]any); ok {
				title = firstStr(desc, "description")
				if title == "" {
					title = firstStr(desc, "shortTitle")
				}
			}
			if title == "" {
				title = "未命名动态"
			}
			cover := firstURL(it, "coverUrl", "thumbUrl")
			var durSec float64
			if desc, ok := it["desc"].(map[string]any); ok {
				if media, ok := desc["media"].([]any); ok && len(media) > 0 {
					if m0, ok := media[0].(map[string]any); ok {
						if cover == "" {
							cover = firstURL(m0, "coverUrl", "thumbUrl")
						}
						dur := firstFloat(m0, "videoPlayLen")
						if dur > 1000 {
							dur /= 1000
						}
						durSec = math.Round(dur*10) / 10
					}
				}
			}
			w := AccountWorkData{
				WorkID:       id,
				Title:        strings.TrimSpace(title),
				CoverURL:     cover,
				PublishedAt:  parseTimestamp(it["createTime"]),
				DurationSec:  durSec,
				StatusText:   "已发布",
				PlayCount:    firstInt(it, "readCount", "browseCount", "playCount"),
				LikeCount:    firstInt(it, "likeCount", "favCount"),
				CommentCount: firstInt(it, "commentCount"),
				ShareCount:   firstInt(it, "forwardCount", "shareCount"),
				CollectCount: firstInt(it, "favCount", "collectCount"),
			}
			if prev, exists := works[w.WorkID]; exists {
				works[w.WorkID] = mergeWork(prev, w)
			} else {
				works[w.WorkID] = w
			}
		}
	}
}
