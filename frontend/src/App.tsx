import { useCallback, useEffect, useState } from 'react'
import {
  AlertCircle,
  AudioLines,
  BarChart3,
  Bot,
  CheckCircle2,
  Film,
  History as HistoryIcon,
  Image as ImageIcon,
  Info,
  LayoutTemplate,
  Lightbulb,
  Mic,
  ScanSearch,
  Scissors,
  Send,
  Settings as SettingsIcon,
  Sparkles,
  X,
} from 'lucide-react'
import { app, onEvent } from './api'
import { TitleBar } from './components/TitleBar'
import { AIGenChat } from './pages/AIGenChat'
import { Analytics } from './pages/Analytics'
import { ASRStudio } from './pages/ASRStudio'
import { CoverStudio } from './pages/CoverStudio'
import { History } from './pages/History'
import { JianyingStudio } from './pages/JianyingStudio'
import { Library } from './pages/Library'
import { Publish } from './pages/Publish'
import { Settings } from './pages/Settings'
import { Studio } from './pages/Studio'
import { Templates } from './pages/Templates'
import { VideoAnalyzer } from './pages/VideoAnalyzer'
import { Viewpoints } from './pages/Viewpoints'
import { VoiceStudio } from './pages/VoiceStudio'
import type {
  AIVideoProgressEvent,
  AppSettings,
  AppToast,
  ASRProgressEvent,
  CreationHistoryDTO,
  MediaEnv,
  NavKey,
  ProgressEvent,
  VideoCloneBlueprint,
} from './types'

const DEFAULT_SETTINGS: AppSettings = {
  llmProvider: 'deepseek',
  llmBaseURL: 'https://api.deepseek.com/v1',
  llmAPIKey: '',
  llmModel: 'deepseek-chat',
  pexelsAPIKey: '',
  pixabayAPIKey: '',
  localMaterialDir: '',
  autoDownloadDir: '',
  ttsProvider: 'edge',
  ttsVoice: 'zh-CN-XiaoxiaoNeural',
  ttsRate: '+0%',
  ttsPitch: '+0Hz',
  edgeChromiumVersion: '143.0.3650.75',
  openaiTTSURL: 'https://api.openai.com/v1',
  openaiTTSKey: '',
  openaiTTSModel: 'tts-1',
  openaiTTSVoice: 'alloy',
  customTTSURL: '',
  customTTSHeadersJSON: '',
  imageGenProvider: 'siliconflow',
  imageGenBaseURL: 'https://api.siliconflow.cn/v1',
  imageGenAPIKey: '',
  imageGenModel: 'black-forest-labs/FLUX.1-schnell',
  imageGenSize: '768x1024',
  videoGenProvider: 'siliconflow',
  videoGenBaseURL: 'https://api.siliconflow.cn/v1',
  videoGenAPIKey: '',
  videoGenModel: 'Wan-AI/Wan2.1-T2V-14B',
  videoGenEnabled: false,
  ffmpegPath: '',
  ffprobePath: '',
  hwAccel: 'auto',
  defaultFont: 'Microsoft YaHei',
  defaultAspect: '9:16',
  browserPath: '',
  publishHeadless: false,
  autoClickPublish: true,
  minDelaySec: 45,
  maxDelaySec: 180,
  dailyLimitPerAccount: 5,
  proxyURL: '',
  jianyingDraftDir: '',
  jianyingDeviceID: '',
  jianyingIID: '',
  asrEngine: 'api',
  asrAPIURL: 'https://api.siliconflow.cn/v1',
  asrAPIKey: '',
  asrModel: 'FunAudioLLM/SenseVoiceSmall',
  asrPythonPath: '',
  asrModelDir: 'C:\\_asr_models',
  asrConcurrency: 2,
  mcpHTTPEnabled: false,
  mcpHTTPPort: 18765,
  theme: 'light',
}

