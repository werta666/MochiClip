package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"mochiclip/internal/editor"
	"mochiclip/internal/store"
)

// ==================== BGM Music Library ====================

func (a *App) bgmDir() string {
	dir := filepath.Join(a.dataDir, "bgm")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func (a *App) ListBGMTracks() ([]store.BGMTrack, error) {
	if a.store == nil {
		return []store.BGMTrack{}, nil
	}
	list, err := a.store.ListBGMTracks()
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (a *App) ImportBGMTracks() ([]store.BGMTrack, error) {
	if a.ctx == nil {
		return nil, errors.New("app context not ready")
	}
	paths, err := wailsRuntime.OpenMultipleFilesDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择要导入的 BGM 音频文件",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "音频文件", Pattern: "*.mp3;*.wav;*.m4a;*.aac;*.ogg;*.flac"},
		},
	})
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return []store.BGMTrack{}, nil
	}
	imported := make([]store.BGMTrack, 0, len(paths))
	for _, p := range paths {
		t, iErr := a.ImportBGMFile(p, "", "通用", "")
		if iErr == nil && t != nil {
			imported = append(imported, *t)
		}
	}
	return imported, nil
}

func (a *App) ImportBGMFile(srcPath, name, category, tags string) (*store.BGMTrack, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	srcPath = strings.TrimSpace(srcPath)
	if srcPath == "" {
		return nil, errors.New("音频路径为空")
	}
	info, err := os.Stat(srcPath)
	if err != nil || info.IsDir() {
		return nil, fmt.Errorf("无法读取音频文件: %w", err)
	}
	ext := strings.ToLower(filepath.Ext(srcPath))
	switch ext {
	case ".mp3", ".wav", ".m4a", ".aac", ".ogg", ".flac":
	default:
		return nil, fmt.Errorf("不支持的音频格式: %s", ext)
	}

	id := "bgm-" + uuid.NewString()[:8]
	baseName := strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
	displayName := strings.TrimSpace(name)
	if displayName == "" {
		displayName = baseName
	}
	safeBase := sanitizeSlug(baseName)
	dst := filepath.Join(a.bgmDir(), fmt.Sprintf("%s_%s%s", safeBase, id[4:], ext))

	in, err := os.Open(srcPath)
	if err != nil {
		return nil, err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return nil, err
	}
	n, cpErr := io.Copy(out, in)
	clErr := out.Close()
	if cpErr != nil || clErr != nil {
		_ = os.Remove(dst)
		if cpErr != nil {
			return nil, cpErr
		}
		return nil, clErr
	}

	durSec := 0.0
	if cfg, cErr := a.store.GetSettings(); cErr == nil {
		env := editor.DetectEnvironment(cfg.FFmpegPath, cfg.FFprobePath)
		if env.FFprobeFound {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			if d, pErr := editor.ProbeDuration(ctx, env.FFprobePath, dst); pErr == nil && d > 0 {
				durSec = d
			}
			cancel()
		}
	}

	if strings.TrimSpace(category) == "" {
		category = "通用"
	}
	track := store.BGMTrack{
		ID:          id,
		Name:        displayName,
		Category:    strings.TrimSpace(category),
		FilePath:    dst,
		DurationSec: durSec,
		SizeBytes:   n,
		Tags:        strings.TrimSpace(tags),
		CreatedAt:   time.Now().Format(time.RFC3339),
	}
	if err := a.store.UpsertBGMTrack(track); err != nil {
		_ = os.Remove(dst)
		return nil, err
	}
	return &track, nil
}

