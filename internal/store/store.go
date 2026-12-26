package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const settingsKey = "app_settings"

type AppSettings struct {
	// LLM
	LLMProvider string `json:"llmProvider"`
	LLMBaseURL  string `json:"llmBaseURL"`
	LLMAPIKey   string `json:"llmAPIKey"`
	LLMModel    string `json:"llmModel"`

	// Stock materials
	PexelsAPIKey     string `json:"pexelsAPIKey"`
	PixabayAPIKey    string `json:"pixabayAPIKey"`
	LocalMaterialDir string `json:"localMaterialDir"`
	AutoDownloadDir  string `json:"autoDownloadDir"`

	// TTS (Edge / OpenAI-compat / Local Windows SAPI / Custom HTTP)
	TTSProvider          string `json:"ttsProvider"` // edge | openai | local_sapi | custom_http
	TTSVoice             string `json:"ttsVoice"`
	TTSRate              string `json:"ttsRate"`
	TTSPitch             string `json:"ttsPitch"`
	EdgeChromiumVersion  string `json:"edgeChromiumVersion"`
	OpenAITTSURL         string `json:"openaiTTSURL"`
	OpenAITTSKey         string `json:"openaiTTSKey"`
	OpenAITTSModel       string `json:"openaiTTSModel"`
	OpenAITTSVoice       string `json:"openaiTTSVoice"`
	CustomTTSURL         string `json:"customTTSURL"`
	CustomTTSHeadersJSON string `json:"customTTSHeadersJSON"`

	// Image Gen API (OpenAI-compat / SiliconFlow Flux / Custom)
	ImageGenProvider string `json:"imageGenProvider"` // siliconflow | openai | custom
	ImageGenBaseURL  string `json:"imageGenBaseURL"`
	ImageGenAPIKey   string `json:"imageGenAPIKey"`
	ImageGenModel    string `json:"imageGenModel"`
	ImageGenSize     string `json:"imageGenSize"`

	// AI Video Gen API (SiliconFlow Wan2.1 / OpenAI-compat / Custom)
	VideoGenProvider string `json:"videoGenProvider"` // siliconflow | openai_compat | custom
	VideoGenBaseURL  string `json:"videoGenBaseURL"`
	VideoGenAPIKey   string `json:"videoGenAPIKey"`
	VideoGenModel    string `json:"videoGenModel"`
	VideoGenEnabled  bool   `json:"videoGenEnabled"`

	// Rendering
	FFmpegPath    string `json:"ffmpegPath"`
	FFprobePath   string `json:"ffprobePath"`
	HWAccel       string `json:"hwAccel"` // auto | h264_nvenc | h264_qsv | h264_amf | libx264
	DefaultFont   string `json:"defaultFont"`
	DefaultAspect string `json:"defaultAspect"` // 9:16 | 16:9

	// Native Publisher (Pure-Go go-rod + stealth driving local Chrome/Edge)
	BrowserPath          string `json:"browserPath"`
	PublishHeadless      bool   `json:"publishHeadless"`
	AutoClickPublish     bool   `json:"autoClickPublish"`
	MinDelaySec          int    `json:"minDelaySec"`
	MaxDelaySec          int    `json:"maxDelaySec"`
	DailyLimitPerAccount int    `json:"dailyLimitPerAccount"`
	ProxyURL             string `json:"proxyURL"`

	// Jianying Draft Export
	JianyingDraftDir string `json:"jianyingDraftDir"`
	JianyingDeviceID string `json:"jianyingDeviceID"`
	JianyingIID      string `json:"jianyingIID"`

	// External Cover Skill Directory (HTML/Canvas render, zero image-gen API)
	CoverSkillDir string `json:"coverSkillDir"`

	// ASR (Speech-to-Text)
	ASREngine      string `json:"asrEngine"`      // api | local_funasr | auto
	ASRAPIURL      string `json:"asrAPIURL"`
	ASRAPIKey      string `json:"asrAPIKey"`
	ASRModel       string `json:"asrModel"`
	ASRPythonPath  string `json:"asrPythonPath"`
	ASRModelDir    string `json:"asrModelDir"`
	ASRConcurrency int    `json:"asrConcurrency"`

	// Local MCP HTTP Server
	MCPHTTPEnabled bool `json:"mcpHTTPEnabled"`
	MCPHTTPPort    int  `json:"mcpHTTPPort"`

	// UI
	Theme string `json:"theme"` // light | dark | system
}

func DefaultSettings() AppSettings {
	font := "Microsoft YaHei"
	if runtime.GOOS == "darwin" {
		font = "PingFang SC"
	}
	return AppSettings{
		LLMProvider:          "deepseek",
		LLMBaseURL:           "https://api.deepseek.com/v1",
		LLMModel:             "deepseek-chat",
		TTSProvider:          "edge",
		TTSVoice:             "zh-CN-XiaoxiaoNeural",
		TTSRate:              "+0%",
		TTSPitch:             "+0Hz",
		EdgeChromiumVersion:  "143.0.3650.75",
		OpenAITTSURL:         "https://api.openai.com/v1",
		OpenAITTSModel:       "tts-1",
		OpenAITTSVoice:       "alloy",
		ImageGenProvider:     "siliconflow",
		ImageGenBaseURL:      "https://api.siliconflow.cn/v1",
		ImageGenModel:        "black-forest-labs/FLUX.1-schnell",
		ImageGenSize:         "768x1024",
		VideoGenProvider:     "siliconflow",
		VideoGenBaseURL:      "https://api.siliconflow.cn/v1",
		VideoGenModel:        "Wan-AI/Wan2.1-T2V-14B",
		HWAccel:              "auto",
		DefaultFont:          font,
		DefaultAspect:        "9:16",
		PublishHeadless:      false,
		AutoClickPublish:     true,
		MinDelaySec:          45,
		MaxDelaySec:          180,
		DailyLimitPerAccount: 5,
		ASREngine:            "api",
		ASRAPIURL:            "https://api.siliconflow.cn/v1",
		ASRModel:             "FunAudioLLM/SenseVoiceSmall",
		ASRModelDir:          `C:\_asr_models`,
		ASRConcurrency:       2,
		MCPHTTPEnabled:       false,
		MCPHTTPPort:          18765,
		Theme:                "light",
	}
}

type VideoRecord struct {
	ID           string  `json:"id"`
	Topic        string  `json:"topic"`
	Script       string  `json:"script"`
	ScenesJSON   string  `json:"scenesJSON"`
	DouyinTitle  string  `json:"douyinTitle"`
	DouyinTags   string  `json:"douyinTags"`
	XHSTitle     string  `json:"xhsTitle"`
	XHSBody      string  `json:"xhsBody"`
	XHSTags      string  `json:"xhsTags"`
	VideoPath    string  `json:"videoPath"`
	ThumbPath    string  `json:"thumbPath"`
	SubtitlePath string  `json:"subtitlePath"`
	DurationSec  float64 `json:"durationSec"`
	Width        int     `json:"width"`
	Height       int     `json:"height"`
	Aspect       string  `json:"aspect"`
	Status       string  `json:"status"`
	ErrorMsg     string  `json:"errorMsg"`
	CreatedAt    string  `json:"createdAt"`
}

type PostRecord struct {
	ID              string `json:"id"`
	Topic           string `json:"topic"`
	SkillID         string `json:"skillID"`
	Platform        string `json:"platform"`
	Title           string `json:"title"`
	TitleCandidates string `json:"titleCandidates"`
	Body            string `json:"body"`
	TagsJSON        string `json:"tagsJSON"`
	SlidesJSON      string `json:"slidesJSON"`
	ImagePathsJSON  string `json:"imagePathsJSON"`
	CreatedAt       string `json:"createdAt"`
}

type AccountRecord struct {
	ID            string `json:"id"`
	Platform      string `json:"platform"` // douyin | xiaohongshu | ...
	Name          string `json:"name"`
	CookiePath    string `json:"cookiePath"`
	Status        string `json:"status"` // online | expired | pending | unknown
	LastCheckedAt string `json:"lastCheckedAt"`
	CreatedAt     string `json:"createdAt"`
}

// AccountSnapshot stores the latest synced profile & overview metrics for one bound account.
type AccountSnapshot struct {
	AccountID          string `json:"accountID"`
	Platform           string `json:"platform"`
	Nickname           string `json:"nickname"`
	UniqueID           string `json:"uniqueID"`
	AvatarURL          string `json:"avatarURL"`
	Signature          string `json:"signature"`
	FollowerCount      int64  `json:"followerCount"`
	FollowingCount     int64  `json:"followingCount"`
	TotalLiked         int64  `json:"totalLiked"`
	WorkCount          int64  `json:"workCount"`
	RecentPlayCount    int64  `json:"recentPlayCount"`
	RecentLikeCount    int64  `json:"recentLikeCount"`
	RecentCommentCount int64  `json:"recentCommentCount"`
	RecentShareCount   int64  `json:"recentShareCount"`
	RecentFansDelta    int64  `json:"recentFansDelta"`
	ProfileVisits      int64  `json:"profileVisits"`
	FetchedAt          string `json:"fetchedAt"`
}

// AccountWork stores per-video/post performance metrics for one bound account.
type AccountWork struct {
	AccountID    string  `json:"accountID"`
	WorkID       string  `json:"workID"`
	Title        string  `json:"title"`
	CoverURL     string  `json:"coverURL"`
	ShareURL     string  `json:"shareURL"`
	PublishedAt  string  `json:"publishedAt"`
	DurationSec  float64 `json:"durationSec"`
	StatusText   string  `json:"statusText"`
	PlayCount    int64   `json:"playCount"`
	LikeCount    int64   `json:"likeCount"`
	CommentCount int64   `json:"commentCount"`
	ShareCount   int64   `json:"shareCount"`
	CollectCount int64   `json:"collectCount"`
	FinishRate        float64 `json:"finishRate"`
	FinishRate5s      float64 `json:"finishRate5s"`
	BounceRate2s      float64 `json:"bounceRate2s"`
	AvgPlaySec        float64 `json:"avgPlaySec"`
	AvgViewProportion float64 `json:"avgViewProportion"`
	FanViewProportion float64 `json:"fanViewProportion"`
	CoverShow         int64   `json:"coverShow"`
	HomepageVisits    int64   `json:"homepageVisits"`
}

// AccountAIReport stores cached AI diagnosis or works retention review for an account.
type AccountAIReport struct {
	AccountID   string `json:"accountID"`
	ReportType  string `json:"reportType"` // account | works
	ModelName   string `json:"modelName"`
	ContentJSON string `json:"contentJSON"`
	CreatedAt   string `json:"createdAt"`
}

// HotTrendItem stores one trending topic or featured hot video item.
type HotTrendItem struct {
	Source     string `json:"source"` // douyin_hot | douyin_treasure
	RankIdx    int    `json:"rankIdx"`
	Title      string `json:"title"`
	HotValue   int64  `json:"hotValue"`
	Label      string `json:"label"`
	BoardName  string `json:"boardName"`
	TimeText   string `json:"timeText"`
	CoverURL   string `json:"coverURL"`
	AuthorName string `json:"authorName"`
	LikeCount  int64  `json:"likeCount"`
	TargetURL  string `json:"targetURL"`
	FetchedAt  string `json:"fetchedAt"`
}

type PublishJob struct {
	ID             string `json:"id"`
	VideoID        string `json:"videoID"`
	AccountID      string `json:"accountID"`
	Platform       string `json:"platform"`
	Mode           string `json:"mode"` // video | images
	Title          string `json:"title"`
	Body           string `json:"body"`
	TagsJSON       string `json:"tagsJSON"`
	CoverPath      string `json:"coverPath"`
	ScheduledAt    string `json:"scheduledAt"`
	Status         string `json:"status"` // pending | scheduled | running | success | failed | cancelled
	LogText        string `json:"logText"`
	ScreenshotPath string `json:"screenshotPath"`
	ErrorMsg       string `json:"errorMsg"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
}

type TemplateConfig struct {
	TemplateMode     string  `json:"templateMode"` // stock_mix | web_anim | static_audio
	AnimStyle        string  `json:"animStyle"`
	AnimSkillID      string  `json:"animSkillID"`
	AIPageGenerate   bool    `json:"aiPageGenerate"`
	CustomHTML       string  `json:"customHTML"`
	StaticStyle      string  `json:"staticStyle"`
	Transition       string  `json:"transition"`
	Aspect           string  `json:"aspect"`
	Voice            string  `json:"voice"`
	Rate             string  `json:"rate"`
	AutoTrimSilence  bool    `json:"autoTrimSilence"`
	BGMVolume        float64 `json:"bgmVolume"`
	SubtitleEnabled  bool    `json:"subtitleEnabled"`
	SubtitleSize     int     `json:"subtitleSize"`
	SubtitleColor    string  `json:"subtitleColor"`
	SubtitleSafeZone string  `json:"subtitleSafeZone"`
	ScriptStyle      string  `json:"scriptStyle"`
	TargetDuration   int     `json:"targetDuration"`
}

type VideoTemplate struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Category    string         `json:"category"`
	Description string         `json:"description"`
	AccentColor string         `json:"accentColor"`
	IsBuiltin   bool           `json:"isBuiltin"`
	Config      TemplateConfig `json:"config"`
	CreatedAt   string         `json:"createdAt"`
	UpdatedAt   string         `json:"updatedAt"`
}

// CopySkill describes a user-editable copywriting / script / prompt skill.
type CopySkill struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"` // 短视频口播 | 图文种草 | 提示词润色 | 通用
	Description string `json:"description"`
	SystemRule  string `json:"systemRule"`
	IsBuiltin   bool   `json:"isBuiltin"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

// LLMModel describes a user-managed OpenAI-compatible chat/reasoning model.
type LLMModel struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Provider  string `json:"provider"`
	BaseURL   string `json:"baseURL"`
	APIKey    string `json:"apiKey"`
	Model     string `json:"model"`
	Enabled   bool   `json:"enabled"`
	IsDefault bool   `json:"isDefault"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// MediaModel describes a user-managed AI image or AI video generation endpoint.
type MediaModel struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	Kind                string `json:"kind"`     // image | video
	Vendor              string `json:"vendor"`   // siliconflow | openai | kling | volcengine | dashscope | minimax | grsai | custom
	Enabled             bool   `json:"enabled"`
	IsDefault           bool   `json:"isDefault"`
	ExecMode            string `json:"execMode"` // sync | async_poll | async_callback
	SubmitURL           string `json:"submitURL"`
	SubmitMethod        string `json:"submitMethod"` // POST
	APIKey              string `json:"apiKey"`
	HeadersJSON         string `json:"headersJSON"`
	StatusURLTemplate   string `json:"statusURLTemplate"`  // e.g. https://.../tasks/{{task_id}}
	StatusMethod        string `json:"statusMethod"`       // GET | POST
	StatusBodyTemplate  string `json:"statusBodyTemplate"` // e.g. {"requestId":"{{task_id}}"}
	PollIntervalSec     int    `json:"pollIntervalSec"`
	PollTimeoutSec      int    `json:"pollTimeoutSec"`
	CallbackURL         string `json:"callbackURL"`
	DefaultSize         string `json:"defaultSize"` // mobile-first, e.g. 1080x1920 / 768x1024
	DefaultDurationSec  int    `json:"defaultDurationSec"`
	MinDurationSec      int    `json:"minDurationSec"`
	MaxDurationSec      int    `json:"maxDurationSec"`
	RequestTemplateJSON string `json:"requestTemplateJSON"`
	ResponseMappingJSON string `json:"responseMappingJSON"`
	UseLLMAgent         bool   `json:"useLLMAgent"`
	AgentLLMModelID     string `json:"agentLLMModelID"` // optional LLMModel.ID driving payload assembly
	CreatedAt           string `json:"createdAt"`
	UpdatedAt           string `json:"updatedAt"`
}

