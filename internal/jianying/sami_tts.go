package jianying

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

const (
	SAMIWebSocketURL = "wss://sami.bytedance.com/internal/api/v2/ws"
	SAMIAppID        = "3704"
	SAMIAppKey       = "IZjhUeAYwP"
)

var (
	reDeviceID     = regexp.MustCompile(`device_id\\&#\*(\d+)`)
	reDeviceIDRaw  = regexp.MustCompile(`device_id&#\*(\d+)`)
	reLogDeviceID  = regexp.MustCompile(`"?device_id"?\s*[:=]\s*"?(\d{6,})`)
	reLogIID       = regexp.MustCompile(`iid=(\d+)`)
	reLogInstallID = regexp.MustCompile(`"?(?:install_id|iid)"?\s*[:=]\s*"?(\d{6,})`)
)

// LocalConfig holds Jianying device identifiers extracted from local client data.
type LocalConfig struct {
	DeviceID string `json:"deviceID"`
	IID      string `json:"iid"`
	Source   string `json:"source"`
	Found    bool   `json:"found"`
}

// SpeakerOption describes a curated Jianying SAMI TTS speaker.
type SpeakerOption struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Language string `json:"language"`
	Gender   string `json:"gender"`
	Style    string `json:"style"`
}

// PopularSpeakers returns curated Jianying cloud voices matching MochiClip workflows.
func PopularSpeakers() []SpeakerOption {
	return []SpeakerOption{
		{ID: "zh_male_vopyounan", Name: "沉稳男声（剪映情感/旁白）", Language: "zh-CN", Gender: "Male", Style: "沉稳 / 情感 / 叙事"},
		{ID: "ICL_zh_female_manbo_jianying", Name: "曼波女声（剪映热门解说）", Language: "zh-CN", Gender: "Female", Style: "热门 / 幽默 / 解说"},
		{ID: "zh_female_xiaopengyou", Name: "小朋友（剪映童声趣味）", Language: "zh-CN", Gender: "Female", Style: "童声 / 可爱 / 趣味"},
		{ID: "zh_male_huoli", Name: "活力男声（剪映通用爆款）", Language: "zh-CN", Gender: "Male", Style: "活力 / 干货 / 快节奏"},
		{ID: "zh_female_tianmei", Name: "甜美女声（剪映种草/生活）", Language: "zh-CN", Gender: "Female", Style: "甜美 / 种草 / 亲和"},
		{ID: "zh_male_chunhou", Name: "醇厚男声（剪映纪录片/历史）", Language: "zh-CN", Gender: "Male", Style: "醇厚 / 磁性 / 故事"},
		{ID: "zh_female_qingxin", Name: "清新女声（剪映科普/Vlog）", Language: "zh-CN", Gender: "Female", Style: "清新 / 自然 / 科普"},
		{ID: "zh_male_jieshuo", Name: "影视解说男声（剪映解说）", Language: "zh-CN", Gender: "Male", Style: "解说 / 紧凑 / 影视"},
		{ID: "zh_female_wenrou", Name: "温柔女声（剪映治愈/情感）", Language: "zh-CN", Gender: "Female", Style: "温柔 / 治愈 / 情感"},
		{ID: "zh_male_yangguang", Name: "阳光男声（剪映年轻/好物）", Language: "zh-CN", Gender: "Male", Style: "阳光 / 轻松 / 好物"},
	}
}

// DetectLocalConfig reads device_id and iid from the local JianyingPro User Data directory.
func DetectLocalConfig() LocalConfig {
	for _, dir := range candidateUserDataDirs() {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return DetectLocalConfigFrom(dir)
		}
	}
	return LocalConfig{}
}

