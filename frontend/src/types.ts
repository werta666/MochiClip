export type NavKey = 'studio' | 'aigen' | 'templates' | 'voice' | 'library' | 'analytics' | 'publish' | 'settings'
export type SafeZone = 'none' | 'douyin' | 'xiaohongshu'
export type StudioTemplateMode = 'template_run' | 'stock_mix' | 'web_anim' | 'static_audio' | 'post_studio'

export interface AppSettings {
  llmProvider: string
  llmBaseURL: string
  llmAPIKey: string
  llmModel: string
  pexelsAPIKey: string
  pixabayAPIKey: string
  localMaterialDir: string
  autoDownloadDir: string
  ttsProvider: 'edge' | 'openai' | 'local_sapi' | 'custom_http'
  ttsVoice: string
  ttsRate: string
  ttsPitch: string
  edgeChromiumVersion: string
  openaiTTSURL: string
  openaiTTSKey: string
  openaiTTSModel: string
  openaiTTSVoice: string
  customTTSURL: string
  customTTSHeadersJSON: string
  imageGenProvider: string
  imageGenBaseURL: string
  imageGenAPIKey: string
  imageGenModel: string
  imageGenSize: string
  videoGenProvider: string
  videoGenBaseURL: string
  videoGenAPIKey: string
  videoGenModel: string
  videoGenEnabled: boolean
  ffmpegPath: string
  ffprobePath: string
  hwAccel: string
  defaultFont: string
  defaultAspect: string
  browserPath: string
  publishHeadless: boolean
  autoClickPublish: boolean
  minDelaySec: number
  maxDelaySec: number
  dailyLimitPerAccount: number
  proxyURL: string
  theme: 'light' | 'dark' | 'system'
}

export interface MediaEnv {
  ffmpegFound: boolean
  ffmpegPath: string
  ffprobeFound: boolean
  ffprobePath: string
  availableEncoders: string[]
  recommendedEncoder: string
  versionLine: string
}

export interface PublisherSetup {
  ready: boolean
  backend: string
  browserPath: string
  message: string
}

export interface PlatformSpec {
  id: string
  name: string
  group: 'short_video' | 'content' | 'global'
  supportsVideo: boolean
  supportsImages: boolean
  loginURL: string
  checkURL: string
  uploadURL: string
  imageUploadURL: string
}

export interface PresetItem {
  id: string
  name: string
  baseURL: string
  model: string
  size?: string
}

export interface SizePreset {
  value: string
  label: string
  aspectRatio: string
  width: number
  height: number
  category: 'portrait' | 'square' | 'landscape'
}

export interface LLMModel {
  id: string
  name: string
  provider: string
  baseURL: string
  apiKey: string
  model: string
  enabled: boolean
  isDefault: boolean
  createdAt: string
  updatedAt: string
}

export interface MediaModel {
  id: string
  name: string
  kind: 'image' | 'video'
  vendor: string
  enabled: boolean
  isDefault: boolean
  execMode: 'sync' | 'async_poll' | 'async_callback'
  submitURL: string
  submitMethod: string
  apiKey: string
  headersJSON: string
  statusURLTemplate: string
  statusMethod: string
  statusBodyTemplate: string
  pollIntervalSec: number
  pollTimeoutSec: number
  callbackURL: string
  defaultSize: string
  defaultDurationSec: number
  minDurationSec: number
  maxDurationSec: number
  requestTemplateJSON: string
  responseMappingJSON: string
  useLLMAgent: boolean
  agentLLMModelID: string
  createdAt: string
  updatedAt: string
}

export interface MediaRefInput {
  kind: 'image' | 'video' | 'audio'
  name: string
  path: string
}

export interface MediaRefDTO extends MediaRefInput {
  sizeBytes: number
  previewURL: string
}

export interface AIGenMessageDTO {
  id: string
  mode: 'image' | 'video'
  modelID: string
  modelName: string
  prompt: string
  size: string
  durationSec: number
  firstLastMode: boolean
  inputRefsJSON: string
  status: 'running' | 'succeeded' | 'failed'
  outputPath: string
  outputURL: string
  taskID: string
  assembledJSON: string
  usedAgent: boolean
  elapsedMs: number
  errorMsg: string
  createdAt: string
}

