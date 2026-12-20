package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type AnalyticsInput struct {
	Platform        string
	Nickname        string
	Signature       string
	FollowerCount   int64
	FollowingCount  int64
	TotalLiked      int64
	WorkCount       int64
	RecentPlayCount int64
	RecentLikeCount int64
	RecentComments  int64
	RecentShares    int64
	RecentFansDelta int64
	ProfileVisits   int64
	WorksSummary    string
}

type AccountTopicIdea struct {
	Title string `json:"title"`
	Hook  string `json:"hook"`
	Angle string `json:"angle"`
}

type AccountDiagnosisReport struct {
	Score         int                `json:"score"`
	Stage         string             `json:"stage"`
	Positioning   string             `json:"positioning"`
	Strengths     []string           `json:"strengths"`
	Weaknesses    []string           `json:"weaknesses"`
	ActionPlan7d  []string           `json:"action_plan_7d"`
	TopicIdeas    []AccountTopicIdea `json:"topic_ideas"`
	PostingRhythm string             `json:"posting_rhythm"`
}

type WorkReviewItem struct {
	Title       string `json:"title"`
	Verdict     string `json:"verdict"`
	Pros        string `json:"pros"`
	Issue       string `json:"issue"`
	RewriteHook string `json:"rewrite_hook"`
	NextStep    string `json:"next_step"`
}

type WorksReviewReport struct {
	OverallSummary     string           `json:"overall_summary"`
	HookDiagnosis      string           `json:"hook_diagnosis"`
	RetentionDiagnosis string           `json:"retention_diagnosis"`
	WorkItems          []WorkReviewItem `json:"work_items"`
	ReusableTemplate   string           `json:"reusable_template"`
}

func cleanJSONObject(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```JSON")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)
	if start := strings.Index(s, "{"); start >= 0 {
		if end := strings.LastIndex(s, "}"); end > start {
			s = s[start : end+1]
		}
	}
	return s
}

// AnalyzeAccount produces a structured, actionable creator account diagnosis JSON report.
func (c *Client) AnalyzeAccount(ctx context.Context, in AnalyticsInput) (string, error) {
	system := `你是资深短视频与社媒增长操盘手（擅长抖音/小红书/视频号冷启动诊断）。
基于用户提供的真实后台指标，输出专业、具体、可直接执行的账号诊断报告。
禁止编造未提供的数字，数据不足时直接说明基于现有样本判断。
严格只返回一个合法 JSON 对象，不要 markdown 代码块或额外解释：
{
  "score": 0到100的整数健康分,
  "stage": "如：冷启动破圈期 / 垂直积累期 / 瓶颈调整期",
  "positioning": "结合简介和历史作品的内容定位与变现/涨粉清晰度评价（2-3句）",
  "strengths": ["核心优势1", "核心优势2"],
  "weaknesses": ["当前短板1", "当前短板2", "当前短板3"],
  "action_plan_7d": ["具体第1-2天做什么", "第3-5天做什么", "第6-7天复盘什么"],
  "topic_ideas": [
    {"title": "可直接开拍的具体选题1", "hook": "前3秒黄金钩子台词", "angle": "切入角度与预计时长"},
    {"title": "可直接开拍的具体选题2", "hook": "前3秒黄金钩子台词", "angle": "切入角度与预计时长"},
    {"title": "可直接开拍的具体选题3", "hook": "前3秒黄金钩子台词", "angle": "切入角度与预计时长"}
  ],
  "posting_rhythm": "推荐更新频率、最佳时长区间、形式配比建议"
}`
	user := fmt.Sprintf(
		"平台：%s\n昵称：%s\n简介：%s\n粉丝：%d | 关注：%d | 总获赞：%d | 作品数：%d\n近期播放：%d | 近期点赞：%d | 近期评论：%d | 近期分享：%d | 净增粉丝：%d | 主页访问：%d\n\n近期作品列表：\n%s",
		in.Platform, in.Nickname, in.Signature, in.FollowerCount, in.FollowingCount, in.TotalLiked, in.WorkCount,
		in.RecentPlayCount, in.RecentLikeCount, in.RecentComments, in.RecentShares, in.RecentFansDelta, in.ProfileVisits,
		in.WorksSummary,
	)
	raw, err := c.chat(ctx, system, user, 0.45)
	if err != nil {
		return "", err
	}
	cleaned := cleanJSONObject(raw)
	var check AccountDiagnosisReport
	if err := json.Unmarshal([]byte(cleaned), &check); err != nil {
		return "", fmt.Errorf("解析账号诊断 JSON 失败: %w", err)
	}
	return cleaned, nil
}

// AnalyzeWorks audits recent works focusing on 2s bounce rate, completion rate, avg watch seconds, and fan ratio.
func (c *Client) AnalyzeWorks(ctx context.Context, platform string, worksSummary string) (string, error) {
	system := `你是精通短视频留存算法与钩子工程的复盘教练。
核心认知：
- 2秒跳出率决定能否冲破冷启动流量池（>50% 说明前2秒画面或开场文案失效）。
- 5秒完播率与平均播放占比决定中段节奏是否注水。
- 整体完播率与互动率（评论/收藏/分享）决定进入更大流量池。
- 对私密作品或暂无留存指标的旧作品，明确标注不参与完播排名，只做选题与互动观察。
严格只返回一个合法 JSON 对象，不要 markdown 代码块或额外解释：
{
  "overall_summary": "整体留存与内容节奏总评（2-3句）",
  "hook_diagnosis": "基于2秒跳出率与开头标题的钩子诊断",
  "retention_diagnosis": "基于完播率、5秒完播、均播时长、粉丝占比的节奏诊断",
  "work_items": [
    {
      "title": "作品标题（简短）",
      "verdict": "如：钩子偏弱 / 留存亮眼 / 话题散焦 / 样本不足",
      "pros": "值得保留的优点",
      "issue": "最需要改的1个具体问题",
      "rewrite_hook": "可直接替换的前3秒改写台词",
      "next_step": "重剪/复刻/转系列的具体动作"
    }
  ],
  "reusable_template": "提炼出的下一条可抄作业脚本结构（开头/中段/结尾节奏）"
}`
	user := fmt.Sprintf("平台：%s\n以下为待复盘的近期作品（优先含完播率/2秒跳出率/均播数据）：\n%s", platform, worksSummary)
	raw, err := c.chat(ctx, system, user, 0.45)
	if err != nil {
		return "", err
	}
	cleaned := cleanJSONObject(raw)
	var check WorksReviewReport
	if err := json.Unmarshal([]byte(cleaned), &check); err != nil {
		return "", fmt.Errorf("解析作品复盘 JSON 失败: %w", err)
	}
	return cleaned, nil
}
