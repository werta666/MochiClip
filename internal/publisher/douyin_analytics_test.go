package publisher

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseDouyinCapturedJSON(t *testing.T) {
	var snap AccountSnapshotData
	works := make(map[string]AccountWorkData)

	// 1. Recommended hot feed MUST be ignored!
	hotJSON := `{"aweme_list":[{"aweme_id":"999999999999","desc":"推荐视频不应入库","statistics":{"digg_count":999999,"play_count":8888888}}]}`
	parseDouyinCapturedJSON("https://creator.douyin.com/aweme/v1/web/douyin/select/hot/item/list/", []byte(hotJSON), &snap, works)
	if len(works) != 0 {
		t.Fatalf("expected recommended hot feed ignored, got %+v", works)
	}

	// 2. Profile (note string total_favorited)
	profileJSON := `{"user":{"nickname":"PandaCC","unique_id":"43524866699","avatar_thumb":{"url_list":["https://p3.douyinpic.com/a.jpg"]},"signature":"专注效率工具","follower_count":45,"following_count":622,"total_favorited":"133","aweme_count":6}}`
	parseDouyinCapturedJSON("https://creator.douyin.com/web/api/media/user/info/", []byte(profileJSON), &snap, works)

	// 3. Dashboard metrics (real Douyin format)
	dashJSON := `{"metrics":[{"english_metric_name":"play_cnt","metric_value":1205},{"english_metric_name":"digg_cnt","metric_value":33},{"english_metric_name":"homepage_view_cnt","metric_value":4},{"english_metric_name":"new_fans_cnt","metric_value":2}]}`
	parseDouyinCapturedJSON("https://creator.douyin.com/janus/douyin/creator/data/overview/dashboard/fans", []byte(dashJSON), &snap, works)

	// 4. Real Creator Center pc/work_list format (items + aweme_list with exact string IDs, private status, completion_rate, avg_view_second)
	workListJSON := `{
		"items": [
			{"id":"7703751570944719539","description":"萌物 测试","create_time":"1793669437","video_info":{"duration":"12100"},"cover":{"url_list":["https://p5.douyinpic.com/c1.jpg"]},"metrics":{"view_count":"0","like_count":"5","comment_count":"2","share_count":"0","favorite_count":"0","completion_rate":"0.147541","avg_view_second":"4.788945"}},
			{"id":"7387376572593900850","description":"海边日落","create_time":"1720007640","video_info":{"duration":"6000"},"cover":{"url_list":["https://p5.douyinpic.com/c2.jpg"]},"metrics":{"view_count":"1258","like_count":"14","comment_count":"2","share_count":"0","favorite_count":"0"}}
		],
		"aweme_list": [
			{"aweme_id":"7703751570944719539","desc":"萌物 测试","status":{"private_status":1},"statistics":{"digg_count":5,"comment_count":2}},
			{"aweme_id":"7387376572593900850","desc":"海边日落","status":{"private_status":0},"statistics":{"digg_count":14,"comment_count":2}}
		]
	}`
	parseDouyinCapturedJSON("https://creator.douyin.com/janus/douyin/creator/pc/work_list", []byte(workListJSON), &snap, works)

	if snap.Nickname != "PandaCC" || snap.TotalLiked != 133 || snap.FollowerCount != 45 {
		t.Fatalf("profile parse mismatch: %+v", snap)
	}
	if snap.RecentPlayCount != 1205 || snap.ProfileVisits != 4 || snap.RecentFansDelta != 2 {
		t.Fatalf("dashboard parse mismatch: %+v", snap)
	}
	if len(works) != 2 {
		t.Fatalf("expected 2 own works, got %d: %+v", len(works), works)
	}
	priv := works["7703751570944719539"]
	if priv.StatusText != "私密" || priv.FinishRate != 14.75 || priv.AvgPlaySec != 4.8 || priv.DurationSec != 12.1 {
		t.Fatalf("private work parse mismatch: %+v", priv)
	}
	pub := works["7387376572593900850"]
	if pub.PlayCount != 1258 || pub.LikeCount != 14 || pub.StatusText != "已发布" {
		t.Fatalf("public work parse mismatch: %+v", pub)
	}
}

