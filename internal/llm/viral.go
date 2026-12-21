package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

type ViralShotInput struct {
	Index        int     `json:"index"`
	Narration    string  `json:"narration"`
	VisualPrompt string  `json:"visualPrompt"`
	DurationSec  float64 `json:"durationSec"`
}

type ViralVideoMetrics struct {
	DurationSec  float64 `json:"durationSec"`
	ShotCount    int     `json:"shotCount"`
	AvgShotSec   float64 `json:"avgShotSec"`
	MeanVolumeDB float64 `json:"meanVolumeDB"`
	SilenceRatio float64 `json:"silenceRatio"`
}

type ViralEvalRequest struct {
	Mode              string             `json:"mode"`
	Topic             string             `json:"topic"`
	Title             string             `json:"title"`
	Tags              []string           `json:"tags"`
	Script            string             `json:"script"`
	TargetDurationSec int                `json:"targetDurationSec"`
	StyleName         string             `json:"styleName"`
	Shots             []ViralShotInput   `json:"shots"`
	VideoMetrics      *ViralVideoMetrics `json:"videoMetrics,omitempty"`
	FrameDataURLs     []string           `json:"-"`
	VideoDataURL      string             `json:"-"`
}

type ViralDimension struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	Score   int    `json:"score"`
	Weight  int    `json:"weight"`
	Comment string `json:"comment"`
}

type RetentionPoint struct {
	Sec       float64 `json:"sec"`
	Retention float64 `json:"retention"`
	Phase     string  `json:"phase"`
	Risk      string  `json:"risk"` // ok | warn | danger
	Note      string  `json:"note"`
}

type ViralPacingMetrics struct {
	TotalChars        int     `json:"totalChars"`
	DurationSec       float64 `json:"durationSec"`
	CharsPerSec       float64 `json:"charsPerSec"`
	Hook3sChars       int     `json:"hook3sChars"`
	ShotCount         int     `json:"shotCount"`
	AvgShotSec        float64 `json:"avgShotSec"`
	MeanVolumeDB      float64 `json:"meanVolumeDB"`
	SilenceRatio      float64 `json:"silenceRatio"`
	HasVideoInspect   bool    `json:"hasVideoInspect"`
	UsedVideoTransfer bool    `json:"usedVideoTransfer"`
}

type ViralScoreReport struct {
	OverallScore            int                `json:"overallScore"`
	PredictedTier           string             `json:"predictedTier"`
	PredictedCompletionRate float64            `json:"predictedCompletionRate"`
	Predicted5sBounceRate   float64            `json:"predicted5sBounceRate"`
	RetentionModel          string             `json:"retentionModel"`
	RetentionCurve          []RetentionPoint   `json:"retentionCurve"`
	Summary                 string             `json:"summary"`
	Dimensions              []ViralDimension   `json:"dimensions"`
	Metrics                 ViralPacingMetrics `json:"metrics"`
	FatalFlaws              []string           `json:"fatalFlaws"`
	ActionableFixes         []string           `json:"actionableFixes"`
}

type ViralOptimizeRequest struct {
	ViralEvalRequest
	TargetScore int `json:"targetScore"`
	MaxRounds   int `json:"maxRounds"`
}

type ViralOptimizeRound struct {
	Round          int              `json:"round"`
	Score          int              `json:"score"`
	Delta          int              `json:"delta"`
	Report         ViralScoreReport `json:"report"`
	ChangesSummary string           `json:"changesSummary"`
	Title          string           `json:"title"`
	Tags           []string         `json:"tags"`
	Script         string           `json:"script"`
	Shots          []ViralShotInput `json:"shots"`
}

type ViralOptimizeResult struct {
	InitialScore  int                  `json:"initialScore"`
	FinalScore    int                  `json:"finalScore"`
	TargetScore   int                  `json:"targetScore"`
	ReachedTarget bool                 `json:"reachedTarget"`
	Rounds        []ViralOptimizeRound `json:"rounds"`
	BestTitle     string               `json:"bestTitle"`
	BestTags      []string             `json:"bestTags"`
	BestScript    string               `json:"bestScript"`
	BestShots     []ViralShotInput     `json:"bestShots"`
}

