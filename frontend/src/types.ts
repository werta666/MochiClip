export type NavKey =
  | 'studio'
  | 'history'
  | 'analyzer'
  | 'viewpoints'
  | 'cover'
  | 'asr'
  | 'jianying'
  | 'aigen'
  | 'templates'
  | 'voice'
  | 'library'
  | 'analytics'
  | 'publish'
  | 'settings'
export type SafeZone = 'none' | 'douyin' | 'xiaohongshu'
export type StudioTemplateMode = 'template_run' | 'stock_mix' | 'web_anim' | 'ai_video' | 'post_studio'

export interface AppSettings {
  llmProvider: string
  llmBaseURL: string
  llmAPIKey: string
  llmModel: string
  pexelsAPIKey: string
  pixabayAPIKey: string
  localMaterialDir: string
  autoDownloadDir: string
  ttsProvider: 'edge' | 'openai' | 'local_sapi' | 'custom_http' | 'jianying_sami'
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
  jianyingDraftDir: string
  jianyingDeviceID: string
  jianyingIID: string
  asrEngine: 'api' | 'local_funasr' | string
  asrAPIURL: string
  asrAPIKey: string
  asrModel: string
  asrPythonPath: string
  asrModelDir: string
  asrConcurrency: number
  coverSkillDir?: string
  mcpHTTPEnabled: boolean
  mcpHTTPPort: number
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
  scope?: 'web_anim' | 'ai_video' | 'both'
  family?: string
  category: string
  preview?: string
  description: string
  instructions: string
  filePath: string
  isBuiltin: boolean
}