func TestFetchAccountAnalytics_DouyinCDPIntegration(t *testing.T) {
	tmp := t.TempDir()
	pub := NewNativeRodPublisher(tmp, "", true, "")
	if st := pub.CheckSetup(context.Background()); !st.Ready {
		t.Skipf("no browser available: %s", st.Message)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/web/api/media/user/info/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"user":{"nickname":"本地CDP测试号","unique_id":"cdp_test","follower_count":9900,"following_count":12,"total_favorited":"45000","aweme_count":2}}`))
	})
	mux.HandleFunc("/aweme/v1/web/douyin/select/hot/item/list/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"aweme_list":[{"aweme_id":"888888888","desc":"推荐脏数据","statistics":{"digg_count":999999}}]}`))
	})
	mux.HandleFunc("/janus/douyin/creator/pc/work_list", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"id":"7387376572593900850","description":"本人公开作品A","create_time":"1720007640","metrics":{"view_count":"1258","like_count":"14","comment_count":"2","share_count":"1","favorite_count":"3","completion_rate":"0.28","avg_view_second":"6.4"}}],"aweme_list":[{"aweme_id":"7387376572593900850","status":{"private_status":0}}]}`))
	})
	mux.HandleFunc("/janus/douyin/creator/data/overview/dashboard", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"metrics":[{"english_metric_name":"play_cnt","metric_value":1258},{"english_metric_name":"new_fans_cnt","metric_value":12},{"english_metric_name":"homepage_view_cnt","metric_value":45}]}`))
	})
	mux.HandleFunc("/home", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html><body>home<script>fetch('/web/api/media/user/info/');fetch('/aweme/v1/web/douyin/select/hot/item/list/');</script></body></html>`))
	})
	mux.HandleFunc("/manage", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html><body>manage<script>fetch('/janus/douyin/creator/pc/work_list');</script></body></html>`))
	})
	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html><body>stats<script>fetch('/janus/douyin/creator/data/overview/dashboard');</script></body></html>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	cookieFile := filepath.Join(tmp, "cookies", "douyin_acc-test.json")
	_ = os.MkdirAll(filepath.Dir(cookieFile), 0o755)
	_ = os.WriteFile(cookieFile, []byte(`[{"name":"sessionid","value":"demo","domain":"127.0.0.1","path":"/"}]`), 0o600)

	pub.mu.Lock()
	pub.analyticsOverrides["douyin"] = [3]string{srv.URL + "/home", srv.URL + "/manage", srv.URL + "/stats"}
	pub.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	res, err := pub.FetchAccountAnalytics(ctx, "acc-test", "douyin", cookieFile, nil)
	if err != nil {
		t.Fatalf("FetchAccountAnalytics failed: %v", err)
	}
	if res.Snapshot.Nickname != "本地CDP测试号" || res.Snapshot.TotalLiked != 45000 {
		t.Fatalf("unexpected snapshot: %+v", res.Snapshot)
	}
	if len(res.Works) != 1 || res.Works[0].WorkID != "7387376572593900850" || res.Works[0].PlayCount != 1258 {
		t.Fatalf("unexpected works: %+v", res.Works)
	}
	if res.Snapshot.RecentFansDelta != 12 || res.Snapshot.ProfileVisits != 45 {
		t.Fatalf("unexpected overview stats: %+v", res.Snapshot)
	}
}