func (a *App) UpdateBGMTrack(id, name, category, tags string) (*store.BGMTrack, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	existing, err := a.store.GetBGMTrack(strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if n := strings.TrimSpace(name); n != "" {
		existing.Name = n
	}
	if c := strings.TrimSpace(category); c != "" {
		existing.Category = c
	}
	existing.Tags = strings.TrimSpace(tags)
	if err := a.store.UpsertBGMTrack(*existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (a *App) DeleteBGMTrack(id string) error {
	if a.store == nil {
		return errors.New("store not ready")
	}
	existing, err := a.store.GetBGMTrack(strings.TrimSpace(id))
	if err == nil && existing != nil && existing.FilePath != "" {
		dirAbs, _ := filepath.Abs(a.bgmDir())
		fileAbs, _ := filepath.Abs(existing.FilePath)
		if strings.HasPrefix(strings.ToLower(fileAbs), strings.ToLower(dirAbs+string(filepath.Separator))) {
			_ = os.Remove(fileAbs)
		}
	}
	return a.store.DeleteBGMTrack(strings.TrimSpace(id))
}

func (a *App) OpenBGMDir() error {
	a.OpenPathInExplorer(a.bgmDir())
	return nil
}

// ==================== Canvas Cover Skill Detection & Studio ====================

type CoverSkillEnvStatus struct {
	Found         bool     `json:"found"`
	BaseDir       string   `json:"baseDir"`
	RoyCoverPy    string   `json:"royCoverPy"`
	TemplateHTML  string   `json:"templateHTML"`
	ShotCJS       string   `json:"shotCJS"`
	BuiltInReady  bool     `json:"builtInReady"`
	RequiresImage bool     `json:"requiresImage"`
	Summary       string   `json:"summary"`
	Missing       []string `json:"missing"`
}

func (a *App) DetectCoverSkillEnv(configuredDir string) CoverSkillEnvStatus {
	base := strings.TrimSpace(configuredDir)
	if base == "" && a.store != nil {
		if cfg, err := a.store.GetSettings(); err == nil {
			base = strings.TrimSpace(cfg.CoverSkillDir)
		}
	}
	candidates := []string{}
	if base != "" {
		candidates = append(candidates, base)
	}
	candidates = append(candidates,
		`E:\BaiduNetdiskDownload\AI自动化视频工作流_引擎脚本`,
		`D:\AI自动化视频工作流_引擎脚本`,
		`C:\AI自动化视频工作流_引擎脚本`,
	)

	chosen := ""
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			chosen = c
			break
		}
	}

	status := CoverSkillEnvStatus{
		BaseDir:       chosen,
		BuiltInReady:  true,
		RequiresImage: false,
		Missing:       []string{},
	}
	if chosen == "" {
		status.Summary = "未检测到外部封面脚本目录；内置 HTML5 Canvas 封面引擎已就绪（零生图消耗）"
		status.Missing = append(status.Missing, "外部封面脚本目录")
		return status
	}

	royPy := filepath.Join(chosen, "脚本", "90_公共库", "01_工具", "roy_cover.py")
	tplHTML := filepath.Join(chosen, "脚本", "04_剪辑", "roy16x9", "template.html")
	shotCJS := filepath.Join(chosen, "脚本", "04_剪辑", "motion", "shot_html.cjs")

	if fileExists(royPy) {
		status.RoyCoverPy = royPy
	} else {
		status.Missing = append(status.Missing, "roy_cover.py")
	}
	if fileExists(tplHTML) {
		status.TemplateHTML = tplHTML
	} else {
		status.Missing = append(status.Missing, "roy16x9/template.html")
	}
	if fileExists(shotCJS) {
		status.ShotCJS = shotCJS
	} else {
		status.Missing = append(status.Missing, "motion/shot_html.cjs")
	}

	status.Found = status.RoyCoverPy != "" && status.TemplateHTML != ""
	if status.Found {
		status.Summary = "已检测到外部 Canvas 封面模板（roy_cover.py + template.html），纯 HTML/Canvas 渲染，无需消耗生图 API"
	} else {
		status.Summary = "外部目录部分组件缺失，可直接使用内置 HTML5 Canvas 封面引擎（零生图消耗）"
	}
	return status
}

type CoverCopyResult struct {
	Title     string `json:"title"`
	Subtitle  string `json:"subtitle"`
	EnTagline string `json:"enTagline"`
	Tag       string `json:"tag"`
	Brand     string `json:"brand"`
}

func (a *App) GenerateCoverCopy(topic, script, preset string) (*CoverCopyResult, error) {
	if a.store == nil {
		return nil, errors.New("数据库未就绪")
	}
	cfg, err := a.store.GetSettings()
	if err != nil {
		return nil, err
	}
	cli := a.resolveLLMClient("", cfg)
	if cli == nil {
		return nil, errors.New("未配置可用 LLM 模型，请先在「设置」中添加")
	}
	topic = strings.TrimSpace(topic)
	script = strings.TrimSpace(script)
	if topic == "" && script == "" {
		return nil, errors.New("请输入视频主题或文案")
	}

	sysPrompt := `你是顶级短视频封面文案策划（适配抖音/小红书/B站高点击率封面）。
只输出严格 JSON（不要 markdown 代码块，不要解释）：
{
  "title": "主大标题（4-7个中文字，强反常识或直击痛点，适合超大粗体）",
  "subtitle": "副标题钩子（8-16个字，制造好奇或点出收益）",
  "enTagline": "简短高级感英文装饰词（2-4个词，如 WAKE UP EARLY）",
  "tag": "角落分类标签（2-4个字，如 认知觉醒 / 效率干货 / 情感真相）",
  "brand": "品牌角标文字（如 MochiClip 干货）"
}`
	userPrompt := fmt.Sprintf("封面版式：%s\n主题：%s\n文案摘要：%s", preset, topic, truncateRunes(script, 600))
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	raw, err := cli.ChatVision(ctx, sysPrompt, userPrompt, nil, 0.55)
	if err != nil {
		return nil, err
	}
	cleaned := strings.TrimSpace(raw)
	if idx := strings.Index(cleaned, "{"); idx >= 0 {
		cleaned = cleaned[idx:]
	}
	if idx := strings.LastIndex(cleaned, "}"); idx >= 0 {
		cleaned = cleaned[:idx+1]
	}
	var out CoverCopyResult
	if err := json.Unmarshal([]byte(cleaned), &out); err != nil {
		return nil, fmt.Errorf("解析封面文案 JSON 失败: %w", err)
	}
	return &out, nil
}

func (a *App) coversDir() string {
	dir := filepath.Join(a.dataDir, "covers")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

type SaveCoverResult struct {
	FilePath string `json:"filePath"`
	FileName string `json:"fileName"`
	URL      string `json:"url"`
}

func (a *App) SaveCoverPNG(dataURL, fileName, targetDir string) (*SaveCoverResult, error) {
	raw := strings.TrimSpace(dataURL)
	if idx := strings.Index(raw, ","); idx >= 0 {
		raw = raw[idx+1:]
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(data) < 64 {
		return nil, errors.New("无效的 PNG 图片数据")
	}
	dir := strings.TrimSpace(targetDir)
	if dir == "" {
		dir = a.coversDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(fileName)
	if name == "" {
		name = "cover_" + time.Now().Format("20060102_150405") + ".png"
	}
	name = sanitizeSlug(strings.TrimSuffix(name, filepath.Ext(name))) + ".png"
	outPath := filepath.Join(dir, name)
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		return nil, err
	}
	return &SaveCoverResult{
		FilePath: outPath,
		FileName: name,
		URL:      a.MediaURL(outPath),
	}, nil
}

func (a *App) OpenCoversDir() error {
	a.OpenPathInExplorer(a.coversDir())
	return nil
}

// ==================== Cover Templates CRUD & AI Skill-Driven Design ====================

func (a *App) ListCoverTemplates() ([]store.CoverTemplate, error) {
	if a.store == nil {
		return []store.CoverTemplate{}, nil
	}
	return a.store.ListCoverTemplates()
}

func (a *App) SaveCoverTemplate(tpl store.CoverTemplate) (*store.CoverTemplate, error) {
	if a.store == nil {
		return nil, errors.New("store not ready")
	}
	tpl.Name = strings.TrimSpace(tpl.Name)
	if tpl.Name == "" {
		return nil, errors.New("模板名称不能为空")
	}
	if strings.TrimSpace(tpl.ID) == "" {
		tpl.ID = "ctpl-" + uuid.NewString()[:8]
	}
	if strings.TrimSpace(tpl.Category) == "" {
		tpl.Category = "自定义"
	}
	if strings.TrimSpace(tpl.ConfigJSON) == "" {
		return nil, errors.New("模板配置不能为空")
	}
	if err := a.store.UpsertCoverTemplate(tpl); err != nil {
		return nil, err
	}
	return &tpl, nil
}

func (a *App) DeleteCoverTemplate(id string) error {
	if a.store == nil {
		return errors.New("store not ready")
	}
	return a.store.DeleteCoverTemplate(strings.TrimSpace(id))
}

type CoverDesignRequest struct {
	Topic       string `json:"topic"`
	Script      string `json:"script"`
	VideoStyle  string `json:"videoStyle"`
	ColorHint   string `json:"colorHint"`
	Aspect      string `json:"aspect"`      // 16:9 | 3:4
	SkillName   string `json:"skillName"`
	SkillRules  string `json:"skillRules"`
	KeepCopy    bool   `json:"keepCopy"`
}

type CoverDesignSpec struct {
	Preset        string `json:"preset"`        // h_16x9_safe | h_16x9_cinema | h_16x9_vs_split | h_16x9_tech_grid | v_3x4_red | v_3x4_magazine | v_3x4_yellow_bold | v_minimal_card
	Bg1           string `json:"bg1"`
	Bg2           string `json:"bg2"`
	Bg3           string `json:"bg3"`
	AccentColor   string `json:"accentColor"`
	TitleColor    string `json:"titleColor"`
	StrokeColor   string `json:"strokeColor"`
	SubColor      string `json:"subColor"`
	Motif         string `json:"motif"`         // none | grid | glow | stripes | frame | diagonal | filmbars | dots
	TitleAlign    string `json:"titleAlign"`    // left | center
	TitleScale    int    `json:"titleScale"`    // 80..125
	StrokeWidth   int    `json:"strokeWidth"`   // 0..24
	WatermarkText string `json:"watermarkText"`
	DesignNote    string `json:"designNote"`
	Title         string `json:"title"`
	Subtitle      string `json:"subtitle"`
	EnTagline     string `json:"enTagline"`
	Tag           string `json:"tag"`
	Brand         string `json:"brand"`
}

func (a *App) GenerateCoverDesign(req CoverDesignRequest) (*CoverDesignSpec, error) {
	if a.store == nil {
		return nil, errors.New("数据库未就绪")
	}
	cfg, err := a.store.GetSettings()
	if err != nil {
		return nil, err
	}
	cli := a.resolveLLMClient("", cfg)
	if cli == nil {
		return nil, errors.New("未配置可用 LLM 模型，请先在「设置」中添加")
	}

	aspect := strings.TrimSpace(req.Aspect)
	if aspect != "3:4" {
		aspect = "16:9"
	}
	presetsList := "h_16x9_safe（红条左对齐4:3安全区）, h_16x9_cinema（电影宽屏居中黑边感）, h_16x9_vs_split（斜切双栏对比/痛点对撞）, h_16x9_tech_grid（科技网格HUD角框）"
	if aspect == "3:4" {
		presetsList = "v_3x4_red（竖版冲击红标）, v_3x4_magazine（杂志刊号大水印）, v_3x4_yellow_bold（黄黑高点击大字报）, v_minimal_card（极简留白干货卡）"
	}

	skillBlock := ""
	if strings.TrimSpace(req.SkillRules) != "" {
		skillBlock = fmt.Sprintf("\n用户选定的设计 Skill（%s）核心规范：\n%s\n请严格贯彻上述视觉构图、配色克制原则与标题冲击力要求。\n",
			strings.TrimSpace(req.SkillName), truncateRunes(strings.TrimSpace(req.SkillRules), 900))
	}

	sysPrompt := fmt.Sprintf(`你是资深短视频视觉总监与封面配色设计师（零生图，纯 HTML5 Canvas 排版设计）。
你需要根据用户的视频主题、风格描述、配色要求与选定设计 Skill，输出一套完整、和谐、高点击率、文字高对比度可读的 Canvas 封面设计参数 JSON。
可选版式 preset（必须选其一）：%s
可选装饰纹样 motif（必须选其一）：none, grid, glow, stripes, frame, diagonal, filmbars, dots
%s
配色要求：
- 所有颜色必须是合法 6 位十六进制 #RRGGBB。
- bg1/bg2/bg3 构成有层次感的渐变背景；titleColor 与背景必须有强对比（WCAG 可读）。
- strokeColor 与 titleColor 形成明显反差（深底白字时可设为 0 描边或暗描边；红字/亮黄字建议白/黑粗描边）。
- watermarkText 为 1-6 个字符的大号背景水印（如 "01" / "TOP" / "AI" / "VOL.3"），不合适可留空。
- designNote 用一句话说明设计思路（35字内）。

只输出严格 JSON（不要 markdown 代码块，不要多余解释）：
{
  "preset": "...",
  "bg1": "#0b1020",
  "bg2": "#162447",
  "bg3": "#090d16",
  "accentColor": "#38bdf8",
  "titleColor": "#ffffff",
  "strokeColor": "#000000",
  "subColor": "#facc15",
  "motif": "grid",
  "titleAlign": "left",
  "titleScale": 100,
  "strokeWidth": 10,
  "watermarkText": "01",
  "designNote": "...",
  "title": "主大标题（4-7字）",
  "subtitle": "副标题钩子（8-16字）",
  "enTagline": "SHORT ENGLISH TAGLINE",
  "tag": "分类标签（2-4字）",
  "brand": "品牌角标"
}`, presetsList, skillBlock)

	userPrompt := fmt.Sprintf("目标画幅：%s\n主题：%s\n文案摘要：%s\n用户指定视频风格：%s\n用户指定配色偏好：%s\n是否保留原文案（true则title/subtitle尽量贴合用户原文）：%v",
		aspect,
		strings.TrimSpace(req.Topic),
		truncateRunes(strings.TrimSpace(req.Script), 600),
		firstNonEmptyStr(req.VideoStyle, "高点击率现代短视频"),
		firstNonEmptyStr(req.ColorHint, "由你根据主题与风格自由搭配高级高对比配色"),
		req.KeepCopy,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()
	raw, err := cli.ChatVision(ctx, sysPrompt, userPrompt, nil, 0.65)
	if err != nil {
		return nil, err
	}
	cleaned := strings.TrimSpace(raw)
	if idx := strings.Index(cleaned, "{"); idx >= 0 {
		cleaned = cleaned[idx:]
	}
	if idx := strings.LastIndex(cleaned, "}"); idx >= 0 {
		cleaned = cleaned[:idx+1]
	}
	var spec CoverDesignSpec
	if err := json.Unmarshal([]byte(cleaned), &spec); err != nil {
		return nil, fmt.Errorf("解析 AI 封面设计 JSON 失败: %w", err)
	}
	if spec.TitleScale < 75 || spec.TitleScale > 130 {
		spec.TitleScale = 100
	}
	if spec.StrokeWidth < 0 || spec.StrokeWidth > 26 {
		spec.StrokeWidth = 10
	}
	if spec.TitleAlign != "left" && spec.TitleAlign != "center" {
		spec.TitleAlign = "left"
	}
	return &spec, nil
}

func firstNonEmptyStr(a, b string) string {
	if s := strings.TrimSpace(a); s != "" {
		return s
	}
	return b
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