// DetectLocalConfigFrom parses TTNet config and recent Log files inside userDataDir.
func DetectLocalConfigFrom(userDataDir string) LocalConfig {
	cfg := LocalConfig{Source: userDataDir}
	if strings.TrimSpace(userDataDir) == "" {
		return cfg
	}

	ttnetPath := filepath.Join(userDataDir, "TTNet", "tt_net_config.config")
	if data, err := os.ReadFile(ttnetPath); err == nil {
		if m := reDeviceIDRaw.FindSubmatch(data); len(m) >= 2 {
			cfg.DeviceID = string(m[1])
		} else if m := reDeviceID.FindSubmatch(data); len(m) >= 2 {
			cfg.DeviceID = string(m[1])
		}
	}

	logDir := filepath.Join(userDataDir, "Log")
	if entries, err := os.ReadDir(logDir); err == nil {
		type logFile struct {
			path  string
			mtime time.Time
		}
		var logs []logFile
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".log") {
				continue
			}
			info, iErr := e.Info()
			if iErr != nil {
				continue
			}
			logs = append(logs, logFile{path: filepath.Join(logDir, e.Name()), mtime: info.ModTime()})
		}
		sort.Slice(logs, func(i, j int) bool { return logs[i].mtime.After(logs[j].mtime) })
		limit := min(len(logs), 8)
		for _, lf := range logs[:limit] {
			f, fErr := os.Open(lf.path)
			if fErr != nil {
				continue
			}
			chunk, _ := io.ReadAll(io.LimitReader(f, 2_000_000))
			_ = f.Close()
			if cfg.DeviceID == "" {
				if m := reLogDeviceID.FindSubmatch(chunk); len(m) >= 2 {
					cfg.DeviceID = string(m[1])
				}
			}
			if cfg.IID == "" {
				if m := reLogIID.FindSubmatch(chunk); len(m) >= 2 {
					cfg.IID = string(m[1])
				} else if m := reLogInstallID.FindSubmatch(chunk); len(m) >= 2 {
					cfg.IID = string(m[1])
				}
			}
			if cfg.DeviceID != "" && cfg.IID != "" {
				break
			}
		}
	}

	cfg.Found = cfg.DeviceID != "" && cfg.IID != ""
	return cfg
}

func candidateUserDataDirs() []string {
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		if home == "" {
			return nil
		}
		return []string{
			filepath.Join(home, "Library", "Containers", "com.lemon.lvpro", "Data", "Library", "Application Support", "JianyingPro", "User Data"),
			filepath.Join(home, "Library", "Application Support", "JianyingPro", "User Data"),
		}
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		return []string{filepath.Join(local, "JianyingPro", "User Data")}
	}
	return nil
}

// SAMIRequest configures a single Jianying SAMI WebSocket synthesis request.
type SAMIRequest struct {
	Text         string
	Speaker      string
	DeviceID     string
	IID          string
	OutPath      string
	FFmpegPath   string
	OutputFormat string // "wav" | "mp3" (defaults from OutPath extension, else "wav")
	InsecureSSL  bool
	Retries      int
	WSURL        string // optional override for testing
}

// SAMIResult holds metadata about the synthesized and re-decoded audio file.
type SAMIResult struct {
	AudioPath string
	Bytes     int64
	Speaker   string
	Format    string
}

type samiEventMsg struct {
	Event      string `json:"event"`
	StatusText string `json:"status_text"`
	StatusCode int    `json:"status_code"`
}

// SynthesizeSAMI synthesizes speech via Jianying's SAMI WebSocket API and re-decodes
// the returned ogg_opus stream with FFmpeg into clean 48kHz mono WAV or MP3 (fixing
// broken SAMI ogg_opus container timestamps).
func SynthesizeSAMI(ctx context.Context, req SAMIRequest) (*SAMIResult, error) {
	text := strings.TrimSpace(req.Text)
	if text == "" {
		return nil, errors.New("SAMI TTS text is empty")
	}
	if strings.TrimSpace(req.OutPath) == "" {
		return nil, errors.New("SAMI TTS output path is empty")
	}
	speaker := strings.TrimSpace(req.Speaker)
	if speaker == "" {
		speaker = "zh_male_huoli"
	}

	devID := strings.TrimSpace(req.DeviceID)
	iid := strings.TrimSpace(req.IID)
	if devID == "" || iid == "" {
		detected := DetectLocalConfig()
		if devID == "" {
			devID = detected.DeviceID
		}
		if iid == "" {
			iid = detected.IID
		}
	}
	if devID == "" || iid == "" {
		return nil, errors.New("missing Jianying device_id or iid (install/run Jianying Pro once or configure manually)")
	}

	baseWS := strings.TrimSpace(req.WSURL)
	if baseWS == "" {
		baseWS = SAMIWebSocketURL
	}
	retries := req.Retries
	if retries <= 0 {
		retries = 2
	}

	var oggBytes []byte
	var lastErr error
	for attempt := 0; attempt < retries; attempt++ {
		oggBytes, lastErr = callSAMIOnce(ctx, baseWS, text, speaker, devID, iid, req.InsecureSSL)
		if lastErr == nil && len(oggBytes) > 0 {
			break
		}
		if attempt+1 < retries {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(350 * time.Millisecond):
			}
		}
	}
	if lastErr != nil {
		return nil, lastErr
	}
	if len(oggBytes) == 0 {
		return nil, errors.New("SAMI TTS returned empty audio")
	}

	if err := os.MkdirAll(filepath.Dir(req.OutPath), 0o755); err != nil {
		return nil, err
	}

	format := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(req.OutputFormat), "."))
	if format == "" {
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(req.OutPath), "."))
		if ext == "mp3" || ext == "wav" {
			format = ext
		} else {
			format = "wav"
		}
	}

	ffmpeg := strings.TrimSpace(req.FFmpegPath)
	if ffmpeg == "" {
		if p, err := exec.LookPath("ffmpeg"); err == nil {
			ffmpeg = p
		}
	}
	if ffmpeg == "" {
		// Fall back to writing raw OGG if FFmpeg is genuinely absent, with explicit format tag.
		if err := os.WriteFile(req.OutPath, oggBytes, 0o644); err != nil {
			return nil, err
		}
		return &SAMIResult{
			AudioPath: req.OutPath,
			Bytes:     int64(len(oggBytes)),
			Speaker:   speaker,
			Format:    "ogg",
		}, nil
	}

	tmpOGG, err := os.CreateTemp(filepath.Dir(req.OutPath), "mochi_sami_*.ogg")
	if err != nil {
		return nil, err
	}
	tmpOGGPath := tmpOGG.Name()
	defer os.Remove(tmpOGGPath)
	if _, err := tmpOGG.Write(oggBytes); err != nil {
		_ = tmpOGG.Close()
		return nil, err
	}
	if err := tmpOGG.Close(); err != nil {
		return nil, err
	}

	args := []string{"-y", "-loglevel", "error", "-i", tmpOGGPath, "-ar", "48000", "-ac", "1"}
	if format == "mp3" {
		args = append(args, "-c:a", "libmp3lame", "-b:a", "128k")
	} else {
		args = append(args, "-c:a", "pcm_s16le")
	}
	args = append(args, req.OutPath)

	cmd := exec.CommandContext(ctx, ffmpeg, args...)
	hideWindow(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("FFmpeg decode SAMI ogg_opus failed: %w %s", err, strings.TrimSpace(stderr.String()))
	}

	info, err := os.Stat(req.OutPath)
	if err != nil {
		return nil, err
	}
	return &SAMIResult{
		AudioPath: req.OutPath,
		Bytes:     info.Size(),
		Speaker:   speaker,
		Format:    format,
	}, nil
}

