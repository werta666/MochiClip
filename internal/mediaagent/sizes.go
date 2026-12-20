package mediaagent

import (
	"fmt"
	"strconv"
	"strings"
)

// SizePreset defines a mobile-first image or video resolution preset.
type SizePreset struct {
	Value       string `json:"value"`
	Label       string `json:"label"`
	AspectRatio string `json:"aspectRatio"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Category    string `json:"category"` // portrait | square | landscape
}

// MobileSizes returns mainstream mobile-first image/video resolutions for Douyin, Xiaohongshu, Reels, and Bilibili.
func MobileSizes() []SizePreset {
	return []SizePreset{
		{Value: "1080x1920", Label: "1080×1920 (9:16 抖音/快手/视频号全屏高清)", AspectRatio: "9:16", Width: 1080, Height: 1920, Category: "portrait"},
		{Value: "720x1280", Label: "720×1280 (9:16 竖屏流畅版 · AI视频推荐)", AspectRatio: "9:16", Width: 720, Height: 1280, Category: "portrait"},
		{Value: "768x1344", Label: "768×1344 (9:16 竖版生图 · FLUX/SDXL)", AspectRatio: "9:16", Width: 768, Height: 1344, Category: "portrait"},
		{Value: "1024x1792", Label: "1024×1792 (9:16 超清竖版 · OpenAI)", AspectRatio: "9:16", Width: 1024, Height: 1792, Category: "portrait"},
		{Value: "1080x1440", Label: "1080×1440 (3:4 小红书高清图文)", AspectRatio: "3:4", Width: 1080, Height: 1440, Category: "portrait"},
		{Value: "768x1024", Label: "768×1024 (3:4 小红书生图标准)", AspectRatio: "3:4", Width: 768, Height: 1024, Category: "portrait"},
		{Value: "1024x1536", Label: "1024×1536 (2:3 手机海报竖图 · GPT-Image-1)", AspectRatio: "2:3", Width: 1024, Height: 1536, Category: "portrait"},
		{Value: "1080x1350", Label: "1080×1350 (4:5 社媒竖版卡片)", AspectRatio: "4:5", Width: 1080, Height: 1350, Category: "portrait"},
		{Value: "1024x1024", Label: "1024×1024 (1:1 通用方图)", AspectRatio: "1:1", Width: 1024, Height: 1024, Category: "square"},
		{Value: "1280x720", Label: "1280×720 (16:9 横屏 · B站/YouTube)", AspectRatio: "16:9", Width: 1280, Height: 720, Category: "landscape"},
	}
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a <= 0 {
		return 1
	}
	return a
}

// ParseSize parses strings like "1080x1920", "768*1024", or "9:16" into width, height, and aspectRatio.
func ParseSize(raw string) (width int, height int, aspectRatio string) {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "×", "x")
	s = strings.ReplaceAll(s, "*", "x")
	if parts := strings.Split(s, "x"); len(parts) == 2 {
		w, errW := strconv.Atoi(strings.TrimSpace(parts[0]))
		h, errH := strconv.Atoi(strings.TrimSpace(parts[1]))
		if errW == nil && errH == nil && w > 0 && h > 0 {
			g := gcd(w, h)
			return w, h, fmt.Sprintf("%d:%d", w/g, h/g)
		}
	}
	// Handle aspect ratio input directly
	switch s {
	case "3:4":
		return 1080, 1440, "3:4"
	case "2:3":
		return 1024, 1536, "2:3"
	case "4:5":
		return 1080, 1350, "4:5"
	case "1:1":
		return 1024, 1024, "1:1"
	case "16:9":
		return 1280, 720, "16:9"
	default:
		return 1080, 1920, "9:16"
	}
}

func NormalizeSizeString(raw, fallback string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		s = strings.TrimSpace(fallback)
	}
	if s == "" {
		s = "1080x1920"
	}
	w, h, _ := ParseSize(s)
	return fmt.Sprintf("%dx%d", w, h)
}