// AIGenMessage stores a single AI image/video chat generation request and result.
type AIGenMessage struct {
	ID            string `json:"id"`
	Mode          string `json:"mode"` // image | video
	ModelID       string `json:"modelID"`
	ModelName     string `json:"modelName"`
	Prompt        string `json:"prompt"`
	Size          string `json:"size"`
	DurationSec   int    `json:"durationSec"`
	FirstLastMode bool   `json:"firstLastMode"`
	InputRefsJSON string `json:"inputRefsJSON"` // JSON array of {kind,name,path,order}
	Status        string `json:"status"`        // running | succeeded | failed
	OutputPath    string `json:"outputPath"`
	TaskID        string `json:"taskID"`
	AssembledJSON string `json:"assembledJSON"`
	UsedAgent     bool   `json:"usedAgent"`
	ElapsedMs     int64  `json:"elapsedMs"`
	ErrorMsg      string `json:"errorMsg"`
	CreatedAt     string `json:"createdAt"`
}

// ResolveAutoDownloadDir returns configured auto-download directory or <dataDir>/ai_gallery.
func ResolveAutoDownloadDir(dataDir, configured string) string {
	if dir := strings.TrimSpace(configured); dir != "" {
		return dir
	}
	return filepath.Join(dataDir, "ai_gallery")
}

type Store struct {
	db      *sql.DB
	dataDir string
}

func ResolveDataDir() (string, error) {
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		base := filepath.Base(exeDir)
		if base != "go-build" {
			candidate := filepath.Join(exeDir, "data")
			if err := os.MkdirAll(candidate, 0o755); err == nil {
				return candidate, nil
			}
		}
	}
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		cwd, cwdErr := os.Getwd()
		if cwdErr != nil {
			return "", fmt.Errorf("resolve data dir: %w", err)
		}
		return filepath.Join(cwd, "data"), nil
	}
	return filepath.Join(cfgDir, "MochiClip", "data"), nil
}

