package mcpserver

import "encoding/json"

// Tool describes an MCP tool definition exposed via tools/list.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

func schema(raw string) json.RawMessage {
	return json.RawMessage(raw)
}

// ToolDefinitions returns the complete MochiClip MCP tool catalog.
func ToolDefinitions() []Tool {
	return []Tool{
		{
			Name:        "mochi_get_status",
			Description: "Get MochiClip runtime status, environment readiness (FFmpeg/Jianying/ASR/MCP), and basic counts.",
			InputSchema: schema(`{"type":"object","properties":{}}`),
		},
		{
			Name:        "mochi_list_skills",
			Description: "List animation and post-processing skills available in MochiClip.",
			InputSchema: schema(`{"type":"object","properties":{"category":{"type":"string","description":"Optional filter: animation, post, or all"}}}`),
		},
		{
			Name:        "mochi_save_skill",
			Description: "Create or update a MochiClip skill definition.",
			InputSchema: schema(`{"type":"object","properties":{"id":{"type":"string"},"name":{"type":"string"},"category":{"type":"string"},"content":{"type":"string"}},"required":["name","content"]}`),
		},
		{
			Name:        "mochi_list_templates",
			Description: "List built-in and saved video generation templates.",
			InputSchema: schema(`{"type":"object","properties":{}}`),
		},
		{
			Name:        "mochi_generate_script",
			Description: "Generate a structured short-video narration script and scene breakdown from a topic.",
			InputSchema: schema(`{"type":"object","properties":{"topic":{"type":"string"},"style":{"type":"string"},"durationSec":{"type":"integer"},"platform":{"type":"string"},"skillID":{"type":"string"}},"required":["topic"]}`),
		},
		{
			Name:        "mochi_start_video_render",
			Description: "Start a video render job from script/scenes or template parameters.",
			InputSchema: schema(`{"type":"object","properties":{"title":{"type":"string"},"script":{"type":"string"},"mode":{"type":"string"},"templateID":{"type":"string"},"voice":{"type":"string"},"ttsProvider":{"type":"string"},"width":{"type":"integer"},"height":{"type":"integer"}},"required":["title"]}`),
		},
		{
			Name:        "mochi_list_history",
			Description: "List recent script and generation history records.",
			InputSchema: schema(`{"type":"object","properties":{"limit":{"type":"integer"}}}`),
		},
		{
			Name:        "mochi_list_videos",
			Description: "List rendered video projects and output paths.",
			InputSchema: schema(`{"type":"object","properties":{"limit":{"type":"integer"}}}`),
		},
		{
			Name:        "mochi_evaluate_viral_score",
			Description: "Evaluate a short-video script or title for viral hook, retention, and CTA score.",
			InputSchema: schema(`{"type":"object","properties":{"title":{"type":"string"},"script":{"type":"string"},"platform":{"type":"string"}},"required":["script"]}`),
		},
		{
			Name:        "mochi_auto_optimize_viral",
			Description: "Automatically rewrite and optimize a short-video script for higher viral score.",
			InputSchema: schema(`{"type":"object","properties":{"title":{"type":"string"},"script":{"type":"string"},"platform":{"type":"string"},"targetScore":{"type":"integer"}},"required":["script"]}`),
		},
		{
			Name:        "mochi_analyze_video",
			Description: "Analyze a local video file (metadata, pacing, scenes, or AI breakdown).",
			InputSchema: schema(`{"type":"object","properties":{"videoPath":{"type":"string"},"prompt":{"type":"string"}},"required":["videoPath"]}`),
		},
		{
			Name:        "mochi_list_viewpoint_libraries",
			Description: "List saved categorized viral viewpoint libraries and item counts.",
			InputSchema: schema(`{"type":"object","properties":{}}`),
		},
		{
			Name:        "mochi_generate_viewpoints",
			Description: "Generate categorized viral viewpoints (A/B/C groups) and save them into a viewpoint library.",
			InputSchema: schema(`{"type":"object","properties":{"libraryID":{"type":"string"},"libraryName":{"type":"string"},"positioning":{"type":"string"},"boundaries":{"type":"string"},"count":{"type":"integer"}},"required":["positioning"]}`),
		},
		{
			Name:        "mochi_list_asr_jobs",
			Description: "List speech-to-text (ASR) transcription jobs and their status/outputs.",
			InputSchema: schema(`{"type":"object","properties":{"limit":{"type":"integer"}}}`),
		},
		{
			Name:        "mochi_start_asr_job",
			Description: "Queue an ASR transcription job for a local audio or video file.",
			InputSchema: schema(`{"type":"object","properties":{"sourcePath":{"type":"string"},"engine":{"type":"string"},"model":{"type":"string"}},"required":["sourcePath"]}`),
		},
		{
			Name:        "mochi_list_jianying_drafts",
			Description: "List Jianying Pro draft folders with track count, segment count, encryption flag, and duration.",
			InputSchema: schema(`{"type":"object","properties":{"rootDir":{"type":"string"}}}`),
		},
		{
			Name:        "mochi_inspect_jianying_draft",
			Description: "Inspect a Jianying Pro draft folder (auto-decrypts supported 6.x formats and lists tracks/materials/texts).",
			InputSchema: schema(`{"type":"object","properties":{"draftPath":{"type":"string"}},"required":["draftPath"]}`),
		},
		{
			Name:        "mochi_export_jianying_draft",
			Description: "Export a multi-track Jianying Pro draft (video/images, voice/BGM, white+black-border subtitles with 180ms paragraph gap).",
			InputSchema: schema(`{"type":"object","properties":{"draftName":{"type":"string"},"rootDir":{"type":"string"},"width":{"type":"integer"},"height":{"type":"integer"},"gapMs":{"type":"integer"},"overwrite":{"type":"boolean"},"videoClips":{"type":"array"},"voiceAudio":{"type":"object"},"bgmAudio":{"type":"object"},"paragraphs":{"type":"array"},"subtitles":{"type":"array"}},"required":["draftName"]}`),
		},
		{
			Name:        "mochi_list_hot_trends",
			Description: "Fetch current hot trends / viral topics for supported platforms (e.g. Douyin).",
			InputSchema: schema(`{"type":"object","properties":{"platform":{"type":"string"},"limit":{"type":"integer"}}}`),
		},
		{
			Name:        "mochi_download_hot_video",
			Description: "Download a hot trend / Douyin video by URL or share link to the local download folder.",
			InputSchema: schema(`{"type":"object","properties":{"url":{"type":"string"},"accountID":{"type":"string"},"title":{"type":"string"}},"required":["url"]}`),
		},
		{
			Name:        "mochi_list_accounts",
			Description: "List connected social media publishing accounts.",
			InputSchema: schema(`{"type":"object","properties":{}}`),
		},
		{
			Name:        "mochi_create_publish_job",
			Description: "Create a scheduled or immediate publishing job for a rendered video.",
			InputSchema: schema(`{"type":"object","properties":{"videoID":{"type":"string"},"accountID":{"type":"string"},"title":{"type":"string"},"description":{"type":"string"},"tags":{"type":"array","items":{"type":"string"}},"scheduledAt":{"type":"string"}},"required":["videoID","accountID","title"]}`),
		},
	}
}
