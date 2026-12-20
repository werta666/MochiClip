package stock

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

type Material struct {
	URL       string  `json:"url"`
	LocalPath string  `json:"localPath"`
	IsImage   bool    `json:"isImage"`
	Width     int     `json:"width"`
	Height    int     `json:"height"`
	Duration  float64 `json:"duration"`
	Source    string  `json:"source"` // pexels | pixabay | local
	Keyword   string  `json:"keyword"`
	Tags      string  `json:"tags"`
	Score     int     `json:"score"`
}

type SceneQuery struct {
	Keywords    []string
	DurationSec float64
}

type SearchOptions struct {
	Keywords         []string
	Scenes           []SceneQuery // When provided, binds materials per scene with semantic scoring.
	Aspect           string       // 9:16 | 16:9
	PexelsAPIKey     string
	PixabayAPIKey    string
	LocalMaterialDir string
	CacheDir         string
	MaxItems         int
}

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// ScoreMaterial ranks a stock candidate by orientation fit, resolution, duration fit, and keyword relevance.
func ScoreMaterial(m Material, portrait bool, targetDur float64, keywords []string, alreadyUsed bool) int {
	score := 0
	if m.Width > 0 && m.Height > 0 {
		isPort := m.Height >= m.Width
		if isPort == portrait {
			score += 40
		} else {
			score -= 10
		}
		shortEdge := min(m.Width, m.Height)
		if shortEdge >= 720 && shortEdge <= 1200 {
			score += 25
		} else if shortEdge > 1200 {
			score += 18
		} else if shortEdge >= 480 {
			score += 8
		}
	}
	if m.Duration > 0 && targetDur > 0 {
		if m.Duration >= targetDur && m.Duration <= targetDur*4 {
			score += 20
		} else if m.Duration >= 2.0 {
			score += 10
		}
	}
	haystack := strings.ToLower(m.Keyword + " " + m.Tags + " " + m.URL)
	for _, kw := range keywords {
		for _, tok := range strings.Fields(strings.ToLower(kw)) {
			if len(tok) >= 3 && strings.Contains(haystack, tok) {
				score += 8
			}
		}
	}
	if alreadyUsed {
		score -= 50
	}
	return score
}

