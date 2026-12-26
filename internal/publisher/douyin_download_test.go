package publisher

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDouyinURLHelpersAndWatermarkStrip(t *testing.T) {
	share := "2.84 复制打开抖音，看看【小狗开饭啦】 https://v.douyin.com/iABC123/ 更多精彩。"
	if got := ExtractURLFromText(share); got != "https://v.douyin.com/iABC123/" {
		t.Fatalf("ExtractURLFromText = %q", got)
	}

	wm := "https://aweme.snssdk.com/aweme/v1/playwm/?video_id=v0200&ratio=1080p"
	want := "https://aweme.snssdk.com/aweme/v1/play/?video_id=v0200&ratio=1080p"
	if got := StripDouyinWatermark(wm); got != want {
		t.Fatalf("StripDouyinWatermark = %q, want %q", got, want)
	}

	if !IsDirectVideoURL("https://v3-web.douyinvod.com/abc/video.mp4?token=1") {
		t.Fatalf("expected direct video URL to be detected")
	}
	if !IsDirectVideoURL(wm) {
		t.Fatalf("expected aweme playwm URL to be detected as direct stream")
	}
	if IsDirectVideoURL("https://www.douyin.com/video/7400000000000000001") {
		t.Fatalf("did not expect HTML page URL to be direct video URL")
	}

	if id := ExtractAwemeID("https://www.douyin.com/video/7400000000000000001?modeFrom=user"); id != "7400000000000000001" {
		t.Fatalf("ExtractAwemeID path = %q", id)
	}
	if id := ExtractAwemeID("https://www.douyin.com/jingxuan?modal_id=7412345678901234567"); id != "7412345678901234567" {
		t.Fatalf("ExtractAwemeID query = %q", id)
	}
	if id := ExtractAwemeID("https://v3-web.douyinvod.com/abc/video.mp4?video_id=7499999999999999999&a=1"); id != "7499999999999999999" {
		t.Fatalf("ExtractAwemeID video_id = %q", id)
	}

	name := SafeDouyinFilename(`狗粮: 怎么选? / 避坑指南 #养狗`, "7400000000000000001")
	if strings.ContainsAny(name, `<>:"/\|?*#`) || !strings.HasSuffix(name, "_7400000000000000001.mp4") {
		t.Fatalf("unsafe filename: %q", name)
	}
}

func TestExtractPlayURLFromAwemeJSON(t *testing.T) {
	raw := []byte(`{
		"aweme_detail": {
			"aweme_id": "7401112223334445556",
			"desc": "柴犬的五个冷知识 #萌宠",
			"video": {
				"play_addr": {
					"url_list": [
						"https://aweme.snssdk.com/aweme/v1/playwm/?video_id=xyz",
						"https://v3-web.douyinvod.com/nowm.mp4"
					]
				}
			}
		}
	}`)
	playURL, title, id := ExtractPlayURLFromAwemeJSON(raw)
	if playURL != "https://v3-web.douyinvod.com/nowm.mp4" {
		t.Fatalf("expected non-watermark URL, got %q", playURL)
	}
	if title != "柴犬的五个冷知识 #萌宠" || id != "7401112223334445556" {
		t.Fatalf("unexpected meta: title=%q id=%q", title, id)
	}
}

func TestDownloadDirectVideoAndPublisherFastPath(t *testing.T) {
	payload := []byte("FAKE-MP4-BINARY-CONTENT-1234567890")
	var gotReferer, gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotReferer = r.Header.Get("Referer")
		gotUA = r.Header.Get("User-Agent")
		if r.URL.Path == "/aweme/v1/playwm/demo.mp4" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.URL.Path == "/html" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<html>blocked</html>"))
			return
		}
		w.Header().Set("Content-Type", "video/mp4")
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	destDir := t.TempDir()
	pub := NewNativeRodPublisher(destDir, "", true, "")
	res, err := pub.DownloadDouyinVideo(context.Background(), DouyinDownloadRequest{
		TargetURL: srv.URL + "/aweme/v1/playwm/demo.mp4",
		DestDir:   filepath.Join(destDir, "douyin_hot"),
		TitleHint: "热门测试视频",
	})
	if err != nil {
		t.Fatalf("download direct video: %v", err)
	}
	if !strings.Contains(res.ResolvedURL, "/play/") {
		t.Fatalf("expected watermark-stripped URL, got %q", res.ResolvedURL)
	}
	if gotReferer != "https://www.douyin.com/" || !strings.Contains(gotUA, "Mozilla/5.0") {
		t.Fatalf("missing Douyin headers: referer=%q ua=%q", gotReferer, gotUA)
	}
	if res.SizeBytes != int64(len(payload)) {
		t.Fatalf("size mismatch: got %d want %d", res.SizeBytes, len(payload))
	}
	data, err := os.ReadFile(res.FilePath)
	if err != nil || string(data) != string(payload) {
		t.Fatalf("downloaded content mismatch: err=%v len=%d", err, len(data))
	}

	// Verify HTML response is rejected.
	if _, err := DownloadDirectVideo(context.Background(), srv.URL+"/html", filepath.Join(destDir, "bad.mp4"), ""); err == nil {
		t.Fatalf("expected HTML response to fail")
	}
}

func TestParseSharePageHTML(t *testing.T) {
	html := `<html><script>window._ROUTER_DATA = {"loaderData":{"video_(id)/page":{"videoInfoRes":{"item_list":[{"aweme_id":"7455566677788899900","desc":"测试分享页解析","video":{"play_addr":{"url_list":["https://aweme.snssdk.com/aweme/v1/playwm/?video_id=abc"]}}}]}}}};</script></html>`
	playURL, title, id := ParseSharePageHTML(html)
	if id != "7455566677788899900" || title != "测试分享页解析" {
		t.Fatalf("unexpected share meta: id=%q title=%q", id, title)
	}
	if playURL != "https://aweme.snssdk.com/aweme/v1/play/?video_id=abc" {
		t.Fatalf("expected watermark-stripped share playURL, got %q", playURL)
	}
}
