import type {
  AIGenMessageDTO,
  AIGenTaskRequest,
  AIVideoAssetDTO,
  AIVideoPlanDTO,
  AIVideoProjectStateDTO,
  AIVideoShotDTO,
  ASRJob,
  ASRModelEnvStatus,
  AccountAIReport,
  AccountAnalyticsDTO,
  AccountRecord,
  AccountSnapshot,
  AnimPreset,
  AnimSkill,
  AppSettings,
  AssemblePreview,
  BGMTrack,
  BatchCloneJianyingRequest,
  BatchCloneJianyingResult,
  AutoExportJianyingRequest,
  AutoExportJianyingResult,
  BatchDownloadResult,
  BatchRuleBuildRequest,
  CloudLibrarySnapshot,
  CopySkill,
  CoverCopyResult,
  CoverDesignRequest,
  CoverDesignSpec,
  CoverSkillEnvStatus,
  CoverTemplate,
  CreationHistoryDTO,
  CreatorVideoItem,
  EditRule,
  DouhotStatus,
  DouyinDownloadResult,
  DraftInspection,
  DraftSummary,
  ExportDraftRequest,
  ExportDraftResult,
  ExportVoiceResult,
  ExportedAudioDTO,
  GenerateRequest,
  GenerateViewpointsRequest,
  HotTrendItem,
  JianyingStatusDTO,
  JianyingUpdateResult,
  LLMModel,
  MCPStatusDTO,
  MediaEnv,
  OpsRecommendation,
  QCReport,
  SaveCoverResult,
  MediaModel,
  MediaModelTestResult,
  MediaRefDTO,
  PlatformSpec,
  PostDTO,
  PostPlan,
  PostingSkill,
  PresetItem,
  PublishJobDTO,
  PublisherSetup,
  ScriptPlan,
  SizePreset,
  SkillImportReport,
  SlideCard,
  SpeakerOption,
  TextEdit,
  VideoDTO,
  VideoAnalysisResult,
  VideoTemplate,
  ViewpointItem,
  ViewpointLibrary,
  ViralEvalRequest,
  ViralOptimizeResult,
  ViralScoreReport,
  VoiceOption,
  VoicePreviewResult,
} from './types'

