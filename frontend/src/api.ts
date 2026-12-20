import type {
  AIGenMessageDTO,
  AIGenTaskRequest,
  AccountAIReport,
  AccountAnalyticsDTO,
  AccountRecord,
  AccountSnapshot,
  AnimPreset,
  AnimSkill,
  AppSettings,
  AssemblePreview,
  CopySkill,
  DouhotStatus,
  ExportVoiceResult,
  ExportedAudioDTO,
  GenerateRequest,
  HotTrendItem,
  LLMModel,
  MediaEnv,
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
  SlideCard,
  VideoDTO,
  VideoTemplate,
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
    copySkillID?: string
    language: string
    targetDurationSec: number
    customPrompt: string
  }) => Promise<ScriptPlan>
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