func TestMultiPlatformParsersAndHotTrends(t *testing.T) {
	for _, p := range []string{"douyin", "xiaohongshu", "tencent"} {
		if !SupportsAnalytics(p) {
			t.Fatalf("expected SupportsAnalytics(%q)=true", p)
		}
	}

	// Billboard parser
	bill, err := parseDouyinBillboardJSON([]byte(`{"word_list":[{"word":"冬至糯叽叽","hot_value":12249913,"label":3,"position":1}]}`))
	if err != nil || len(bill) != 1 || bill[0].Label != "热" || bill[0].HotValue != 12249913 {
		t.Fatalf("billboard parse mismatch: %+v err=%v", bill, err)
	}

	// Hot treasure items parser
	hot := parseDouyinHotItems([]byte(`{"aweme_list":[{"aweme_id":"12345","desc":"爆款测试","author":{"nickname":"达人A"},"statistics":{"digg_count":88888}}]}`))
	if len(hot) != 1 || hot[0].AuthorName != "达人A" || hot[0].LikeCount != 88888 {
		t.Fatalf("hot items parse mismatch: %+v", hot)
	}

	// Douhot real API parsers (hot_search/query_list + challenge_billboard + video_billboard)
	dhSearch := parseDouhotCapturedJSON(
		"https://douhot.douyin.com/douhot/v1/dashboard/hot_search/query_list",
		[]byte(`{"code":0,"data":{"search_list":[{"key_word":"情感共鸣","search_score":3999964,"trends":[{"date":"20261219","value":3999964}]}]}}`),
		0,
	)
	if len(dhSearch) != 1 || dhSearch[0].BoardName != "搜索榜" || dhSearch[0].TimeText != "2026-12-19" {
		t.Fatalf("douhot search parse mismatch: %+v", dhSearch)
	}
	dhTopic := parseDouhotCapturedJSON(
		"https://douhot.douyin.com/douhot/v1/material/challenge_billboard",
		[]byte(`{"code":0,"data":{"objs":[{"challenge_id":"1613473035081731","challenge_name":"两性情感","score":1349079,"trends":[{"date":"20261219","value":1349079}]}]}}`),
		0,
	)
	if len(dhTopic) != 1 || dhTopic[0].BoardName != "话题榜" || dhTopic[0].Title != "#两性情感" {
		t.Fatalf("douhot topic parse mismatch: %+v", dhTopic)
	}
	dhVid := parseDouhotCapturedJSON(
		"https://douhot.douyin.com/douhot/v1/material/video_billboard",
		[]byte(`{"code":0,"data":{"objs":[{"item_id":"7717982773773343962","item_title":"二创配音","nick_name":"是软软呀","play_cnt":4428533,"publish_time":1797067646}]}}`),
		1,
	)
	if len(dhVid) != 1 || dhVid[0].BoardName != "低粉爆款榜" || dhVid[0].HotValue != 4428533 || dhVid[0].AuthorName != "是软软呀" {
		t.Fatalf("douhot video parse mismatch: %+v", dhVid)
	}

	// Douyin extra retention fields
	var dySnap AccountSnapshotData
	dyWorks := make(map[string]AccountWorkData)
	parseDouyinCapturedJSON(
		"https://creator.douyin.com/janus/douyin/creator/pc/work_list",
		[]byte(`{"items":[{"id":"7703751570944719539","description":"留存测试","create_time":"1793669437","metrics":{"completion_rate":"0.1475","completion_rate_5s":"0.3115","bounce_rate_2s":"0.4472","avg_view_proportion":"0.3958","fan_view_proportion":"0.2152","cover_show":"12","homepage_visit_count":"9","avg_view_second":"4.8"}}]}`),
		&dySnap, dyWorks,
	)
	dw := dyWorks["7703751570944719539"]
	if dw.BounceRate2s != 44.72 || dw.FinishRate5s != 31.15 || dw.FanViewProportion != 21.52 || dw.CoverShow != 12 || dw.HomepageVisits != 9 {
		t.Fatalf("douyin retention parse mismatch: %+v", dw)
	}

	// Xiaohongshu parser
	var xhsSnap AccountSnapshotData
	xhsWorks := make(map[string]AccountWorkData)
	parseXHSCapturedJSON("https://creator.xiaohongshu.com/api/galaxy/creator/user/info", []byte(`{"data":{"nickname":"小红书博主","red_id":"xhs_99","fans_count":3200,"notes_count":18}}`), &xhsSnap, xhsWorks)
	parseXHSCapturedJSON("https://creator.xiaohongshu.com/api/galaxy/creator/note/user/posted", []byte(`{"data":{"notes":[{"id":"note12345","display_title":"极简桌面改造","view_count":5400,"likes":310,"collected_count":180,"comments_count":22,"shared_count":15,"time":1730000000}]}}`), &xhsSnap, xhsWorks)
	if xhsSnap.Nickname != "小红书博主" || xhsSnap.FollowerCount != 3200 || len(xhsWorks) != 1 || xhsWorks["note12345"].CollectCount != 180 {
		t.Fatalf("xhs parse mismatch: snap=%+v works=%+v", xhsSnap, xhsWorks)
	}

	// WeChat Channels parser
	var txSnap AccountSnapshotData
	txWorks := make(map[string]AccountWorkData)
	parseTencentCapturedJSON("https://channels.weixin.qq.com/cgi-bin/mmfinderassistant-bin/auth/auth_data", []byte(`{"data":{"finderUser":{"nickname":"视频号测试","uniqId":"sph_1","fansCount":1500,"feedsCount":9}}}`), &txSnap, txWorks)
	parseTencentCapturedJSON("https://channels.weixin.qq.com/cgi-bin/mmfinderassistant-bin/post/post_list", []byte(`{"data":{"list":[{"objectId":"obj999","desc":{"description":"视频号作品A"},"readCount":2100,"likeCount":88,"commentCount":11,"forwardCount":7,"favCount":19,"createTime":1730000000}]}}`), &txSnap, txWorks)
	if txSnap.Nickname != "视频号测试" || txSnap.FollowerCount != 1500 || len(txWorks) != 1 || txWorks["obj999"].PlayCount != 2100 {
		t.Fatalf("tencent parse mismatch: snap=%+v works=%+v", txSnap, txWorks)
	}
}