func ComputeViralMetrics(req ViralEvalRequest) ViralPacingMetrics {
	text := strings.TrimSpace(req.Script)
	if text == "" && len(req.Shots) > 0 {
		var parts []string
		for _, s := range req.Shots {
			if n := strings.TrimSpace(s.Narration); n != "" {
				parts = append(parts, n)
			}
		}
		text = strings.Join(parts, " ")
	}
	cleanText := strings.Map(func(r rune) rune {
		if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
			return -1
		}
		return r
	}, text)
	totalChars := utf8.RuneCountInString(cleanText)

	dur := float64(req.TargetDurationSec)
	shotCount := len(req.Shots)
	avgShot := 0.0
	if shotCount > 0 {
		sum := 0.0
		for _, s := range req.Shots {
			if s.DurationSec > 0 {
				sum += s.DurationSec
			}
		}
		if sum > 0 {
			avgShot = sum / float64(shotCount)
			if dur <= 0 {
				dur = sum
			}
		}
	}
	meanVol := 0.0
	silRatio := 0.0
	hasVideo := len(req.FrameDataURLs) > 0
	if req.VideoMetrics != nil {
		hasVideo = true
		if req.VideoMetrics.DurationSec > 0 {
			dur = req.VideoMetrics.DurationSec
		}
		if req.VideoMetrics.ShotCount > 0 {
			shotCount = req.VideoMetrics.ShotCount
		}
		if req.VideoMetrics.AvgShotSec > 0 {
			avgShot = req.VideoMetrics.AvgShotSec
		}
		meanVol = req.VideoMetrics.MeanVolumeDB
		silRatio = req.VideoMetrics.SilenceRatio
	}
	if dur <= 0 {
		if totalChars > 0 {
			dur = math.Max(5, float64(totalChars)/4.2)
		} else {
			dur = 30
		}
	}
	if avgShot <= 0 && shotCount > 0 {
		avgShot = dur / float64(shotCount)
	}
	cps := float64(totalChars) / dur
	firstClause := text
	for _, sep := range []string{"。", "！", "？", "!", "?", "\n"} {
		if idx := strings.Index(firstClause, sep); idx > 0 {
			firstClause = firstClause[:idx]
			break
		}
	}
	firstClause = strings.TrimSpace(firstClause)
	hookChars := utf8.RuneCountInString(firstClause)
	return ViralPacingMetrics{
		TotalChars:      totalChars,
		DurationSec:     math.Round(dur*10) / 10,
		CharsPerSec:     math.Round(cps*10) / 10,
		Hook3sChars:     hookChars,
		ShotCount:       shotCount,
		AvgShotSec:      math.Round(avgShot*10) / 10,
		MeanVolumeDB:    math.Round(meanVol*10) / 10,
		SilenceRatio:    math.Round(silRatio*1000) / 1000,
		HasVideoInspect: hasVideo,
	}
}

func tierForScore(score int) string {
	switch {
	case score >= 88:
		return "S级爆款潜力"
	case score >= 78:
		return "A级热门池"
	case score >= 65:
		return "B级基础流量池"
	default:
		return "C级冷启动风险"
	}
}

func clampScore(n int) int {
	if n < 0 {
		return 0
	}
	if n > 100 {
		return 100
	}
	return n
}

