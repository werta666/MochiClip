package imagegen

import (
	"bytes"
	"context"
	"encoding/base64"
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
	BaseURL string
	APIKey  string
	Model   string
	Size    string
}

type Preset struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	BaseURL string `json:"baseURL"`
	Model   string `json:"model"`
	Size    string `json:"size"`
}

func Presets() []Preset {
	return []Preset{
		{ID: "siliconflow", Name: "SiliconFlow (FLUX.1)", BaseURL: "https://api.siliconflow.cn/v1", Model: "black-forest-labs/FLUX.1-schnell", Size: "768x1024"},
		{ID: "openai", Name: "OpenAI (gpt-image-1)", BaseURL: "https://api.openai.com/v1", Model: "gpt-image-1", Size: "1024x1536"},
		{ID: "custom", Name: "自定义 OpenAI 兼容生图", BaseURL: "", Model: "", Size: "1024x1024"},
	}
}

type Client struct {
	cfg        Config
	httpClient *http.Client
}

func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: 120 * time.Second},
	}
}

type genResp struct {
	Data []struct {
		B64JSON string `json:"b64_json"`
		URL     string `json:"url"`
	} `json:"data"`
	Images []struct {
		URL string `json:"url"`
	} `json:"images"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// Generate saves an AI-generated image to outPath via OpenAI-compatible /images/generations.
func (c *Client) Generate(ctx context.Context, prompt, size, outPath string) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(c.cfg.BaseURL), "/")
	if base == "" {
		return "", errors.New("未配置生图 API Base URL")
	}
	model := strings.TrimSpace(c.cfg.Model)
	if model == "" {
		model = "black-forest-labs/FLUX.1-schnell"
	}
	if strings.TrimSpace(size) == "" {
		size = strings.TrimSpace(c.cfg.Size)
	}
	if size == "" {
		size = "768x1024"
	}

	payloadMap := map[string]any{
		"model":  model,
		"prompt": strings.TrimSpace(prompt),
		"n":      1,
		"size":   size,
	}
	if strings.Contains(strings.ToLower(base), "siliconflow") {
		payloadMap["image_size"] = size
	}
	bodyBytes, err := json.Marshal(payloadMap)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/images/generations", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if key := strings.TrimSpace(c.cfg.APIKey); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("生图请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 25<<20))
	if err != nil {
		return "", err
	}
	var parsed genResp
	_ = json.Unmarshal(respBytes, &parsed)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if parsed.Error != nil && parsed.Error.Message != "" {
			return "", fmt.Errorf("生图 HTTP %d: %s", resp.StatusCode, parsed.Error.Message)
		}
		return "", fmt.Errorf("生图 HTTP %d: %s", resp.StatusCode, truncate(string(respBytes), 260))
	}

	var imgBytes []byte
	var imgURL string
	if len(parsed.Data) > 0 {
		if parsed.Data[0].B64JSON != "" {
			imgBytes, err = base64.StdEncoding.DecodeString(parsed.Data[0].B64JSON)
			if err != nil {
				return "", fmt.Errorf("解码 b64_json 失败: %w", err)
			}
		} else {
			imgURL = parsed.Data[0].URL
		}
	} else if len(parsed.Images) > 0 {
		imgURL = parsed.Images[0].URL
	}

	if len(imgBytes) == 0 && imgURL != "" {
		imgReq, err := http.NewRequestWithContext(ctx, http.MethodGet, imgURL, nil)
		if err != nil {
			return "", err
		}
		imgResp, err := c.httpClient.Do(imgReq)
		if err != nil {
			return "", fmt.Errorf("下载生成图片失败: %w", err)
		}
		defer imgResp.Body.Close()
		imgBytes, err = io.ReadAll(io.LimitReader(imgResp.Body, 25<<20))
		if err != nil {
			return "", err
		}
	}
	if len(imgBytes) == 0 {
		return "", errors.New("生图 API 未返回图片数据")
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(outPath, imgBytes, 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}