func Open(dataDir string) (*Store, error) {
	subDirs := []string{
		"db",
		filepath.Join("cache", "stock"),
		filepath.Join("cache", "refs"),
		"work",
		"outputs",
		"ai_gallery",
		"posts",
		"profiles",
		"screenshots",
		"cookies",
	}
	for _, sub := range subDirs {
		if err := os.MkdirAll(filepath.Join(dataDir, sub), 0o755); err != nil {
			return nil, fmt.Errorf("create data subdir %s: %w", sub, err)
		}
	}

	dbPath := filepath.Join(dataDir, "db", "mochiclip.db")
	db, err := sql.Open("sqlite", dbPath+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	s := &Store{db: db, dataDir: dataDir}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) DataDir() string {
	return s.dataDir
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS videos (
	id TEXT PRIMARY KEY,
	topic TEXT NOT NULL,
	script TEXT NOT NULL DEFAULT '',
	scenes_json TEXT NOT NULL DEFAULT '[]',
	douyin_title TEXT NOT NULL DEFAULT '',
	douyin_tags TEXT NOT NULL DEFAULT '[]',
	xhs_title TEXT NOT NULL DEFAULT '',
	xhs_body TEXT NOT NULL DEFAULT '',
	xhs_tags TEXT NOT NULL DEFAULT '[]',
	video_path TEXT NOT NULL DEFAULT '',
	thumb_path TEXT NOT NULL DEFAULT '',
	subtitle_path TEXT NOT NULL DEFAULT '',
	duration_sec REAL NOT NULL DEFAULT 0,
	width INTEGER NOT NULL DEFAULT 1080,
	height INTEGER NOT NULL DEFAULT 1920,
	aspect TEXT NOT NULL DEFAULT '9:16',
	status TEXT NOT NULL DEFAULT 'ready',
	error_msg TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS posts (
	id TEXT PRIMARY KEY,
	topic TEXT NOT NULL,
	skill_id TEXT NOT NULL DEFAULT '',
	platform TEXT NOT NULL DEFAULT 'xiaohongshu',
	title TEXT NOT NULL DEFAULT '',
	title_candidates TEXT NOT NULL DEFAULT '[]',
	body TEXT NOT NULL DEFAULT '',
	tags_json TEXT NOT NULL DEFAULT '[]',
	slides_json TEXT NOT NULL DEFAULT '[]',
	image_paths_json TEXT NOT NULL DEFAULT '[]',
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS accounts (
	id TEXT PRIMARY KEY,
	platform TEXT NOT NULL,
	name TEXT NOT NULL,
	cookie_path TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'unknown',
	last_checked_at TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS publish_jobs (
	id TEXT PRIMARY KEY,
	video_id TEXT NOT NULL,
	account_id TEXT NOT NULL,
	platform TEXT NOT NULL,
	mode TEXT NOT NULL DEFAULT 'video',
	title TEXT NOT NULL DEFAULT '',
	body TEXT NOT NULL DEFAULT '',
	tags_json TEXT NOT NULL DEFAULT '[]',
	cover_path TEXT NOT NULL DEFAULT '',
	scheduled_at TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'pending',
	log_text TEXT NOT NULL DEFAULT '',
	screenshot_path TEXT NOT NULL DEFAULT '',
	error_msg TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS templates (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	category TEXT NOT NULL DEFAULT '通用',
	description TEXT NOT NULL DEFAULT '',
	accent_color TEXT NOT NULL DEFAULT '#2563EB',
	is_builtin INTEGER NOT NULL DEFAULT 0,
	config_json TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS copy_skills (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	category TEXT NOT NULL DEFAULT '通用',
	description TEXT NOT NULL DEFAULT '',
	system_rule TEXT NOT NULL DEFAULT '',
	is_builtin INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS account_snapshots (
	account_id TEXT PRIMARY KEY,
	platform TEXT NOT NULL DEFAULT '',
	nickname TEXT NOT NULL DEFAULT '',
	unique_id TEXT NOT NULL DEFAULT '',
	avatar_url TEXT NOT NULL DEFAULT '',
	signature TEXT NOT NULL DEFAULT '',
	follower_count INTEGER NOT NULL DEFAULT 0,
	following_count INTEGER NOT NULL DEFAULT 0,
	total_liked INTEGER NOT NULL DEFAULT 0,
	work_count INTEGER NOT NULL DEFAULT 0,
	recent_play_count INTEGER NOT NULL DEFAULT 0,
	recent_like_count INTEGER NOT NULL DEFAULT 0,
	recent_comment_count INTEGER NOT NULL DEFAULT 0,
	recent_share_count INTEGER NOT NULL DEFAULT 0,
	recent_fans_delta INTEGER NOT NULL DEFAULT 0,
	profile_visits INTEGER NOT NULL DEFAULT 0,
	fetched_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS account_works (
	account_id TEXT NOT NULL,
	work_id TEXT NOT NULL,
	title TEXT NOT NULL DEFAULT '',
	cover_url TEXT NOT NULL DEFAULT '',
	share_url TEXT NOT NULL DEFAULT '',
	published_at TEXT NOT NULL DEFAULT '',
	duration_sec REAL NOT NULL DEFAULT 0,
	status_text TEXT NOT NULL DEFAULT '',
	play_count INTEGER NOT NULL DEFAULT 0,
	like_count INTEGER NOT NULL DEFAULT 0,
	comment_count INTEGER NOT NULL DEFAULT 0,
	share_count INTEGER NOT NULL DEFAULT 0,
	collect_count INTEGER NOT NULL DEFAULT 0,
	finish_rate REAL NOT NULL DEFAULT 0,
	avg_play_sec REAL NOT NULL DEFAULT 0,
	bounce_rate_2s REAL NOT NULL DEFAULT 0,
	finish_rate_5s REAL NOT NULL DEFAULT 0,
	avg_view_proportion REAL NOT NULL DEFAULT 0,
	fan_view_proportion REAL NOT NULL DEFAULT 0,
	cover_show INTEGER NOT NULL DEFAULT 0,
	homepage_visits INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (account_id, work_id)
);

CREATE TABLE IF NOT EXISTS account_ai_reports (
	account_id TEXT NOT NULL,
	report_type TEXT NOT NULL,
	model_name TEXT NOT NULL DEFAULT '',
	content_json TEXT NOT NULL DEFAULT '{}',
	created_at TEXT NOT NULL,
	PRIMARY KEY (account_id, report_type)
);

CREATE TABLE IF NOT EXISTS hot_trends (
	source TEXT NOT NULL,
	rank_idx INTEGER NOT NULL,
	title TEXT NOT NULL,
	hot_value INTEGER NOT NULL DEFAULT 0,
	label TEXT NOT NULL DEFAULT '',
	board_name TEXT NOT NULL DEFAULT '',
	time_text TEXT NOT NULL DEFAULT '',
	cover_url TEXT NOT NULL DEFAULT '',
	author_name TEXT NOT NULL DEFAULT '',
	like_count INTEGER NOT NULL DEFAULT 0,
	target_url TEXT NOT NULL DEFAULT '',
	fetched_at TEXT NOT NULL,
	PRIMARY KEY (source, rank_idx)
);

CREATE TABLE IF NOT EXISTS llm_models (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	provider TEXT NOT NULL DEFAULT 'custom',
	base_url TEXT NOT NULL DEFAULT '',
	api_key TEXT NOT NULL DEFAULT '',
	model TEXT NOT NULL DEFAULT '',
	enabled INTEGER NOT NULL DEFAULT 1,
	is_default INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS media_models (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	kind TEXT NOT NULL,
	vendor TEXT NOT NULL DEFAULT 'custom',
	enabled INTEGER NOT NULL DEFAULT 1,
	is_default INTEGER NOT NULL DEFAULT 0,
	exec_mode TEXT NOT NULL DEFAULT 'sync',
	submit_url TEXT NOT NULL DEFAULT '',
	submit_method TEXT NOT NULL DEFAULT 'POST',
	api_key TEXT NOT NULL DEFAULT '',
	headers_json TEXT NOT NULL DEFAULT '{}',
	status_url_template TEXT NOT NULL DEFAULT '',
	status_method TEXT NOT NULL DEFAULT 'GET',
	status_body_template TEXT NOT NULL DEFAULT '',
	poll_interval_sec INTEGER NOT NULL DEFAULT 4,
	poll_timeout_sec INTEGER NOT NULL DEFAULT 240,
	callback_url TEXT NOT NULL DEFAULT '',
	default_size TEXT NOT NULL DEFAULT '1080x1920',
	default_duration_sec INTEGER NOT NULL DEFAULT 5,
	min_duration_sec INTEGER NOT NULL DEFAULT 0,
	max_duration_sec INTEGER NOT NULL DEFAULT 0,
	request_template_json TEXT NOT NULL DEFAULT '{}',
	response_mapping_json TEXT NOT NULL DEFAULT '{}',
	use_llm_agent INTEGER NOT NULL DEFAULT 1,
	agent_llm_model_id TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS ai_gen_messages (
	id TEXT PRIMARY KEY,
	mode TEXT NOT NULL DEFAULT 'image',
	model_id TEXT NOT NULL DEFAULT '',
	model_name TEXT NOT NULL DEFAULT '',
	prompt TEXT NOT NULL DEFAULT '',
	size TEXT NOT NULL DEFAULT '',
	duration_sec INTEGER NOT NULL DEFAULT 0,
	first_last_mode INTEGER NOT NULL DEFAULT 0,
	input_refs_json TEXT NOT NULL DEFAULT '[]',
	status TEXT NOT NULL DEFAULT 'running',
	output_path TEXT NOT NULL DEFAULT '',
	task_id TEXT NOT NULL DEFAULT '',
	assembled_json TEXT NOT NULL DEFAULT '{}',
	used_agent INTEGER NOT NULL DEFAULT 0,
	elapsed_ms INTEGER NOT NULL DEFAULT 0,
	error_msg TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS ai_video_projects (
	id TEXT PRIMARY KEY,
	topic TEXT NOT NULL DEFAULT '',
	payload_json TEXT NOT NULL DEFAULT '{}',
	updated_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS creation_history (
	id TEXT PRIMARY KEY,
	mode TEXT NOT NULL DEFAULT 'stock_mix',
	title TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'draft',
	progress_pct INTEGER NOT NULL DEFAULT 0,
	progress_note TEXT NOT NULL DEFAULT '',
	payload_json TEXT NOT NULL DEFAULT '{}',
	output_video_id TEXT NOT NULL DEFAULT '',
	output_path TEXT NOT NULL DEFAULT '',
	thumb_path TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS video_analyses (
	id TEXT PRIMARY KEY,
	source_path TEXT NOT NULL DEFAULT '',
	title TEXT NOT NULL DEFAULT '',
	remake_enabled INTEGER NOT NULL DEFAULT 0,
	remake_topic TEXT NOT NULL DEFAULT '',
	payload_json TEXT NOT NULL DEFAULT '{}',
	created_at TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS viewpoint_libraries (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	positioning TEXT NOT NULL DEFAULT '',
	boundaries TEXT NOT NULL DEFAULT '',
	item_format TEXT NOT NULL DEFAULT '',
	description TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS viewpoint_items (
	id TEXT PRIMARY KEY,
	library_id TEXT NOT NULL,
	group_label TEXT NOT NULL DEFAULT '',
	sort_order INTEGER NOT NULL DEFAULT 0,
	title TEXT NOT NULL DEFAULT '',
	content TEXT NOT NULL DEFAULT '',
	hook TEXT NOT NULL DEFAULT '',
	trivia TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'pending',
	linked_video_id TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_viewpoint_items_lib ON viewpoint_items(library_id, group_label, sort_order);

CREATE TABLE IF NOT EXISTS asr_jobs (
	id TEXT PRIMARY KEY,
	source_path TEXT NOT NULL DEFAULT '',
	file_name TEXT NOT NULL DEFAULT '',
	engine TEXT NOT NULL DEFAULT 'api',
	model TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'queued',
	progress_pct INTEGER NOT NULL DEFAULT 0,
	duration_sec REAL NOT NULL DEFAULT 0,
	transcript TEXT NOT NULL DEFAULT '',
	srt_content TEXT NOT NULL DEFAULT '',
	output_txt_path TEXT NOT NULL DEFAULT '',
	output_srt_path TEXT NOT NULL DEFAULT '',
	error_msg TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS bgm_tracks (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL DEFAULT '',
	category TEXT NOT NULL DEFAULT '通用',
	file_path TEXT NOT NULL DEFAULT '',
	duration_sec REAL NOT NULL DEFAULT 0,
	size_bytes INTEGER NOT NULL DEFAULT 0,
	tags TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS cover_templates (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL DEFAULT '',
	category TEXT NOT NULL DEFAULT '自定义',
	aspect TEXT NOT NULL DEFAULT '16:9',
	config_json TEXT NOT NULL DEFAULT '{}',
	created_at TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT ''
);
`
	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("migrate sqlite: %w", err)
	}
	if err := s.ensureMediaModelColumn("agent_llm_model_id", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	if err := s.ensureMediaModelColumn("min_duration_sec", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	if err := s.ensureMediaModelColumn("max_duration_sec", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	for _, col := range []struct{ name, def string }{
		{"bounce_rate_2s", "REAL NOT NULL DEFAULT 0"},
		{"finish_rate_5s", "REAL NOT NULL DEFAULT 0"},
		{"avg_view_proportion", "REAL NOT NULL DEFAULT 0"},
		{"fan_view_proportion", "REAL NOT NULL DEFAULT 0"},
		{"cover_show", "INTEGER NOT NULL DEFAULT 0"},
		{"homepage_visits", "INTEGER NOT NULL DEFAULT 0"},
	} {
		if err := s.ensureTableColumn("account_works", col.name, col.def); err != nil {
			return err
		}
	}
	for _, col := range []struct{ name, def string }{
		{"board_name", "TEXT NOT NULL DEFAULT ''"},
		{"time_text", "TEXT NOT NULL DEFAULT ''"},
	} {
		if err := s.ensureTableColumn("hot_trends", col.name, col.def); err != nil {
			return err
		}
	}
	if err := s.seedDefaultTemplates(); err != nil {
		return err
	}
	if err := s.seedDefaultCopySkills(); err != nil {
		return err
	}
	if err := s.seedDefaultLLMModels(); err != nil {
		return err
	}
	if err := s.seedDefaultMediaModels(); err != nil {
		return err
	}
	if _, err := s.db.Exec(`UPDATE media_models SET min_duration_sec = 2, max_duration_sec = 45 WHERE (id LIKE '%happywan%' OR vendor = 'grsai') AND kind = 'video' AND max_duration_sec = 0`); err != nil {
		return err
	}
	_, err := s.db.Exec(`UPDATE media_models SET min_duration_sec = 2, max_duration_sec = 15 WHERE kind = 'video' AND max_duration_sec = 0`)
	return err
}

func (s *Store) seedDefaultTemplates() error {
	_, _ = s.db.Exec(`DELETE FROM templates WHERE id = 'tpl-pixel-story' AND is_builtin = 1`)

	now := time.Now().Format(time.RFC3339)
	minimalQuote := VideoTemplate{
		ID: "tpl-minimal-bookquote", Name: "极简配图轻推语录", Category: "音频配图",
		Description: "随机审美背景图 + 柔和缓推镜头 (Ken Burns) + 静音自动收紧 + 小红书安全区字幕",
		AccentColor: "#0D9488", IsBuiltin: true, CreatedAt: now, UpdatedAt: now,
		Config: TemplateConfig{
			TemplateMode: "static_audio", StaticStyle: "ken_burns", Aspect: "9:16",
			Voice: "zh-CN-XiaoxiaoNeural", Rate: "-5%", AutoTrimSilence: true,
			BGMVolume: 0.28, SubtitleEnabled: true, SubtitleSize: 60, SubtitleColor: "#FFFFFF",
			SubtitleSafeZone: "xiaohongshu", ScriptStyle: "故事叙事", TargetDuration: 35,
		},
	}

	var count int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM templates`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		var exists int
		if err := s.db.QueryRow(`SELECT COUNT(1) FROM templates WHERE id = ?`, minimalQuote.ID).Scan(&exists); err == nil && exists == 0 {
			_ = s.UpsertTemplate(minimalQuote)
		}
		return nil
	}
	defaults := []VideoTemplate{
		{
			ID: "tpl-hot-drygoods", Name: "爆款干货语义混剪", Category: "素材混剪",
			Description: "Pexels/Pixabay 按分镜精准配画 + 淡入淡出转场 + 晓晓亲和女声 + 抖音安全区字幕",
			AccentColor: "#2563EB", IsBuiltin: true, CreatedAt: now, UpdatedAt: now,
			Config: TemplateConfig{
				TemplateMode: "stock_mix", Transition: "fade", Aspect: "9:16",
				Voice: "zh-CN-XiaoxiaoNeural", Rate: "+5%", AutoTrimSilence: true,
				BGMVolume: 0.28, SubtitleEnabled: true, SubtitleSize: 64, SubtitleColor: "#FFFFFF",
				SubtitleSafeZone: "douyin", ScriptStyle: "口播干货", TargetDuration: 45,
			},
		},
		{
			ID: "tpl-manim-explainer", Name: "3B1B 科普白板动画", Category: "网页动画",
			Description: "深蓝数学黑板风 + 渐显坐标绘线与步骤节点 + 云扬专业播报",
			AccentColor: "#0EA5E9", IsBuiltin: true, CreatedAt: now, UpdatedAt: now,
			Config: TemplateConfig{
				TemplateMode: "web_anim", AnimStyle: "manim_board",
				Aspect: "9:16", Voice: "zh-CN-YunyangNeural", Rate: "+0%", AutoTrimSilence: true,
				BGMVolume: 0.24, SubtitleEnabled: true, SubtitleSize: 60, SubtitleColor: "#FFE066",
				SubtitleSafeZone: "douyin", ScriptStyle: "热门科普", TargetDuration: 45,
			},
		},
		{
			ID: "tpl-orbital-quote", Name: "算法星轨哲思语录", Category: "网页动画",
			Description: "星轨流场粒子尾迹 + 极简居中语录 + 慢速治愈女声",
			AccentColor: "#F59E0B", IsBuiltin: true, CreatedAt: now, UpdatedAt: now,
			Config: TemplateConfig{
				TemplateMode: "web_anim", AnimStyle: "orbital_flow",
				Aspect: "9:16", Voice: "zh-CN-XiaoxiaoNeural", Rate: "-10%", AutoTrimSilence: false,
				BGMVolume: 0.28, SubtitleEnabled: true, SubtitleSize: 62, SubtitleColor: "#FFFFFF",
				SubtitleSafeZone: "xiaohongshu", ScriptStyle: "故事叙事", TargetDuration: 30,
			},
		},
		{
			ID: "tpl-kinetic-punch", Name: "高冲击动态大字金句", Category: "网页动画",
			Description: "杂志级黑底大字节奏卡点 + 云健激昂解说 + 利落强钩子开场",
			AccentColor: "#EF4444", IsBuiltin: true, CreatedAt: now, UpdatedAt: now,
			Config: TemplateConfig{
				TemplateMode: "web_anim", AnimStyle: "kinetic_type",
				Aspect: "9:16", Voice: "zh-CN-YunjianNeural", Rate: "+10%", AutoTrimSilence: true,
				BGMVolume: 0.28, SubtitleEnabled: false, SubtitleSize: 64, SubtitleColor: "#FFFFFF",
				SubtitleSafeZone: "douyin", ScriptStyle: "口播干货", TargetDuration: 30,
			},
		},
		{
			ID: "tpl-vinyl-radio", Name: "极简黑胶声波电台", Category: "音频配图",
			Description: "随机审美背景图 + 毛玻璃唱片 + 实时 FFmpeg 音频声波 + 自动人声闪避",
			AccentColor: "#16A34A", IsBuiltin: true, CreatedAt: now, UpdatedAt: now,
			Config: TemplateConfig{
				TemplateMode: "static_audio", StaticStyle: "vinyl_wave", Aspect: "9:16",
				Voice: "en-US-EmmaMultilingualNeural", Rate: "-5%", AutoTrimSilence: true,
				BGMVolume: 0.28, SubtitleEnabled: true, SubtitleSize: 58, SubtitleColor: "#FFFFFF",
				SubtitleSafeZone: "xiaohongshu", ScriptStyle: "种草安利", TargetDuration: 45,
			},
		},
		minimalQuote,
	}
	for _, t := range defaults {
		if err := s.UpsertTemplate(t); err != nil {
			return err
		}
	}
	return nil
}

// Templates

func (s *Store) UpsertTemplate(t VideoTemplate) error {
	now := time.Now().Format(time.RFC3339)
	if t.CreatedAt == "" {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
	if t.Category == "" {
		t.Category = "通用"
	}
	if t.AccentColor == "" {
		t.AccentColor = "#2563EB"
	}
	cfgBytes, err := json.Marshal(t.Config)
	if err != nil {
		return err
	}
	builtin := 0
	if t.IsBuiltin {
		builtin = 1
	}
	_, err = s.db.Exec(`INSERT INTO templates (
		id, name, category, description, accent_color, is_builtin, config_json, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		name = excluded.name,
		category = excluded.category,
		description = excluded.description,
		accent_color = excluded.accent_color,
		config_json = excluded.config_json,
		updated_at = excluded.updated_at`,
		t.ID, t.Name, t.Category, t.Description, t.AccentColor, builtin, string(cfgBytes), t.CreatedAt, t.UpdatedAt)
	return err
}

func (s *Store) ListTemplates() ([]VideoTemplate, error) {
	rows, err := s.db.Query(`SELECT id, name, category, description, accent_color, is_builtin, config_json, created_at, updated_at
		FROM templates ORDER BY is_builtin DESC, updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []VideoTemplate
	for rows.Next() {
		var t VideoTemplate
		var builtin int
		var cfgJSON string
		if err := rows.Scan(&t.ID, &t.Name, &t.Category, &t.Description, &t.AccentColor, &builtin, &cfgJSON, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		t.IsBuiltin = builtin == 1
		_ = json.Unmarshal([]byte(cfgJSON), &t.Config)
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) GetTemplate(id string) (*VideoTemplate, error) {
	var t VideoTemplate
	var builtin int
	var cfgJSON string
	err := s.db.QueryRow(`SELECT id, name, category, description, accent_color, is_builtin, config_json, created_at, updated_at
		FROM templates WHERE id = ?`, id).Scan(
		&t.ID, &t.Name, &t.Category, &t.Description, &t.AccentColor, &builtin, &cfgJSON, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	t.IsBuiltin = builtin == 1
	_ = json.Unmarshal([]byte(cfgJSON), &t.Config)
	return &t, nil
}

func (s *Store) DeleteTemplate(id string) error {
	_, err := s.db.Exec(`DELETE FROM templates WHERE id = ?`, id)
	return err
}

// Copy Skills (user-editable script/copy/prompt skills across all Studio modes & AI Gen chat)

func (s *Store) seedDefaultCopySkills() error {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM copy_skills`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	now := time.Now().Format(time.RFC3339)
	defaults := []CopySkill{
		{
			ID: "hook_3sec", Name: "短视频 3 秒黄金钩子口播", Category: "短视频口播", IsBuiltin: true,
			Description: "反常识开场 + 痛点场景 + 3 条可执行要点 + 评论区互动收尾，适合抖音/快手/视频号",
			SystemRule:  "你是高完播短视频口播编导：第 1 句必须用反常识结论或强痛点数字抓人（<=18字）；中段用短句口语拆解 2~3 个具体可执行步骤，每句适合一口气读完；禁止空话和播音腔；结尾用轻量反问引导评论或收藏。",
			CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "story_emotional", Name: "情绪共鸣叙事口播", Category: "短视频口播", IsBuiltin: true,
			Description: "画面感细节切入 + 转折顿悟 + 温暖金句收尾，适合夜景故事/成长感悟/音频电台",
			SystemRule:  "你是克制有温度的故事型文案作者：用具体的时间、声音或生活细节开场，避免说教；通过一个微小转折引发共鸣；结尾留一句值得截图的短金句；语速舒缓、留白自然。",
			CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "xhs_koc", Name: "小红书真实感种草", Category: "图文种草", IsBuiltin: true,
			Description: "5 类高点击标题 + 去 AI 味真人语气 + 呼吸感分段 + SEO 埋词与违禁词自检",
			SystemRule:  "像真人朋友聊天一样写文案，彻底去掉说明书腔；给出反差/清单/悬念/避坑/利他 5 个视角标题；正文用短段落与克制 Emoji，自然埋入搜索长尾词；主动规避“第一/根治/全网最低”等极限违禁词。",
			CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "baoyu_cards", Name: "结构化知识图卡", Category: "图文种草", IsBuiltin: true,
			Description: "高信息密度要点卡片：主视觉封面 + 分点干货卡 + 总结行动卡，视觉风格统一",
			SystemRule:  "把复杂主题拆解为清爽易读的结构化知识卡片体系：每张卡片主标题 <=14 字，要点 3~4 条且每条 <=24 字；配图提示词保持统一极简纸感或中性影棚视觉风格。",
			CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "koc_review", Name: "实测避坑清单", Category: "图文种草", IsBuiltin: true,
			Description: "先讲缺点再讲亮点、真实数据与适用人群，打造高信任高收藏内容",
			SystemRule:  "以真实体验者视角写作：痛点引入，先说 2 个真实不足/劝退点，再列 3 个带细节的亮点与适用建议；配图强调自然光实拍感而非塑料商业图。",
			CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "prompt_master", Name: "电影感生图/视频提示词大师", Category: "提示词润色", IsBuiltin: true,
			Description: "把简单想法扩写为 [主体+场景道具+光影色调+镜头景别+质感风格] 专业画面指令",
			SystemRule:  "你是专业视觉导演：将用户输入扩写为清晰、具体、可直接用于生图或视频生成模型的专业提示词，明确主体动作、环境层次、自然光影、镜头运动/景深、色彩氛围与构图比例，剔除矛盾词与廉价堆砌词，默认避免乱码文字水印。",
			CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "multi_platform", Name: "多平台矩阵一稿多发", Category: "通用", IsBuiltin: true,
			Description: "同时兼顾小红书种草、抖音强节奏与朋友圈精简语感，一套主题多端复用",
			SystemRule:  "你是全平台新媒体总编：同一主题兼顾小红书真诚种草语感、抖音前 3 秒强冲突节奏和朋友圈克制短句，配图兼顾 3:4 与 9:16 中心安全构图。",
			CreatedAt: now, UpdatedAt: now,
		},
	}
	for _, sk := range defaults {
		if err := s.UpsertCopySkill(sk); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) UpsertCopySkill(sk CopySkill) error {
	now := time.Now().Format(time.RFC3339)
	if sk.CreatedAt == "" {
		sk.CreatedAt = now
	}
	sk.UpdatedAt = now
	if strings.TrimSpace(sk.Category) == "" {
		sk.Category = "通用"
	}
	builtin := 0
	if sk.IsBuiltin {
		builtin = 1
	}
	_, err := s.db.Exec(`INSERT INTO copy_skills (
		id, name, category, description, system_rule, is_builtin, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		name = excluded.name,
		category = excluded.category,
		description = excluded.description,
		system_rule = excluded.system_rule,
		updated_at = excluded.updated_at`,
		sk.ID, sk.Name, sk.Category, sk.Description, sk.SystemRule, builtin, sk.CreatedAt, sk.UpdatedAt)
	return err
}

func (s *Store) ListCopySkills() ([]CopySkill, error) {
	rows, err := s.db.Query(`SELECT id, name, category, description, system_rule, is_builtin, created_at, updated_at
		FROM copy_skills ORDER BY is_builtin DESC, updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CopySkill
	for rows.Next() {
		var sk CopySkill
		var builtin int
		if err := rows.Scan(&sk.ID, &sk.Name, &sk.Category, &sk.Description, &sk.SystemRule, &builtin, &sk.CreatedAt, &sk.UpdatedAt); err != nil {
			return nil, err
		}
		sk.IsBuiltin = builtin == 1
		out = append(out, sk)
	}
	return out, rows.Err()
}

func (s *Store) GetCopySkill(id string) (*CopySkill, error) {
	var sk CopySkill
	var builtin int
	err := s.db.QueryRow(`SELECT id, name, category, description, system_rule, is_builtin, created_at, updated_at
		FROM copy_skills WHERE id = ?`, id).Scan(
		&sk.ID, &sk.Name, &sk.Category, &sk.Description, &sk.SystemRule, &builtin, &sk.CreatedAt, &sk.UpdatedAt)
	if err != nil {
		return nil, err
	}
	sk.IsBuiltin = builtin == 1
	return &sk, nil
}

func (s *Store) DeleteCopySkill(id string) error {
	_, err := s.db.Exec(`DELETE FROM copy_skills WHERE id = ?`, id)
	return err
}

// LLM Models (multi-model chat/reasoning registry)

func (s *Store) ensureTableColumn(tableName, colName, colDef string) error {
	rows, err := s.db.Query(fmt.Sprintf("PRAGMA table_info(%s)", tableName))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil && name == colName {
			return nil
		}
	}
	_, err = s.db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", tableName, colName, colDef))
	return err
}

func (s *Store) ensureMediaModelColumn(colName, colDef string) error {
	rows, err := s.db.Query(`PRAGMA table_info(media_models)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil && name == colName {
			return nil
		}
	}
	_, err = s.db.Exec(fmt.Sprintf(`ALTER TABLE media_models ADD COLUMN %s %s`, colName, colDef))
	return err
}

func (s *Store) seedDefaultLLMModels() error {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM llm_models`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	cfg, _ := s.GetSettings()
	now := time.Now().Format(time.RFC3339)
	if strings.TrimSpace(cfg.LLMBaseURL) != "" && strings.TrimSpace(cfg.LLMModel) != "" {
		return s.UpsertLLMModel(LLMModel{
			ID: "llm-default", Name: cfg.LLMModel, Provider: cfg.LLMProvider,
			BaseURL: cfg.LLMBaseURL, APIKey: cfg.LLMAPIKey, Model: cfg.LLMModel,
			Enabled: true, IsDefault: true, CreatedAt: now, UpdatedAt: now,
		})
	}
	return nil
}

func (s *Store) UpsertLLMModel(m LLMModel) error {
	now := time.Now().Format(time.RFC3339)
	if m.CreatedAt == "" {
		m.CreatedAt = now
	}
	m.UpdatedAt = now
	if m.Provider == "" {
		m.Provider = "custom"
	}
	if m.IsDefault {
		_, _ = s.db.Exec(`UPDATE llm_models SET is_default = 0 WHERE id != ?`, m.ID)
	}
	enabled, isDefault := 0, 0
	if m.Enabled {
		enabled = 1
	}
	if m.IsDefault {
		isDefault = 1
	}
	_, err := s.db.Exec(`INSERT INTO llm_models (
		id, name, provider, base_url, api_key, model, enabled, is_default, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		name = excluded.name,
		provider = excluded.provider,
		base_url = excluded.base_url,
		api_key = excluded.api_key,
		model = excluded.model,
		enabled = excluded.enabled,
		is_default = excluded.is_default,
		updated_at = excluded.updated_at`,
		m.ID, m.Name, m.Provider, m.BaseURL, m.APIKey, m.Model, enabled, isDefault, m.CreatedAt, m.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if m.IsDefault {
		if cfg, gErr := s.GetSettings(); gErr == nil {
			cfg.LLMProvider = m.Provider
			cfg.LLMBaseURL = m.BaseURL
			cfg.LLMAPIKey = m.APIKey
			cfg.LLMModel = m.Model
			_ = s.SaveSettings(cfg)
		}
	}
	return nil
}

func (s *Store) ListLLMModels() ([]LLMModel, error) {
	rows, err := s.db.Query(`SELECT id, name, provider, base_url, api_key, model, enabled, is_default, created_at, updated_at
		FROM llm_models ORDER BY is_default DESC, created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LLMModel
	for rows.Next() {
		var m LLMModel
		var enabled, isDefault int
		if err := rows.Scan(&m.ID, &m.Name, &m.Provider, &m.BaseURL, &m.APIKey, &m.Model, &enabled, &isDefault, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		m.Enabled = enabled == 1
		m.IsDefault = isDefault == 1
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) GetLLMModel(id string) (*LLMModel, error) {
	var m LLMModel
	var enabled, isDefault int
	err := s.db.QueryRow(`SELECT id, name, provider, base_url, api_key, model, enabled, is_default, created_at, updated_at
		FROM llm_models WHERE id = ?`, id).Scan(
		&m.ID, &m.Name, &m.Provider, &m.BaseURL, &m.APIKey, &m.Model, &enabled, &isDefault, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return nil, err
	}
	m.Enabled = enabled == 1
	m.IsDefault = isDefault == 1
	return &m, nil
}

func (s *Store) GetDefaultLLMModel() (*LLMModel, error) {
	list, err := s.ListLLMModels()
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].Enabled && list[i].IsDefault {
			return &list[i], nil
		}
	}
	for i := range list {
		if list[i].Enabled {
			return &list[i], nil
		}
	}
	if len(list) > 0 {
		return &list[0], nil
	}
	return nil, sql.ErrNoRows
}

func (s *Store) SetDefaultLLMModel(id string) error {
	m, err := s.GetLLMModel(id)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(`UPDATE llm_models SET is_default = 0`); err != nil {
		return err
	}
	if _, err := s.db.Exec(`UPDATE llm_models SET is_default = 1, enabled = 1 WHERE id = ?`, id); err != nil {
		return err
	}
	if cfg, gErr := s.GetSettings(); gErr == nil {
		cfg.LLMProvider = m.Provider
		cfg.LLMBaseURL = m.BaseURL
		cfg.LLMAPIKey = m.APIKey
		cfg.LLMModel = m.Model
		_ = s.SaveSettings(cfg)
	}
	return nil
}

func (s *Store) DeleteLLMModel(id string) error {
	_, err := s.db.Exec(`DELETE FROM llm_models WHERE id = ?`, id)
	return err
}

// Media Models (AI Image & AI Video multi-model registry)

func (s *Store) seedDefaultMediaModels() error {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM media_models`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	now := time.Now().Format(time.RFC3339)
	defaults := []MediaModel{
		{
			ID: "img-siliconflow-flux", Name: "SiliconFlow · FLUX.1-schnell", Kind: "image", Vendor: "siliconflow",
			Enabled: true, IsDefault: true, ExecMode: "sync",
			SubmitURL: "https://api.siliconflow.cn/v1/images/generations", SubmitMethod: "POST",
			HeadersJSON: "{}", PollIntervalSec: 3, PollTimeoutSec: 120,
			DefaultSize: "768x1024", DefaultDurationSec: 0, UseLLMAgent: true,
			RequestTemplateJSON: "{\n  \"model\": \"black-forest-labs/FLUX.1-schnell\",\n  \"prompt\": \"{{prompt}}\",\n  \"image_size\": \"{{size}}\",\n  \"num_inference_steps\": 4\n}",
			ResponseMappingJSON: "{}", CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "img-openai-gpt", Name: "OpenAI · gpt-image-1", Kind: "image", Vendor: "openai",
			Enabled: true, IsDefault: false, ExecMode: "sync",
			SubmitURL: "https://api.openai.com/v1/images/generations", SubmitMethod: "POST",
			HeadersJSON: "{}", PollIntervalSec: 3, PollTimeoutSec: 120,
			DefaultSize: "1024x1536", DefaultDurationSec: 0, UseLLMAgent: true,
			RequestTemplateJSON: "{\n  \"model\": \"gpt-image-1\",\n  \"prompt\": \"{{prompt}}\",\n  \"size\": \"{{size}}\",\n  \"n\": 1\n}",
			ResponseMappingJSON: "{}", CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "img-dashscope-wanx", Name: "通义万相 · wanx2.1 (异步轮询)", Kind: "image", Vendor: "dashscope",
			Enabled: true, IsDefault: false, ExecMode: "async_poll",
			SubmitURL: "https://dashscope.aliyuncs.com/api/v1/services/aigc/text2image/image-synthesis", SubmitMethod: "POST",
			HeadersJSON: "{\n  \"X-DashScope-Async\": \"enable\"\n}",
			StatusURLTemplate: "https://dashscope.aliyuncs.com/api/v1/tasks/{{task_id}}", StatusMethod: "GET",
			PollIntervalSec: 3, PollTimeoutSec: 180,
			DefaultSize: "768x1024", DefaultDurationSec: 0, UseLLMAgent: true,
			RequestTemplateJSON: "{\n  \"model\": \"wanx2.1-t2i-turbo\",\n  \"input\": {\n    \"prompt\": \"{{prompt}}\"\n  },\n  \"parameters\": {\n    \"size\": \"{{width}}*{{height}}\",\n    \"n\": 1\n  }\n}",
			ResponseMappingJSON: "{}", CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "vid-siliconflow-wan", Name: "SiliconFlow · Wan2.1 (轮询)", Kind: "video", Vendor: "siliconflow",
			Enabled: true, IsDefault: true, ExecMode: "async_poll",
			SubmitURL: "https://api.siliconflow.cn/v1/video/submit", SubmitMethod: "POST",
			HeadersJSON: "{}",
			StatusURLTemplate: "https://api.siliconflow.cn/v1/video/status", StatusMethod: "POST",
			StatusBodyTemplate: `{"requestId":"{{task_id}}"}`,
			PollIntervalSec: 5, PollTimeoutSec: 300,
			DefaultSize: "720x1280", DefaultDurationSec: 5, MinDurationSec: 5, MaxDurationSec: 5, UseLLMAgent: true,
			RequestTemplateJSON: "{\n  \"model\": \"Wan-AI/Wan2.1-T2V-14B\",\n  \"prompt\": \"{{prompt}}\",\n  \"image_size\": \"{{size}}\"\n}",
			ResponseMappingJSON: "{}", CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "vid-kling-async", Name: "可灵 Kling · 文生视频 (轮询/回调)", Kind: "video", Vendor: "kling",
			Enabled: true, IsDefault: false, ExecMode: "async_poll",
			SubmitURL: "https://api.klingai.com/v1/videos/text2video", SubmitMethod: "POST",
			HeadersJSON: "{}",
			StatusURLTemplate: "https://api.klingai.com/v1/videos/text2video/{{task_id}}", StatusMethod: "GET",
			PollIntervalSec: 5, PollTimeoutSec: 360,
			DefaultSize: "1080x1920", DefaultDurationSec: 5, MinDurationSec: 5, MaxDurationSec: 10, UseLLMAgent: true,
			RequestTemplateJSON: "{\n  \"model_name\": \"kling-v1-6\",\n  \"prompt\": \"{{prompt}}\",\n  \"aspect_ratio\": \"{{aspect_ratio}}\",\n  \"duration\": \"{{duration}}\",\n  \"mode\": \"std\",\n  \"callback_url\": \"{{callback_url}}\"\n}",
			ResponseMappingJSON: "{}", CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "vid-seedance-callback", Name: "豆包 Seedance · 方舟视频 (回调+轮询)", Kind: "video", Vendor: "volcengine",
			Enabled: true, IsDefault: false, ExecMode: "async_callback",
			SubmitURL: "https://ark.cn-beijing.volces.com/api/v3/contents/generations/tasks", SubmitMethod: "POST",
			HeadersJSON: "{}",
			StatusURLTemplate: "https://ark.cn-beijing.volces.com/api/v3/contents/generations/tasks/{{task_id}}", StatusMethod: "GET",
			PollIntervalSec: 4, PollTimeoutSec: 300,
			DefaultSize: "1080x1920", DefaultDurationSec: 5, MinDurationSec: 4, MaxDurationSec: 12, UseLLMAgent: true,
			RequestTemplateJSON: "{\n  \"model\": \"doubao-seedance-1-0-lite-t2v-250428\",\n  \"content\": [\n    {\n      \"type\": \"text\",\n      \"text\": \"{{prompt}}\"\n    }\n  ],\n  \"ratio\": \"{{aspect_ratio}}\",\n  \"duration\": {{duration}},\n  \"callback_url\": \"{{callback_url}}\"\n}",
			ResponseMappingJSON: "{}", CreatedAt: now, UpdatedAt: now,
		},
	}
	for _, m := range defaults {
		if err := s.UpsertMediaModel(m); err != nil {
			return err
		}
	}
	return nil
}

func scanMediaModel(scan func(dest ...any) error) (MediaModel, error) {
	var m MediaModel
	var enabled, isDefault, useAgent int
	err := scan(
		&m.ID, &m.Name, &m.Kind, &m.Vendor, &enabled, &isDefault, &m.ExecMode,
		&m.SubmitURL, &m.SubmitMethod, &m.APIKey, &m.HeadersJSON,
		&m.StatusURLTemplate, &m.StatusMethod, &m.StatusBodyTemplate,
		&m.PollIntervalSec, &m.PollTimeoutSec, &m.CallbackURL,
		&m.DefaultSize, &m.DefaultDurationSec, &m.MinDurationSec, &m.MaxDurationSec,
		&m.RequestTemplateJSON, &m.ResponseMappingJSON, &useAgent, &m.AgentLLMModelID,
		&m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return m, err
	}
	m.Enabled = enabled == 1
	m.IsDefault = isDefault == 1
	m.UseLLMAgent = useAgent == 1
	return m, nil
}

func (s *Store) UpsertMediaModel(m MediaModel) error {
	now := time.Now().Format(time.RFC3339)
	if m.CreatedAt == "" {
		m.CreatedAt = now
	}
	m.UpdatedAt = now
	if m.Kind != "video" {
		m.Kind = "image"
	}
	if m.Vendor == "" {
		m.Vendor = "custom"
	}
	if m.ExecMode == "" {
		m.ExecMode = "sync"
	}
	if m.SubmitMethod == "" {
		m.SubmitMethod = "POST"
	}
	if m.StatusMethod == "" {
		m.StatusMethod = "GET"
	}
	if m.HeadersJSON == "" {
		m.HeadersJSON = "{}"
	}
	if m.RequestTemplateJSON == "" {
		m.RequestTemplateJSON = "{}"
	}
	if m.ResponseMappingJSON == "" {
		m.ResponseMappingJSON = "{}"
	}
	if m.PollIntervalSec <= 0 {
		m.PollIntervalSec = 4
	}
	if m.PollTimeoutSec <= 0 {
		m.PollTimeoutSec = 240
	}
	if m.DefaultSize == "" {
		if m.Kind == "video" {
			m.DefaultSize = "720x1280"
		} else {
			m.DefaultSize = "768x1024"
		}
	}
	if m.IsDefault {
		_, _ = s.db.Exec(`UPDATE media_models SET is_default = 0 WHERE kind = ? AND id != ?`, m.Kind, m.ID)
	}
	enabled, isDefault, useAgent := 0, 0, 0
	if m.Enabled {
		enabled = 1
	}
	if m.IsDefault {
		isDefault = 1
	}
	if m.UseLLMAgent {
		useAgent = 1
	}
	_, err := s.db.Exec(`INSERT INTO media_models (
		id, name, kind, vendor, enabled, is_default, exec_mode,
		submit_url, submit_method, api_key, headers_json,
		status_url_template, status_method, status_body_template,
		poll_interval_sec, poll_timeout_sec, callback_url,
		default_size, default_duration_sec, min_duration_sec, max_duration_sec,
		request_template_json, response_mapping_json, use_llm_agent, agent_llm_model_id,
		created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		name = excluded.name,
		kind = excluded.kind,
		vendor = excluded.vendor,
		enabled = excluded.enabled,
		is_default = excluded.is_default,
		exec_mode = excluded.exec_mode,
		submit_url = excluded.submit_url,
		submit_method = excluded.submit_method,
		api_key = excluded.api_key,
		headers_json = excluded.headers_json,
		status_url_template = excluded.status_url_template,
		status_method = excluded.status_method,
		status_body_template = excluded.status_body_template,
		poll_interval_sec = excluded.poll_interval_sec,
		poll_timeout_sec = excluded.poll_timeout_sec,
		callback_url = excluded.callback_url,
		default_size = excluded.default_size,
		default_duration_sec = excluded.default_duration_sec,
		min_duration_sec = excluded.min_duration_sec,
		max_duration_sec = excluded.max_duration_sec,
		request_template_json = excluded.request_template_json,
		response_mapping_json = excluded.response_mapping_json,
		use_llm_agent = excluded.use_llm_agent,
		agent_llm_model_id = excluded.agent_llm_model_id,
		updated_at = excluded.updated_at`,
		m.ID, m.Name, m.Kind, m.Vendor, enabled, isDefault, m.ExecMode,
		m.SubmitURL, m.SubmitMethod, m.APIKey, m.HeadersJSON,
		m.StatusURLTemplate, m.StatusMethod, m.StatusBodyTemplate,
		m.PollIntervalSec, m.PollTimeoutSec, m.CallbackURL,
		m.DefaultSize, m.DefaultDurationSec, m.MinDurationSec, m.MaxDurationSec,
		m.RequestTemplateJSON, m.ResponseMappingJSON, useAgent, m.AgentLLMModelID,
		m.CreatedAt, m.UpdatedAt,
	)
	return err
}

const mediaModelCols = `id, name, kind, vendor, enabled, is_default, exec_mode,
		submit_url, submit_method, api_key, headers_json,
		status_url_template, status_method, status_body_template,
		poll_interval_sec, poll_timeout_sec, callback_url,
		default_size, default_duration_sec, min_duration_sec, max_duration_sec,
		request_template_json, response_mapping_json, use_llm_agent, agent_llm_model_id,
		created_at, updated_at`

func (s *Store) ListMediaModels(kind string) ([]MediaModel, error) {
	var rows *sql.Rows
	var err error
	if kind != "" {
		rows, err = s.db.Query(`SELECT `+mediaModelCols+` FROM media_models WHERE kind = ? ORDER BY is_default DESC, created_at ASC`, kind)
	} else {
		rows, err = s.db.Query(`SELECT ` + mediaModelCols + ` FROM media_models ORDER BY kind ASC, is_default DESC, created_at ASC`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MediaModel
	for rows.Next() {
		m, err := scanMediaModel(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) GetMediaModel(id string) (*MediaModel, error) {
	row := s.db.QueryRow(`SELECT `+mediaModelCols+` FROM media_models WHERE id = ?`, id)
	m, err := scanMediaModel(row.Scan)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Store) GetDefaultMediaModel(kind string) (*MediaModel, error) {
	list, err := s.ListMediaModels(kind)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].Enabled && list[i].IsDefault {
			return &list[i], nil
		}
	}
	for i := range list {
		if list[i].Enabled {
			return &list[i], nil
		}
	}
	if len(list) > 0 {
		return &list[0], nil
	}
	return nil, sql.ErrNoRows
}

func (s *Store) SetDefaultMediaModel(id string) error {
	m, err := s.GetMediaModel(id)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(`UPDATE media_models SET is_default = 0 WHERE kind = ?`, m.Kind); err != nil {
		return err
	}
	_, err = s.db.Exec(`UPDATE media_models SET is_default = 1, enabled = 1 WHERE id = ?`, id)
	return err
}

func (s *Store) DeleteMediaModel(id string) error {
	_, err := s.db.Exec(`DELETE FROM media_models WHERE id = ?`, id)
	return err
}

// AI Generation Chat Messages

func (s *Store) UpsertAIGenMessage(m AIGenMessage) error {
	if m.CreatedAt == "" {
		m.CreatedAt = time.Now().Format(time.RFC3339Nano)
	}
	if m.Mode != "video" {
		m.Mode = "image"
	}
	if m.InputRefsJSON == "" {
		m.InputRefsJSON = "[]"
	}
	if m.Status == "" {
		m.Status = "running"
	}
	if m.AssembledJSON == "" {
		m.AssembledJSON = "{}"
	}
	firstLast, usedAgent := 0, 0
	if m.FirstLastMode {
		firstLast = 1
	}
	if m.UsedAgent {
		usedAgent = 1
	}
	_, err := s.db.Exec(`INSERT INTO ai_gen_messages (
		id, mode, model_id, model_name, prompt, size, duration_sec, first_last_mode,
		input_refs_json, status, output_path, task_id, assembled_json, used_agent,
		elapsed_ms, error_msg, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		mode = excluded.mode,
		model_id = excluded.model_id,
		model_name = excluded.model_name,
		prompt = excluded.prompt,
		size = excluded.size,
		duration_sec = excluded.duration_sec,
		first_last_mode = excluded.first_last_mode,
		input_refs_json = excluded.input_refs_json,
		status = excluded.status,
		output_path = excluded.output_path,
		task_id = excluded.task_id,
		assembled_json = excluded.assembled_json,
		used_agent = excluded.used_agent,
		elapsed_ms = excluded.elapsed_ms,
		error_msg = excluded.error_msg`,
		m.ID, m.Mode, m.ModelID, m.ModelName, m.Prompt, m.Size, m.DurationSec, firstLast,
		m.InputRefsJSON, m.Status, m.OutputPath, m.TaskID, m.AssembledJSON, usedAgent,
		m.ElapsedMs, m.ErrorMsg, m.CreatedAt,
	)
	return err
}

func (s *Store) ListAIGenMessages(limit int) ([]AIGenMessage, error) {
	if limit <= 0 {
		limit = 200
	}
	rows, err := s.db.Query(`SELECT
		id, mode, model_id, model_name, prompt, size, duration_sec, first_last_mode,
		input_refs_json, status, output_path, task_id, assembled_json, used_agent,
		elapsed_ms, error_msg, created_at
		FROM (
			SELECT rowid AS _rid, * FROM ai_gen_messages ORDER BY created_at DESC, rowid DESC LIMIT ?
		) ORDER BY created_at ASC, _rid ASC`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AIGenMessage, 0)
	for rows.Next() {
		var m AIGenMessage
		var firstLast, usedAgent int
		if err := rows.Scan(
			&m.ID, &m.Mode, &m.ModelID, &m.ModelName, &m.Prompt, &m.Size, &m.DurationSec, &firstLast,
			&m.InputRefsJSON, &m.Status, &m.OutputPath, &m.TaskID, &m.AssembledJSON, &usedAgent,
			&m.ElapsedMs, &m.ErrorMsg, &m.CreatedAt,
		); err != nil {
			return nil, err
		}
		m.FirstLastMode = firstLast == 1
		m.UsedAgent = usedAgent == 1
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) DeleteAIGenMessage(id string) error {
	_, err := s.db.Exec(`DELETE FROM ai_gen_messages WHERE id = ?`, id)
	return err
}

func (s *Store) ClearAIGenMessages() error {
	_, err := s.db.Exec(`DELETE FROM ai_gen_messages`)
	return err
}

// Settings

func (s *Store) GetSettings() (AppSettings, error) {
	def := DefaultSettings()
	var raw string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, settingsKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return def, nil
	}
	if err != nil {
		return def, err
	}
	if err := json.Unmarshal([]byte(raw), &def); err != nil {
		return DefaultSettings(), err
	}
	if def.MinDelaySec <= 0 {
		def.MinDelaySec = 45
	}
	if def.MaxDelaySec < def.MinDelaySec {
		def.MaxDelaySec = def.MinDelaySec
	}
	if def.DailyLimitPerAccount <= 0 {
		def.DailyLimitPerAccount = 5
	}
	if def.DefaultAspect == "" {
		def.DefaultAspect = "9:16"
	}
	if def.TTSProvider == "" {
		def.TTSProvider = "edge"
	}
	if def.TTSVoice == "" {
		def.TTSVoice = "zh-CN-XiaoxiaoNeural"
	}
	if def.EdgeChromiumVersion == "" {
		def.EdgeChromiumVersion = "143.0.3650.75"
	}
	if def.ImageGenBaseURL == "" {
		def.ImageGenBaseURL = "https://api.siliconflow.cn/v1"
	}
	if def.ImageGenModel == "" {
		def.ImageGenModel = "black-forest-labs/FLUX.1-schnell"
	}
	if def.ImageGenSize == "" {
		def.ImageGenSize = "768x1024"
	}
	if def.VideoGenBaseURL == "" {
		def.VideoGenBaseURL = "https://api.siliconflow.cn/v1"
	}
	if def.VideoGenModel == "" {
		def.VideoGenModel = "Wan-AI/Wan2.1-T2V-14B"
	}
	if def.ASREngine == "" {
		def.ASREngine = "api"
	}
	if def.ASRAPIURL == "" {
		def.ASRAPIURL = "https://api.siliconflow.cn/v1"
	}
	if def.ASRModel == "" {
		def.ASRModel = "FunAudioLLM/SenseVoiceSmall"
	}
	if def.ASRModelDir == "" && runtime.GOOS == "windows" {
		def.ASRModelDir = `C:\_asr_models`
	}
	if def.ASRConcurrency <= 0 {
		def.ASRConcurrency = 2
	}
	if def.ASRConcurrency > 6 {
		def.ASRConcurrency = 6
	}
	if def.MCPHTTPPort <= 0 {
		def.MCPHTTPPort = 18765
	}
	return def, nil
}

func (s *Store) SaveSettings(cfg AppSettings) error {
	b, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, settingsKey, string(b))
	return err
}

func (s *Store) GetKV(key string) (string, error) {
	var val string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&val)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return val, err
}

func (s *Store) SetKV(key, val string) error {
	_, err := s.db.Exec(`INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, val)
	return err
}

// Videos

func (s *Store) UpsertVideo(v VideoRecord) error {
	if v.CreatedAt == "" {
		v.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if v.ScenesJSON == "" {
		v.ScenesJSON = "[]"
	}
	if v.DouyinTags == "" {
		v.DouyinTags = "[]"
	}
	if v.XHSTags == "" {
		v.XHSTags = "[]"
	}
	_, err := s.db.Exec(`INSERT INTO videos (
		id, topic, script, scenes_json, douyin_title, douyin_tags,
		xhs_title, xhs_body, xhs_tags, video_path, thumb_path, subtitle_path,
		duration_sec, width, height, aspect, status, error_msg, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		topic = excluded.topic,
		script = excluded.script,
		scenes_json = excluded.scenes_json,
		douyin_title = excluded.douyin_title,
		douyin_tags = excluded.douyin_tags,
		xhs_title = excluded.xhs_title,
		xhs_body = excluded.xhs_body,
		xhs_tags = excluded.xhs_tags,
		video_path = excluded.video_path,
		thumb_path = excluded.thumb_path,
		subtitle_path = excluded.subtitle_path,
		duration_sec = excluded.duration_sec,
		width = excluded.width,
		height = excluded.height,
		aspect = excluded.aspect,
		status = excluded.status,
		error_msg = excluded.error_msg`,
		v.ID, v.Topic, v.Script, v.ScenesJSON, v.DouyinTitle, v.DouyinTags,
		v.XHSTitle, v.XHSBody, v.XHSTags, v.VideoPath, v.ThumbPath, v.SubtitlePath,
		v.DurationSec, v.Width, v.Height, v.Aspect, v.Status, v.ErrorMsg, v.CreatedAt,
	)
	return err
}

func (s *Store) ListVideos() ([]VideoRecord, error) {
	rows, err := s.db.Query(`SELECT
		id, topic, script, scenes_json, douyin_title, douyin_tags,
		xhs_title, xhs_body, xhs_tags, video_path, thumb_path, subtitle_path,
		duration_sec, width, height, aspect, status, error_msg, created_at
		FROM videos ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []VideoRecord
	for rows.Next() {
		var v VideoRecord
		if err := rows.Scan(
			&v.ID, &v.Topic, &v.Script, &v.ScenesJSON, &v.DouyinTitle, &v.DouyinTags,
			&v.XHSTitle, &v.XHSBody, &v.XHSTags, &v.VideoPath, &v.ThumbPath, &v.SubtitlePath,
			&v.DurationSec, &v.Width, &v.Height, &v.Aspect, &v.Status, &v.ErrorMsg, &v.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) GetVideo(id string) (*VideoRecord, error) {
	var v VideoRecord
	err := s.db.QueryRow(`SELECT
		id, topic, script, scenes_json, douyin_title, douyin_tags,
		xhs_title, xhs_body, xhs_tags, video_path, thumb_path, subtitle_path,
		duration_sec, width, height, aspect, status, error_msg, created_at
		FROM videos WHERE id = ?`, id).Scan(
		&v.ID, &v.Topic, &v.Script, &v.ScenesJSON, &v.DouyinTitle, &v.DouyinTags,
		&v.XHSTitle, &v.XHSBody, &v.XHSTags, &v.VideoPath, &v.ThumbPath, &v.SubtitlePath,
		&v.DurationSec, &v.Width, &v.Height, &v.Aspect, &v.Status, &v.ErrorMsg, &v.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (s *Store) UpdateVideoCopy(id, douyinTitle, douyinTags, xhsTitle, xhsBody, xhsTags string) error {
	_, err := s.db.Exec(`UPDATE videos SET
		douyin_title = ?, douyin_tags = ?, xhs_title = ?, xhs_body = ?, xhs_tags = ?
		WHERE id = ?`,
		douyinTitle, douyinTags, xhsTitle, xhsBody, xhsTags, id)
	return err
}

func (s *Store) DeleteVideo(id string) error {
	_, err := s.db.Exec(`DELETE FROM videos WHERE id = ?`, id)
	return err
}

// Posts (Mode 3 图文帖子)

func (s *Store) UpsertPost(p PostRecord) error {
	if p.CreatedAt == "" {
		p.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if p.TitleCandidates == "" {
		p.TitleCandidates = "[]"
	}
	if p.TagsJSON == "" {
		p.TagsJSON = "[]"
	}
	if p.SlidesJSON == "" {
		p.SlidesJSON = "[]"
	}
	if p.ImagePathsJSON == "" {
		p.ImagePathsJSON = "[]"
	}
	_, err := s.db.Exec(`INSERT INTO posts (
		id, topic, skill_id, platform, title, title_candidates, body, tags_json, slides_json, image_paths_json, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		topic = excluded.topic,
		skill_id = excluded.skill_id,
		platform = excluded.platform,
		title = excluded.title,
		title_candidates = excluded.title_candidates,
		body = excluded.body,
		tags_json = excluded.tags_json,
		slides_json = excluded.slides_json,
		image_paths_json = excluded.image_paths_json`,
		p.ID, p.Topic, p.SkillID, p.Platform, p.Title, p.TitleCandidates, p.Body, p.TagsJSON, p.SlidesJSON, p.ImagePathsJSON, p.CreatedAt,
	)
	return err
}

func (s *Store) ListPosts() ([]PostRecord, error) {
	rows, err := s.db.Query(`SELECT id, topic, skill_id, platform, title, title_candidates, body, tags_json, slides_json, image_paths_json, created_at
		FROM posts ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PostRecord
	for rows.Next() {
		var p PostRecord
		if err := rows.Scan(&p.ID, &p.Topic, &p.SkillID, &p.Platform, &p.Title, &p.TitleCandidates, &p.Body, &p.TagsJSON, &p.SlidesJSON, &p.ImagePathsJSON, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetPost(id string) (*PostRecord, error) {
	var p PostRecord
	err := s.db.QueryRow(`SELECT id, topic, skill_id, platform, title, title_candidates, body, tags_json, slides_json, image_paths_json, created_at
		FROM posts WHERE id = ?`, id).Scan(
		&p.ID, &p.Topic, &p.SkillID, &p.Platform, &p.Title, &p.TitleCandidates, &p.Body, &p.TagsJSON, &p.SlidesJSON, &p.ImagePathsJSON, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) DeletePost(id string) error {
	_, err := s.db.Exec(`DELETE FROM posts WHERE id = ?`, id)
	return err
}

// Accounts

func (s *Store) UpsertAccount(a AccountRecord) error {
	if a.CreatedAt == "" {
		a.CreatedAt = time.Now().Format(time.RFC3339)
	}
	_, err := s.db.Exec(`INSERT INTO accounts (id, platform, name, cookie_path, status, last_checked_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			platform = excluded.platform,
			name = excluded.name,
			cookie_path = excluded.cookie_path,
			status = excluded.status,
			last_checked_at = excluded.last_checked_at`,
		a.ID, a.Platform, a.Name, a.CookiePath, a.Status, a.LastCheckedAt, a.CreatedAt)
	return err
}

func (s *Store) ListAccounts() ([]AccountRecord, error) {
	rows, err := s.db.Query(`SELECT id, platform, name, cookie_path, status, last_checked_at, created_at
		FROM accounts ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []AccountRecord
	for rows.Next() {
		var a AccountRecord
		if err := rows.Scan(&a.ID, &a.Platform, &a.Name, &a.CookiePath, &a.Status, &a.LastCheckedAt, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) GetAccount(id string) (*AccountRecord, error) {
	var a AccountRecord
	err := s.db.QueryRow(`SELECT id, platform, name, cookie_path, status, last_checked_at, created_at
		FROM accounts WHERE id = ?`, id).Scan(
		&a.ID, &a.Platform, &a.Name, &a.CookiePath, &a.Status, &a.LastCheckedAt, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) DeleteAccount(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM account_ai_reports WHERE account_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM account_works WHERE account_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM account_snapshots WHERE account_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM accounts WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// Account analytics cache (isolated per account_id)

func (s *Store) SaveAccountAnalytics(snap AccountSnapshot, works []AccountWork) error {
	if snap.FetchedAt == "" {
		snap.FetchedAt = time.Now().Format(time.RFC3339)
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.Exec(`INSERT INTO account_snapshots (
		account_id, platform, nickname, unique_id, avatar_url, signature,
		follower_count, following_count, total_liked, work_count,
		recent_play_count, recent_like_count, recent_comment_count, recent_share_count,
		recent_fans_delta, profile_visits, fetched_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(account_id) DO UPDATE SET
		platform = excluded.platform,
		nickname = excluded.nickname,
		unique_id = excluded.unique_id,
		avatar_url = excluded.avatar_url,
		signature = excluded.signature,
		follower_count = excluded.follower_count,
		following_count = excluded.following_count,
		total_liked = excluded.total_liked,
		work_count = excluded.work_count,
		recent_play_count = excluded.recent_play_count,
		recent_like_count = excluded.recent_like_count,
		recent_comment_count = excluded.recent_comment_count,
		recent_share_count = excluded.recent_share_count,
		recent_fans_delta = excluded.recent_fans_delta,
		profile_visits = excluded.profile_visits,
		fetched_at = excluded.fetched_at`,
		snap.AccountID, snap.Platform, snap.Nickname, snap.UniqueID, snap.AvatarURL, snap.Signature,
		snap.FollowerCount, snap.FollowingCount, snap.TotalLiked, snap.WorkCount,
		snap.RecentPlayCount, snap.RecentLikeCount, snap.RecentCommentCount, snap.RecentShareCount,
		snap.RecentFansDelta, snap.ProfileVisits, snap.FetchedAt,
	)
	if err != nil {
		return err
	}

	if works != nil {
		if _, err := tx.Exec(`DELETE FROM account_works WHERE account_id = ?`, snap.AccountID); err != nil {
			return err
		}
		stmt, err := tx.Prepare(`INSERT OR REPLACE INTO account_works (
			account_id, work_id, title, cover_url, share_url, published_at, duration_sec,
			status_text, play_count, like_count, comment_count, share_count, collect_count,
			finish_rate, avg_play_sec, bounce_rate_2s, finish_rate_5s, avg_view_proportion,
			fan_view_proportion, cover_show, homepage_visits
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, w := range works {
			if _, err := stmt.Exec(
				snap.AccountID, w.WorkID, w.Title, w.CoverURL, w.ShareURL, w.PublishedAt, w.DurationSec,
				w.StatusText, w.PlayCount, w.LikeCount, w.CommentCount, w.ShareCount, w.CollectCount,
				w.FinishRate, w.AvgPlaySec, w.BounceRate2s, w.FinishRate5s, w.AvgViewProportion,
				w.FanViewProportion, w.CoverShow, w.HomepageVisits,
			); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *Store) GetAccountSnapshot(accountID string) (*AccountSnapshot, error) {
	var snap AccountSnapshot
	err := s.db.QueryRow(`SELECT account_id, platform, nickname, unique_id, avatar_url, signature,
		follower_count, following_count, total_liked, work_count,
		recent_play_count, recent_like_count, recent_comment_count, recent_share_count,
		recent_fans_delta, profile_visits, fetched_at
		FROM account_snapshots WHERE account_id = ?`, accountID).Scan(
		&snap.AccountID, &snap.Platform, &snap.Nickname, &snap.UniqueID, &snap.AvatarURL, &snap.Signature,
		&snap.FollowerCount, &snap.FollowingCount, &snap.TotalLiked, &snap.WorkCount,
		&snap.RecentPlayCount, &snap.RecentLikeCount, &snap.RecentCommentCount, &snap.RecentShareCount,
		&snap.RecentFansDelta, &snap.ProfileVisits, &snap.FetchedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &snap, nil
}

func (s *Store) ListAccountSnapshots() ([]AccountSnapshot, error) {
	rows, err := s.db.Query(`SELECT account_id, platform, nickname, unique_id, avatar_url, signature,
		follower_count, following_count, total_liked, work_count,
		recent_play_count, recent_like_count, recent_comment_count, recent_share_count,
		recent_fans_delta, profile_visits, fetched_at
		FROM account_snapshots ORDER BY fetched_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AccountSnapshot
	for rows.Next() {
		var snap AccountSnapshot
		if err := rows.Scan(
			&snap.AccountID, &snap.Platform, &snap.Nickname, &snap.UniqueID, &snap.AvatarURL, &snap.Signature,
			&snap.FollowerCount, &snap.FollowingCount, &snap.TotalLiked, &snap.WorkCount,
			&snap.RecentPlayCount, &snap.RecentLikeCount, &snap.RecentCommentCount, &snap.RecentShareCount,
			&snap.RecentFansDelta, &snap.ProfileVisits, &snap.FetchedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, snap)
	}
	return out, rows.Err()
}

func (s *Store) ListAccountWorks(accountID string) ([]AccountWork, error) {
	rows, err := s.db.Query(`SELECT account_id, work_id, title, cover_url, share_url, published_at, duration_sec,
		status_text, play_count, like_count, comment_count, share_count, collect_count,
		finish_rate, avg_play_sec, bounce_rate_2s, finish_rate_5s, avg_view_proportion,
		fan_view_proportion, cover_show, homepage_visits
		FROM account_works WHERE account_id = ? ORDER BY published_at DESC, play_count DESC`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AccountWork
	for rows.Next() {
		var w AccountWork
		if err := rows.Scan(
			&w.AccountID, &w.WorkID, &w.Title, &w.CoverURL, &w.ShareURL, &w.PublishedAt, &w.DurationSec,
			&w.StatusText, &w.PlayCount, &w.LikeCount, &w.CommentCount, &w.ShareCount, &w.CollectCount,
			&w.FinishRate, &w.AvgPlaySec, &w.BounceRate2s, &w.FinishRate5s, &w.AvgViewProportion,
			&w.FanViewProportion, &w.CoverShow, &w.HomepageVisits,
		); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// Account AI Reports (cached diagnosis & works retention review)

func (s *Store) SaveAccountAIReport(r AccountAIReport) error {
	if r.CreatedAt == "" {
		r.CreatedAt = time.Now().Format(time.RFC3339)
	}
	_, err := s.db.Exec(`INSERT INTO account_ai_reports (
		account_id, report_type, model_name, content_json, created_at
	) VALUES (?, ?, ?, ?, ?)
	ON CONFLICT(account_id, report_type) DO UPDATE SET
		model_name = excluded.model_name,
		content_json = excluded.content_json,
		created_at = excluded.created_at`,
		r.AccountID, r.ReportType, r.ModelName, r.ContentJSON, r.CreatedAt)
	return err
}

func (s *Store) ListAccountAIReports(accountID string) ([]AccountAIReport, error) {
	rows, err := s.db.Query(`SELECT account_id, report_type, model_name, content_json, created_at
		FROM account_ai_reports WHERE account_id = ?`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AccountAIReport
	for rows.Next() {
		var r AccountAIReport
		if err := rows.Scan(&r.AccountID, &r.ReportType, &r.ModelName, &r.ContentJSON, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Hot Trends cache (douyin_hot / douyin_treasure)

func (s *Store) ReplaceHotTrends(source string, items []HotTrendItem) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM hot_trends WHERE source = ?`, source); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO hot_trends (
		source, rank_idx, title, hot_value, label, board_name, time_text, cover_url, author_name, like_count, target_url, fetched_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	now := time.Now().Format(time.RFC3339)
	for i, it := range items {
		rank := it.RankIdx
		if rank <= 0 {
			rank = i + 1
		}
		fetched := it.FetchedAt
		if fetched == "" {
			fetched = now
		}
		if _, err := stmt.Exec(source, rank, it.Title, it.HotValue, it.Label, it.BoardName, it.TimeText, it.CoverURL, it.AuthorName, it.LikeCount, it.TargetURL, fetched); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListHotTrends(source string) ([]HotTrendItem, error) {
	rows, err := s.db.Query(`SELECT source, rank_idx, title, hot_value, label, board_name, time_text, cover_url, author_name, like_count, target_url, fetched_at
		FROM hot_trends WHERE source = ? ORDER BY rank_idx ASC`, source)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HotTrendItem
	for rows.Next() {
		var it HotTrendItem
		if err := rows.Scan(&it.Source, &it.RankIdx, &it.Title, &it.HotValue, &it.Label, &it.BoardName, &it.TimeText, &it.CoverURL, &it.AuthorName, &it.LikeCount, &it.TargetURL, &it.FetchedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// Publish jobs

func (s *Store) UpsertPublishJob(j PublishJob) error {
	now := time.Now().Format(time.RFC3339)
	if j.CreatedAt == "" {
		j.CreatedAt = now
	}
	j.UpdatedAt = now
	if j.Mode == "" {
		j.Mode = "video"
	}
	if j.TagsJSON == "" {
		j.TagsJSON = "[]"
	}
	_, err := s.db.Exec(`INSERT INTO publish_jobs (
		id, video_id, account_id, platform, mode, title, body, tags_json,
		cover_path, scheduled_at, status, log_text, screenshot_path, error_msg, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		title = excluded.title,
		body = excluded.body,
		tags_json = excluded.tags_json,
		cover_path = excluded.cover_path,
		scheduled_at = excluded.scheduled_at,
		status = excluded.status,
		log_text = excluded.log_text,
		screenshot_path = excluded.screenshot_path,
		error_msg = excluded.error_msg,
		updated_at = excluded.updated_at`,
		j.ID, j.VideoID, j.AccountID, j.Platform, j.Mode, j.Title, j.Body, j.TagsJSON,
		j.CoverPath, j.ScheduledAt, j.Status, j.LogText, j.ScreenshotPath, j.ErrorMsg, j.CreatedAt, j.UpdatedAt,
	)
	return err
}

func (s *Store) ListPublishJobs() ([]PublishJob, error) {
	rows, err := s.db.Query(`SELECT
		id, video_id, account_id, platform, mode, title, body, tags_json,
		cover_path, scheduled_at, status, log_text, screenshot_path, error_msg, created_at, updated_at
		FROM publish_jobs ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []PublishJob
	for rows.Next() {
		var j PublishJob
		if err := rows.Scan(
			&j.ID, &j.VideoID, &j.AccountID, &j.Platform, &j.Mode, &j.Title, &j.Body, &j.TagsJSON,
			&j.CoverPath, &j.ScheduledAt, &j.Status, &j.LogText, &j.ScreenshotPath, &j.ErrorMsg, &j.CreatedAt, &j.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

func (s *Store) GetPublishJob(id string) (*PublishJob, error) {
	var j PublishJob
	err := s.db.QueryRow(`SELECT
		id, video_id, account_id, platform, mode, title, body, tags_json,
		cover_path, scheduled_at, status, log_text, screenshot_path, error_msg, created_at, updated_at
		FROM publish_jobs WHERE id = ?`, id).Scan(
		&j.ID, &j.VideoID, &j.AccountID, &j.Platform, &j.Mode, &j.Title, &j.Body, &j.TagsJSON,
		&j.CoverPath, &j.ScheduledAt, &j.Status, &j.LogText, &j.ScreenshotPath, &j.ErrorMsg, &j.CreatedAt, &j.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (s *Store) CountTodaySuccessByAccount(accountID string, now time.Time) (int, error) {
	dayPrefix := now.Format("2006-01-02")
	var count int
	err := s.db.QueryRow(`SELECT COUNT(1) FROM publish_jobs
		WHERE account_id = ? AND status = 'success' AND updated_at LIKE ?`,
		accountID, dayPrefix+"%").Scan(&count)
	return count, err
}

func (s *Store) UpdatePublishJobStatus(id, status, logText, screenshotPath, errMsg string) error {
	now := time.Now().Format(time.RFC3339)
	_, err := s.db.Exec(`UPDATE publish_jobs SET
		status = ?, log_text = ?, screenshot_path = ?, error_msg = ?, updated_at = ?
		WHERE id = ?`,
		status, logText, screenshotPath, errMsg, now, id)
	return err
}

// AIVideoProjectRow stores a serialized AI Video project so progress survives restarts and tab switches.
type AIVideoProjectRow struct {
	ID          string `json:"id"`
	Topic       string `json:"topic"`
	PayloadJSON string `json:"payloadJSON"`
	UpdatedAt   string `json:"updatedAt"`
}

func (s *Store) UpsertAIVideoProject(id, topic, payloadJSON string) error {
	now := time.Now().Format(time.RFC3339Nano)
	_, err := s.db.Exec(`INSERT INTO ai_video_projects (id, topic, payload_json, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			topic = excluded.topic,
			payload_json = excluded.payload_json,
			updated_at = excluded.updated_at`,
		id, topic, payloadJSON, now)
	return err
}

func (s *Store) ListAIVideoProjects(limit int) ([]AIVideoProjectRow, error) {
	if limit <= 0 {
		limit = 30
	}
	rows, err := s.db.Query(`SELECT id, topic, payload_json, updated_at
		FROM ai_video_projects ORDER BY updated_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AIVideoProjectRow
	for rows.Next() {
		var r AIVideoProjectRow
		if err := rows.Scan(&r.ID, &r.Topic, &r.PayloadJSON, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) DeleteAIVideoProject(id string) error {
	_, err := s.db.Exec(`DELETE FROM ai_video_projects WHERE id = ?`, id)
	return err
}

// CreationHistoryRow tracks draft/running/completed/failed creation tasks across all Studio modes.
type CreationHistoryRow struct {
	ID            string `json:"id"`
	Mode          string `json:"mode"`
	Title         string `json:"title"`
	Status        string `json:"status"`
	ProgressPct   int    `json:"progressPct"`
	ProgressNote  string `json:"progressNote"`
	PayloadJSON   string `json:"payloadJSON"`
	OutputVideoID string `json:"outputVideoID"`
	OutputPath    string `json:"outputPath"`
	ThumbPath     string `json:"thumbPath"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

func (s *Store) UpsertCreationHistory(r CreationHistoryRow) error {
	now := time.Now().Format(time.RFC3339Nano)
	if r.CreatedAt == "" {
		r.CreatedAt = now
	}
	r.UpdatedAt = now
	if r.Mode == "" {
		r.Mode = "stock_mix"
	}
	if r.Status == "" {
		r.Status = "draft"
	}
	if r.PayloadJSON == "" {
		r.PayloadJSON = "{}"
	}
	_, err := s.db.Exec(`INSERT INTO creation_history (
		id, mode, title, status, progress_pct, progress_note, payload_json,
		output_video_id, output_path, thumb_path, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		mode = excluded.mode,
		title = CASE WHEN excluded.title <> '' THEN excluded.title ELSE creation_history.title END,
		status = excluded.status,
		progress_pct = excluded.progress_pct,
		progress_note = excluded.progress_note,
		payload_json = CASE WHEN excluded.payload_json <> '{}' THEN excluded.payload_json ELSE creation_history.payload_json END,
		output_video_id = CASE WHEN excluded.output_video_id <> '' THEN excluded.output_video_id ELSE creation_history.output_video_id END,
		output_path = CASE WHEN excluded.output_path <> '' THEN excluded.output_path ELSE creation_history.output_path END,
		thumb_path = CASE WHEN excluded.thumb_path <> '' THEN excluded.thumb_path ELSE creation_history.thumb_path END,
		updated_at = excluded.updated_at`,
		r.ID, r.Mode, r.Title, r.Status, r.ProgressPct, r.ProgressNote, r.PayloadJSON,
		r.OutputVideoID, r.OutputPath, r.ThumbPath, r.CreatedAt, r.UpdatedAt,
	)
	return err
}

func (s *Store) UpdateCreationHistoryStatus(id, status string, pct int, note, outputVideoID, outputPath, thumbPath string) error {
	now := time.Now().Format(time.RFC3339Nano)
	_, err := s.db.Exec(`UPDATE creation_history SET
		status = ?,
		progress_pct = ?,
		progress_note = ?,
		output_video_id = CASE WHEN ? <> '' THEN ? ELSE output_video_id END,
		output_path = CASE WHEN ? <> '' THEN ? ELSE output_path END,
		thumb_path = CASE WHEN ? <> '' THEN ? ELSE thumb_path END,
		updated_at = ?
		WHERE id = ?`,
		status, pct, note,
		outputVideoID, outputVideoID,
		outputPath, outputPath,
		thumbPath, thumbPath,
		now, id,
	)
	return err
}

func (s *Store) ListCreationHistory(statusFilter, modeFilter string, limit int) ([]CreationHistoryRow, error) {
	if limit <= 0 {
		limit = 100
	}
	var conds []string
	var args []any
	if statusFilter != "" && statusFilter != "all" {
		conds = append(conds, "status = ?")
		args = append(args, statusFilter)
	}
	if modeFilter != "" && modeFilter != "all" {
		conds = append(conds, "mode = ?")
		args = append(args, modeFilter)
	}
	query := `SELECT id, mode, title, status, progress_pct, progress_note, payload_json,
		output_video_id, output_path, thumb_path, created_at, updated_at
		FROM creation_history`
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY updated_at DESC LIMIT ?"
	args = append(args, limit)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CreationHistoryRow
	for rows.Next() {
		var r CreationHistoryRow
		if err := rows.Scan(
			&r.ID, &r.Mode, &r.Title, &r.Status, &r.ProgressPct, &r.ProgressNote, &r.PayloadJSON,
			&r.OutputVideoID, &r.OutputPath, &r.ThumbPath, &r.CreatedAt, &r.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) GetCreationHistory(id string) (*CreationHistoryRow, error) {
	var r CreationHistoryRow
	err := s.db.QueryRow(`SELECT id, mode, title, status, progress_pct, progress_note, payload_json,
		output_video_id, output_path, thumb_path, created_at, updated_at
		FROM creation_history WHERE id = ?`, id).Scan(
		&r.ID, &r.Mode, &r.Title, &r.Status, &r.ProgressPct, &r.ProgressNote, &r.PayloadJSON,
		&r.OutputVideoID, &r.OutputPath, &r.ThumbPath, &r.CreatedAt, &r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) DeleteCreationHistory(id string) error {
	_, err := s.db.Exec(`DELETE FROM creation_history WHERE id = ?`, id)
	return err
}

// VideoAnalysisRow stores a deconstructed reference video breakdown and optional AI clone blueprint JSON.
type VideoAnalysisRow struct {
	ID            string `json:"id"`
	SourcePath    string `json:"sourcePath"`
	Title         string `json:"title"`
	RemakeEnabled bool   `json:"remakeEnabled"`
	RemakeTopic   string `json:"remakeTopic"`
	PayloadJSON   string `json:"payloadJSON"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

func (s *Store) UpsertVideoAnalysis(r VideoAnalysisRow) error {
	now := time.Now().Format(time.RFC3339Nano)
	if r.CreatedAt == "" {
		r.CreatedAt = now
	}
	r.UpdatedAt = now
	if r.PayloadJSON == "" {
		r.PayloadJSON = "{}"
	}
	remakeInt := 0
	if r.RemakeEnabled {
		remakeInt = 1
	}
	_, err := s.db.Exec(`INSERT INTO video_analyses (
		id, source_path, title, remake_enabled, remake_topic, payload_json, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		source_path = excluded.source_path,
		title = excluded.title,
		remake_enabled = excluded.remake_enabled,
		remake_topic = excluded.remake_topic,
		payload_json = excluded.payload_json,
		updated_at = excluded.updated_at`,
		r.ID, r.SourcePath, r.Title, remakeInt, r.RemakeTopic, r.PayloadJSON, r.CreatedAt, r.UpdatedAt,
	)
	return err
}

func (s *Store) ListVideoAnalyses(limit int) ([]VideoAnalysisRow, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(`SELECT id, source_path, title, remake_enabled, remake_topic, payload_json, created_at, updated_at
		FROM video_analyses ORDER BY updated_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []VideoAnalysisRow
	for rows.Next() {
		var r VideoAnalysisRow
		var remakeInt int
		if err := rows.Scan(&r.ID, &r.SourcePath, &r.Title, &remakeInt, &r.RemakeTopic, &r.PayloadJSON, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		r.RemakeEnabled = remakeInt != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) GetVideoAnalysis(id string) (*VideoAnalysisRow, error) {
	var r VideoAnalysisRow
	var remakeInt int
	err := s.db.QueryRow(`SELECT id, source_path, title, remake_enabled, remake_topic, payload_json, created_at, updated_at
		FROM video_analyses WHERE id = ?`, id).Scan(
		&r.ID, &r.SourcePath, &r.Title, &remakeInt, &r.RemakeTopic, &r.PayloadJSON, &r.CreatedAt, &r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	r.RemakeEnabled = remakeInt != 0
	return &r, nil
}

func (s *Store) DeleteVideoAnalysis(id string) error {
	_, err := s.db.Exec(`DELETE FROM video_analyses WHERE id = ?`, id)
	return err
}

// Viewpoint Libraries & Items

type ViewpointLibrary struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Positioning string `json:"positioning"`
	Boundaries  string `json:"boundaries"`
	ItemFormat  string `json:"itemFormat"`
	Description string `json:"description"`
	ItemCount   int    `json:"itemCount"`
	UsedCount   int    `json:"usedCount"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type ViewpointItem struct {
	ID            string `json:"id"`
	LibraryID     string `json:"libraryID"`
	GroupLabel    string `json:"groupLabel"`
	SortOrder     int    `json:"sortOrder"`
	Title         string `json:"title"`
	Content       string `json:"content"`
	Hook          string `json:"hook"`
	Trivia        string `json:"trivia"`
	Status        string `json:"status"` // pending | used
	LinkedVideoID string `json:"linkedVideoID"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

func (s *Store) UpsertViewpointLibrary(lib ViewpointLibrary) error {
	now := time.Now().Format(time.RFC3339Nano)
	if lib.CreatedAt == "" {
		lib.CreatedAt = now
	}
	lib.UpdatedAt = now
	_, err := s.db.Exec(`INSERT INTO viewpoint_libraries (
		id, name, positioning, boundaries, item_format, description, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		name = excluded.name,
		positioning = excluded.positioning,
		boundaries = excluded.boundaries,
		item_format = excluded.item_format,
		description = excluded.description,
		updated_at = excluded.updated_at`,
		lib.ID, lib.Name, lib.Positioning, lib.Boundaries, lib.ItemFormat, lib.Description, lib.CreatedAt, lib.UpdatedAt,
	)
	return err
}

func (s *Store) ListViewpointLibraries() ([]ViewpointLibrary, error) {
	rows, err := s.db.Query(`SELECT
		l.id, l.name, l.positioning, l.boundaries, l.item_format, l.description,
		COUNT(i.id) AS item_count,
		COALESCE(SUM(CASE WHEN i.status = 'used' THEN 1 ELSE 0 END), 0) AS used_count,
		l.created_at, l.updated_at
		FROM viewpoint_libraries l
		LEFT JOIN viewpoint_items i ON i.library_id = l.id
		GROUP BY l.id
		ORDER BY l.updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ViewpointLibrary, 0)
	for rows.Next() {
		var lib ViewpointLibrary
		if err := rows.Scan(
			&lib.ID, &lib.Name, &lib.Positioning, &lib.Boundaries, &lib.ItemFormat, &lib.Description,
			&lib.ItemCount, &lib.UsedCount, &lib.CreatedAt, &lib.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, lib)
	}
	return out, rows.Err()
}

func (s *Store) GetViewpointLibrary(id string) (*ViewpointLibrary, error) {
	var lib ViewpointLibrary
	err := s.db.QueryRow(`SELECT
		l.id, l.name, l.positioning, l.boundaries, l.item_format, l.description,
		COUNT(i.id) AS item_count,
		COALESCE(SUM(CASE WHEN i.status = 'used' THEN 1 ELSE 0 END), 0) AS used_count,
		l.created_at, l.updated_at
		FROM viewpoint_libraries l
		LEFT JOIN viewpoint_items i ON i.library_id = l.id
		WHERE l.id = ?
		GROUP BY l.id`, id).Scan(
		&lib.ID, &lib.Name, &lib.Positioning, &lib.Boundaries, &lib.ItemFormat, &lib.Description,
		&lib.ItemCount, &lib.UsedCount, &lib.CreatedAt, &lib.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &lib, nil
}

func (s *Store) DeleteViewpointLibrary(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM viewpoint_items WHERE library_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM viewpoint_libraries WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) UpsertViewpointItem(it ViewpointItem) error {
	now := time.Now().Format(time.RFC3339Nano)
	if it.CreatedAt == "" {
		it.CreatedAt = now
	}
	it.UpdatedAt = now
	if it.Status != "used" {
		it.Status = "pending"
	}
	_, err := s.db.Exec(`INSERT INTO viewpoint_items (
		id, library_id, group_label, sort_order, title, content, hook, trivia, status, linked_video_id, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		library_id = excluded.library_id,
		group_label = excluded.group_label,
		sort_order = excluded.sort_order,
		title = excluded.title,
		content = excluded.content,
		hook = excluded.hook,
		trivia = excluded.trivia,
		status = excluded.status,
		linked_video_id = excluded.linked_video_id,
		updated_at = excluded.updated_at`,
		it.ID, it.LibraryID, it.GroupLabel, it.SortOrder, it.Title, it.Content, it.Hook, it.Trivia, it.Status, it.LinkedVideoID, it.CreatedAt, it.UpdatedAt,
	)
	return err
}

func (s *Store) BatchInsertViewpointItems(items []ViewpointItem) error {
	if len(items) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.Prepare(`INSERT INTO viewpoint_items (
		id, library_id, group_label, sort_order, title, content, hook, trivia, status, linked_video_id, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		library_id = excluded.library_id,
		group_label = excluded.group_label,
		sort_order = excluded.sort_order,
		title = excluded.title,
		content = excluded.content,
		hook = excluded.hook,
		trivia = excluded.trivia,
		status = excluded.status,
		linked_video_id = excluded.linked_video_id,
		updated_at = excluded.updated_at`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	now := time.Now().Format(time.RFC3339Nano)
	for _, it := range items {
		created := it.CreatedAt
		if created == "" {
			created = now
		}
		status := it.Status
		if status != "used" {
			status = "pending"
		}
		if _, err := stmt.Exec(
			it.ID, it.LibraryID, it.GroupLabel, it.SortOrder, it.Title, it.Content, it.Hook, it.Trivia, status, it.LinkedVideoID, created, now,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListViewpointItems(libraryID, groupLabel, status string) ([]ViewpointItem, error) {
	var conds []string
	var args []any
	if libraryID != "" {
		conds = append(conds, "library_id = ?")
		args = append(args, libraryID)
	}
	if groupLabel != "" && groupLabel != "all" {
		conds = append(conds, "group_label = ?")
		args = append(args, groupLabel)
	}
	if status != "" && status != "all" {
		conds = append(conds, "status = ?")
		args = append(args, status)
	}
	query := `SELECT id, library_id, group_label, sort_order, title, content, hook, trivia, status, linked_video_id, created_at, updated_at FROM viewpoint_items`
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY group_label ASC, sort_order ASC, created_at ASC"
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ViewpointItem, 0)
	for rows.Next() {
		var it ViewpointItem
		if err := rows.Scan(
			&it.ID, &it.LibraryID, &it.GroupLabel, &it.SortOrder, &it.Title, &it.Content,
			&it.Hook, &it.Trivia, &it.Status, &it.LinkedVideoID, &it.CreatedAt, &it.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Store) GetViewpointItem(id string) (*ViewpointItem, error) {
	var it ViewpointItem
	err := s.db.QueryRow(`SELECT id, library_id, group_label, sort_order, title, content, hook, trivia, status, linked_video_id, created_at, updated_at
		FROM viewpoint_items WHERE id = ?`, id).Scan(
		&it.ID, &it.LibraryID, &it.GroupLabel, &it.SortOrder, &it.Title, &it.Content,
		&it.Hook, &it.Trivia, &it.Status, &it.LinkedVideoID, &it.CreatedAt, &it.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &it, nil
}

func (s *Store) UpdateViewpointItemStatus(id, status, linkedVideoID string) error {
	if status != "used" {
		status = "pending"
	}
	now := time.Now().Format(time.RFC3339Nano)
	_, err := s.db.Exec(`UPDATE viewpoint_items SET status = ?, linked_video_id = ?, updated_at = ? WHERE id = ?`,
		status, linkedVideoID, now, id)
	return err
}

func (s *Store) DeleteViewpointItem(id string) error {
	_, err := s.db.Exec(`DELETE FROM viewpoint_items WHERE id = ?`, id)
	return err
}

// ASR Jobs

type ASRJob struct {
	ID            string  `json:"id"`
	SourcePath    string  `json:"sourcePath"`
	FileName      string  `json:"fileName"`
	Engine        string  `json:"engine"` // api | local_funasr
	Model         string  `json:"model"`
	Status        string  `json:"status"` // queued | running | completed | failed
	ProgressPct   int     `json:"progressPct"`
	DurationSec   float64 `json:"durationSec"`
	Transcript    string  `json:"transcript"`
	SRTContent    string  `json:"srtContent"`
	OutputTxtPath string  `json:"outputTxtPath"`
	OutputSrtPath string  `json:"outputSrtPath"`
	ErrorMsg      string  `json:"errorMsg"`
	CreatedAt     string  `json:"createdAt"`
	UpdatedAt     string  `json:"updatedAt"`
}

func (s *Store) UpsertASRJob(j ASRJob) error {
	now := time.Now().Format(time.RFC3339Nano)
	if j.CreatedAt == "" {
		j.CreatedAt = now
	}
	j.UpdatedAt = now
	if j.Engine == "" {
		j.Engine = "api"
	}
	if j.Status == "" {
		j.Status = "queued"
	}
	_, err := s.db.Exec(`INSERT INTO asr_jobs (
		id, source_path, file_name, engine, model, status, progress_pct, duration_sec,
		transcript, srt_content, output_txt_path, output_srt_path, error_msg, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		source_path = excluded.source_path,
		file_name = excluded.file_name,
		engine = excluded.engine,
		model = excluded.model,
		status = excluded.status,
		progress_pct = excluded.progress_pct,
		duration_sec = excluded.duration_sec,
		transcript = excluded.transcript,
		srt_content = excluded.srt_content,
		output_txt_path = excluded.output_txt_path,
		output_srt_path = excluded.output_srt_path,
		error_msg = excluded.error_msg,
		updated_at = excluded.updated_at`,
		j.ID, j.SourcePath, j.FileName, j.Engine, j.Model, j.Status, j.ProgressPct, j.DurationSec,
		j.Transcript, j.SRTContent, j.OutputTxtPath, j.OutputSrtPath, j.ErrorMsg, j.CreatedAt, j.UpdatedAt,
	)
	return err
}

func (s *Store) UpdateASRJobStatus(id, status string, pct int, durationSec float64, transcript, srtContent, outTxt, outSrt, errMsg string) error {
	now := time.Now().Format(time.RFC3339Nano)
	_, err := s.db.Exec(`UPDATE asr_jobs SET
		status = ?,
		progress_pct = ?,
		duration_sec = CASE WHEN ? > 0 THEN ? ELSE duration_sec END,
		transcript = CASE WHEN ? <> '' THEN ? ELSE transcript END,
		srt_content = CASE WHEN ? <> '' THEN ? ELSE srt_content END,
		output_txt_path = CASE WHEN ? <> '' THEN ? ELSE output_txt_path END,
		output_srt_path = CASE WHEN ? <> '' THEN ? ELSE output_srt_path END,
		error_msg = ?,
		updated_at = ?
		WHERE id = ?`,
		status, pct,
		durationSec, durationSec,
		transcript, transcript,
		srtContent, srtContent,
		outTxt, outTxt,
		outSrt, outSrt,
		errMsg, now, id,
	)
	return err
}

func (s *Store) ListASRJobs(limit int) ([]ASRJob, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.Query(`SELECT
		id, source_path, file_name, engine, model, status, progress_pct, duration_sec,
		transcript, srt_content, output_txt_path, output_srt_path, error_msg, created_at, updated_at
		FROM asr_jobs ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ASRJob, 0)
	for rows.Next() {
		var j ASRJob
		if err := rows.Scan(
			&j.ID, &j.SourcePath, &j.FileName, &j.Engine, &j.Model, &j.Status, &j.ProgressPct, &j.DurationSec,
			&j.Transcript, &j.SRTContent, &j.OutputTxtPath, &j.OutputSrtPath, &j.ErrorMsg, &j.CreatedAt, &j.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

func (s *Store) GetASRJob(id string) (*ASRJob, error) {
	var j ASRJob
	err := s.db.QueryRow(`SELECT
		id, source_path, file_name, engine, model, status, progress_pct, duration_sec,
		transcript, srt_content, output_txt_path, output_srt_path, error_msg, created_at, updated_at
		FROM asr_jobs WHERE id = ?`, id).Scan(
		&j.ID, &j.SourcePath, &j.FileName, &j.Engine, &j.Model, &j.Status, &j.ProgressPct, &j.DurationSec,
		&j.Transcript, &j.SRTContent, &j.OutputTxtPath, &j.OutputSrtPath, &j.ErrorMsg, &j.CreatedAt, &j.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (s *Store) DeleteASRJob(id string) error {
	_, err := s.db.Exec(`DELETE FROM asr_jobs WHERE id = ?`, id)
	return err
}

// BGMTrack represents a reusable background music track managed in the Template Library.
type BGMTrack struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	FilePath    string  `json:"filePath"`
	DurationSec float64 `json:"durationSec"`
	SizeBytes   int64   `json:"sizeBytes"`
	Tags        string  `json:"tags"`
	CreatedAt   string  `json:"createdAt"`
}

func (s *Store) ListBGMTracks() ([]BGMTrack, error) {
	rows, err := s.db.Query(`SELECT id, name, category, file_path, duration_sec, size_bytes, tags, created_at FROM bgm_tracks ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]BGMTrack, 0)
	for rows.Next() {
		var t BGMTrack
		if err := rows.Scan(&t.ID, &t.Name, &t.Category, &t.FilePath, &t.DurationSec, &t.SizeBytes, &t.Tags, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) GetBGMTrack(id string) (*BGMTrack, error) {
	var t BGMTrack
	err := s.db.QueryRow(`SELECT id, name, category, file_path, duration_sec, size_bytes, tags, created_at FROM bgm_tracks WHERE id = ?`, id).Scan(
		&t.ID, &t.Name, &t.Category, &t.FilePath, &t.DurationSec, &t.SizeBytes, &t.Tags, &t.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *Store) UpsertBGMTrack(t BGMTrack) error {
	if strings.TrimSpace(t.CreatedAt) == "" {
		t.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if strings.TrimSpace(t.Category) == "" {
		t.Category = "通用"
	}
	_, err := s.db.Exec(`INSERT INTO bgm_tracks (id, name, category, file_path, duration_sec, size_bytes, tags, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			category = excluded.category,
			file_path = excluded.file_path,
			duration_sec = excluded.duration_sec,
			size_bytes = excluded.size_bytes,
			tags = excluded.tags`,
		t.ID, t.Name, t.Category, t.FilePath, t.DurationSec, t.SizeBytes, t.Tags, t.CreatedAt,
	)
	return err
}

func (s *Store) DeleteBGMTrack(id string) error {
	_, err := s.db.Exec(`DELETE FROM bgm_tracks WHERE id = ?`, id)
	return err
}

// CoverTemplate stores a user-saved or AI-generated Canvas cover design template.
type CoverTemplate struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	Aspect     string `json:"aspect"`
	ConfigJSON string `json:"configJSON"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
}

func (s *Store) ListCoverTemplates() ([]CoverTemplate, error) {
	rows, err := s.db.Query(`SELECT id, name, category, aspect, config_json, created_at, updated_at FROM cover_templates ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CoverTemplate, 0)
	for rows.Next() {
		var t CoverTemplate
		if err := rows.Scan(&t.ID, &t.Name, &t.Category, &t.Aspect, &t.ConfigJSON, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) UpsertCoverTemplate(t CoverTemplate) error {
	now := time.Now().Format(time.RFC3339)
	if strings.TrimSpace(t.CreatedAt) == "" {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
	if strings.TrimSpace(t.Category) == "" {
		t.Category = "自定义"
	}
	if strings.TrimSpace(t.Aspect) == "" {
		t.Aspect = "16:9"
	}
	_, err := s.db.Exec(`INSERT INTO cover_templates (id, name, category, aspect, config_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			category = excluded.category,
			aspect = excluded.aspect,
			config_json = excluded.config_json,
			updated_at = excluded.updated_at`,
		t.ID, t.Name, t.Category, t.Aspect, t.ConfigJSON, t.CreatedAt, t.UpdatedAt,
	)
	return err
}

func (s *Store) DeleteCoverTemplate(id string) error {
	_, err := s.db.Exec(`DELETE FROM cover_templates WHERE id = ?`, id)
	return err
}
