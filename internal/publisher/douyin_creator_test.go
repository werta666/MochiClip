package publisher

import "testing"

func TestParseCreatorPostListJSON(t *testing.T) {
	raw := []byte(`{
		"aweme_list": [
			{
				"aweme_id": "7411111111111111111",
				"desc": "爆款测试作品",
				"duration": 18500,
				"create_time": 1730000000,
				"author": {"nickname": "测试博主"},
				"statistics": {"digg_count": 52000, "comment_count": 1200, "share_count": 880},
				"video": {
					"cover": {"url_list": ["https://img.example/cover.jpg"]},
					"play_addr": {"url_list": ["https://aweme.snssdk.com/aweme/v1/playwm/?video_id=123"]}
				}
			}
		]
	}`)
	items := ParseCreatorPostListJSON(raw)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	it := items[0]
	if it.AwemeID != "7411111111111111111" || it.LikeCount != 52000 || it.AuthorName != "测试博主" {
		t.Fatalf("unexpected item: %+v", it)
	}
	if it.ShareURL != "https://www.douyin.com/video/7411111111111111111" {
		t.Fatalf("unexpected shareURL: %q", it.ShareURL)
	}
	if it.PlayURL != "https://aweme.snssdk.com/aweme/v1/play/?video_id=123" {
		t.Fatalf("expected playwm stripped, got %q", it.PlayURL)
	}
	if it.DurationSec != 18.5 {
		t.Fatalf("expected duration 18.5s, got %v", it.DurationSec)
	}
}