interface WailsApp {
  WindowMinimise: () => void
  WindowToggleMaximise: () => void
  WindowClose: () => void
  ListSupportedPlatforms: () => Promise<PlatformSpec[]>
  OpenOutputsDir: () => void
  GetEffectiveAutoDownloadDir: () => Promise<string>
  OpenAutoDownloadDir: () => void
  OpenPathInExplorer: (path: string) => void
  SelectDirectory: (title: string, defaultDir: string) => Promise<string>
  SelectAudioFile: () => Promise<string>
  SelectImageFile: () => Promise<string>
  SelectVideoFile: () => Promise<string>
  SaveTextFile: (defaultName: string, content: string) => Promise<string>
  SelectMediaFiles: (kind: 'image' | 'video' | 'audio') => Promise<string[]>
  ImportMediaRefs: (paths: string[], kind: 'image' | 'video' | 'audio') => Promise<MediaRefDTO[]>
  SelectExecutable: (title: string) => Promise<string>
  GetSettings: () => Promise<AppSettings>
  SaveSettings: (cfg: AppSettings) => Promise<void>
  GetDataDir: () => Promise<string>
  GetMediaEnv: () => Promise<MediaEnv>
  InstallFFmpeg: () => Promise<MediaEnv>
  ScanLocalMaterials: (dir: string) => Promise<{ localPath: string; isImage: boolean }[]>
  GetPublisherSetup: () => Promise<PublisherSetup>
  GetLLMPresets: () => Promise<PresetItem[]>
  FetchLLMModels: (baseURL: string, apiKey: string) => Promise<string[]>
  ListLLMModels: () => Promise<LLMModel[]>
  SaveLLMModel: (m: LLMModel) => Promise<LLMModel>
  SetDefaultLLMModel: (id: string) => Promise<void>
  DeleteLLMModel: (id: string) => Promise<void>
  GetImageGenPresets: () => Promise<PresetItem[]>
  GetVideoGenPresets: () => Promise<PresetItem[]>
  ListMediaModels: (kind: string) => Promise<MediaModel[]>
  SaveMediaModel: (m: MediaModel) => Promise<MediaModel>
  DeleteMediaModel: (id: string) => Promise<void>
  SetDefaultMediaModel: (id: string) => Promise<void>
  GetMobileSizes: () => Promise<SizePreset[]>
  GetLocalCallbackBaseURL: () => Promise<string>
  PreviewMediaModelPayload: (m: MediaModel, prompt: string, size: string, durationSec: number) => Promise<AssemblePreview>
  TestMediaModel: (m: MediaModel, prompt: string, size: string, durationSec: number) => Promise<MediaModelTestResult>
  ListAIGenMessages: () => Promise<AIGenMessageDTO[]>
  DeleteAIGenMessage: (id: string) => Promise<void>
  ClearAIGenMessages: () => Promise<void>
  StartAIGenTask: (req: AIGenTaskRequest) => Promise<AIGenMessageDTO>
  GetAnimPresets: () => Promise<AnimPreset[]>
  ListPostingSkills: () => Promise<PostingSkill[]>
  ListCopySkills: () => Promise<CopySkill[]>
  SaveCopySkill: (sk: CopySkill) => Promise<CopySkill>
  DeleteCopySkill: (id: string) => Promise<void>
  TestLLM: (baseURL: string, apiKey: string, model: string) => Promise<string>
  TestImageGen: (baseURL: string, apiKey: string, model: string, size: string) => Promise<string>
  GenerateScript: (req: {
    topic: string
    style: string
    mode?: string
    copySkillID?: string
    language: string
    targetDurationSec: number
    customPrompt: string
  }) => Promise<ScriptPlan>
  GetAudioPreviewURL: (absPath: string) => Promise<string>
  PlanAIVideoStoryboard: (req: {
    topic: string
    language: string
    targetDurationSec: number
    clipDurationSec: number
    videoModelID: string
    copySkillID: string
    styleSkillID: string
    audioFusionEnabled: boolean
    customPrompt: string
  }) => Promise<AIVideoPlanDTO>
  GenerateAIVideoAssets: (projectID: string, imageModelID: string, size: string, assets: AIVideoAssetDTO[]) => Promise<AIVideoAssetDTO[]>
  GenerateSingleAIVideoAsset: (projectID: string, imageModelID: string, size: string, asset: AIVideoAssetDTO) => Promise<AIVideoAssetDTO>
  GenerateSingleAIVideoKeyframe: (
    projectID: string,
    imageModelID: string,
    size: string,
    styleBible: string,
    assets: AIVideoAssetDTO[],
    shot: AIVideoShotDTO,
  ) => Promise<AIVideoShotDTO>
  GenerateAIVideoKeyframes: (
    projectID: string,
    imageModelID: string,
    size: string,
    styleBible: string,
    assets: AIVideoAssetDTO[],
    shots: AIVideoShotDTO[],
    force: boolean,
  ) => Promise<AIVideoShotDTO[]>
  MeasureAIVideoShotDurations: (
    projectID: string,
    shots: AIVideoShotDTO[],
    voice: string,
    rate: string,
    minSec: number,
    maxSec: number,
  ) => Promise<AIVideoShotDTO[]>
  SaveAIVideoProject: (proj: AIVideoProjectStateDTO) => Promise<void>
  ListAIVideoProjects: () => Promise<AIVideoProjectStateDTO[]>
  DeleteAIVideoProject: (id: string) => Promise<void>
  SynthesizeAIVideoShotAudio: (projectID: string, shotID: string, text: string, voice: string, rate: string) => Promise<{ path: string; audioURL: string }>
  BatchGenerateAIVideoShots: (req: {
    projectID: string
    videoModelID: string
    size: string
    styleBible: string
    assets: AIVideoAssetDTO[]
    shots: AIVideoShotDTO[]
    forceRegenerate?: boolean
  }) => Promise<string>
  GenerateSingleAIVideoShot: (req: {
    projectID: string
    videoModelID: string
    size: string
    styleBible: string
    assets: AIVideoAssetDTO[]
    shot: AIVideoShotDTO
    prevVideoPath: string
  }) => Promise<AIVideoShotDTO>
  ComposeAIVideoProject: (req: {
    projectID: string
    topic: string
    script: string
    douyinTitle: string
    douyinTags: string[]
    xhsTitle: string
    xhsTags: string[]
    aspect: string
    editEngine?: 'ffmpeg' | 'jianying'
    transition: string
    audioFusionEnabled: boolean
    audioMode: 'tts' | 'file'
    externalAudioPath: string
    autoTrimSilence: boolean
    voice: string
    rate: string
    bgmPath: string
    bgmVolume: number
    subtitleEnabled: boolean
    subtitleSize: number
    subtitleColor: string
    subtitleSafeZone: string
    shots: AIVideoShotDTO[]
  }) => Promise<{ id: string }>
  ListVoices: () => Promise<VoiceOption[]>
  FetchOnlineEdgeVoices: () => Promise<VoiceOption[]>
  PreviewVoice: (text: string, provider: string, voice: string, rate: string) => Promise<VoicePreviewResult>
  ExportVoiceAudio: (req: {
    text: string
    provider: string
    voice: string
    rate: string
    pitch: string
  }) => Promise<ExportVoiceResult>
  ListExportedAudios: () => Promise<ExportedAudioDTO[]>
  DeleteExportedAudio: (filePath: string) => Promise<void>
  GetAnimationPreviewHTML: (style: string, title: string, script: string, aspect: string) => Promise<string>
  GenerateWebAnimationHTML: (
    topic: string,
    visualStyle: string,
    script: string,
    skillID: string,
    aspect: string,
    durationSec: number,
  ) => Promise<string>
  GetAnimSkillsDir: () => Promise<string>
  ListAnimSkills: () => Promise<AnimSkill[]>
  SaveAnimSkill: (sk: AnimSkill) => Promise<AnimSkill>
  DeleteAnimSkill: (id: string) => Promise<void>
  ListTemplates: () => Promise<VideoTemplate[]>
  SaveTemplate: (tpl: VideoTemplate) => Promise<VideoTemplate>
  DeleteTemplate: (id: string) => Promise<void>
  StartBatchTemplateGenerate: (
    templateID: string,
    topics: string[],
    externalAudioPath: string,
    copySkillID?: string,
    safeZoneOverride?: string,
  ) => Promise<string>
  StartBatchTemplateGenerateWithEngine: (
    templateID: string,
    topics: string[],
    externalAudioPath: string,
    copySkillID?: string,
    safeZoneOverride?: string,
    editEngine?: 'ffmpeg' | 'jianying',
  ) => Promise<string>
  ReloginAccount: (accountID: string) => Promise<AccountRecord>
  GeneratePostContent: (req: {
    topic: string
    draft: string
    skillID: string
    platform: string
    slideCount: number
    imageStyle: string
  }) => Promise<PostPlan>
  SaveAndRenderPost: (req: {
    topic: string
    skillID: string
    platform: string
    title: string
    candidates: string[]
    body: string
    tags: string[]
    slides: SlideCard[]
    renderMode: 'local_card' | 'ai_image'
    imageModelID?: string
    imageSize?: string
  }) => Promise<PostDTO>
  ListPosts: () => Promise<PostDTO[]>
  DeletePost: (id: string) => Promise<void>
  StartGenerate: (req: GenerateRequest) => Promise<string>
  CancelGenerate: (taskID: string) => Promise<void>
  ListVideos: () => Promise<VideoDTO[]>
  UpdateVideoCopy: (
    id: string,
    douyinTitle: string,
    douyinTags: string,
    xhsTitle: string,
    xhsBody: string,
    xhsTags: string,
  ) => Promise<void>
  DeleteVideo: (id: string) => Promise<void>
  ListAccounts: () => Promise<AccountRecord[]>
  AddAccountAndLogin: (platform: string, name: string) => Promise<AccountRecord>
  CheckAccountAuth: (accountID: string) => Promise<AccountRecord>
  DeleteAccount: (accountID: string) => Promise<void>
  ListAnalyticsSnapshots: () => Promise<AccountSnapshot[]>
  GetAccountAnalytics: (accountID: string) => Promise<AccountAnalyticsDTO>
  SyncAccountAnalytics: (accountID: string) => Promise<AccountAnalyticsDTO>
  ListHotTrends: (source: string) => Promise<HotTrendItem[]>
  RefreshHotTrends: (source: string, accountID: string, keyword: string) => Promise<HotTrendItem[]>
  GetDouhotStatus: (accountID: string) => Promise<DouhotStatus>
  LoginDouhot: (accountID: string) => Promise<DouhotStatus>
  GetAccountAIReports: (accountID: string) => Promise<AccountAIReport[]>
  RunAccountAIAnalysis: (accountID: string, reportType: 'account' | 'works') => Promise<AccountAIReport>
  ListPublishJobs: () => Promise<PublishJobDTO[]>
  CreatePublishJob: (req: {
    videoID: string
    accountID: string
    mode: string
    title: string
    body: string
    tags: string[]
    scheduledAt: string
  }) => Promise<PublishJobDTO>
  CancelPublishJob: (jobID: string) => Promise<void>
  RunPublishJobNow: (jobID: string) => Promise<void>
  SaveCreationDraft: (id: string, mode: string, title: string, status: string, payloadJSON: string) => Promise<CreationHistoryDTO>
  ListCreationHistory: (statusFilter: string, modeFilter: string) => Promise<CreationHistoryDTO[]>
  DeleteCreationHistory: (id: string) => Promise<void>
  OpenHistoryAssetsDir: (id: string) => Promise<void>
  EvaluateViralScore: (req: ViralEvalRequest, videoPath: string) => Promise<ViralScoreReport>
  AutoOptimizeViralContent: (
    req: ViralEvalRequest & { targetScore: number; maxRounds: number },
    videoPath: string,
  ) => Promise<ViralOptimizeResult>
  AnalyzeReferenceVideo: (req: {
    videoPath: string
    enableRemake: boolean
    remakeTopic: string
    manualTranscript: string
    enableASR: boolean
    asrBaseURL: string
    asrAPIKey: string
    asrModel: string
    maxFrames: number
    transferMode?: 'frames' | 'video'
  }) => Promise<VideoAnalysisResult>
  ListVideoAnalyses: () => Promise<VideoAnalysisResult[]>
  DeleteVideoAnalysis: (id: string) => Promise<void>
  SelectSkillFiles: () => Promise<string[]>
  ImportSkillsFromFiles: (paths: string[], target: 'anim' | 'copy') => Promise<SkillImportReport>
  ImportSkillsFromDir: (dir: string, target: 'anim' | 'copy') => Promise<SkillImportReport>
  DownloadHotTrendVideo: (targetURL: string, titleHint: string, accountID: string) => Promise<DouyinDownloadResult>
  ListViewpointLibraries: () => Promise<ViewpointLibrary[]>
  SaveViewpointLibrary: (lib: ViewpointLibrary) => Promise<ViewpointLibrary>
  DeleteViewpointLibrary: (id: string) => Promise<void>
  ListViewpointItems: (libraryID: string, groupLabel: string, status: string) => Promise<ViewpointItem[]>
  SaveViewpointItem: (it: ViewpointItem) => Promise<ViewpointItem>
  UpdateViewpointItemStatus: (id: string, status: string, linkedVideoID: string) => Promise<void>
  DeleteViewpointItem: (id: string) => Promise<void>
  GenerateViewpointsAI: (req: GenerateViewpointsRequest, libraryID: string) => Promise<ViewpointLibrary>
  ImportViewpointsMarkdown: (md: string, libraryName: string) => Promise<ViewpointLibrary>
  ExportViewpointsMarkdown: (libraryID: string) => Promise<string>
  StartASRJobs: (paths: string[], engine: string, model: string) => Promise<ASRJob[]>
  DetectLocalASREnv: (pythonPath: string, modelDir: string) => Promise<ASRModelEnvStatus>
  InstallLocalASREnv: (pythonPath: string, modelDir: string) => Promise<ASRModelEnvStatus>
  ListASRJobs: () => Promise<ASRJob[]>
  DeleteASRJob: (id: string) => Promise<void>
  ExportASRSubtitle: (id: string, format: 'txt' | 'srt') => Promise<string>
  GetJianyingStatus: () => Promise<JianyingStatusDTO>
  ListJianyingDrafts: (root: string) => Promise<DraftSummary[]>
  InspectJianyingDraft: (draftPath: string) => Promise<DraftInspection>
  UpdateJianyingDraftTexts: (draftPath: string, edits: TextEdit[]) => Promise<JianyingUpdateResult>
  ExportToJianyingDraft: (req: ExportDraftRequest) => Promise<ExportDraftResult>
  ListJianyingSpeakers: () => Promise<SpeakerOption[]>
  PreviewJianyingVoice: (text: string, speaker: string) => Promise<VoicePreviewResult>
  GetMCPStatus: () => Promise<MCPStatusDTO>
  RestartMCPHTTPServerIfNeeded: () => Promise<void>
  ListBGMTracks: () => Promise<BGMTrack[]>
  ImportBGMTracks: () => Promise<BGMTrack[]>
  ImportBGMFile: (srcPath: string, name: string, category: string, tags: string) => Promise<BGMTrack>
  UpdateBGMTrack: (id: string, name: string, category: string, tags: string) => Promise<BGMTrack>
  DeleteBGMTrack: (id: string) => Promise<void>
  OpenBGMDir: () => Promise<void>
  DetectCoverSkillEnv: (configuredDir: string) => Promise<CoverSkillEnvStatus>
  GenerateCoverCopy: (topic: string, script: string, preset: string) => Promise<CoverCopyResult>
  GenerateCoverDesign: (req: CoverDesignRequest) => Promise<CoverDesignSpec>
  ListCoverTemplates: () => Promise<CoverTemplate[]>
  SaveCoverTemplate: (tpl: CoverTemplate) => Promise<CoverTemplate>
  DeleteCoverTemplate: (id: string) => Promise<void>
  SaveCoverPNG: (dataURL: string, fileName: string, targetDir: string) => Promise<SaveCoverResult>
  OpenCoversDir: () => Promise<void>
  BatchCloneJianyingTemplates: (req: BatchCloneJianyingRequest) => Promise<BatchCloneJianyingResult>
  FetchDouyinCreatorVideos: (profileURL: string, accountID: string, maxItems: number) => Promise<CreatorVideoItem[]>
  BatchDownloadDouyinVideos: (items: CreatorVideoItem[], minLikes: number, accountID: string) => Promise<BatchDownloadResult>
  LoadJianyingCloudLibraries: (configuredDir: string) => Promise<CloudLibrarySnapshot>
  ListJianyingEditRules: () => Promise<EditRule[]>
  SaveJianyingEditRule: (rule: EditRule) => Promise<EditRule[]>
  DeleteJianyingEditRule: (id: string) => Promise<EditRule[]>
  BatchBuildJianyingByRule: (req: BatchRuleBuildRequest) => Promise<BatchCloneJianyingResult>
  RunVideoQualityCheck: (videoID: string, threshold: number, runASR: boolean) => Promise<QCReport>
  GetAccountOpsRecommendations: (accountID: string) => Promise<OpsRecommendation>
  DetectJianyingExePath: () => Promise<string>
  AutoExportJianyingDraft: (req: AutoExportJianyingRequest) => Promise<AutoExportJianyingResult>
}

interface WailsRuntime {
  EventsOn: (eventName: string, cb: (...data: unknown[]) => void) => () => void
}

declare global {
  interface Window {
    go?: { main?: { App?: WailsApp } }
    runtime?: WailsRuntime
  }
}

export function app(): WailsApp | undefined {
  return window.go?.main?.App
}

export function onEvent<T>(name: string, cb: (payload: T) => void): () => void {
  if (!window.runtime?.EventsOn) return () => {}
  return window.runtime.EventsOn(name, (data: unknown) => cb(data as T))
}

export function parseTags(raw: string): string[] {
  try {
    const arr = JSON.parse(raw)
    return Array.isArray(arr) ? arr.map(String) : []
  } catch {
    return []
  }
}

export function formatDuration(sec: number): string {
  const s = Math.max(0, Math.round(sec))
  const m = Math.floor(s / 60)
  const r = s % 60
  return `${m}:${r.toString().padStart(2, '0')}`
}
