package jianying

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestCryptoDetectAndRoundTrip(t *testing.T) {
	plain := []byte(`{"duration":5000000,"tracks":[],"materials":{"texts":[]}}`)
	if IsEncrypted(plain) {
		t.Fatal("plaintext JSON reported as encrypted")
	}
	gotPlain, wasEnc, err := DecryptDraftBytes(append([]byte{0xEF, 0xBB, 0xBF}, plain...))
	if err != nil || wasEnc || !bytes.Equal(gotPlain, plain) {
		t.Fatalf("plaintext decode failed: wasEnc=%v err=%v", wasEnc, err)
	}

	key := make([]byte, 32)
	nonce := make([]byte, 12)
	_, _ = rand.Read(key)
	_, _ = rand.Read(nonce)

	ct, err := EncryptAES256GCM(plain, key, nonce)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	// Direct AES-256-GCM round-trip with prepended nonce
	prepended := append(append([]byte{}, nonce...), ct...)
	round, err := DecryptAES256GCM(prepended, key, nil)
	if err != nil || !bytes.Equal(round, plain) {
		t.Fatalf("AES-GCM round-trip failed: err=%v got=%s", err, round)
	}

	// Layout A: [key(32)][nonce(12)][ct] base64 wrapped
	layoutA := append(append(append([]byte{}, key...), nonce...), ct...)
	b64A := []byte(base64.StdEncoding.EncodeToString(layoutA))
	if !IsEncrypted(b64A) {
		t.Fatal("base64 ciphertext not detected as encrypted")
	}
	decA, wasEnc, err := DecryptDraftBytes(b64A)
	if err != nil || !wasEnc || !bytes.Equal(decA, plain) {
		t.Fatalf("layout A decrypt failed: wasEnc=%v err=%v", wasEnc, err)
	}

	// Layout D: interleaved key/nonce pairs
	layoutD := make([]byte, 0, 44+len(ct))
	for i := 0; i < 12; i++ {
		layoutD = append(layoutD, key[i], nonce[i])
	}
	layoutD = append(layoutD, key[12:]...)
	layoutD = append(layoutD, ct...)
	decD, wasEnc, err := DecryptDraftBytes(layoutD)
	if err != nil || !wasEnc || !bytes.Equal(decD, plain) {
		t.Fatalf("layout D decrypt failed: wasEnc=%v err=%v", wasEnc, err)
	}

	// Unknown cipher must return ErrUnknownCipher with diagnostics
	unknown := []byte(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xAB}, 64)))
	_, _, err = DecryptDraftBytes(unknown)
	if !errors.Is(err, ErrUnknownCipher) {
		t.Fatalf("expected ErrUnknownCipher, got %v", err)
	}
}

func TestBackupFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "draft_info.json")
	data := []byte(`{"ok":true}`)
	if err := os.WriteFile(src, data, 0o644); err != nil {
		t.Fatal(err)
	}
	bak, err := BackupFile(src)
	if err != nil {
		t.Fatalf("BackupFile failed: %v", err)
	}
	if bak != src+".mochi.bak" {
		t.Fatalf("unexpected backup path: %s", bak)
	}
	got, err := os.ReadFile(bak)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("backup mismatch: err=%v got=%s", err, got)
	}
}