const viralEvalSystemPrompt = `你是一名精通抖音/TikTok/小红书推荐算法的短视频爆款预测与留存曲线诊断总监（融合 vyralcontent/content-skills、HKRR 兴趣节点衰弱与刺激时钟模型、ai-virality-predictor 方法论）。
算法核心权重：黄金3秒留存（完播率根基）> 信息密度与节奏（防划走）> 情绪曲线与反转 > 收藏与评论诱因（收藏率权重高于点赞）> 视听画面契合度。
人类注意力衰弱规律：0–2秒筛选闸门、2–5秒钩子确认、每 4–7 秒需要新视觉/信息刺激对抗多巴胺衰弱；若单镜过长或铺垫空洞，留存将呈指数级断崖下滑。

请严格按以下 5 个维度独立打分（0–100 整数）并预测完播率、5秒跳出率与关键兴趣衰弱节点，不要客套：
1. hook_3s（权重 30）：黄金3秒钩子 — 是否有冲突/反常识/利益痛点/强悬念，是否直奔主题无废话。
2. pacing_density（权重 25）：节奏与信息密度 — 语速（中文口播理想 4.0–5.2 字/秒）、镜长（快节奏短视频 2–4 秒/镜）、有无拖沓废话或静音空档。
3. emotion_arc（权重 20）：情绪张力与转折 — 是否有递进、对比、共鸣或结尾高潮记忆点。
4. save_share_trigger（权重 15）：收藏/评论/转发诱因 — 是否提供值得收藏的清单/方法/金句，或可引发评论区站队的开放问题。
5. visual_audio_fit（权重 10）：视听画面契合度 — 分镜画面描述与口播是否互补、具象、符合手机竖屏表现力；若提供了抽帧图片、直传视频或物理指标，务必结合实测画面打分。

仅输出严格 JSON（不要 markdown 代码块，不要多余解释）：
{
  "overallScore": 0,
  "predictedTier": "A级热门池",
  "predictedCompletionRate": 28.5,
  "predicted5sBounceRate": 42.0,
  "summary": "一句犀利总评（40字内）",
  "dimensions": [
    {"key": "hook_3s", "name": "黄金3秒钩子", "score": 0, "weight": 30, "comment": "..."},
    {"key": "pacing_density", "name": "节奏信息密度", "score": 0, "weight": 25, "comment": "..."},
    {"key": "emotion_arc", "name": "情绪张力转折", "score": 0, "weight": 20, "comment": "..."},
    {"key": "save_share_trigger", "name": "收藏互动诱因", "score": 0, "weight": 15, "comment": "..."},
    {"key": "visual_audio_fit", "name": "视听画面契合", "score": 0, "weight": 10, "comment": "..."}
  ],
  "retentionCurve": [
    {"sec": 0, "retention": 100, "phase": "开屏曝光", "risk": "ok", "note": "初始触达"},
    {"sec": 2, "retention": 76, "phase": "首屏闸门", "risk": "warn", "note": "是否出现强视觉/文案冲突"},
    {"sec": 5, "retention": 58, "phase": "钩子确认", "risk": "warn", "note": "决定5秒跳出率"},
    {"sec": 12, "retention": 42, "phase": "中段衰弱", "risk": "danger", "note": "缺少新刺激点"}
  ],
  "fatalFlaws": ["导致卡在基础流量池的致命硬伤（最多3条）"],
  "actionableFixes": ["按优先级排序的修改动作（最多4条，必须具体可改写）"]
}`

func formatViralEvalUserPrompt(req ViralEvalRequest, m ViralPacingMetrics) string {
	var b strings.Builder
	fmt.Fprintf(&b, "创作模式：%s\n", strings.TrimSpace(req.Mode))
	if req.StyleName != "" {
		fmt.Fprintf(&b, "视觉画风/Skill：%s\n", req.StyleName)
	}
	fmt.Fprintf(&b, "主题：%s\n", strings.TrimSpace(req.Topic))
	fmt.Fprintf(&b, "当前标题：%s\n", strings.TrimSpace(req.Title))
	if len(req.Tags) > 0 {
		fmt.Fprintf(&b, "话题标签：%s\n", strings.Join(req.Tags, " "))
	}
	fmt.Fprintf(&b, "实测/估算节奏指标：时长 %.1fs，总字数 %d，语速 %.1f 字/秒，首句约 %d 字，分镜数 %d，平均镜长 %.1fs",
		m.DurationSec, m.TotalChars, m.CharsPerSec, m.Hook3sChars, m.ShotCount, m.AvgShotSec)
	if m.HasVideoInspect && req.VideoMetrics != nil {
		fmt.Fprintf(&b, "，平均音量 %.1f dB，静音占比 %.1f%%", m.MeanVolumeDB, m.SilenceRatio*100)
	}
	b.WriteString("\n\n")
	if strings.TrimSpace(req.Script) != "" {
		fmt.Fprintf(&b, "完整口播文案：\n%s\n\n", strings.TrimSpace(req.Script))
	}
	if len(req.Shots) > 0 {
		b.WriteString("分镜脚本明细：\n")
		for _, s := range req.Shots {
			fmt.Fprintf(&b, "第%d镜 (%.1fs) | 旁白: %s | 画面: %s\n",
				s.Index, s.DurationSec, strings.TrimSpace(s.Narration), strings.TrimSpace(s.VisualPrompt))
		}
	}
	if len(req.FrameDataURLs) > 0 {
		fmt.Fprintf(&b, "\n已附带 %d 张视频关键抽帧图，请结合构图、主体清晰度与视觉冲击力评估视听契合度。\n", len(req.FrameDataURLs))
	}
	return b.String()
}

