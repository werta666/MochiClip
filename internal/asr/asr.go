package asr

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"mochiclip/internal/editor"
	"mochiclip/internal/procutil"
)

const (
	DefaultAPIURL          = "https://api.siliconflow.cn/v1"
	DefaultAPIModel        = "FunAudioLLM/SenseVoiceSmall"
	DefaultLocalScriptPath = `E:\BaiduNetdiskDownload\AI自动化视频工作流_引擎脚本\脚本\02_转写\asr_transcribe.py`
	DefaultModelScopeCache = `C:\_asr_models`
)

// Segment represents a single timestamped transcript cue.
type Segment struct {
	Index    int     `json:"index"`
	StartSec float64 `json:"startSec"`
	EndSec   float64 `json:"endSec"`
	Text     string  `json:"text"`
}

// TranscribeRequest configures a speech-to-text transcription run.
type TranscribeRequest struct {
	SourcePath      string
	Engine          string // api | local_funasr
	APIURL          string
	APIKey          string
	Model           string
	Language        string
	FFmpegPath      string
	PythonPath      string
	LocalScriptPath string
	ModelScopeCache string
	OutputDir       string
	Concurrency     int
	OnProgress      func(pct int, note string)
}

// TranscribeResult contains both plain text and SRT subtitle outputs.
type TranscribeResult struct {
	Transcript    string    `json:"transcript"`
	SRTContent    string    `json:"srtContent"`
	Segments      []Segment `json:"segments"`
	DurationSec   float64   `json:"durationSec"`
	OutputTxtPath string    `json:"outputTxtPath"`
	OutputSrtPath string    `json:"outputSrtPath"`
	EngineUsed    string    `json:"engineUsed"`
	ModelUsed     string    `json:"modelUsed"`
}

var (
	richTagRe       = regexp.MustCompile(`<\|[^|>]*\|>`)
	localTimestampR = regexp.MustCompile(`^\[(\d+):(\d+(?:\.\d+)?)\]\s*(.+)$`)
)

// CleanSenseVoiceText strips SenseVoice rich markup tags such as <|zh|> <|HAPPY|> <|Speech|>.
func CleanSenseVoiceText(s string) string {
	return strings.TrimSpace(richTagRe.ReplaceAllString(s, ""))
}

// NormalizeAPIBaseURL accepts either a base URL (https://api.siliconflow.cn/v1) or a full
// endpoint URL (https://api.siliconflow.cn/v1/audio/transcriptions) and returns the clean base URL.
func NormalizeAPIBaseURL(raw string) string {
	s := strings.TrimRight(strings.TrimSpace(raw), "/")
	lower := strings.ToLower(s)
	for _, suffix := range []string{"/audio/transcriptions", "/chat/completions", "/completions", "/models"} {
		if strings.HasSuffix(lower, suffix) {
			s = strings.TrimRight(s[:len(s)-len(suffix)], "/")
			lower = strings.ToLower(s)
		}
	}
	return s
}

// Transcribe executes speech-to-text using the selected engine ("api" or "local_funasr").
func Transcribe(ctx context.Context, req TranscribeRequest) (*TranscribeResult, error) {
	src := strings.TrimSpace(req.SourcePath)
	if src == "" {
		return nil, errors.New("未指定待转写文件")
	}
	if info, err := os.Stat(src); err != nil || info.IsDir() {
		return nil, fmt.Errorf("待转写文件不存在: %s", src)
	}

	engine := strings.ToLower(strings.TrimSpace(req.Engine))
	if engine == "" {
		engine = "api"
	}
	var (
		res *TranscribeResult
		err error
	)
	switch engine {
	case "api", "openai", "siliconflow":
		res, err = transcribeAPI(ctx, req)
	case "local_funasr", "local", "funasr":
		res, err = transcribeLocalFunASR(ctx, req)
	default:
		return nil, fmt.Errorf("不支持的 ASR 引擎: %s", engine)
	}
	if err != nil {
		return nil, err
	}

	if outDir := strings.TrimSpace(req.OutputDir); outDir != "" {
		if mkErr := os.MkdirAll(outDir, 0o755); mkErr != nil {
			return nil, fmt.Errorf("创建转写输出目录失败: %w", mkErr)
		}
		stem := strings.TrimSuffix(filepath.Base(src), filepath.Ext(src))
		txtPath := filepath.Join(outDir, stem+"_asr.txt")
		srtPath := filepath.Join(outDir, stem+"_asr.srt")
		if wErr := os.WriteFile(txtPath, []byte(res.Transcript+"\n"), 0o644); wErr != nil {
			return nil, fmt.Errorf("写入 TXT 失败: %w", wErr)
		}
		if wErr := os.WriteFile(srtPath, []byte(res.SRTContent), 0o644); wErr != nil {
			return nil, fmt.Errorf("写入 SRT 失败: %w", wErr)
		}
		res.OutputTxtPath = txtPath
		res.OutputSrtPath = srtPath
	}
	return res, nil
}