const NAV_GROUPS: { title: string; items: { key: NavKey; label: string; icon: typeof Sparkles }[] }[] = [
  {
    title: '创作',
    items: [
      { key: 'studio', label: '创作台', icon: Sparkles },
      { key: 'history', label: '历史进度', icon: HistoryIcon },
      { key: 'viewpoints', label: '观点库', icon: Lightbulb },
      { key: 'cover', label: '封面制作', icon: ImageIcon },
      { key: 'analyzer', label: '爆款解析', icon: ScanSearch },
      { key: 'asr', label: '语音识别', icon: AudioLines },
      { key: 'jianying', label: '剪映联动', icon: Scissors },
      { key: 'aigen', label: 'AI 生成', icon: Bot },
      { key: 'templates', label: '模板库', icon: LayoutTemplate },
      { key: 'voice', label: '配音工坊', icon: Mic },
    ],
  },
  {
    title: '资产与分发',
    items: [
      { key: 'library', label: '成片库', icon: Film },
      { key: 'analytics', label: '数据分析', icon: BarChart3 },
      { key: 'publish', label: '发布中心', icon: Send },
    ],
  },
  {
    title: '系统',
    items: [{ key: 'settings', label: '设置', icon: SettingsIcon }],
  },
]

const SECTION_LABELS: Record<NavKey, string> = {
  studio: '创作台',
  history: '历史进度',
  viewpoints: '观点库',
  cover: '封面制作',
  analyzer: '爆款解析',
  asr: '语音识别',
  jianying: '剪映联动',
  aigen: 'AI 生成',
  templates: '模板库',
  voice: '配音工坊',
  library: '成片库',
  analytics: '数据分析',
  publish: '发布中心',
  settings: '设置',
}

