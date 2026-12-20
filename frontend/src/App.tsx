import { useEffect, useState } from 'react'
import { BarChart3, Bot, Film, LayoutTemplate, Mic, Send, Settings as SettingsIcon, Sparkles } from 'lucide-react'
import { app } from './api'
import { TitleBar } from './components/TitleBar'
import { AIGenChat } from './pages/AIGenChat'
import { Analytics } from './pages/Analytics'
import { Library } from './pages/Library'
import { Publish } from './pages/Publish'
import { Settings } from './pages/Settings'
import { Studio } from './pages/Studio'
import { Templates } from './pages/Templates'
import { VoiceStudio } from './pages/VoiceStudio'
import type { AppSettings, MediaEnv, NavKey } from './types'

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
  theme: 'light',
}

const NAV_GROUPS: { title: string; items: { key: NavKey; label: string; icon: typeof Sparkles }[] }[] = [
  {
    title: '创作',
    items: [
      { key: 'studio', label: '创作台', icon: Sparkles },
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
    items: [{ key: 'settings', label: '偏好设置', icon: SettingsIcon }],
  },
]

const SECTION_LABELS: Record<NavKey, string> = {
  studio: '创作台',
  aigen: 'AI 生成',
  templates: '模板库',
  voice: '配音工坊',
  library: '成片库',
  analytics: '数据分析',
  publish: '发布中心',
  settings: '偏好设置',
}

export default function App() {
  const [nav, setNav] = useState<NavKey>('studio')
  const [settings, setSettings] = useState<AppSettings>(DEFAULT_SETTINGS)
  const [mediaEnv, setMediaEnv] = useState<MediaEnv | null>(null)
  const [isDark, setIsDark] = useState(false)
  const [libraryTick, setLibraryTick] = useState(0)
  const [publishTick, setPublishTick] = useState(0)
  const [pendingAudioPath, setPendingAudioPath] = useState('')
  const [pendingTemplateID, setPendingTemplateID] = useState('')
  const [pendingTopic, setPendingTopic] = useState('')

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

      <div className="flex min-h-0 flex-1">
        {/* Clean Modern Navigation Rail (NO duplicate brand header!) */}
        <aside className="glass-sidebar flex w-[196px] shrink-0 flex-col border-r border-[var(--border-hairline)] px-3 py-4">
          <nav className="flex flex-1 flex-col gap-5">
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
                          ? 'bg-[var(--bg-active)] text-[var(--ink-primary)] border border-[var(--border-hairline)]'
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
                      <span>{item.label}</span>
                    </button>
                  )
                })}
              </div>
            ))}
          </nav>

          {/* Engine readiness footer chip */}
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

        {/* Main Workspace */}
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
              onGoTemplates={() => setNav('templates')}
              onGoSettings={() => setNav('settings')}
              onVideoCreated={() => setLibraryTick((n) => n + 1)}
              onPostCreated={() => setLibraryTick((n) => n + 1)}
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