func TestDetectLocalConfigFrom(t *testing.T) {
	dir := t.TempDir()
	ttnetDir := filepath.Join(dir, "TTNet")
	logDir := filepath.Join(dir, "Log")
	_ = os.MkdirAll(ttnetDir, 0o755)
	_ = os.MkdirAll(logDir, 0o755)

	_ = os.WriteFile(filepath.Join(ttnetDir, "tt_net_config.config"), []byte(`foo device_id&#*1234567890 bar`), 0o644)
	oldLog := filepath.Join(logDir, "old.log")
	newLog := filepath.Join(logDir, "new.log")
	_ = os.WriteFile(oldLog, []byte(`iid=111111`), 0o644)
	_ = os.WriteFile(newLog, []byte(`request url?foo=1&iid=9876543210&bar=2`), 0o644)
	oldTime := time.Now().Add(-2 * time.Hour)
	_ = os.Chtimes(oldLog, oldTime, oldTime)

	cfg := DetectLocalConfigFrom(dir)
	if !cfg.Found || cfg.DeviceID != "1234567890" || cfg.IID != "9876543210" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestSynthesizeSAMIMockWS(t *testing.T) {
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("device_id") != "111" || r.URL.Query().Get("iid") != "222" {
			http.Error(w, "missing query", http.StatusBadRequest)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		var start map[string]any
		if err := conn.ReadJSON(&start); err != nil {
			return
		}
		if start["app_id"] != SAMIAppID || start["appkey"] != SAMIAppKey || start["event"] != "StartTask" {
			t.Errorf("unexpected StartTask: %+v", start)
		}
		var finish map[string]any
		_ = conn.ReadJSON(&finish)
		_ = conn.WriteMessage(websocket.BinaryMessage, []byte("OggS-fake-audio-payload"))
		_ = conn.WriteJSON(map[string]any{"event": "TaskFinished"})
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	outPath := filepath.Join(t.TempDir(), "test.ogg")
	// Pass non-existent ffmpeg name? Use empty PATH override via FFmpegPath="" only if ffmpeg not found.
	// To keep unit test deterministic without decoding fake OGG bytes, verify callSAMIOnce directly.
	raw, err := callSAMIOnce(context.Background(), wsURL, "测试文案", "zh_male_vopyounan", "111", "222", false)
	if err != nil {
		t.Fatalf("callSAMIOnce failed: %v", err)
	}
	if string(raw) != "OggS-fake-audio-payload" {
		t.Fatalf("unexpected audio payload: %q", raw)
	}
	_ = outPath
}

func TestExportListInspectUpdateDraft(t *testing.T) {
	root := t.TempDir()
	res, err := ExportDraft(ExportDraftRequest{
		RootDir:   root,
		DraftName: "测试草稿:01",
		Width:     1080,
		Height:    1920,
		Overwrite: true,
		GapMs:     180,
		VideoClips: []DraftMediaClip{
			{Path: filepath.Join(root, "bg.png"), IsImage: true, DurationSec: 6.0},
		},
		Paragraphs: []DraftParagraph{
			{Text: "第一句短一点\n第二句稍微长一些测试比例切分", AudioPath: filepath.Join(root, "p1.wav"), DurationSec: 3.0},
			{Text: "第二段独立配音", AudioPath: filepath.Join(root, "p2.wav"), DurationSec: 2.0},
		},
		BGMAudio: &DraftAudioTrack{
			Path:        filepath.Join(root, "bgm.mp3"),
			DurationSec: 5.18,
			Volume:      0.2,
		},
	})
	if err != nil {
		t.Fatalf("ExportDraft failed: %v", err)
	}
	// Total paragraph duration = 3.0 + 0.18 + 2.0 = 5.18s; video clip = 6.0s -> 6.0s
	if res.DurationSec < 5.99 || res.DurationSec > 6.01 {
		t.Fatalf("expected 6.0s duration, got %.3f", res.DurationSec)
	}
	if res.SubtitleCount != 3 {
		t.Fatalf("expected 3 subtitles, got %d", res.SubtitleCount)
	}

	for _, p := range []string{res.InfoPath, res.ContentPath, res.MetaPath} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("missing exported file %s: %v", p, err)
		}
	}

	// Verify ListDrafts
	list, err := ListDrafts(root)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListDrafts failed: len=%d err=%v", len(list), err)
	}
	if list[0].IsEncrypted || list[0].TrackCount != 4 {
		t.Fatalf("unexpected draft summary: %+v", list[0])
	}

	// Verify InspectDraft + microseconds + black border width 40 + 180ms gap + no overlaps
	insp, err := InspectDraft(res.DraftPath)
	if err != nil {
		t.Fatalf("InspectDraft failed: %v", err)
	}
	if len(insp.Texts) != 3 {
		t.Fatalf("expected 3 texts, got %d", len(insp.Texts))
	}

	var doc map[string]any
	if err := json.Unmarshal(insp.Content, &doc); err != nil {
		t.Fatal(err)
	}
	if int64(doc["duration"].(float64)) != 6_000_000 {
		t.Fatalf("expected duration=6000000us, got %v", doc["duration"])
	}

	// Verify 180ms gap between audio blocks
	tracks := doc["tracks"].([]any)
	var voiceSegs, subSegs []any
	for _, tr := range tracks {
		tm := tr.(map[string]any)
		switch tm["name"] {
		case "配音":
			voiceSegs = tm["segments"].([]any)
		case "字幕":
			subSegs = tm["segments"].([]any)
		}
	}
	if len(voiceSegs) != 2 {
		t.Fatalf("expected 2 voice segments, got %d", len(voiceSegs))
	}
	v0End := int64(voiceSegs[0].(map[string]any)["target_timerange"].(map[string]any)["start"].(float64)) +
		int64(voiceSegs[0].(map[string]any)["target_timerange"].(map[string]any)["duration"].(float64))
	v1Start := int64(voiceSegs[1].(map[string]any)["target_timerange"].(map[string]any)["start"].(float64))
	if v1Start-v0End != 180_000 {
		t.Fatalf("expected 180000us gap between voice blocks, got %d", v1Start-v0End)
	}

	// Verify subtitle segments don't overlap and use integer-ms +2ms guard inside paragraph 1
	var prevEnd int64
	for i, ss := range subSegs {
		tr := ss.(map[string]any)["target_timerange"].(map[string]any)
		st := int64(tr["start"].(float64))
		dur := int64(tr["duration"].(float64))
		if i > 0 && st < prevEnd {
			t.Fatalf("subtitle %d overlaps previous: start=%d prevEnd=%d", i, st, prevEnd)
		}
		if i == 1 && st-prevEnd != 2_000 {
			t.Fatalf("expected 2000us (+2ms) guard between paragraph lines, got %d", st-prevEnd)
		}
		prevEnd = st + dur
	}

	// Verify black border width 40.0 mapped to 0.08
	mats := doc["materials"].(map[string]any)
	firstText := mats["texts"].([]any)[0].(map[string]any)
	var contentObj map[string]any
	if err := json.Unmarshal([]byte(firstText["content"].(string)), &contentObj); err != nil {
		t.Fatal(err)
	}
	stroke := contentObj["styles"].([]any)[0].(map[string]any)["strokes"].([]any)[0].(map[string]any)
	if stroke["width"].(float64) != 0.08 {
		t.Fatalf("expected border width 0.08 (40/100*0.2), got %v", stroke["width"])
	}

	// Verify UpdateDraftTexts creates .mochi.bak and updates text safely
	updated, bak, err := UpdateDraftTexts(res.DraftPath, []TextEdit{
		{MaterialID: insp.Texts[0].MaterialID, Text: "已修改第一句字幕"},
	})
	if err != nil || updated != 1 {
		t.Fatalf("UpdateDraftTexts failed: updated=%d err=%v", updated, err)
	}
	if _, err := os.Stat(bak); err != nil {
		t.Fatalf("backup file not created: %s (%v)", bak, err)
	}
	insp2, err := InspectDraft(res.DraftPath)
	if err != nil {
		t.Fatal(err)
	}
	if insp2.Texts[0].Text != "已修改第一句字幕" {
		t.Fatalf("text update did not persist: got %q", insp2.Texts[0].Text)
	}
}

func TestUpdateDraftTextsRefusesUnknownCipher(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "draft_info.json")
	cipherBytes := []byte(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xCD}, 80)))
	if err := os.WriteFile(p, cipherBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := UpdateDraftTexts(dir, []TextEdit{{Index: 0, Text: "nope"}}); !errors.Is(err, ErrUnknownCipher) {
		t.Fatalf("expected ErrUnknownCipher, got %v", err)
	}
	after, _ := os.ReadFile(p)
	if !bytes.Equal(after, cipherBytes) {
		t.Fatal("encrypted draft file was modified!")
	}
	if _, err := os.Stat(p + ".mochi.bak"); err == nil {
		t.Fatal("should not write backup when refusing unreadable cipher")
	}
}