export interface TemplateConfig {
  templateMode: 'stock_mix' | 'web_anim' | 'static_audio'
  animStyle: string
  animSkillID: string
  aiPageGenerate?: boolean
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
  historyID?: string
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
  editEngine?: 'ffmpeg' | 'jianying'
  materialSource: string
  localMaterialDir: string
  transition: string
  imageModelID?: string
  imageSize?: string
  videoModelID?: string
  videoClipDurationSec?: number
  animStyle: string
  animSkillID?: string
  aiPageGenerate?: boolean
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

export interface AIVideoAssetDTO {
  id: string
  name: string
  kind: 'character' | 'scene' | 'prop'
  prompt: string
  needed: boolean
  imagePath: string
  imageURL: string
  status: 'idle' | 'running' | 'success' | 'failed'
  errorMsg: string
}

export interface AIVideoShotDTO {
  id: string
  index: number
  narration: string
  keyframePrompt: string
  keyframePath: string
  keyframeURL: string
  keyframeStatus: 'idle' | 'running' | 'success' | 'failed'
  keyframeError: string
  videoPrompt: string
  durationSec: number
  spokenDurationSec: number
  refAssetIDs: string[]
  audioPrompt: string
  audioRefPath: string
  audioRefURL: string
  continuityFromPrev: boolean
  continuityReason: string
  enabled: boolean
  videoPath: string
  videoURL: string
  thumbPath: string
  thumbURL: string
  status: 'idle' | 'waiting_prev' | 'running' | 'success' | 'failed'
  progressNote: string
  errorMsg: string
}

export interface AIVideoPlanDTO {
  projectID: string
  styleBible: string
  script: string
  douyinTitle: string
  douyinTags: string[]
  xhsTitle: string
  xhsTags: string[]
  assets: AIVideoAssetDTO[]
  shots: AIVideoShotDTO[]
}

export interface AIVideoProgressEvent {
  taskID: string
  projectID: string
  kind: 'asset' | 'keyframe' | 'shot' | 'compose' | 'batch_done'
  itemID: string
  status: 'waiting_prev' | 'running' | 'success' | 'failed' | 'cancelled'
  note: string
  mediaPath: string
  mediaURL: string
  thumbPath: string
  thumbURL: string
  error: string
  percent: number
}

export interface AIVideoProjectStateDTO {
  projectID: string
  topic: string
  customPrompt: string
  copySkillID: string
  styleSkillID: string
  targetDuration: string
  clipDuration: string
  aspect: string
  mediaSize: string
  imageModelID: string
  videoModelID: string
  audioFusionEnabled: boolean
  audioMode: 'tts' | 'file'
  externalAudioPath: string
  voice: string
  rateNum: number
  bgmPath: string
  bgmVolume: number
  autoTrimSilence: boolean
  subtitleEnabled: boolean
  subtitleSize: number
  subtitleColor: string
  safeZone: SafeZone
  transition: string
  styleBible: string
  script: string
  douyinTitle: string
  douyinTags: string[]
  xhsTitle: string
  xhsTags: string[]
  assets: AIVideoAssetDTO[]
  shots: AIVideoShotDTO[]
  updatedAt: string
}

export interface CreationHistoryDTO {
  id: string
  mode: StudioTemplateMode | 'video_analyze' | 'asr'
  title: string
  status: 'draft' | 'running' | 'completed' | 'failed'
  progressPct: number
  progressNote: string
  payloadJSON: string
  outputVideoID: string
  outputPath: string
  thumbPath: string
  createdAt: string
  updatedAt: string
  thumbURL: string
  outputURL: string
  assetsReady: boolean
  assetsSummary: string
}

export interface ViralShotInput {
  index: number
  narration: string
  visualPrompt: string
  durationSec: number
}

export interface ViralVideoMetrics {
  durationSec: number
  shotCount: number
  avgShotSec: number
  meanVolumeDB: number
  silenceRatio: number
}

export interface ViralEvalRequest {
  mode: string
  topic: string
  title: string
  tags: string[]
  script: string
  targetDurationSec: number
  styleName?: string
  shots: ViralShotInput[]
}

export interface ViralDimension {
  key: string
  name: string
  score: number
  weight: number
  comment: string
}

export interface RetentionPoint {
  sec: number
  retention: number
  phase: string
  risk: 'ok' | 'warn' | 'danger' | string
  note: string
}

export interface ViralPacingMetrics {
  totalChars: number
  durationSec: number
  charsPerSec: number
  hook3sChars: number
  shotCount: number
  avgShotSec: number
  meanVolumeDB: number
  silenceRatio: number
  hasVideoInspect: boolean
  usedVideoTransfer?: boolean
}

export interface ViralScoreReport {
  overallScore: number
  predictedTier: string
  predictedCompletionRate?: number
  predicted5sBounceRate?: number
  retentionModel?: string
  retentionCurve?: RetentionPoint[]
  summary: string
  dimensions: ViralDimension[]
  metrics: ViralPacingMetrics
  fatalFlaws: string[]
  actionableFixes: string[]
}

export interface BGMTrack {
  id: string
  name: string
  category: string
  filePath: string
  durationSec: number
  sizeBytes: number
  tags: string
  createdAt: string
}

export interface CoverSkillEnvStatus {
  found: boolean
  baseDir: string
  royCoverPy: string
  templateHTML: string
  shotCJS: string
  builtInReady: boolean
  requiresImage: boolean
  summary: string
  missing: string[]
}

export interface CoverCopyResult {
  title: string
  subtitle: string
  enTagline: string
  tag: string
  brand: string
}

export interface SaveCoverResult {
  filePath: string
  fileName: string
  url: string
}

export type CoverPresetID =
  | 'h_16x9_safe'
  | 'h_16x9_cinema'
  | 'h_16x9_vs_split'
  | 'h_16x9_tech_grid'
  | 'v_3x4_red'
  | 'v_3x4_magazine'
  | 'v_3x4_yellow_bold'
  | 'v_minimal_card'

export type CoverMotifID = 'none' | 'grid' | 'glow' | 'stripes' | 'frame' | 'diagonal' | 'filmbars' | 'dots'

export interface CoverDesignSpec {
  preset: CoverPresetID | string
  bg1: string
  bg2: string
  bg3: string
  accentColor: string
  titleColor: string
  strokeColor: string
  subColor: string
  motif: CoverMotifID | string
  titleAlign: 'left' | 'center' | string
  titleScale: number
  strokeWidth: number
  watermarkText: string
  designNote?: string
  title: string
  subtitle: string
  enTagline: string
  tag: string
  brand: string
}

export interface CoverTemplate {
  id: string
  name: string
  category: string
  aspect: string
  configJSON: string
  createdAt: string
  updatedAt: string
}

export interface BatchCloneJianyingRequest {
  templateDir: string
  rootDir?: string
  namePrefix: string
  scripts: string[]
  voice?: string
  rate?: string
  gapMs: number
  bgmPath?: string
  bgmVolume?: number
  enableTTS: boolean
  overwrite: boolean
}

export interface BatchCloneJianyingResult {
  created: ExportDraftResult[]
  errors: string[]
}

export interface CreatorVideoItem {
  awemeID: string
  title: string
  shareURL: string
  coverURL: string
  playURL: string
  likeCount: number
  commentCount: number
  shareCount: number
  durationSec: number
  publishedAt: number
  authorName: string
}

export interface BatchDownloadResult {
  downloaded: DouyinDownloadResult[]
  skipped: number
  errors: string[]
}

export interface CloudAssetItem {
  kind: 'music' | 'sfx' | 'text_style' | string
  id: string
  title: string
  durationSec: number
  categories: string
  url: string
}

export interface CloudLibrarySnapshot {
  sourceDir: string
  found: boolean
  music: CloudAssetItem[]
  sfx: CloudAssetItem[]
  textStyles: CloudAssetItem[]
}

export interface EditRule {
  id: string
  name: string
  description: string
  width: number
  height: number
  fps: number
  tailPadSec: number
  gapMs: number
  minClipSec: number
  maxClipSec: number
  voiceRate: string
  bgmPath: string
  bgmVolume: number
  cloudMusicID: string
  cloudTextStyleID: string
  subtitleFontSize: number
  subtitleColor: string
  borderColor: string
  borderWidth: number
  subtitlePosY: number
  maxCharsPerLine: number
  titleEnabled: boolean
  titleFontSize: number
  titleColor: string
  titlePosY: number
  disclaimerEnabled: boolean
  disclaimerText: string
  disclaimerFontSize: number
  disclaimerPosY: number
  isBuiltin: boolean
}

export interface BatchRuleBuildRequest {
  rule: EditRule
  rootDir?: string
  namePrefix: string
  titles?: string[]
  scripts: string[]
  mediaPaths: string[]
  voice?: string
  bgmPath?: string
  enableTTS: boolean
  overwrite: boolean
}

export interface QCReport {
  videoID: string
  videoPath: string
  expectedChars: number
  actualChars: number
  durationSec: number
  expectedDurSec: number
  durationDeltaSec: number
  width: number
  height: number
  hasAudio: boolean
  similarity: number
  threshold: number
  asrTranscript: string
  status: 'PASS' | 'FAIL' | 'WARN' | string
  reasons: string[]
}

export interface OpsWorkInput {
  workID: string
  title: string
  playCount: number
  likeCount: number
  finishRate: number
  bounceRate2s: number
  publishedAt: string
  shareURL: string
}

export interface AutoExportJianyingRequest {
  draftName: string
  draftPath?: string
  outputDir?: string
  outputName?: string
  jianyingExe?: string
  timeoutSec?: number
  returnHome?: boolean
  dryRun?: boolean
}

export interface AutoExportJianyingResult {
  draftName: string
  outputPath: string
  exportDir?: string
  durationSec: number
  fileSize: number
  elapsedSec: number
  dryRun?: boolean
  steps: string[]
}

export interface OpsRecommendation {
  medianPlays: number
  top3Pin: OpsWorkInput[]
  lowPerform: OpsWorkInput[]
  remakeHook: OpsWorkInput[]
}

export interface CoverDesignRequest {
  topic: string
  script: string
  videoStyle: string
  colorHint: string
  aspect: '16:9' | '3:4'
  skillName: string
  skillRules: string
  keepCopy: boolean
}

export interface ViralOptimizeRound {
  round: number
  score: number
  delta: number
  report: ViralScoreReport
  changesSummary: string
  title: string
  tags: string[]
  script: string
  shots: ViralShotInput[]
}

export interface ViralOptimizeResult {
  initialScore: number
  finalScore: number
  targetScore: number
  reachedTarget: boolean
  rounds: ViralOptimizeRound[]
  bestTitle: string
  bestTags: string[]
  bestScript: string
  bestShots: ViralShotInput[]
}

export interface PhysicalTelemetry {
  durationSec: number
  width: number
  height: number
  fps: number
  aspect: string
  hasAudio: boolean
  shotCount: number
  avgShotSec: number
  first3sCuts: number
  cutTimestamps: number[]
  meanVolumeDB: number
  silenceRatio: number
  pacingLabel: string
}

export interface KeyframeItem {
  index: number
  timeSec: number
  imagePath: string
  imageURL: string
}

export interface BreakdownShot {
  index: number
  startSec: number
  endSec: number
  durationSec: number
  beatRole: string
  visualDesc: string
  narration: string
  onScreenText: string
  cameraMotion: string
  audioCue: string
}

export interface VideoBreakdownReport {
  title: string
  transcript: string
  hook3sAnalysis: string
  narrativeFormula: string
  contentHighlights: string[]
  visualStyleTraits: string[]
  editingPacingTraits: string[]
  bgmMood: string
  viralReasons: string[]
  emotionCurve: string
  shots: BreakdownShot[]
}

export interface CloneSourceDNA {
  hookFormula: string
  narrativeStructure: string
  avgShotSec: number
  pacingStyle: string
  visualStyle: string
  bgmMood: string
  recommendedMode: string
  recommendedSkillID: string
}

export interface CloneAsset {
  id: string
  name: string
  kind: 'character' | 'scene' | 'prop'
  prompt: string
}

export interface CloneShot {
  index: number
  startSec: number
  endSec: number
  durationSec: number
  beatRole: string
  narration: string
  onScreenText: string
  cameraMotion: string
  keyframePrompt: string
  videoPrompt: string
  visualKeywords: string[]
  continuityFromPrev: boolean
  audioCue: string
}

export interface VideoCloneBlueprint {
  schemaVersion: string
  sourceDNA: CloneSourceDNA
  remake: {
    topic: string
    aspect: string
    targetDurationSec: number
    douyinTitle: string
    douyinTags: string[]
    xhsTitle: string
    xhsTags: string[]
    fullScript: string
    styleBible: string
    assets: CloneAsset[]
    shots: CloneShot[]
  }
}

export interface VideoAnalysisResult {
  id: string
  sourcePath: string
  fileName: string
  createdAt: string
  telemetry: PhysicalTelemetry
  keyframes: KeyframeItem[]
  transcriptSource: string
  visionMode?: 'base64_video' | 'base64_frames' | 'text_fallback' | 'no_frames'
  framesSentCount?: number
  base64TotalKB?: number
  breakdown: VideoBreakdownReport
  remakeEnabled: boolean
  remakeTopic: string
  cloneBlueprint?: VideoCloneBlueprint
  cloneJSON: string
  warnings: string[]
}

export interface AppToast {
  id: string
  kind: 'success' | 'error' | 'info'
  title: string
  message: string
  actionLabel?: string
  onAction?: () => void
  secondaryLabel?: string
  onSecondaryAction?: () => void
}

export interface SkillImportError {
  file: string
  reason: string
}

export interface SkillImportReport {
  total: number
  imported: number
  skipped: number
  errors: SkillImportError[]
  importedIDs: string[]
}

export interface DouyinDownloadResult {
  filePath: string
  fileName: string
  sourceURL: string
  resolvedURL: string
  sizeBytes: number
  awemeID: string
}

export interface ViewpointLibrary {
  id: string
  name: string
  positioning: string
  boundaries: string
  itemFormat: string
  description: string
  itemCount: number
  usedCount: number
  createdAt: string
  updatedAt: string
}

export interface ViewpointItem {
  id: string
  libraryID: string
  groupLabel: string
  sortOrder: number
  title: string
  content: string
  hook: string
  trivia: string
  status: 'pending' | 'used'
  linkedVideoID: string
  createdAt: string
  updatedAt: string
}

export interface GenerateViewpointsRequest {
  topic: string
  positioning: string
  boundaries: string
  itemFormat: string
  groupLabels: string[]
  countPerGroup: number
  extraPrompt: string
}

export interface ASRJob {
  id: string
  sourcePath: string
  fileName: string
  engine: string
  model: string
  status: 'queued' | 'running' | 'completed' | 'failed'
  progressPct: number
  durationSec: number
  transcript: string
  srtContent: string
  outputTxtPath: string
  outputSrtPath: string
  errorMsg: string
  createdAt: string
  updatedAt: string
}

export interface ASRProgressEvent {
  jobID: string
  status: 'queued' | 'running' | 'completed' | 'failed'
  percent: number
  fileName: string
  transcript: string
  error: string
}

export interface ASRModelEnvStatus {
  pythonPath: string
  pythonVersion: string
  pythonOK: boolean
  pythonVersionWarn: string
  funasrInstalled: boolean
  modelscopeInstalled: boolean
  torchInstalled: boolean
  fbankBackendOK?: boolean
  modelDir: string
  modelDirASCII: boolean
  senseVoiceFound: boolean
  senseVoicePath: string
  vadFound: boolean
  vadPath: string
  ready: boolean
  summary: string
}

export interface ASRInstallEvent {
  percent: number
  message: string
  done: boolean
  error: string
}

export interface JianyingStatusDTO {
  draftsRoot: string
  draftsRootExists: boolean
  deviceID: string
  iid: string
  configFound: boolean
  configSource: string
  speakerCount: number
}

export interface JianyingUpdateResult {
  updatedCount: number
  backupPath: string
}

export interface DraftSummary {
  name: string
  path: string
  contentPath: string
  modifiedAt: string
  isEncrypted: boolean
  trackCount: number
  segmentCount: number
  durationSec: number
}

export interface TrackSummary {
  id: string
  name: string
  type: string
  segmentCount: number
}

export interface DraftTextItem {
  index: number
  materialID: string
  text: string
  type: string
}

export interface DraftInspection {
  name: string
  path: string
  contentPath: string
  metaPath: string
  isEncrypted: boolean
  decrypted: boolean
  warning?: string
  trackCount: number
  segmentCount: number
  durationSec: number
  tracks: TrackSummary[]
  materialCounts: Record<string, number>
  texts: DraftTextItem[]
  content?: unknown
  meta?: unknown
}

export interface TextEdit {
  materialID: string
  index: number
  text: string
}

export interface DraftMediaClip {
  path: string
  isImage: boolean
  durationSec: number
  startSec: number
  width: number
  height: number
}

export interface DraftAudioTrack {
  path: string
  durationSec: number
  startSec: number
  volume: number
  name: string
}

export interface DraftSubtitleLine {
  text: string
  startSec: number
  endSec: number
}

export interface DraftParagraph {
  text: string
  audioPath: string
  durationSec: number
}

export interface ExportDraftRequest {
  rootDir: string
  draftName: string
  width: number
  height: number
  fps: number
  overwrite: boolean
  gapMs: number
  videoClips: DraftMediaClip[]
  voiceAudio?: DraftAudioTrack | null
  bgmAudio?: DraftAudioTrack | null
  paragraphs?: DraftParagraph[]
  subtitles?: DraftSubtitleLine[]
  ffprobePath?: string
}

export interface ExportDraftResult {
  draftName: string
  draftPath: string
  infoPath: string
  contentPath: string
  metaPath: string
  durationSec: number
  trackCount: number
  segmentCount: number
  subtitleCount: number
}

export interface SpeakerOption {
  id: string
  name: string
  language: string
  gender: string
  style: string
}

export interface MCPStatusDTO {
  exePath: string
  httpEnabled: boolean
  httpPort: number
  httpURL: string
  httpRunning: boolean
  toolCount: number
  stdioConfigJSON: string
  httpConfigJSON: string
}