func ParseViralScoreJSON(raw string, m ViralPacingMetrics) (*ViralScoreReport, error) {
	cleaned := strings.TrimSpace(raw)
	if idx := strings.Index(cleaned, "{"); idx >= 0 {
		cleaned = cleaned[idx:]
	}
	if idx := strings.LastIndex(cleaned, "}"); idx >= 0 {
		cleaned = cleaned[:idx+1]
	}
	var report ViralScoreReport
	if err := json.Unmarshal([]byte(cleaned), &report); err != nil {
		return nil, fmt.Errorf("解析热度评分 JSON 失败: %w", err)
	}
	report.Metrics = m
	weights := map[string]int{
		"hook_3s":            30,
		"pacing_density":     25,
		"emotion_arc":        20,
		"save_share_trigger": 15,
		"visual_audio_fit":   10,
	}
	if len(report.Dimensions) > 0 {
		weighted := 0
		totalW := 0
		for i := range report.Dimensions {
			d := &report.Dimensions[i]
			d.Score = clampScore(d.Score)
			if w, ok := weights[d.Key]; ok {
				d.Weight = w
			} else if d.Weight <= 0 {
				d.Weight = 20
			}
			weighted += d.Score * d.Weight
			totalW += d.Weight
		}
		if totalW > 0 {
			report.OverallScore = int(math.Round(float64(weighted) / float64(totalW)))
		}
	}
	report.OverallScore = clampScore(report.OverallScore)
	report.PredictedTier = tierForScore(report.OverallScore)
	if report.FatalFlaws == nil {
		report.FatalFlaws = []string{}
	}
	if report.ActionableFixes == nil {
		report.ActionableFixes = []string{}
	}
	EnsureRetentionPrediction(&report)
	return &report, nil
}

func clampPct(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return math.Round(v*10) / 10
}

func dimScoreOr(dims []ViralDimension, key string, fallback int) int {
	for _, d := range dims {
		if d.Key == key {
			return clampScore(d.Score)
		}
	}
	return clampScore(fallback)
}

func riskForDrop(drop float64) string {
	switch {
	case drop >= 18:
		return "danger"
	case drop >= 9:
		return "warn"
	default:
		return "ok"
	}
}