func callSAMIOnce(ctx context.Context, baseWS, text, speaker, devID, iid string, insecureSSL bool) ([]byte, error) {
	u, err := url.Parse(baseWS)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("device_id", devID)
	q.Set("iid", iid)
	u.RawQuery = q.Encode()

	dialer := websocket.Dialer{HandshakeTimeout: 20 * time.Second}
	if insecureSSL {
		dialer.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec
	}
	headers := http.Header{}
	headers.Set("User-Agent", fmt.Sprintf("JianyingPro/5.9.0.11632 (Windows 10.0.19045; app_id:%s; device_id:%s)", SAMIAppID, devID))

	conn, _, err := dialer.DialContext(ctx, u.String(), headers)
	if err != nil {
		return nil, fmt.Errorf("SAMI WebSocket connect failed: %w", err)
	}
	defer conn.Close()

	randBuf := make([]byte, 4)
	_, _ = rand.Read(randBuf)
	taskID := "ai_gen_" + hex.EncodeToString(randBuf)

	payloadBytes, err := json.Marshal(map[string]any{
		"text":    text,
		"speaker": speaker,
		"audio_config": map[string]any{
			"format":      "ogg_opus",
			"sample_rate": 24000,
			"bit_rate":    64000,
		},
	})
	if err != nil {
		return nil, err
	}
	startMsg := map[string]any{
		"app_id":     SAMIAppID,
		"appkey":     SAMIAppKey,
		"event":      "StartTask",
		"namespace":  "TTS",
		"task_id":    taskID,
		"message_id": taskID + "_0",
		"payload":    string(payloadBytes),
	}
	if err := conn.WriteJSON(startMsg); err != nil {
		return nil, err
	}
	finishMsg := map[string]any{
		"appkey":    SAMIAppKey,
		"event":     "FinishTask",
		"namespace": "TTS",
	}
	if err := conn.WriteJSON(finishMsg); err != nil {
		return nil, err
	}

	var audioBuf bytes.Buffer
	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		_ = conn.SetReadDeadline(time.Now().Add(15 * time.Second))
		msgType, data, err := conn.ReadMessage()
		if err != nil {
			return nil, fmt.Errorf("SAMI read failed: %w", err)
		}
		if msgType == websocket.TextMessage {
			var ev samiEventMsg
			if err := json.Unmarshal(data, &ev); err != nil {
				continue
			}
			if ev.Event == "TaskFailed" {
				return nil, fmt.Errorf("SAMI Error: %s (Code: %d)", ev.StatusText, ev.StatusCode)
			}
			if ev.Event == "TaskFinished" {
				break
			}
		} else if msgType == websocket.BinaryMessage {
			audioBuf.Write(data)
		}
	}
	if audioBuf.Len() == 0 {
		return nil, errors.New("SAMI returned no audio bytes")
	}
	return audioBuf.Bytes(), nil
}
