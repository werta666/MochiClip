package videogen

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Config struct {
	Provider string // siliconflow | openai_compat | custom
	BaseURL  string
	APIKey   string
	Model    string
}

type Preset struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	BaseURL string `json:"baseURL"`
	Model   string `json:"model"`
}

func Presets() []Preset {
	return []Preset{
		{ID: "siliconflow", Name: "SiliconFlow (Wan2.1)", BaseURL: "https://api.siliconflow.cn/v1", Model: "Wan-AI/Wan2.1-T2V-14B"},
		{ID: "openai_compat", Name: "OpenAI 兼容视频网关", BaseURL: "https://api.openai.com/v1", Model: "sora-2"},
		{ID: "custom", Name: "自定义 AI 视频接口", BaseURL: "", Model: ""},
	}
}

type Client struct {
	cfg        Config
	httpClient *http.Client
}

func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}

// GenerateClip submits a text-to-video job (SiliconFlow async submit+status protocol) and downloads the MP4.
func (c *Client) GenerateClip(ctx context.Context, prompt, aspect, outPath string) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(c.cfg.BaseURL), "/")
	if base == "" || strings.TrimSpace(c.cfg.APIKey) == "" {
		return "", errors.New("未配置 AI 视频生成 API Base URL 或 API Key")
	}
	model := strings.TrimSpace(c.cfg.Model)
	if model == "" {
		model = "Wan-AI/Wan2.1-T2V-14B"
	}
	imgSize := "720x1280"
	if aspect == "16:9" {
		imgSize = "1280x720"
	}

	body, _ := json.Marshal(map[string]any{
		"model":      model,
		"prompt":     strings.TrimSpace(prompt),
		"image_size": imgSize,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/video/submit", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(c.cfg.APIKey))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("AI 视频提交失败 HTTP %d: %s", resp.StatusCode, string(raw))
	}

	var submitRes struct {
		RequestID string `json:"requestId"`
		ID        string `json:"id"`
	}
	_ = json.Unmarshal(raw, &submitRes)
	reqID := submitRes.RequestID
	if reqID == "" {
		reqID = submitRes.ID
	}
	if reqID == "" {
		return "", errors.New("AI 视频 API 未返回任务 ID")
	}

	// Poll up to 4 minutes.
	deadline := time.Now().Add(4 * time.Minute)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(5 * time.Second):
		}

		pollBody, _ := json.Marshal(map[string]string{"requestId": reqID})
		pReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, base+"/video/status", bytes.NewReader(pollBody))
		pReq.Header.Set("Content-Type", "application/json")
		pReq.Header.Set("Authorization", "Bearer "+strings.TrimSpace(c.cfg.APIKey))
		pResp, err := c.httpClient.Do(pReq)
		if err != nil {
			continue
		}
		pRaw, _ := io.ReadAll(io.LimitReader(pResp.Body, 4<<20))
		pResp.Body.Close()

		var statusRes struct {
			Status  string `json:"status"`
			Reason  string `json:"reason"`
			Results struct {
				Videos []struct {
					URL string `json:"url"`
				} `json:"videos"`
			} `json:"results"`
		}
		if json.Unmarshal(pRaw, &statusRes) != nil {
			continue
		}
		switch strings.ToLower(statusRes.Status) {
		case "succeed", "succeeded", "completed":
			if len(statusRes.Results.Videos) == 0 || statusRes.Results.Videos[0].URL == "" {
				return "", errors.New("AI 视频任务完成但未返回视频链接")
			}
			return c.download(ctx, statusRes.Results.Videos[0].URL, outPath)
		case "failed", "error":
			return "", fmt.Errorf("AI 视频生成失败: %s", statusRes.Reason)
		}
	}
	return "", errors.New("AI 视频生成超时")
}

func (c *Client) download(ctx context.Context, rawURL, outPath string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return "", err
	}
	f, err := os.Create(outPath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(f, io.LimitReader(resp.Body, 120<<20)); err != nil {
		return "", err
	}
	return outPath, nil
}