// EnsureRetentionPrediction guarantees coherent completion rate, 5s bounce rate, and monotonic
// attention-decay curve (inspired by HKRR / stimulus-clock decay math).
func EnsureRetentionPrediction(report *ViralScoreReport) {
	if report == nil {
		return
	}
	report.RetentionModel = "attention-decay-hkrr-v1"
	dur := report.Metrics.DurationSec
	if dur <= 0 {
		dur = 30
	}
	hook := float64(dimScoreOr(report.Dimensions, "hook_3s", report.OverallScore))
	pacing := float64(dimScoreOr(report.Dimensions, "pacing_density", report.OverallScore))
	emotion := float64(dimScoreOr(report.Dimensions, "emotion_arc", report.OverallScore))
	visual := float64(dimScoreOr(report.Dimensions, "visual_audio_fit", report.OverallScore))

	// Duration penalty reflects real short-form exponential decay across longer runtimes.
	durPenalty := math.Min(18, math.Max(0, (dur-12)*0.28))
	shotPenalty := 0.0
	if report.Metrics.AvgShotSec > 5.0 {
		shotPenalty = math.Min(16, (report.Metrics.AvgShotSec-5.0)*2.2)
	}
	// 5s bounce rate dominated by hook_3s + visual opening + pacing.
	est5sRet := 18.0 + hook*0.42 + visual*0.18 + pacing*0.15 - shotPenalty*0.45
	est5sRet = clampPct(math.Max(10, math.Min(88, est5sRet)))
	est5sBounce := clampPct(100 - est5sRet)

	// Final completion rate dominated by 5s gate * mid-decay survival.
	midDecay := 0.24 + (pacing*0.0028 + emotion*0.0026) - durPenalty*0.006 - shotPenalty*0.008
	midDecay = math.Max(0.12, math.Min(0.86, midDecay))
	estCompletion := clampPct(math.Max(2.5, math.Min(78, est5sRet*midDecay)))

	// Normalize LLM-provided metrics if sensible; otherwise substitute HKRR model estimate.
	if report.Predicted5sBounceRate <= 1 || report.Predicted5sBounceRate >= 98 {
		report.Predicted5sBounceRate = est5sBounce
	} else {
		report.Predicted5sBounceRate = clampPct(report.Predicted5sBounceRate)
	}
	if report.PredictedCompletionRate <= 0.5 || report.PredictedCompletionRate >= 95 {
		report.PredictedCompletionRate = estCompletion
	} else {
		report.PredictedCompletionRate = clampPct(report.PredictedCompletionRate)
	}
	if report.PredictedCompletionRate > 100-report.Predicted5sBounceRate {
		report.PredictedCompletionRate = clampPct(math.Max(2, (100-report.Predicted5sBounceRate)*0.82))
	}

	// Build or sanitize retention curve so it always starts at 100%, decays monotonically,
	// and hits 5s & end targets consistently.
	if len(report.RetentionCurve) < 3 {
		t2 := math.Min(2.0, dur*0.25)
		t5 := math.Min(5.0, dur*0.5)
		ret5 := clampPct(100 - report.Predicted5sBounceRate)
		retEnd := report.PredictedCompletionRate
		ret2 := clampPct(ret5 + (100-ret5)*0.48)
		nodes := []RetentionPoint{
			{Sec: 0, Retention: 100, Phase: "开屏曝光", Risk: "ok", Note: "初始流量触达"},
			{Sec: math.Round(t2*10) / 10, Retention: ret2, Phase: "2秒闸门", Risk: riskForDrop(100 - ret2), Note: "前2秒视觉冲突与首句信息筛选"},
		}
		if dur > 5.5 {
			nodes = append(nodes, RetentionPoint{
				Sec: math.Round(t5*10) / 10, Retention: ret5, Phase: "5秒确认", Risk: riskForDrop(ret2 - ret5), Note: "决定5秒跳出率的核心节点",
			})
			for _, frac := range []float64{0.35, 0.62, 0.85} {
				ts := dur * frac
				if ts <= t5+1.2 || ts >= dur-1.0 {
					continue
				}
				progress := (ts - t5) / math.Max(1, dur-t5)
				// Smooth exponential decay from ret5 down to retEnd.
				val := retEnd + (ret5-retEnd)*math.Pow(1-progress, 1.35)
				val = clampPct(val)
				phase := "中段兴趣衰弱"
				note := "建议每4-6秒插入切镜/转折/新信息刺激"
				if frac >= 0.6 && frac < 0.8 {
					phase = "二次刺激节点"
					note = "需抛情绪转折或核心干货防中段弃看"
				} else if frac >= 0.8 {
					phase = "收尾冲刺"
					note = "提前埋结尾反转与收藏评论钩子"
				}
				prev := nodes[len(nodes)-1].Retention
				if val > prev {
					val = prev
				}
				nodes = append(nodes, RetentionPoint{
					Sec: math.Round(ts*10) / 10, Retention: val, Phase: phase, Risk: riskForDrop(prev - val), Note: note,
				})
			}
		}
		prev := nodes[len(nodes)-1].Retention
		nodes = append(nodes, RetentionPoint{
			Sec: math.Round(dur*10) / 10, Retention: math.Min(prev, retEnd), Phase: "完播终点", Risk: riskForDrop(prev - retEnd), Note: "最终完播与复播转化",
		})
		report.RetentionCurve = nodes
	} else {
		curve := make([]RetentionPoint, 0, len(report.RetentionCurve)+2)
		prevRet := 100.0
		for i, pt := range report.RetentionCurve {
			r := clampPct(pt.Retention)
			sec := math.Max(0, math.Min(dur, math.Round(pt.Sec*10)/10))
			if i == 0 && sec > 0.2 {
				curve = append(curve, RetentionPoint{Sec: 0, Retention: 100, Phase: "开屏曝光", Risk: "ok", Note: "初始流量触达"})
			}
			if i == 0 && sec <= 0.2 {
				r = 100
				sec = 0
			}
			if r > prevRet {
				r = prevRet
			}
			risk := pt.Risk
			if risk != "ok" && risk != "warn" && risk != "danger" {
				risk = riskForDrop(prevRet - r)
			}
			curve = append(curve, RetentionPoint{
				Sec: sec, Retention: r, Phase: pt.Phase, Risk: risk, Note: pt.Note,
			})
			prevRet = r
		}
		last := curve[len(curve)-1]
		if dur-last.Sec > 1.0 {
			endRet := math.Min(prevRet, report.PredictedCompletionRate)
			curve = append(curve, RetentionPoint{
				Sec: math.Round(dur*10) / 10, Retention: endRet, Phase: "完播终点", Risk: riskForDrop(prevRet - endRet), Note: "预测最终完播留存",
			})
		} else {
			report.PredictedCompletionRate = clampPct(last.Retention)
		}
		report.RetentionCurve = curve
	}
}