// FetchMaterials gathers stock clips/images concurrently.
// When opts.Scenes is provided and stock API keys exist, it searches per scene and picks the highest-scoring
// unique clip per scene so visuals align semantically with the script rather than random stock dumps.
func (c *Client) FetchMaterials(ctx context.Context, opts SearchOptions) ([]Material, error) {
	maxItems := opts.MaxItems
	if maxItems <= 0 {
		maxItems = 8
	}
	if opts.CacheDir != "" {
		if err := os.MkdirAll(opts.CacheDir, 0o755); err != nil {
			return nil, err
		}
	}

	portrait := opts.Aspect != "16:9"
	hasRemote := strings.TrimSpace(opts.PexelsAPIKey) != "" || strings.TrimSpace(opts.PixabayAPIKey) != ""

	var locals []Material
	if dir := strings.TrimSpace(opts.LocalMaterialDir); dir != "" {
		if l, err := ScanLocalMaterials(dir); err == nil {
			locals = l
		}
	}

	var chosen []Material

	// Semantic per-scene matching when Scenes + remote keys exist.
	if hasRemote && len(opts.Scenes) > 0 {
		scenePool := make([][]Material, len(opts.Scenes))
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(4)
		for idx, sc := range opts.Scenes {
			idx, sc := idx, sc
			g.Go(func() error {
				kws := uniqueKeywords(sc.Keywords)
				if len(kws) == 0 {
					kws = uniqueKeywords(opts.Keywords)
				}
				if len(kws) == 0 {
					kws = []string{"minimalist aesthetic"}
				}
				var list []Material
				for _, kw := range kws[:min(2, len(kws))] {
					if key := strings.TrimSpace(opts.PexelsAPIKey); key != "" {
						if items, err := c.searchPexelsVideos(gctx, key, kw, portrait, 5); err == nil {
							list = append(list, items...)
						}
					}
					if key := strings.TrimSpace(opts.PixabayAPIKey); key != "" {
						if items, err := c.searchPixabayVideos(gctx, key, kw, 5); err == nil {
							list = append(list, items...)
						}
					}
					if len(list) >= 3 {
						break
					}
				}
				scenePool[idx] = list
				return nil
			})
		}
		_ = g.Wait()

		usedURL := make(map[string]bool)
		for idx, list := range scenePool {
			if len(list) == 0 {
				continue
			}
			sc := opts.Scenes[idx]
			for i := range list {
				list[i].Score = ScoreMaterial(list[i], portrait, sc.DurationSec, sc.Keywords, usedURL[list[i].URL])
			}
			sort.SliceStable(list, func(i, j int) bool { return list[i].Score > list[j].Score })
			best := list[0]
			usedURL[best.URL] = true
			chosen = append(chosen, best)
		}
	} else if hasRemote {
		// Keyword-based fallback search.
		var mu sync.Mutex
		seen := make(map[string]struct{})
		keywords := uniqueKeywords(opts.Keywords)
		if len(keywords) == 0 {
			keywords = []string{"minimalist lifestyle"}
		}
		g, gctx := errgroup.WithContext(ctx)
		g.SetLimit(4)
		for _, kw := range keywords {
			kw := kw
			if key := strings.TrimSpace(opts.PexelsAPIKey); key != "" {
				g.Go(func() error {
					if items, err := c.searchPexelsVideos(gctx, key, kw, portrait, 4); err == nil {
						mu.Lock()
						for _, it := range items {
							if _, ok := seen[it.URL]; !ok {
								seen[it.URL] = struct{}{}
								chosen = append(chosen, it)
							}
						}
						mu.Unlock()
					}
					return nil
				})
			}
			if key := strings.TrimSpace(opts.PixabayAPIKey); key != "" {
				g.Go(func() error {
					if items, err := c.searchPixabayVideos(gctx, key, kw, 4); err == nil {
						mu.Lock()
						for _, it := range items {
							if _, ok := seen[it.URL]; !ok {
								seen[it.URL] = struct{}{}
								chosen = append(chosen, it)
							}
						}
						mu.Unlock()
					}
					return nil
				})
			}
		}
		_ = g.Wait()
	}

	// Merge local materials when remote is empty or mixed.
	if len(chosen) == 0 {
		chosen = append(chosen, locals...)
	} else if len(locals) > 0 && len(chosen) < maxItems {
		chosen = append(chosen, locals...)
	}

	if len(chosen) == 0 {
		return nil, errors.New("未找到可用素材：请配置 Pexels/Pixabay API Key 或在偏好设置中选择本地素材文件夹")
	}
	if len(chosen) > maxItems {
		chosen = chosen[:maxItems]
	}

	// Download remote materials concurrently while preserving scene order!
	results := make([]*Material, len(chosen))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(4)
	for i, item := range chosen {
		i, item := i, item
		if item.LocalPath != "" {
			cp := item
			results[i] = &cp
			continue
		}
		g.Go(func() error {
			localPath, err := c.downloadCached(gctx, item.URL, opts.CacheDir)
			if err != nil {
				return nil
			}
			cp := item
			cp.LocalPath = localPath
			results[i] = &cp
			return nil
		})
	}
	_ = g.Wait()

	out := make([]Material, 0, len(results))
	for _, r := range results {
		if r != nil {
			out = append(out, *r)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("素材下载失败，请检查网络连接或改用本地素材库")
	}
	return out, nil
}

// PickRandomImage finds a random image from localDir or Pexels photo search (used by Mode 4 static audio video).
func (c *Client) PickRandomImage(ctx context.Context, localDir, pexelsKey, keyword, cacheDir string, portrait bool) (string, error) {
	if dir := strings.TrimSpace(localDir); dir != "" {
		if locals, err := ScanLocalMaterials(dir); err == nil {
			var imgs []string
			for _, m := range locals {
				if m.IsImage {
					imgs = append(imgs, m.LocalPath)
				}
			}
			if len(imgs) > 0 {
				return imgs[rand.Intn(len(imgs))], nil
			}
		}
	}
	if key := strings.TrimSpace(pexelsKey); key != "" {
		if kw := strings.TrimSpace(keyword); kw == "" {
			keyword = "minimalist aesthetic calm"
		}
		orientation := "landscape"
		if portrait {
			orientation = "portrait"
		}
		u := fmt.Sprintf("https://api.pexels.com/v1/search?query=%s&orientation=%s&per_page=10",
			url.QueryEscape(keyword), orientation)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err == nil {
			req.Header.Set("Authorization", key)
			if resp, err := c.httpClient.Do(req); err == nil {
				defer resp.Body.Close()
				var parsed struct {
					Photos []struct {
						Src struct {
							Large2x string `json:"large2x"`
							Large   string `json:"large"`
						} `json:"src"`
					} `json:"photos"`
				}
				if json.NewDecoder(resp.Body).Decode(&parsed) == nil && len(parsed.Photos) > 0 {
					pick := parsed.Photos[rand.Intn(len(parsed.Photos))]
					imgURL := pick.Src.Large2x
					if imgURL == "" {
						imgURL = pick.Src.Large
					}
					if imgURL != "" {
						return c.downloadCached(ctx, imgURL, cacheDir)
					}
				}
			}
		}
	}
	return "", errors.New("未找到背景图片：请选择一张静态图片、配置本地素材目录或 Pexels Key")
}

// ScanLocalMaterials returns video/image files inside a directory (non-recursive).
func ScanLocalMaterials(dir string) ([]Material, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []Material
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		isImg := false
		switch ext {
		case ".mp4", ".mov", ".mkv", ".webm", ".m4v":
			isImg = false
		case ".jpg", ".jpeg", ".png", ".webp":
			isImg = true
		default:
			continue
		}
		out = append(out, Material{
			LocalPath: filepath.Join(dir, e.Name()),
			IsImage:   isImg,
			Source:    "local",
			Tags:      e.Name(),
		})
	}
	return out, nil
}