func reportProgress(cb func(int, string), pct int, note string) {
	if cb != nil {
		cb(pct, note)
	}
}

func transcribeAPI(ctx context.Context, req TranscribeRequest) (*TranscribeResult, error) {
	base := NormalizeAPIBaseURL(req.APIURL)
	if base == "" {
		base = DefaultAPIURL
	}
	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = DefaultAPIModel
	}
	endpoint := base + "/audio/transcriptions"

	uploadPath := req.SourcePath
	cleanup := func() {}
	ext := strings.ToLower(filepath.Ext(req.SourcePath))

	ffmpegPath := strings.TrimSpace(req.FFmpegPath)
	if ffmpegPath == "" {
		env := editor.DetectEnvironment("", "")
		ffmpegPath = env.FFmpegPath
	}

	reportProgress(req.OnProgress, 12, "准备音频流...")
	if ffmpegPath != "" && shouldExtractMP3(ext) {
		tmpDir, err := os.MkdirTemp("", "mochiclip-asr-*")
		if err != nil {
			return nil, err
		}
		cleanup = func() { _ = os.RemoveAll(tmpDir) }
		defer cleanup()

		tmpMP3 := filepath.Join(tmpDir, "audio_16k.mp3")
		if err := extractAudioMP3(ctx, ffmpegPath, req.SourcePath, tmpMP3); err != nil {
			// Fall back to direct upload when source is already a supported audio format.
			if !isAudioExt(ext) {
				return nil, err
			}
		} else {
			uploadPath = tmpMP3
		}
	}

	reportProgress(req.OnProgress, 35, "上传音频并调用 ASR 接口...")
	if ffmpegPath != "" && shouldAutoChunkFile(uploadPath) {
		tmpChunkDir, cErr := os.MkdirTemp("", "mochiclip-asr-chunks-*")
		if cErr == nil {
			defer os.RemoveAll(tmpChunkDir)
			if chunks, sErr := splitAudioChunks(ctx, ffmpegPath, uploadPath, tmpChunkDir, 180); sErr == nil && len(chunks) > 1 {
				res, err := transcribeAPIChunks(ctx, endpoint, req, model, chunks)
				if err == nil {
					reportProgress(req.OnProgress, 100, "转写完成")
					return res, nil
				}
			}
		}
	}
	raw, status, err := postTranscription(ctx, endpoint, req.APIKey, model, req.Language, uploadPath, "verbose_json")
	if err != nil {
		return nil, err
	}
	if status == http.StatusBadRequest || status == http.StatusUnprocessableEntity {
		lower := strings.ToLower(string(raw))
		if strings.Contains(lower, "response_format") || strings.Contains(lower, "verbose_json") {
			reportProgress(req.OnProgress, 55, "接口不支持 verbose_json，回退到 json 模式...")
			raw, status, err = postTranscription(ctx, endpoint, req.APIKey, model, req.Language, uploadPath, "json")
			if err != nil {
				return nil, err
			}
		}
	}
	if status < 200 || status >= 300 {
		snippet := strings.TrimSpace(string(raw))
		if len(snippet) > 300 {
			snippet = snippet[:300]
		}
		return nil, fmt.Errorf("ASR API HTTP %d: %s", status, snippet)
	}

	reportProgress(req.OnProgress, 85, "整理字幕与时间戳...")
	res, err := parseAPIResponse(raw, "api", model)
	if err != nil {
		return nil, err
	}
	reportProgress(req.OnProgress, 100, "转写完成")
	return res, nil
}