export default function App() {
  const [nav, setNav] = useState<NavKey>('studio')
  const [settings, setSettings] = useState<AppSettings>(DEFAULT_SETTINGS)
  const [mediaEnv, setMediaEnv] = useState<MediaEnv | null>(null)
  const [isDark, setIsDark] = useState(false)
  const [libraryTick, setLibraryTick] = useState(0)
  const [publishTick, setPublishTick] = useState(0)
  const [historyTick, setHistoryTick] = useState(0)
  const [pendingAudioPath, setPendingAudioPath] = useState('')
  const [pendingTemplateID, setPendingTemplateID] = useState('')
  const [pendingTopic, setPendingTopic] = useState('')
  const [pendingScript, setPendingScript] = useState('')
  const [pendingASRVideoPath, setPendingASRVideoPath] = useState('')
  const [pendingASRJobID, setPendingASRJobID] = useState('')
  const [pendingAnalysisID, setPendingAnalysisID] = useState('')
  const [pendingHistoryRestore, setPendingHistoryRestore] = useState<CreationHistoryDTO | null>(null)
  const [pendingCloneImport, setPendingCloneImport] = useState<{ target: 'ai_video' | 'studio'; blueprint: VideoCloneBlueprint } | null>(null)
  const [toasts, setToasts] = useState<AppToast[]>([])
  const [hasRunningTask, setHasRunningTask] = useState(false)

  const dismissToast = useCallback((id: string) => {
    setToasts((prev) => prev.filter((t) => t.id !== id))
  }, [])

  const pushToast = useCallback((t: Omit<AppToast, 'id'>) => {
    const id = `toast-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`
    setToasts((prev) => [{ ...t, id }, ...prev].slice(0, 4))
    if (t.kind !== 'error') {
      window.setTimeout(() => {
        setToasts((prev) => prev.filter((x) => x.id !== id))
      }, 10000)
    }
  }, [])

  async function refreshEnv() {
    const env = await app()?.GetMediaEnv().catch(() => null)
    if (env) setMediaEnv(env)
  }

  useEffect(() => {
    app()
      ?.GetSettings()
      .then((cfg) => {
        if (cfg) {
          setSettings({ ...DEFAULT_SETTINGS, ...cfg })
          setIsDark(cfg.theme === 'dark')
        }
      })
      .catch(() => {})
    refreshEnv()
  }, [])

  useEffect(() => {
    document.documentElement.classList.toggle('dark', isDark)
  }, [isDark])

  // Global completion notifications (stay visible even when user switches tabs)
  useEffect(() => {
    const offPipeline = onEvent<ProgressEvent>('pipeline:progress', (evt) => {
      if (evt.status === 'running') {
        setHasRunningTask(true)
        return
      }
      setHasRunningTask(false)
      setHistoryTick((n) => n + 1)
      if (evt.status === 'success') {
        const isDraft = (evt.message || '').includes('剪映草稿')
        setLibraryTick((n) => n + 1)
        pushToast({
          kind: 'success',
          title: isDraft ? '剪映草稿已生成' : '视频生成完毕',
          message: evt.message || '成片已自动归档到成片库，可随时预览或发布。',
          actionLabel: isDraft ? '去剪映联动' : '查看成片',
          onAction: () => setNav(isDraft ? 'jianying' : 'library'),
          secondaryLabel: '打开目录',
          onSecondaryAction: () => app()?.OpenOutputsDir(),
        })
      } else if (evt.status === 'failed') {
        pushToast({
          kind: 'error',
          title: '视频生成失败',
          message: evt.error || evt.message || '请检查 FFmpeg 或模型配置后重试',
        })
      }
    })

    const offAIVideo = onEvent<AIVideoProgressEvent>('aivideo:progress', (evt) => {
      if (evt.kind === 'compose') {
        if (evt.status === 'success') {
          const isDraft = (evt.note || '').includes('剪映草稿')
          setLibraryTick((n) => n + 1)
          setHistoryTick((n) => n + 1)
          pushToast({
            kind: 'success',
            title: isDraft ? '剪映草稿已生成' : 'AI 视频成片已导出',
            message: evt.note || '已保存到成片库',
            actionLabel: isDraft ? '去剪映联动' : '查看成片',
            onAction: () => setNav(isDraft ? 'jianying' : 'library'),
            secondaryLabel: '打开目录',
            onSecondaryAction: () => app()?.OpenOutputsDir(),
          })
        } else if (evt.status === 'failed') {
          pushToast({
            kind: 'error',
            title: 'AI 视频拼接失败',
            message: evt.error || evt.note || '请重试',
          })
        }
      } else if (evt.kind === 'batch_done') {
        setHistoryTick((n) => n + 1)
        pushToast({
          kind: evt.status === 'failed' ? 'error' : 'success',
          title: 'AI 视频批量分镜已完成',
          message: evt.note || '可在创作台预览各分镜并一键拼接导出',
          actionLabel: '前往创作台',
          onAction: () => setNav('studio'),
        })
      }
    })

    const offASR = onEvent<ASRProgressEvent>('asr:progress', (evt) => {
      if (evt.status === 'completed') {
        pushToast({
          kind: 'success',
          title: '语音识别已完成',
          message: evt.fileName ? `${evt.fileName} 已完成转写，可查看全文或导出 SRT。` : '识别任务已完成',
          actionLabel: '查看文案',
          onAction: () => setNav('asr'),
        })
      } else if (evt.status === 'failed') {
        pushToast({
          kind: 'error',
          title: '语音识别失败',
          message: evt.error || evt.fileName || '请检查 ASR 引擎配置后重试',
        })
      }
    })

    return () => {
      offPipeline()
      offAIVideo()
      offASR()
    }
  }, [pushToast])

  async function handleToggleTheme() {
    const next = !isDark
    setIsDark(next)
    const updated: AppSettings = { ...settings, theme: next ? 'dark' : 'light' }
    setSettings(updated)
    await app()?.SaveSettings(updated).catch(() => {})
  }

  return (
    <div className="flex h-screen flex-col overflow-hidden bg-[var(--bg-canvas)] text-[var(--ink-primary)]">
      <TitleBar sectionLabel={SECTION_LABELS[nav]} isDark={isDark} onToggleTheme={handleToggleTheme} />

      {/* Global Flat Toast Stack (Zero blur / Zero heavy shadow for 4K 240Hz smoothness) */}
      {toasts.length > 0 && (
        <div className="fixed right-5 top-14 z-[120] flex w-[340px] max-w-[calc(100vw-2.5rem)] flex-col gap-2">
          {toasts.map((t) => {
            const Icon = t.kind === 'success' ? CheckCircle2 : t.kind === 'error' ? AlertCircle : Info
            const borderCls =
              t.kind === 'success'
                ? 'border-[var(--status-green)]/50'
                : t.kind === 'error'
                  ? 'border-red-500/50'
                  : 'border-[var(--accent)]/40'
            const iconCls =
              t.kind === 'success'
                ? 'text-[var(--status-green)]'
                : t.kind === 'error'
                  ? 'text-red-500'
                  : 'text-[var(--accent)]'
            return (
              <div
                key={t.id}
                className={`flex flex-col gap-1.5 rounded-xl border ${borderCls} bg-[var(--bg-card)] px-3.5 py-3 text-[12px]`}
              >
                <div className="flex items-start gap-2">
                  <Icon className={`mt-0.5 h-4 w-4 shrink-0 ${iconCls}`} strokeWidth={2} />
                  <div className="min-w-0 flex-1">
                    <div className="font-semibold text-[var(--ink-primary)]">{t.title}</div>
                    <div className="mt-0.5 break-words text-[11.5px] leading-relaxed text-[var(--ink-secondary)]">
                      {t.message}
                    </div>
                  </div>
                  <button
                    type="button"
                    onClick={() => dismissToast(t.id)}
                    className="rounded p-0.5 text-[var(--ink-tertiary)] hover:text-[var(--ink-primary)]"
                    title="关闭提示"
                  >
                    <X className="h-3.5 w-3.5" />
                  </button>
                </div>
                {(t.actionLabel || t.secondaryLabel) && (
                  <div className="flex items-center justify-end gap-2 pt-1">
                    {t.secondaryLabel && (
                      <button
                        type="button"
                        onClick={() => {
                          t.onSecondaryAction?.()
                          dismissToast(t.id)
                        }}
                        className="apple-btn-secondary px-2.5 py-1 text-[11px]"
                      >
                        {t.secondaryLabel}
                      </button>
                    )}
                    {t.actionLabel && (
                      <button
                        type="button"
                        onClick={() => {
                          t.onAction?.()
                          dismissToast(t.id)
                        }}
                        className="apple-btn-primary px-2.5 py-1 text-[11px]"
                      >
                        {t.actionLabel}
                      </button>
                    )}
                  </div>
                )}
              </div>
            )
          })}
        </div>
      )}

      <div className="flex min-h-0 flex-1">
        <aside className="glass-sidebar flex w-[196px] shrink-0 flex-col border-r border-[var(--border-hairline)] px-3 py-4">
          <nav className="flex flex-1 flex-col gap-5 overflow-y-auto">
            {NAV_GROUPS.map((group) => (
              <div key={group.title} className="flex flex-col gap-1">
                <div className="mb-1 px-2.5 text-[10.5px] font-semibold tracking-wider text-[var(--ink-tertiary)] uppercase">
                  {group.title}
                </div>
                {group.items.map((item) => {
                  const Icon = item.icon
                  const active = nav === item.key
                  return (
                    <button
                      key={item.key}
                      type="button"
                      onClick={() => setNav(item.key)}
                      className={`relative flex items-center gap-2.5 rounded-lg px-2.5 py-2 text-[13px] font-medium transition-colors ${
                        active
                          ? 'border border-[var(--border-hairline)] bg-[var(--bg-active)] text-[var(--ink-primary)]'
                          : 'border border-transparent text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)] hover:text-[var(--ink-primary)]'
                      }`}
                    >
                      {active && (
                        <span className="absolute left-0 top-1/2 h-4 w-[3px] -translate-y-1/2 rounded-r-full bg-[var(--accent)]" />
                      )}
                      <Icon
                        className={`h-4 w-4 ${active ? 'text-[var(--accent)]' : ''}`}
                        strokeWidth={active ? 2 : 1.65}
                      />
                      <span className="flex-1 text-left">{item.label}</span>
                      {item.key === 'history' && hasRunningTask && (
                        <span className="h-2 w-2 rounded-full bg-[var(--accent)]" title="有正在执行的任务" />
                      )}
                    </button>
                  )
                })}
              </div>
            ))}
          </nav>

          <button
            type="button"
            onClick={() => setNav('settings')}
            className="mt-3 flex items-center gap-2.5 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card)] px-3 py-2 text-left transition-colors hover:border-[var(--border-strong)]"
          >
            <span
              className={`h-2 w-2 shrink-0 rounded-full ${
                mediaEnv?.ffmpegFound ? 'bg-[var(--status-green)]' : 'bg-[var(--status-amber)]'
              }`}
            />
            <div className="min-w-0">
              <div className="truncate text-[11.5px] font-semibold text-[var(--ink-primary)]">
                {mediaEnv?.ffmpegFound ? '引擎就绪' : '待配置 FFmpeg'}
              </div>
              <div className="truncate text-[10px] text-[var(--ink-tertiary)]">
                {mediaEnv?.ffmpegFound ? mediaEnv.recommendedEncoder : '点击前往配置'}
              </div>
            </div>
          </button>
        </aside>

        <main className="min-w-0 flex-1 overflow-hidden">
          {nav === 'studio' && (
            <Studio
              settings={settings}
              mediaEnv={mediaEnv}
              injectedAudioPath={pendingAudioPath}
              onConsumeInjectedAudio={() => setPendingAudioPath('')}
              injectedTemplateID={pendingTemplateID}
              onConsumeInjectedTemplate={() => setPendingTemplateID('')}
              injectedTopic={pendingTopic}
              onConsumeInjectedTopic={() => setPendingTopic('')}
              injectedScript={pendingScript}
              onConsumeInjectedScript={() => setPendingScript('')}
              injectedHistory={pendingHistoryRestore}
              onConsumeInjectedHistory={() => setPendingHistoryRestore(null)}
              injectedClone={pendingCloneImport}
              onConsumeInjectedClone={() => setPendingCloneImport(null)}
              onGoTemplates={() => setNav('templates')}
              onGoSettings={() => setNav('settings')}
              onGoLibrary={() => setNav('library')}
              onNotify={pushToast}
              onVideoCreated={() => {
                setLibraryTick((n) => n + 1)
                setHistoryTick((n) => n + 1)
              }}
              onPostCreated={() => {
                setLibraryTick((n) => n + 1)
                setHistoryTick((n) => n + 1)
              }}
            />
          )}
          {nav === 'history' && (
            <History
              refreshToken={historyTick}
              onRestoreToStudio={(item) => {
                setPendingHistoryRestore(item)
                setNav('studio')
              }}
              onOpenAnalysis={(analysisID) => {
                setPendingAnalysisID(analysisID)
                setNav('analyzer')
              }}
              onOpenASRJob={(jobID) => {
                setPendingASRJobID(jobID)
                setNav('asr')
              }}
              onNotify={pushToast}
            />
          )}
          {nav === 'viewpoints' && (
            <Viewpoints
              onUseViewpoint={(topic, script) => {
                setPendingTopic(topic)
                setPendingScript(script)
                setNav('studio')
              }}
              onNotify={pushToast}
            />
          )}
          {nav === 'cover' && <CoverStudio onNotify={pushToast} />}
          {nav === 'asr' && (
            <ASRStudio
              settings={settings}
              injectedVideoPath={pendingASRVideoPath}
              onConsumeInjectedVideo={() => setPendingASRVideoPath('')}
              injectedASRJobID={pendingASRJobID}
              onConsumeInjectedASRJob={() => setPendingASRJobID('')}
              onGoHistory={() => setNav('history')}
              onSendTranscriptToStudio={(topic, transcript) => {
                setPendingTopic(topic)
                setPendingScript(transcript)
                setNav('studio')
              }}
              onNotify={pushToast}
            />
          )}
          {nav === 'jianying' && (
            <JianyingStudio defaultDraftDir={settings.jianyingDraftDir} onNotify={pushToast} />
          )}
          {nav === 'analyzer' && (
            <VideoAnalyzer
              injectedAnalysisID={pendingAnalysisID}
              onConsumeInjectedAnalysis={() => setPendingAnalysisID('')}
              onGoHistory={() => setNav('history')}
              onCloneToAIVideo={(bp) => {
                setPendingCloneImport({ target: 'ai_video', blueprint: bp })
                setNav('studio')
              }}
              onCloneToStudio={(bp) => {
                setPendingCloneImport({ target: 'studio', blueprint: bp })
                setNav('studio')
              }}
              onNotify={pushToast}
            />
          )}
          {nav === 'aigen' && <AIGenChat onGoSettings={() => setNav('settings')} />}
          {nav === 'templates' && (
            <Templates
              onUseTemplate={(tid) => {
                setPendingTemplateID(tid)
                setNav('studio')
              }}
            />
          )}
          {nav === 'voice' && (
            <VoiceStudio
              onSendAudioToStudio={(fp) => {
                setPendingAudioPath(fp)
                setNav('studio')
              }}
            />
          )}
          {nav === 'library' && (
            <Library
              refreshToken={libraryTick}
              onJobCreated={() => {
                setPublishTick((n) => n + 1)
                setNav('publish')
              }}
            />
          )}
          {nav === 'analytics' && (
            <Analytics
              onGoPublish={() => setNav('publish')}
              onUseTopic={(topic) => {
                setPendingTopic(topic)
                setNav('studio')
              }}
              onSendVideoToASR={(filePath) => {
                setPendingASRVideoPath(filePath)
                setNav('asr')
              }}
            />
          )}
          {nav === 'publish' && <Publish refreshToken={publishTick} onGoSettings={() => setNav('settings')} />}
          {nav === 'settings' && (
            <Settings
              settings={settings}
              mediaEnv={mediaEnv}
              onSaved={(cfg) => {
                setSettings(cfg)
                setIsDark(cfg.theme === 'dark')
                refreshEnv()
              }}
            />
          )}
        </main>
      </div>
    </div>
  )
}