func (c *Client) EvaluateViralPotential(ctx context.Context, req ViralEvalRequest) (*ViralScoreReport, error) {
	if strings.TrimSpace(req.Topic) == "" && strings.TrimSpace(req.Script) == "" && len(req.Shots) == 0 {
		return nil, errors.New("缺少可评估的主题、文案或分镜内容")
	}
	metrics := ComputeViralMetrics(req)
	userPrompt := formatViralEvalUserPrompt(req, metrics)
	var (
		raw string
		err error
	)
	if strings.TrimSpace(req.VideoDataURL) != "" {
		var modeUsed string
		raw, modeUsed, err = c.ChatVideoWithMeta(ctx, viralEvalSystemPrompt, userPrompt, req.VideoDataURL, req.FrameDataURLs, 0.25)
		metrics.UsedVideoTransfer = strings.Contains(strings.ToLower(modeUsed), "video")
		if metrics.UsedVideoTransfer {
			metrics.HasVideoInspect = true
		}
	} else {
		raw, err = c.ChatVision(ctx, viralEvalSystemPrompt, userPrompt, req.FrameDataURLs, 0.25)
	}
	if err != nil {
		return nil, err
	}
	return ParseViralScoreJSON(raw, metrics)
}

const viralRewriteSystemPrompt = `你是顶级短视频爆款改写主编。你将根据热度评估报告中的低分维度、致命硬伤与修改建议，对当前标题、标签、口播文案（以及若提供了分镜列表，同步改写分镜旁白与画面提示词）进行定向升级。
要求：
- 保持核心主题、语言与目标时长不变，不要编造与主题无关的内容。
- 黄金3秒必须强钩子开场（反常识/痛点/冲突/结果前置），砍掉一切铺垫废话。
- 控制节奏密度（中文口播 4.0–5.2 字/秒），结尾加入高收藏/评论触发句。
- 若输入包含分镜列表，必须输出相同数量与顺序的 shots 数组，并强化每镜视觉动作与冲突感。

仅输出严格 JSON（不要 markdown 代码块）：
{
  "changesSummary": "本轮针对低分项做了哪些关键升级（50字内）",
  "title": "升级后的爆款标题",
  "tags": ["标签1", "标签2", "标签3"],
  "script": "升级后的完整口播文案",
  "shots": [
    {"index": 1, "narration": "...", "visualPrompt": "...", "durationSec": 5}
  ]
}`

type rawRewrite struct {
	ChangesSummary string           `json:"changesSummary"`
	Title          string           `json:"title"`
	Tags           []string         `json:"tags"`
	Script         string           `json:"script"`
	Shots          []ViralShotInput `json:"shots"`
}

func parseRewriteJSON(raw string) (*rawRewrite, error) {
	cleaned := strings.TrimSpace(raw)
	if idx := strings.Index(cleaned, "{"); idx >= 0 {
		cleaned = cleaned[idx:]
	}
	if idx := strings.LastIndex(cleaned, "}"); idx >= 0 {
		cleaned = cleaned[:idx+1]
	}
	var out rawRewrite
	if err := json.Unmarshal([]byte(cleaned), &out); err != nil {
		return nil, fmt.Errorf("解析改写结果 JSON 失败: %w", err)
	}
	return &out, nil
}