func postTranscription(ctx context.Context, endpoint, apiKey, model, language, filePath, responseFormat string) ([]byte, int, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("model", model); err != nil {
		return nil, 0, err
	}
	if responseFormat != "" {
		if err := writer.WriteField("response_format", responseFormat); err != nil {
			return nil, 0, err
		}
	}
	if lang := strings.TrimSpace(language); lang != "" {
		if err := writer.WriteField("language", lang); err != nil {
			return nil, 0, err
		}
	}
	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return nil, 0, err
	}
	if _, err := io.Copy(part, f); err != nil {
		return nil, 0, err
	}
	if err := writer.Close(); err != nil {
		return nil, 0, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return nil, 0, err
	}
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())
	if key := strings.TrimSpace(apiKey); key != "" {
		httpReq.Header.Set("Authorization", "Bearer "+key)
	}

	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, 0, fmt.Errorf("ASR 请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, 0, err
	}
	return respBytes, resp.StatusCode, nil
}

func parseAPIResponse(raw []byte, engineUsed, modelUsed string) (*TranscribeResult, error) {
	var parsed struct {
		Text     string  `json:"text"`
		Duration float64 `json:"duration"`
		Segments []struct {
			ID    int     `json:"id"`
			Start float64 `json:"start"`
			End   float64 `json:"end"`
			Text  string  `json:"text"`
		} `json:"segments"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error,omitempty"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("解析 ASR 响应 JSON 失败: %w", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return nil, errors.New(parsed.Error.Message)
	}

	var segs []Segment
	var maxEnd float64
	for _, s := range parsed.Segments {
		t := CleanSenseVoiceText(s.Text)
		if t == "" {
			continue
		}
		if s.End > maxEnd {
			maxEnd = s.End
		}
		segs = append(segs, Segment{
			Index:    len(segs) + 1,
			StartSec: s.Start,
			EndSec:   s.End,
			Text:     t,
		})
	}
	dur := parsed.Duration
	if dur <= 0 {
		dur = maxEnd
	}
	if len(segs) == 0 {
		clean := CleanSenseVoiceText(parsed.Text)
		if clean == "" {
			return nil, errors.New("ASR 返回空转写结果")
		}
		segs = SplitTextToSegments(clean, dur)
		if dur <= 0 && len(segs) > 0 {
			dur = segs[len(segs)-1].EndSec
		}
	}
	return &TranscribeResult{
		Transcript:  FormatTXT(segs),
		SRTContent:  FormatSRT(segs),
		Segments:    segs,
		DurationSec: dur,
		EngineUsed:  engineUsed,
		ModelUsed:   modelUsed,
	}, nil
}

func shouldExtractMP3(ext string) bool {
	return ext != ".mp3"
}

func isAudioExt(ext string) bool {
	switch ext {
	case ".mp3", ".wav", ".m4a", ".ogg", ".flac", ".aac", ".webm":
		return true
	default:
		return false
	}
}

func extractAudioMP3(ctx context.Context, ffmpegPath, srcPath, dstMP3 string) error {
	cmd := exec.CommandContext(ctx, ffmpegPath,
		"-y", "-i", srcPath, "-vn",
		"-ac", "1", "-ar", "16000", "-b:a", "64k",
		dstMP3,
	)
	procutil.HideWindow(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if len(msg) > 240 {
			msg = msg[len(msg)-240:]
		}
		return fmt.Errorf("FFmpeg 抽取音轨失败: %w %s", err, msg)
	}
	info, err := os.Stat(dstMP3)
	if err != nil || info.Size() < 100 {
		return errors.New("FFmpeg 输出音频为空，源文件可能没有音轨")
	}
	return nil
}

// CleanPythonEnv builds an isolated environment for local FunASR Python execution.
// Strips NODE_OPTIONS, ELECTRON_RUN_AS_NODE, PYTHONPATH and sets UTF-8 + ASCII ModelScope cache.
func CleanPythonEnv(modelScopeCache string) []string {
	cache := strings.TrimSpace(modelScopeCache)
	if cache == "" {
		cache = DefaultModelScopeCache
	}
	strip := map[string]bool{
		"NODE_OPTIONS":         true,
		"ELECTRON_RUN_AS_NODE": true,
		"PYTHONPATH":           true,
		"PYTHONUTF8":           true,
		"PYTHONIOENCODING":     true,
		"MODELSCOPE_CACHE":     true,
		"HF_HOME":              true,
		"MODELSCOPE_LOG_LEVEL": true,
	}
	base := os.Environ()
	out := make([]string, 0, len(base)+5)
	for _, kv := range base {
		k, _, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		if strip[strings.ToUpper(k)] {
			continue
		}
		out = append(out, kv)
	}
	out = append(out,
		"PYTHONUTF8=1",
		"PYTHONIOENCODING=utf-8",
		"MODELSCOPE_CACHE="+cache,
		"HF_HOME="+filepath.Join(cache, "hf"),
		"MODELSCOPE_LOG_LEVEL=ERROR",
	)
	return out
}

func resolvePython(configured string) (string, error) {
	if p := strings.TrimSpace(configured); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
		if found, err := exec.LookPath(p); err == nil {
			return found, nil
		}
		return "", fmt.Errorf("未找到指定的 Python 可执行文件: %s", p)
	}
	for _, cand := range []string{"python", "python3", "py"} {
		if found, err := exec.LookPath(cand); err == nil {
			return found, nil
		}
	}
	return "", errors.New("未检测到 Python 环境，请在设置中指定 Python 路径或切换到 API 转写")
}

func shouldAutoChunkFile(path string) bool {
	st, err := os.Stat(path)
	if err != nil {
		return false
	}
	// Auto-segment audio larger than 18MB (~38min at 64kbps mono) or via explicit large threshold.
	return st.Size() > 18*1024*1024
}

func splitAudioChunks(ctx context.Context, ffmpegPath, srcMP3, outDir string, segSec int) ([]string, error) {
	if segSec <= 0 {
		segSec = 180
	}
	pattern := filepath.Join(outDir, "chunk_%03d.mp3")
	cmd := exec.CommandContext(ctx, ffmpegPath,
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", srcMP3,
		"-f", "segment", "-segment_time", strconv.Itoa(segSec),
		"-c", "copy",
		pattern,
	)
	procutil.HideWindow(cmd)
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	matches, err := filepath.Glob(filepath.Join(outDir, "chunk_*.mp3"))
	if err != nil || len(matches) == 0 {
		return nil, errors.New("未生成切片音频")
	}
	return matches, nil
}

func transcribeAPIChunks(ctx context.Context, endpoint string, req TranscribeRequest, model string, chunks []string) (*TranscribeResult, error) {
	workers := req.Concurrency
	if workers <= 0 {
		workers = 2
	}
	if workers > 4 {
		workers = 4
	}
	type chunkOut struct {
		segs []Segment
		dur  float64
		err  error
	}
	results := make([]chunkOut, len(chunks))
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	var doneCount int
	var mu sync.Mutex

	for i, ch := range chunks {
		wg.Add(1)
		go func(idx int, path string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			raw, status, err := postTranscription(ctx, endpoint, req.APIKey, model, req.Language, path, "verbose_json")
			if err == nil && (status == http.StatusBadRequest || status == http.StatusUnprocessableEntity) {
				raw, status, err = postTranscription(ctx, endpoint, req.APIKey, model, req.Language, path, "json")
			}
			if err != nil || status < 200 || status >= 300 {
				results[idx].err = fmt.Errorf("切片 %d 识别失败 (HTTP %d): %v", idx+1, status, err)
				return
			}
			parsed, pErr := parseAPIResponse(raw, "api", model)
			if pErr != nil {
				results[idx].err = pErr
				return
			}
			results[idx] = chunkOut{segs: parsed.Segments, dur: parsed.DurationSec}
			mu.Lock()
			doneCount++
			pct := 35 + doneCount*55/len(chunks)
			mu.Unlock()
			reportProgress(req.OnProgress, pct, fmt.Sprintf("已完成切片 %d/%d", doneCount, len(chunks)))
		}(i, ch)
	}
	wg.Wait()

	var allSegs []Segment
	offset := 0.0
	for i, r := range results {
		if r.err != nil {
			return nil, r.err
		}
		for _, s := range r.segs {
			allSegs = append(allSegs, Segment{
				Index:    len(allSegs) + 1,
				StartSec: s.StartSec + offset,
				EndSec:   s.EndSec + offset,
				Text:     s.Text,
			})
		}
		dur := r.dur
		if dur <= 0 && len(r.segs) > 0 {
			dur = r.segs[len(r.segs)-1].EndSec
		}
		if dur <= 0 {
			dur = 180
		}
		offset += dur
		_ = i
	}
	if len(allSegs) == 0 {
		return nil, errors.New("切片转写结果为空")
	}
	return &TranscribeResult{
		Transcript:  FormatTXT(allSegs),
		SRTContent:  FormatSRT(allSegs),
		Segments:    allSegs,
		DurationSec: offset,
		EngineUsed:  "api",
		ModelUsed:   model,
	}, nil
}

func transcribeLocalFunASR(ctx context.Context, req TranscribeRequest) (*TranscribeResult, error) {
	modelDir := effectiveModelDir(req.ModelScopeCache)
	pyBin := probePythonCandidates(req.PythonPath)
	if pyBin == "" {
		return nil, errors.New("未检测到 Python 环境，请在「设置 → 语音识别」配置 Python 或一键安装")
	}
	scriptPath := strings.TrimSpace(req.LocalScriptPath)
	useBuiltIn := false
	if scriptPath == "" {
		var wErr error
		scriptPath, wErr = WriteBuiltInRunner(filepath.Join(filepath.Dir(req.OutputDir), "asr_runner"))
		if wErr != nil {
			// Fallback to reference workflow script if present.
			if _, statErr := os.Stat(DefaultLocalScriptPath); statErr == nil {
				scriptPath = DefaultLocalScriptPath
			} else {
				return nil, wErr
			}
		} else {
			useBuiltIn = true
		}
	}
	if _, err := os.Stat(scriptPath); err != nil {
		return nil, fmt.Errorf("未找到本地转写脚本: %s", scriptPath)
	}

	ffBin := strings.TrimSpace(req.FFmpegPath)
	if ffBin == "" {
		env := editor.DetectEnvironment("", "")
		ffBin = env.FFmpegPath
	}

	ext := filepath.Ext(req.SourcePath)
	sidecarTxt := strings.TrimSuffix(req.SourcePath, ext) + "_asr.txt"
	tmpOut := ""
	if useBuiltIn {
		tmpDir, err := os.MkdirTemp("", "mochi-funasr-*")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(tmpDir)
		tmpOut = filepath.Join(tmpDir, "result_asr.txt")
		sidecarTxt = tmpOut
	}

	reportProgress(req.OnProgress, 10, "启动本地 FunASR SenseVoice-Small (FSMN-VAD 自动切分)...")
	var args []string
	if useBuiltIn {
		modelID := strings.TrimSpace(req.Model)
		if modelID == "" {
			modelID = SenseVoiceRepoID
		}
		args = []string{scriptPath, "--file", req.SourcePath, "--out-txt", tmpOut, "--model-dir", modelDir, "--model-id", modelID, "--ffmpeg", ffBin, "--device", "auto", "--timestamps"}
	} else {
		args = []string{scriptPath, "--file", req.SourcePath, "--timestamps", "--suffix", "_asr"}
	}
	cmd := exec.CommandContext(ctx, pyBin, args...)
	procutil.HideWindow(cmd)
	cmd.Env = CleanPythonEnv(modelDir)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("启动本地 ASR 进程失败: %w", err)
	}

	var logErr string
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		switch {
		case strings.Contains(line, "模型加载完成"):
			reportProgress(req.OnProgress, 45, "模型已加载，正在识别人声...")
		case strings.Contains(line, "转写 "):
			reportProgress(req.OnProgress, 65, line)
		case strings.HasPrefix(line, "[ERROR]"):
			logErr = line
		case strings.HasPrefix(line, "[RESULT]"):
			reportProgress(req.OnProgress, 92, "转写完成，正在解析结果...")
		}
	}
	runErr := cmd.Wait()
	if runErr != nil {
		detail := strings.TrimSpace(logErr + " " + stderr.String())
		if len(detail) > 300 {
			detail = detail[:300]
		}
		return nil, fmt.Errorf("本地 FunASR 执行失败: %w %s", runErr, detail)
	}

	content, err := os.ReadFile(sidecarTxt)
	if err != nil {
		return nil, fmt.Errorf("未找到本地转写输出文件 %s: %w", sidecarTxt, err)
	}
	segs := parseLocalFunASRText(string(content))
	if len(segs) == 0 {
		return nil, errors.New("本地 FunASR 未识别出有效人声内容")
	}
	dur := segs[len(segs)-1].EndSec
	reportProgress(req.OnProgress, 100, "转写完成")
	return &TranscribeResult{
		Transcript:  FormatTXT(segs),
		SRTContent:  FormatSRT(segs),
		Segments:    segs,
		DurationSec: dur,
		EngineUsed:  "local_funasr",
		ModelUsed:   "iic/SenseVoiceSmall",
	}, nil
}

func parseLocalFunASRText(raw string) []Segment {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	var segs []Segment
	var plain []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if m := localTimestampR.FindStringSubmatch(line); len(m) == 4 {
			mins, _ := strconv.ParseFloat(m[1], 64)
			secs, _ := strconv.ParseFloat(m[2], 64)
			start := mins*60 + secs
			txt := CleanSenseVoiceText(m[3])
			if txt == "" {
				continue
			}
			segs = append(segs, Segment{
				Index:    len(segs) + 1,
				StartSec: start,
				Text:     txt,
			})
		} else {
			txt := CleanSenseVoiceText(line)
			if txt != "" {
				plain = append(plain, txt)
			}
		}
	}
	if len(segs) == 0 {
		if len(plain) == 0 {
			return nil
		}
		return SplitTextToSegments(strings.Join(plain, "\n"), 0)
	}
	for i := range segs {
		if i+1 < len(segs) && segs[i+1].StartSec > segs[i].StartSec {
			segs[i].EndSec = segs[i+1].StartSec
		} else {
			est := math.Max(1.8, float64(utf8.RuneCountInString(segs[i].Text))/4.2)
			segs[i].EndSec = segs[i].StartSec + est
		}
	}
	return segs
}

// SplitTextToSegments splits plain text into readable subtitle segments and estimates timings.
func SplitTextToSegments(text string, totalDurationSec float64) []Segment {
	clean := CleanSenseVoiceText(text)
	if clean == "" {
		return nil
	}
	var chunks []string
	var cur strings.Builder
	for _, ch := range clean {
		if ch == '\r' {
			continue
		}
		if ch == '\n' {
			if s := strings.TrimSpace(cur.String()); s != "" {
				chunks = append(chunks, s)
			}
			cur.Reset()
			continue
		}
		cur.WriteRune(ch)
		switch ch {
		case '。', '！', '？', '!', '?', '；', ';':
			if s := strings.TrimSpace(cur.String()); s != "" {
				chunks = append(chunks, s)
			}
			cur.Reset()
		case '，', ',', '、':
			if utf8.RuneCountInString(cur.String()) >= 22 {
				if s := strings.TrimSpace(cur.String()); s != "" {
					chunks = append(chunks, s)
				}
				cur.Reset()
			}
		}
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		chunks = append(chunks, s)
	}
	if len(chunks) == 0 {
		return nil
	}

	totalRunes := 0
	for _, c := range chunks {
		n := utf8.RuneCountInString(c)
		if n < 1 {
			n = 1
		}
		totalRunes += n
	}
	dur := totalDurationSec
	if dur <= 0 {
		dur = math.Max(2.0, float64(totalRunes)/4.2)
	}

	segs := make([]Segment, 0, len(chunks))
	t := 0.0
	for i, c := range chunks {
		weight := float64(max(1, utf8.RuneCountInString(c))) / float64(totalRunes)
		segDur := math.Max(0.6, dur*weight)
		end := t + segDur
		if i == len(chunks)-1 && totalDurationSec > 0 && end < totalDurationSec {
			end = totalDurationSec
		}
		segs = append(segs, Segment{
			Index:    i + 1,
			StartSec: t,
			EndSec:   end,
			Text:     c,
		})
		t = end
	}
	return segs
}

// FormatSRTTime converts seconds into SRT timestamp format HH:MM:SS,mmm.
func FormatSRTTime(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	ms := int64(math.Round(sec * 1000))
	h := ms / 3600000
	ms %= 3600000
	m := ms / 60000
	ms %= 60000
	s := ms / 1000
	ms %= 1000
	return fmt.Sprintf("%02d:%02d:%02d,%03d", h, m, s, ms)
}

// FormatSRT renders segments into standard UTF-8 SubRip (.srt) format.
func FormatSRT(segments []Segment) string {
	var b strings.Builder
	idx := 1
	for _, s := range segments {
		txt := strings.TrimSpace(s.Text)
		if txt == "" {
			continue
		}
		end := s.EndSec
		if end <= s.StartSec {
			end = s.StartSec + 1.5
		}
		fmt.Fprintf(&b, "%d\n%s --> %s\n%s\n\n", idx, FormatSRTTime(s.StartSec), FormatSRTTime(end), txt)
		idx++
	}
	return b.String()
}

// FormatTXT renders segments as newline-separated clean transcript text.
func FormatTXT(segments []Segment) string {
	lines := make([]string, 0, len(segments))
	for _, s := range segments {
		if t := strings.TrimSpace(s.Text); t != "" {
			lines = append(lines, t)
		}
	}
	return strings.Join(lines, "\n")
}
