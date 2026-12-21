package asr

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatSRTAndTXTAndSplit(t *testing.T) {
	segs := SplitTextToSegments("<|zh|><|HAPPY|>你好世界！这是第二句话。最后一句。", 9.0)
	if len(segs) != 3 {
		t.Fatalf("expected 3 segments, got %d: %+v", len(segs), segs)
	}
	if strings.Contains(segs[0].Text, "<|") {
		t.Fatalf("rich tags not stripped: %q", segs[0].Text)
	}
	srt := FormatSRT(segs)
	if !strings.Contains(srt, "1\n00:00:00,000 --> ") || !strings.Contains(srt, "这是第二句话。") {
		t.Fatalf("unexpected SRT:\n%s", srt)
	}
	txt := FormatTXT(segs)
	if txt != "你好世界！\n这是第二句话。\n最后一句。" {
		t.Fatalf("unexpected TXT: %q", txt)
	}
	if got := FormatSRTTime(3661.234); got != "01:01:01,234" {
		t.Fatalf("unexpected SRT time: %q", got)
	}
}

func TestCleanPythonEnv(t *testing.T) {
	t.Setenv("NODE_OPTIONS", "--max-old-space-size=4096")
	t.Setenv("ELECTRON_RUN_AS_NODE", "1")
	t.Setenv("PYTHONPATH", `C:\bad`)

	env := CleanPythonEnv(`C:\_asr_models`)
	kv := make(map[string]string, len(env))
	for _, entry := range env {
		k, v, ok := strings.Cut(entry, "=")
		if ok {
			kv[strings.ToUpper(k)] = v
		}
	}
	for _, stripped := range []string{"NODE_OPTIONS", "ELECTRON_RUN_AS_NODE", "PYTHONPATH"} {
		if _, exists := kv[stripped]; exists {
			t.Fatalf("expected %s to be stripped", stripped)
		}
	}
	if kv["PYTHONUTF8"] != "1" || kv["PYTHONIOENCODING"] != "utf-8" || kv["MODELSCOPE_CACHE"] != `C:\_asr_models` {
		t.Fatalf("expected python env vars missing: %+v", kv)
	}
}

func TestTranscribeAPIVerboseAndFallback(t *testing.T) {
	dir := t.TempDir()
	audioPath := filepath.Join(dir, "sample.mp3")
	if err := os.WriteFile(audioPath, []byte("fake-mp3-bytes"), 0o644); err != nil {
		t.Fatalf("write audio: %v", err)
	}

	calls := 0
	var formats []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/audio/transcriptions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			t.Errorf("parse multipart: %v", err)
		}
		calls++
		fmtVal := r.FormValue("response_format")
		formats = append(formats, fmtVal)
		if fmtVal == "verbose_json" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"unsupported response_format verbose_json"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"text": "<|zh|><|Speech|>第一句话。第二句话。",
		})
	}))
	defer srv.Close()

	outDir := filepath.Join(dir, "out")
	res, err := Transcribe(context.Background(), TranscribeRequest{
		SourcePath: audioPath,
		Engine:     "api",
		APIURL:     srv.URL + "/v1",
		APIKey:     "sk-demo",
		Model:      "FunAudioLLM/SenseVoiceSmall",
		OutputDir:  outDir,
	})
	if err != nil {
		t.Fatalf("transcribe api: %v", err)
	}
	if calls != 2 || formats[0] != "verbose_json" || formats[1] != "json" {
		t.Fatalf("expected verbose_json -> json fallback, got formats=%v", formats)
	}
	if res.Transcript != "第一句话。\n第二句话。" || len(res.Segments) != 2 {
		t.Fatalf("unexpected transcript: %+v", res)
	}
	if _, err := os.Stat(res.OutputTxtPath); err != nil {
		t.Fatalf("missing txt output: %v", err)
	}
	if _, err := os.Stat(res.OutputSrtPath); err != nil {
		t.Fatalf("missing srt output: %v", err)
	}
}

func TestNormalizeAPIBaseURL(t *testing.T) {
	cases := map[string]string{
		"https://api.siliconflow.cn/v1/audio/transcriptions": "https://api.siliconflow.cn/v1",
		"https://api.openai.com/v1/":                         "https://api.openai.com/v1",
		"https://api.openai.com/v1/chat/completions":         "https://api.openai.com/v1",
	}
	for in, want := range cases {
		if got := NormalizeAPIBaseURL(in); got != want {
			t.Fatalf("NormalizeAPIBaseURL(%q) = %q, want %q", in, got, want)
		}
	}
}