func (c *Client) AutoOptimizeViralLoop(ctx context.Context, req ViralOptimizeRequest) (*ViralOptimizeResult, error) {
	target := req.TargetScore
	if target <= 0 {
		target = 85
	}
	if target < 70 {
		target = 70
	}
	if target > 96 {
		target = 96
	}
	maxRounds := req.MaxRounds
	if maxRounds <= 0 {
		maxRounds = 2
	}
	if maxRounds > 3 {
		maxRounds = 3
	}

	cur := req.ViralEvalRequest
	initReport, err := c.EvaluateViralPotential(ctx, cur)
	if err != nil {
		return nil, err
	}

	result := &ViralOptimizeResult{
		InitialScore:  initReport.OverallScore,
		FinalScore:    initReport.OverallScore,
		TargetScore:   target,
		ReachedTarget: initReport.OverallScore >= target,
		BestTitle:     cur.Title,
		BestTags:      append([]string(nil), cur.Tags...),
		BestScript:    cur.Script,
		BestShots:     append([]ViralShotInput(nil), cur.Shots...),
		Rounds: []ViralOptimizeRound{
			{
				Round:          0,
				Score:          initReport.OverallScore,
				Delta:          0,
				Report:         *initReport,
				ChangesSummary: "原始版本基线诊断",
				Title:          cur.Title,
				Tags:           append([]string(nil), cur.Tags...),
				Script:         cur.Script,
				Shots:          append([]ViralShotInput(nil), cur.Shots...),
			},
		},
	}

	lastReport := initReport
	bestScore := initReport.OverallScore
	for round := 1; round <= maxRounds && bestScore < target; round++ {
		reportJSON, _ := json.MarshalIndent(lastReport, "", "  ")
		var ub strings.Builder
		fmt.Fprintf(&ub, "当前目标分：%d（当前 %d 分，第 %d/%d 轮优化）\n", target, lastReport.OverallScore, round, maxRounds)
		fmt.Fprintf(&ub, "主题：%s\n当前标题：%s\n当前标签：%s\n目标时长：%ds\n\n",
			cur.Topic, cur.Title, strings.Join(cur.Tags, " "), cur.TargetDurationSec)
		fmt.Fprintf(&ub, "当前文案：\n%s\n\n", cur.Script)
		if len(cur.Shots) > 0 {
			shotsJSON, _ := json.MarshalIndent(cur.Shots, "", "  ")
			fmt.Fprintf(&ub, "当前分镜：\n%s\n\n", string(shotsJSON))
		}
		fmt.Fprintf(&ub, "上轮诊断报告：\n%s\n\n请只针对低分项、fatalFlaws 和 actionableFixes 做大幅优化。", string(reportJSON))

		rawRewriteResp, err := c.chat(ctx, viralRewriteSystemPrompt, ub.String(), 0.55)
		if err != nil {
			break
		}
		rw, err := parseRewriteJSON(rawRewriteResp)
		if err != nil || strings.TrimSpace(rw.Script) == "" && len(rw.Shots) == 0 {
			break
		}

		next := cur
		if strings.TrimSpace(rw.Title) != "" {
			next.Title = strings.TrimSpace(rw.Title)
		}
		if len(rw.Tags) > 0 {
			next.Tags = rw.Tags
		}
		if strings.TrimSpace(rw.Script) != "" {
			next.Script = strings.TrimSpace(rw.Script)
		}
		if len(rw.Shots) > 0 {
			next.Shots = rw.Shots
		}
		// Keep frame visual context only on baseline if shots changed; re-evaluate rewritten copy + metrics.
		next.FrameDataURLs = nil
		evalReport, err := c.EvaluateViralPotential(ctx, next)
		if err != nil {
			break
		}
		delta := evalReport.OverallScore - lastReport.OverallScore
		result.Rounds = append(result.Rounds, ViralOptimizeRound{
			Round:          round,
			Score:          evalReport.OverallScore,
			Delta:          delta,
			Report:         *evalReport,
			ChangesSummary: strings.TrimSpace(rw.ChangesSummary),
			Title:          next.Title,
			Tags:           append([]string(nil), next.Tags...),
			Script:         next.Script,
			Shots:          append([]ViralShotInput(nil), next.Shots...),
		})
		if evalReport.OverallScore > bestScore {
			bestScore = evalReport.OverallScore
			result.FinalScore = bestScore
			result.BestTitle = next.Title
			result.BestTags = append([]string(nil), next.Tags...)
			result.BestScript = next.Script
			result.BestShots = append([]ViralShotInput(nil), next.Shots...)
		}
		cur = next
		lastReport = evalReport
		if bestScore >= target {
			result.ReachedTarget = true
			break
		}
		if delta <= 0 {
			// Stop early if iterative rewrite plateaued.
			break
		}
	}
	return result, nil
}