export interface AIGenTaskRequest {
  mode: 'image' | 'video'
  modelID: string
  copySkillID?: string
  prompt: string
  size: string
  durationSec: number
  firstLastMode: boolean
  images: MediaRefInput[]
  videos: MediaRefInput[]
  audios: MediaRefInput[]
  firstFrame?: MediaRefInput | null
  lastFrame?: MediaRefInput | null
}

export interface AssemblePreview {
  assembledJSON: string
  usedAgent: boolean
  note: string
}

export interface MediaModelTestResult {
  ok: boolean
  mediaURL: string
  filePath: string
  taskID: string
  assembledJSON: string
  usedAgent: boolean
  elapsedMs: number
  message: string
}

export interface AnimPreset {
  id: string
  name: string
  category?: string
  skillID?: string
  description: string
}

export interface AnimSkill {
  id: string
  name: string
  source: string
  category: string
  description: string
  instructions: string
  filePath: string
  isBuiltin: boolean
}

export interface TemplateConfig {
  templateMode: 'stock_mix' | 'web_anim' | 'static_audio'
  animStyle: string
  animSkillID: string
  customHTML: string
  staticStyle: string
  transition: string
  aspect: string
  voice: string
  rate: string
  autoTrimSilence: boolean
  bgmVolume: number
  subtitleEnabled: boolean
  subtitleSize: number
  subtitleColor: string
  subtitleSafeZone: SafeZone
  scriptStyle: string
  targetDuration: number
}

export interface VideoTemplate {
  id: string
  name: string
  category: string
  description: string
  accentColor: string
  isBuiltin: boolean
  config: TemplateConfig
  createdAt: string
  updatedAt: string
}

export interface PostingSkill {
  id: string
  name: string
  sourceRef: string
  platform: string
  description: string
}

export interface CopySkill {
  id: string
  name: string
  category: string
  description: string
  systemRule: string
  isBuiltin: boolean
  createdAt: string
  updatedAt: string
}

export interface SlideCard {
  role: string
  headline: string
  bullets: string[]
  image_prompt_en: string
  image_prompt_zh: string
}

export interface PostPlan {
  title_candidates: string[]
  polished_title: string
  body: string
  tags: string[]
  compliance_notes: string[]
  slides: SlideCard[]
}

export interface PostDTO {
  id: string
  topic: string
  skillID: string
  platform: string
  title: string
  titleCandidates: string
  body: string
  tagsJSON: string
  slidesJSON: string
  imagePathsJSON: string
  createdAt: string
  imageURLs: string[]
}

export interface ScenePlan {
  text: string
  visual_keywords: string[]
  duration_hint_sec: number
}

export interface ScriptPlan {
  script: string
  scenes: ScenePlan[]
  douyin_title: string
  douyin_tags: string[]
  xhs_title: string
  xhs_body: string
  xhs_tags: string[]
}

export interface VoiceOption {
  id: string
  name: string
  language: string
  gender: string
  style: string
  provider: string
}

export interface ExportedAudioDTO {
  name: string
  filePath: string
  audioURL: string
  sizeBytes: number
  durationSec: number
  createdAt: string
}

export interface ExportVoiceResult extends ExportedAudioDTO {
  providerUsed: string
  fallbackNote: string
}

export interface VoicePreviewResult {
  audioURL: string
  providerUsed: string
  fallbackNote: string
}

export interface ProgressEvent {
  taskID: string
  stage: string
  percent: number
  message: string
  status: 'running' | 'success' | 'failed' | 'cancelled'
  videoID: string
  error: string
}

export interface VideoDTO {
  id: string
  topic: string
  script: string
  scenesJSON: string
  douyinTitle: string
  douyinTags: string
  xhsTitle: string
  xhsBody: string
  xhsTags: string
  videoPath: string
  thumbPath: string
  subtitlePath: string
  durationSec: number
  width: number
  height: number
  aspect: string
  status: string
  errorMsg: string
  createdAt: string
  videoURL: string
  thumbURL: string
}