type pexelsResp struct {
	Videos []struct {
		URL        string  `json:"url"`
		Width      int     `json:"width"`
		Height     int     `json:"height"`
		Duration   float64 `json:"duration"`
		VideoFiles []struct {
			Link     string `json:"link"`
			Width    int    `json:"width"`
			Height   int    `json:"height"`
			FileType string `json:"file_type"`
		} `json:"video_files"`
	} `json:"videos"`
}

func (c *Client) searchPexelsVideos(ctx context.Context, apiKey, keyword string, portrait bool, perPage int) ([]Material, error) {
	orientation := "landscape"
	if portrait {
		orientation = "portrait"
	}
	u := fmt.Sprintf("https://api.pexels.com/videos/search?query=%s&orientation=%s&per_page=%d",
		url.QueryEscape(keyword), orientation, perPage)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pexels status %d", resp.StatusCode)
	}

	var parsed pexelsResp
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}

	var out []Material
	for _, v := range parsed.Videos {
		bestURL := ""
		bestW, bestH := 0, 0
		for _, f := range v.VideoFiles {
			if f.FileType != "" && !strings.Contains(f.FileType, "mp4") {
				continue
			}
			shortEdge := min(f.Width, f.Height)
			if shortEdge < 480 {
				continue
			}
			if bestURL == "" || (shortEdge >= 720 && shortEdge <= 1080) {
				bestURL = f.Link
				bestW = f.Width
				bestH = f.Height
			}
		}
		if bestURL == "" && len(v.VideoFiles) > 0 {
			bestURL = v.VideoFiles[0].Link
			bestW = v.VideoFiles[0].Width
			bestH = v.VideoFiles[0].Height
		}
		if bestURL != "" {
			out = append(out, Material{
				URL:      bestURL,
				Width:    bestW,
				Height:   bestH,
				Duration: v.Duration,
				Source:   "pexels",
				Keyword:  keyword,
				Tags:     v.URL,
			})
		}
	}
	return out, nil
}

type pixabayResp struct {
	Hits []struct {
		Tags     string  `json:"tags"`
		Duration float64 `json:"duration"`
		Videos   struct {
			Large struct {
				URL    string `json:"url"`
				Width  int    `json:"width"`
				Height int    `json:"height"`
			} `json:"large"`
			Medium struct {
				URL    string `json:"url"`
				Width  int    `json:"width"`
				Height int    `json:"height"`
			} `json:"medium"`
		} `json:"videos"`
	} `json:"hits"`
}

func (c *Client) searchPixabayVideos(ctx context.Context, apiKey, keyword string, perPage int) ([]Material, error) {
	u := fmt.Sprintf("https://pixabay.com/api/videos/?key=%s&q=%s&per_page=%d&safesearch=true",
		url.QueryEscape(apiKey), url.QueryEscape(keyword), max(3, perPage))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pixabay status %d", resp.StatusCode)
	}
	var parsed pixabayResp
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	var out []Material
	for _, h := range parsed.Hits {
		vf := h.Videos.Medium
		if vf.URL == "" {
			vf = h.Videos.Large
		}
		if vf.URL != "" {
			out = append(out, Material{
				URL:      vf.URL,
				Width:    vf.Width,
				Height:   vf.Height,
				Duration: h.Duration,
				Source:   "pixabay",
				Keyword:  keyword,
				Tags:     h.Tags,
			})
		}
	}
	return out, nil
}

func (c *Client) downloadCached(ctx context.Context, rawURL, cacheDir string) (string, error) {
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(rawURL))
	name := hex.EncodeToString(sum[:12]) + ".mp4"
	low := strings.ToLower(rawURL)
	if strings.Contains(low, ".jpg") || strings.Contains(low, ".jpeg") || strings.Contains(low, "images.pexels.com") {
		name = hex.EncodeToString(sum[:12]) + ".jpg"
	} else if strings.Contains(low, ".png") {
		name = hex.EncodeToString(sum[:12]) + ".png"
	}
	dst := filepath.Join(cacheDir, name)
	if info, err := os.Stat(dst); err == nil && info.Size() > 1024 {
		return dst, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download status %d", resp.StatusCode)
	}

	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	_, copyErr := io.Copy(f, io.LimitReader(resp.Body, 80<<20))
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return "", copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return "", closeErr
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return dst, nil
}

func uniqueKeywords(kws []string) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, k := range kws {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		lk := strings.ToLower(k)
		if _, ok := seen[lk]; ok {
			continue
		}
		seen[lk] = struct{}{}
		out = append(out, k)
	}
	return out
}
