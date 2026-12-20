package publisher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// ErrAuthExpired indicates the account session redirected to login or lacks valid credentials.
var ErrAuthExpired = errors.New("账号登录态已失效，请前往发布中心重新扫码登录")

// AccountSnapshotData holds platform-agnostic profile & overview metrics returned by CDP capture.
type AccountSnapshotData struct {
	Platform           string `json:"platform"`
	Nickname           string `json:"nickname"`
	UniqueID           string `json:"uniqueID"`
	AvatarURL          string `json:"avatarURL"`
	Signature          string `json:"signature"`
	FollowerCount      int64  `json:"followerCount"`
	FollowingCount     int64  `json:"followingCount"`
	TotalLiked         int64  `json:"totalLiked"`
	WorkCount          int64  `json:"workCount"`
	RecentPlayCount    int64  `json:"recentPlayCount"`
	RecentLikeCount    int64  `json:"recentLikeCount"`
	RecentCommentCount int64  `json:"recentCommentCount"`
	RecentShareCount   int64  `json:"recentShareCount"`
	RecentFansDelta    int64  `json:"recentFansDelta"`
	ProfileVisits      int64  `json:"profileVisits"`
	FetchedAt          string `json:"fetchedAt"`
}

// AccountWorkData holds per-work analytics returned by CDP capture.
type AccountWorkData struct {
	WorkID       string  `json:"workID"`
	Title        string  `json:"title"`
	CoverURL     string  `json:"coverURL"`
	ShareURL     string  `json:"shareURL"`
	PublishedAt  string  `json:"publishedAt"`
	DurationSec  float64 `json:"durationSec"`
	StatusText   string  `json:"statusText"`
	PlayCount    int64   `json:"playCount"`
	LikeCount    int64   `json:"likeCount"`
	CommentCount int64   `json:"commentCount"`
	ShareCount   int64   `json:"shareCount"`
	CollectCount int64   `json:"collectCount"`
	FinishRate        float64 `json:"finishRate"`
	FinishRate5s      float64 `json:"finishRate5s"`
	BounceRate2s      float64 `json:"bounceRate2s"`
	AvgPlaySec        float64 `json:"avgPlaySec"`
	AvgViewProportion float64 `json:"avgViewProportion"`
	FanViewProportion float64 `json:"fanViewProportion"`
	CoverShow         int64   `json:"coverShow"`
	HomepageVisits    int64   `json:"homepageVisits"`
}

// HotTrendData represents a trending keyword or featured hot creator video.
type HotTrendData struct {
	Source     string `json:"source"`
	RankIdx    int    `json:"rankIdx"`
	Title      string `json:"title"`
	HotValue   int64  `json:"hotValue"`
	Label      string `json:"label"`
	BoardName  string `json:"boardName"`
	TimeText   string `json:"timeText"`
	CoverURL   string `json:"coverURL"`
	AuthorName string `json:"authorName"`
	LikeCount  int64  `json:"likeCount"`
	TargetURL  string `json:"targetURL"`
	FetchedAt  string `json:"fetchedAt"`
}

// AnalyticsResult groups synced account metrics, recent works, optional hot items, and non-fatal warnings.
type AnalyticsResult struct {
	Snapshot AccountSnapshotData `json:"snapshot"`
	Works    []AccountWorkData   `json:"works"`
	HotItems []HotTrendData      `json:"hotItems"`
	Warnings []string            `json:"warnings"`
}

// SupportsAnalytics reports whether native analytics sync is implemented for platform.
func SupportsAnalytics(platform string) bool {
	switch NormalizePlatform(platform) {
	case "douyin", "xiaohongshu", "tencent":
		return true
	default:
		return false
	}
}

// FetchAccountAnalytics launches an isolated headless browser using the account's saved profile
// and cookie backup, captures authenticated Creator Center JSON responses, and parses account
// profile & work analytics without reverse-engineering request signatures.
func (n *NativeRodPublisher) FetchAccountAnalytics(
	ctx context.Context,
	accountID, platform, cookiePath string,
	onLog func(string),
) (*AnalyticsResult, error) {
	logf := func(msg string) {
		if onLog != nil {
			onLog(msg)
		}
	}
	norm := NormalizePlatform(platform)
	if !SupportsAnalytics(norm) {
		spec, _ := GetPlatform(norm)
		return nil, fmt.Errorf("平台「%s」暂未适配数据分析，当前第一版已支持抖音", spec.Name)
	}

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
		return nil, ErrAuthExpired
	}

	unlock := n.lockProfile(accountID)
	defer unlock()

	runCtx, cancel := context.WithTimeout(ctx, 75*time.Second)
	defer cancel()

	logf("正在启动无头浏览器加载账号凭证…")
	browser, cleanup, err := n.launchBrowser(runCtx, pDir, true)
	if err != nil {
		return nil, fmt.Errorf("启动浏览器失败: %w", err)
	}
	defer cleanup()

	page, err := newStealthPage(browser)
	if err != nil {
		return nil, fmt.Errorf("创建分析页面失败: %w", err)
	}
	_ = loadCookies(page, cookiePath)

	n.mu.Lock()
	overrides := n.analyticsOverrides[norm]
	n.mu.Unlock()

	var res *AnalyticsResult
	switch norm {
	case "douyin":
		res, err = fetchDouyinAnalytics(runCtx, page, overrides, logf)
	case "xiaohongshu":
		res, err = fetchXHSAnalytics(runCtx, page, overrides, logf)
	case "tencent":
		res, err = fetchTencentAnalytics(runCtx, page, overrides, logf)
	default:
		return nil, fmt.Errorf("暂不支持平台 %s 的数据分析", norm)
	}
	if err != nil {
		return nil, err
	}
	res.Snapshot.Platform = norm
	res.Snapshot.FetchedAt = time.Now().Format(time.RFC3339)
	_ = saveCookies(page, cookiePath)
	return res, nil
}