export interface AccountRecord {
  id: string
  platform: string
  name: string
  cookiePath: string
  status: 'online' | 'expired' | 'pending' | 'unknown'
  lastCheckedAt: string
  createdAt: string
}

export interface AccountSnapshot {
  accountID: string
  platform: string
  nickname: string
  uniqueID: string
  avatarURL: string
  signature: string
  followerCount: number
  followingCount: number
  totalLiked: number
  workCount: number
  recentPlayCount: number
  recentLikeCount: number
  recentCommentCount: number
  recentShareCount: number
  recentFansDelta: number
  profileVisits: number
  fetchedAt: string
}

export interface AccountWork {
  accountID: string
  workID: string
  title: string
  coverURL: string
  shareURL: string
  publishedAt: string
  durationSec: number
  statusText: string
  playCount: number
  likeCount: number
  commentCount: number
  shareCount: number
  collectCount: number
  finishRate: number
  finishRate5s: number
  bounceRate2s: number
  avgPlaySec: number
  avgViewProportion: number
  fanViewProportion: number
  coverShow: number
  homepageVisits: number
}

export interface AccountAIReport {
  accountID: string
  reportType: 'account' | 'works'
  modelName: string
  contentJSON: string
  createdAt: string
}

export interface AccountDiagnosisReport {
  score: number
  stage: string
  positioning: string
  strengths: string[]
  weaknesses: string[]
  action_plan_7d: string[]
  topic_ideas: { title: string; hook: string; angle: string }[]
  posting_rhythm: string
}

export interface WorksReviewReport {
  overall_summary: string
  hook_diagnosis: string
  retention_diagnosis: string
  work_items: {
    title: string
    verdict: string
    pros: string
    issue: string
    rewrite_hook: string
    next_step: string
  }[]
  reusable_template: string
}

export interface HotTrendItem {
  source: 'douyin_hot' | 'douyin_treasure'
  rankIdx: number
  title: string
  hotValue: number
  label: string
  boardName: string
  timeText: string
  coverURL: string
  authorName: string
  likeCount: number
  targetURL: string
  fetchedAt: string
}

export interface DouhotStatus {
  loggedIn: boolean
  nickname: string
  updatedAt: string
}

export interface AccountAnalyticsDTO {
  account: AccountRecord
  snapshot: AccountSnapshot | null
  works: AccountWork[]
  supported: boolean
  warnings: string[]
}

export interface PublishJobDTO {
  id: string
  videoID: string
  accountID: string
  platform: string
  mode: string
  title: string
  body: string
  tagsJSON: string
  coverPath: string
  scheduledAt: string
  status: 'pending' | 'scheduled' | 'running' | 'success' | 'failed' | 'cancelled'
  logText: string
  screenshotPath: string
  errorMsg: string
  createdAt: string
  updatedAt: string
  screenshotURL: string
}

export interface GenerateRequest {
  taskID?: string
  templateMode: 'stock_mix' | 'web_anim' | 'static_audio'
  topic: string
  style: string
  copySkillID?: string
  language: string
  targetDuration: number
  script: string
  scenes: ScenePlan[]
  douyinTitle: string
  douyinTags: string[]
  xhsTitle: string
  xhsBody: string
  xhsTags: string[]
  audioMode: 'tts' | 'file'
  externalAudioPath: string
  autoTrimSilence: boolean
  voice: string
  rate: string
  bgmPath: string
  bgmVolume: number
  aspect: string
  materialSource: string
  localMaterialDir: string
  transition: string
  imageModelID?: string
  imageSize?: string
  videoModelID?: string
  videoClipDurationSec?: number
  animStyle: string
  animSkillID?: string
  customHTML: string
  animFPS: number
  staticStyle: string
  staticImagePath: string
  subtitleEnabled: boolean
  subtitleFont: string
  subtitleSize: number
  subtitleColor: string
  subtitleSafeZone: SafeZone
}
