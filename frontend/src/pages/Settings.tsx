import { useEffect, useRef, useState } from 'react'
import {
  AudioLines,
  Bot,
  Check,
  CheckCircle2,
  Copy,
  Cpu,
  Download,
  FolderOpen,
  HardDriveDownload,
  Loader2,
  Moon,
  Play,
  Plug,
  RotateCcw,
  Save,
  Scissors,
  ShieldCheck,
  Sun,
  Volume2,
} from 'lucide-react'
import { app, onEvent } from '../api'
import { AppleSelect } from '../components/AppleSelect'
import { LLMModelsPanel } from '../components/LLMModelsPanel'
import { MediaModelsPanel } from '../components/MediaModelsPanel'
import type { AppSettings, ASRInstallEvent, ASRModelEnvStatus, CoverSkillEnvStatus, LLMModel, MCPStatusDTO, MediaEnv } from '../types'

interface SettingsProps {
  settings: AppSettings
  mediaEnv: MediaEnv | null
  onSaved: (cfg: AppSettings) => void
}

type SettingsTab = 'ai' | 'voice' | 'render' | 'publish'

const TABS: { id: SettingsTab; label: string; icon: typeof Bot }[] = [
  { id: 'ai', label: 'AI 模型', icon: Bot },
  { id: 'voice', label: '语音与素材', icon: Volume2 },
  { id: 'render', label: '渲染与下载', icon: HardDriveDownload },
  { id: 'publish', label: '发布与外观', icon: ShieldCheck },
]

export function Settings({ settings, mediaEnv, onSaved }: SettingsProps) {
  const [activeTab, setActiveTab] = useState<SettingsTab>('ai')
  const [form, setForm] = useState<AppSettings>(settings)
  const [llmModels, setLlmModels] = useState<LLMModel[]>([])
  const [effectiveAutoDir, setEffectiveAutoDir] = useState('')

  const [testingTTS, setTestingTTS] = useState(false)
  const [ttsMsg, setTtsMsg] = useState('')
  const [localMatCount, setLocalMatCount] = useState<number | null>(null)

  const [downloadingFF, setDownloadingFF] = useState(false)
  const [ffProg, setFfProg] = useState<{ percent: number; message: string } | null>(null)
  const [savedMsg, setSavedMsg] = useState('')
  const [mcpStatus, setMcpStatus] = useState<MCPStatusDTO | null>(null)
  const [copiedMCP, setCopiedMCP] = useState<'stdio' | 'http' | ''>('')
  const [asrEnv, setAsrEnv] = useState<ASRModelEnvStatus | null>(null)
  const [checkingASR, setCheckingASR] = useState(false)
  const [installingASR, setInstallingASR] = useState(false)
  const [asrInstallProg, setAsrInstallProg] = useState<{ percent: number; message: string; error?: string } | null>(null)
  const [coverEnv, setCoverEnv] = useState<CoverSkillEnvStatus | null>(null)
  const [checkingCover, setCheckingCover] = useState(false)
  const audioRef = useRef<HTMLAudioElement | null>(null)

  useEffect(() => {
    setForm(settings)
  }, [settings])

  useEffect(() => {
    app()?.ListLLMModels().then((ls) => ls && setLlmModels(ls)).catch(() => {})
    app()?.GetEffectiveAutoDownloadDir().then((d) => d && setEffectiveAutoDir(d)).catch(() => {})
    app()?.GetMCPStatus().then((st) => st && setMcpStatus(st)).catch(() => {})
    app()?.DetectLocalASREnv(settings.asrPythonPath || '', settings.asrModelDir || '').then((st) => st && setAsrEnv(st)).catch(() => {})
    app()?.DetectCoverSkillEnv(settings.coverSkillDir || '').then((st) => st && setCoverEnv(st)).catch(() => {})
  }, [])

  useEffect(() => {
    return onEvent<ASRInstallEvent>('asr:install', (evt) => {
      setAsrInstallProg({ percent: evt.percent, message: evt.message, error: evt.error || undefined })
      if (evt.done) {
        setInstallingASR(false)
      }
    })
  }, [])

  useEffect(() => {
    if (!form.localMaterialDir) {
      setLocalMatCount(null)
      return
    }
    app()?.ScanLocalMaterials(form.localMaterialDir).then((l) => setLocalMatCount(l ? l.length : 0)).catch(() => setLocalMatCount(null))
  }, [form.localMaterialDir])

  useEffect(() => {
    return onEvent<{ percent: number; message: string }>('ffmpeg:download', (evt) => {
      setFfProg(evt)
    })
  }, [])

  function update<K extends keyof AppSettings>(key: K, val: AppSettings[K]) {
    setForm((prev) => ({ ...prev, [key]: val }))
    setSavedMsg('')
  }

  async function handleTestTTS() {
    setTestingTTS(true)
    setTtsMsg('')
    try {
      await app()?.SaveSettings(form)
      const res = await app()?.PreviewVoice('你好，这是 MochiClip 语音合成接口测试。', form.ttsProvider, form.ttsVoice, form.ttsRate)
      if (res?.audioURL && audioRef.current) {
        audioRef.current.src = res.audioURL
        await audioRef.current.play()
      }
      setTtsMsg(res?.fallbackNote || `试听成功（引擎：${res?.providerUsed}）`)
    } catch (e) {
      setTtsMsg('测试失败：' + String(e))
    } finally {
      setTestingTTS(false)
    }
  }

  async function handleCheckASR() {
    setCheckingASR(true)
    try {
      const st = await app()?.DetectLocalASREnv(form.asrPythonPath || '', form.asrModelDir || '')
      if (st) setAsrEnv(st)
    } finally {
      setCheckingASR(false)
    }
  }

  async function handleInstallASR() {
    setInstallingASR(true)
    setAsrInstallProg({ percent: 4, message: '正在探测本地环境与国内源…' })
    try {
      await app()?.SaveSettings(form)
      onSaved(form)
      const st = await app()?.InstallLocalASREnv(form.asrPythonPath || '', form.asrModelDir || '')
      if (st) setAsrEnv(st)
    } catch (e) {
      setAsrInstallProg({ percent: 0, message: '', error: String(e) })
    } finally {
      setInstallingASR(false)
    }
  }

  async function handleInstallFFmpeg() {
    setDownloadingFF(true)
    setFfProg({ percent: 2, message: '准备下载便携版 FFmpeg…' })
    try {
      const env = await app()?.InstallFFmpeg()
      if (env && env.ffmpegFound) {
        const next = { ...form, ffmpegPath: env.ffmpegPath, ffprobePath: env.ffprobePath }
        setForm(next)
        onSaved(next)
        setFfProg({ percent: 100, message: `已安装并检测到编码器：${env.recommendedEncoder}` })
      }
    } catch (e) {
      setFfProg({ percent: 0, message: '下载失败：' + String(e) })
    } finally {
      setDownloadingFF(false)
    }
  }

  async function handleSave() {
    await app()?.SaveSettings(form)
    onSaved(form)
    const [dir, mcp] = await Promise.all([
      app()?.GetEffectiveAutoDownloadDir().catch(() => ''),
      app()?.GetMCPStatus().catch(() => null),
    ])
    if (dir) setEffectiveAutoDir(dir)
    if (mcp) setMcpStatus(mcp)
    setSavedMsg('设置已保存')
    setTimeout(() => setSavedMsg(''), 2000)
  }

  async function handleCopySnippet(kind: 'stdio' | 'http', text: string) {
    if (!text) return
    await navigator.clipboard.writeText(text).catch(() => {})
    setCopiedMCP(kind)
    setTimeout(() => setCopiedMCP(''), 1800)
  }

  async function handleSelectTheme(theme: AppSettings['theme']) {
    const next = { ...form, theme }
    setForm(next)
    await app()?.SaveSettings(next).catch(() => {})
    onSaved(next)
  }

  return (
    <div className="flex h-full flex-col overflow-hidden">
      <audio ref={audioRef} className="hidden" />

      {/* Top crisp header + horizontal category tabs (always full-width, zero blur) */}
      <div className="shrink-0 border-b border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-7 pt-5">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div>
            <h1 className="text-[21px] font-semibold tracking-tight">设置</h1>
            <p className="mt-0.5 text-[12.5px] text-[var(--ink-secondary)]">
              分类管理大模型、生图视频、语音素材、下载目录与发布环境
            </p>
          </div>
          <div className="flex items-center gap-3 pb-0.5">
            {savedMsg && (
              <span className="flex items-center gap-1 text-[12px] text-[var(--status-green)]">
                <CheckCircle2 className="h-3.5 w-3.5" />
                {savedMsg}
              </span>
            )}
            <button type="button" onClick={handleSave} className="apple-btn-primary flex items-center gap-1.5 px-4 py-2 text-[13px]">
              <Save className="h-3.5 w-3.5" />
              保存全部设置
            </button>
          </div>
        </div>

        <nav className="mt-4 flex flex-wrap items-center gap-1">
          {TABS.map((t) => {
            const Icon = t.icon
            const active = activeTab === t.id
            return (
              <button
                key={t.id}
                type="button"
                onClick={() => setActiveTab(t.id)}
                className={`relative flex items-center gap-2 rounded-t-lg px-4 py-2.5 text-[13px] font-medium transition-colors ${
                  active
                    ? 'text-[var(--ink-primary)]'
                    : 'text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)] hover:text-[var(--ink-primary)]'
                }`}
              >
                <Icon className={`h-4 w-4 ${active ? 'text-[var(--accent)]' : ''}`} strokeWidth={active ? 2 : 1.7} />
                <span>{t.label}</span>
                {active && (
                  <span className="absolute inset-x-2 bottom-0 h-[2px] rounded-t-full bg-[var(--accent)]" />
                )}
              </button>
            )
          })}
        </nav>
      </div>

      {/* Full-width scrollable body; only active tab mounts for crisp WebView2 perf */}
      <div className="flex-1 overflow-y-auto px-7 py-6">
        {activeTab === 'ai' && (
          <div className="flex w-full flex-col gap-6 pb-8">
            <LLMModelsPanel onModelsChanged={setLlmModels} />
            <MediaModelsPanel llmModels={llmModels} />
          </div>
        )}

        {activeTab === 'voice' && (
          <div className="grid w-full grid-cols-1 gap-6 pb-8 xl:grid-cols-2">
            {/* TTS Card */}
            <section className="apple-card flex flex-col p-6">
              <div className="mb-4 flex items-center gap-2">
                <Volume2 className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
                <div>
                  <h2 className="text-[14.5px] font-semibold">语音合成 TTS</h2>
                  <p className="text-[11.5px] text-[var(--ink-secondary)]">兼容云端 API 与本地离线引擎</p>
                </div>
              </div>

              <div className="mb-4 grid grid-cols-2 gap-1.5 rounded-xl bg-[var(--bg-input)] p-1 text-[12px] sm:grid-cols-5">
                {(
                  [
                    { id: 'edge', label: 'Edge-TTS' },
                    { id: 'jianying_sami', label: '剪映 SAMI' },
                    { id: 'openai', label: 'OpenAI 兼容' },
                    { id: 'local_sapi', label: '本地离线' },
                    { id: 'custom_http', label: '本地 HTTP' },
                  ] as const
                ).map((m) => (
                  <button
                    key={m.id}
                    type="button"
                    onClick={() => update('ttsProvider', m.id)}
                    className={`rounded-lg py-1.5 font-medium transition-colors ${
                      form.ttsProvider === m.id ? 'bg-[var(--bg-card)] text-[var(--ink-primary)] shadow-xs' : 'text-[var(--ink-secondary)]'
                    }`}
                  >
                    {m.label}
                  </button>
                ))}
              </div>

              <div className="flex-1">
                {form.ttsProvider === 'edge' && (
                  <div className="grid grid-cols-1 gap-3.5 md:grid-cols-2">
                    <div>
                      <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">Edge Chromium 协议版本</label>
                      <input value={form.edgeChromiumVersion} onChange={(e) => update('edgeChromiumVersion', e.target.value)} className="apple-input w-full px-3 py-2 text-[12.5px]" />
                    </div>
                    <div>
                      <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">网络代理（可选）</label>
                      <input value={form.proxyURL} onChange={(e) => update('proxyURL', e.target.value)} placeholder="留空直连，如 http://127.0.0.1:7890" className="apple-input w-full px-3 py-2 text-[12.5px]" />
                    </div>
                    <p className="rounded-xl bg-[var(--bg-card-subtle)] p-3 text-[11.5px] leading-relaxed text-[var(--ink-tertiary)] md:col-span-2">
                      当 Edge-TTS 遇到微软协议限流或断网时，系统会自动无感降级到 Windows 本地离线语音，保证出片不中断。
                    </p>
                  </div>
                )}

                {form.ttsProvider === 'openai' && (
                  <div className="grid grid-cols-1 gap-3.5 md:grid-cols-2">
                    <div className="md:col-span-2">
                      <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">TTS Base URL（OpenAI / FishAudio / CosyVoice 网关）</label>
                      <input value={form.openaiTTSURL} onChange={(e) => update('openaiTTSURL', e.target.value)} className="apple-input w-full px-3 py-2 text-[12.5px]" />
                    </div>
                    <div>
                      <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">TTS API Key</label>
                      <input type="password" value={form.openaiTTSKey} onChange={(e) => update('openaiTTSKey', e.target.value)} className="apple-input w-full px-3 py-2 text-[12.5px]" />
                    </div>
                    <div className="grid grid-cols-2 gap-2.5">
                      <div>
                        <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">模型</label>
                        <input value={form.openaiTTSModel} onChange={(e) => update('openaiTTSModel', e.target.value)} className="apple-input w-full px-3 py-2 text-[12.5px]" />
                      </div>
                      <div>
                        <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">音色名</label>
                        <input value={form.openaiTTSVoice} onChange={(e) => update('openaiTTSVoice', e.target.value)} className="apple-input w-full px-3 py-2 text-[12.5px]" />
                      </div>
                    </div>
                  </div>
                )}

                {form.ttsProvider === 'jianying_sami' && (
                  <p className="rounded-xl bg-[var(--bg-card-subtle)] p-4 text-[12.5px] leading-relaxed text-[var(--ink-secondary)]">
                    调用剪映云端 SAMI 音色合成配音。默认自动探测本机剪映的 device_id 与 iid，也可在「渲染与下载 → 剪映联动配置」手动覆盖。
                  </p>
                )}

                {form.ttsProvider === 'local_sapi' && (
                  <p className="rounded-xl bg-[var(--bg-card-subtle)] p-4 text-[12.5px] leading-relaxed text-[var(--ink-secondary)]">
                    直接调用 Windows 内置 System.Speech 语音引擎（Microsoft Huihui 中文 / Zira 英文），100% 离线零密钥、永不 403。
                  </p>
                )}

                {form.ttsProvider === 'custom_http' && (
                  <div className="grid grid-cols-1 gap-3.5">
                    <div>
                      <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">本地 TTS HTTP 接口（POST JSON {"{text, voice, rate}"} 返回音频流）</label>
                      <input value={form.customTTSURL} onChange={(e) => update('customTTSURL', e.target.value)} placeholder="http://127.0.0.1:9880/tts" className="apple-input w-full px-3 py-2 text-[12.5px]" />
                    </div>
                    <div>
                      <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">自定义请求头 JSON（可选）</label>
                      <input value={form.customTTSHeadersJSON} onChange={(e) => update('customTTSHeadersJSON', e.target.value)} placeholder='{"Authorization": "Bearer ..."}' className="apple-input w-full px-3 py-2 font-mono text-[12px]" />
                    </div>
                  </div>
                )}
              </div>

              <div className="mt-5 flex flex-wrap items-center gap-3 border-t border-[var(--border-hairline)] pt-4">
                <button type="button" onClick={handleTestTTS} disabled={testingTTS} className="apple-btn-secondary flex items-center gap-1.5 px-3.5 py-1.5 text-[12px]">
                  {testingTTS ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Play className="h-3.5 w-3.5" />}
                  试听测试当前 TTS
                </button>
                {ttsMsg && <span className="text-[12px] text-[var(--ink-secondary)]">{ttsMsg}</span>}
              </div>
            </section>

            {/* Stock & Local Materials Card */}
            <section className="apple-card flex flex-col p-6">
              <div className="mb-4 flex items-center justify-between gap-2">
                <div>
                  <h2 className="text-[14.5px] font-semibold">素材源与本地素材库</h2>
                  <p className="text-[11.5px] text-[var(--ink-secondary)]">在线版权图库密钥与离线本地素材目录</p>
                </div>
                {localMatCount !== null && (
                  <span className="rounded-full bg-[var(--bg-input)] px-2.5 py-0.5 text-[11px] tabular-nums text-[var(--ink-secondary)]">
                    已扫描 {localMatCount} 个素材
                  </span>
                )}
              </div>
              <div className="grid grid-cols-1 gap-4">
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">Pexels API Key</label>
                  <input type="password" value={form.pexelsAPIKey} onChange={(e) => update('pexelsAPIKey', e.target.value)} placeholder="留空则跳过 Pexels" className="apple-input w-full px-3 py-2 text-[12.5px]" />
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">Pixabay API Key</label>
                  <input type="password" value={form.pixabayAPIKey} onChange={(e) => update('pixabayAPIKey', e.target.value)} placeholder="留空则跳过 Pixabay" className="apple-input w-full px-3 py-2 text-[12.5px]" />
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">本地素材目录（支持 mp4 / mov / jpg / png）</label>
                  <div className="flex gap-2">
                    <input value={form.localMaterialDir} onChange={(e) => update('localMaterialDir', e.target.value)} placeholder="选择本地素材目录，离线零 Key 出片" className="apple-input flex-1 px-3 py-2 text-[12.5px]" />
                    <button
                      type="button"
                      onClick={async () => {
                        const p = await app()?.SelectDirectory('选择本地素材目录', form.localMaterialDir)
                        if (p) update('localMaterialDir', p)
                      }}
                      className="apple-btn-secondary flex shrink-0 items-center gap-1.5 px-3.5 text-[12px]"
                    >
                      <FolderOpen className="h-3.5 w-3.5" /> 浏览
                    </button>
                  </div>
                </div>
              </div>
            </section>

            {/* ASR Small Model Card */}
            <section className="apple-card flex flex-col p-6 xl:col-span-2">
              <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                  <AudioLines className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
                  <div>
                    <h2 className="text-[14.5px] font-semibold">语音识别小模型（ASR）</h2>
                    <p className="text-[11.5px] text-[var(--ink-secondary)]">
                      支持云端 SenseVoice / Whisper API 或本机 FunASR SenseVoice-Small
                    </p>
                  </div>
                </div>
                <div className="inline-flex rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-input)] p-0.5 text-[12px]">
                  <button
                    type="button"
                    onClick={() => update('asrEngine', 'api')}
                    className={`rounded-md px-3 py-1 font-medium transition-colors ${
                      form.asrEngine !== 'local_funasr' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'
                    }`}
                  >
                    云端 SenseVoice / Whisper API
                  </button>
                  <button
                    type="button"
                    onClick={() => update('asrEngine', 'local_funasr')}
                    className={`rounded-md px-3 py-1 font-medium transition-colors ${
                      form.asrEngine === 'local_funasr' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'
                    }`}
                  >
                    本地 FunASR SenseVoice-Small
                  </button>
                </div>
              </div>

              <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">ASR API Base URL</label>
                  <input
                    value={form.asrAPIURL || ''}
                    onChange={(e) => update('asrAPIURL', e.target.value)}
                    placeholder="https://api.siliconflow.cn/v1"
                    className="apple-input w-full px-3 py-2 font-mono text-[12px]"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">ASR API Key</label>
                  <input
                    type="password"
                    value={form.asrAPIKey || ''}
                    onChange={(e) => update('asrAPIKey', e.target.value)}
                    placeholder="硅基流动或 OpenAI 兼容密钥"
                    className="apple-input w-full px-3 py-2 text-[12.5px]"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">ASR 默认模型</label>
                  <input
                    value={form.asrModel || ''}
                    onChange={(e) => update('asrModel', e.target.value)}
                    placeholder="FunAudioLLM/SenseVoiceSmall 或 whisper-1"
                    className="apple-input w-full px-3 py-2 font-mono text-[12px]"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">本地 Python 路径（FunASR 用，留空自动探测）</label>
                  <div className="flex gap-2">
                    <input
                      value={form.asrPythonPath || ''}
                      onChange={(e) => update('asrPythonPath', e.target.value)}
                      placeholder="例：C:\Python311\python.exe"
                      className="apple-input flex-1 px-3 py-2 font-mono text-[12px]"
                    />
                    <button
                      type="button"
                      onClick={async () => {
                        const p = await app()?.SelectExecutable('选择 python.exe')
                        if (p) update('asrPythonPath', p)
                      }}
                      className="apple-btn-secondary shrink-0 px-3.5 text-[12px]"
                    >
                      选择
                    </button>
                  </div>
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">本地模型存储目录（推荐纯 ASCII 路径，如 C:\_asr_models）</label>
                  <div className="flex gap-2">
                    <input
                      value={form.asrModelDir || ''}
                      onChange={(e) => update('asrModelDir', e.target.value)}
                      placeholder="C:\_asr_models"
                      className="apple-input flex-1 px-3 py-2 font-mono text-[12px]"
                    />
                    <button
                      type="button"
                      onClick={async () => {
                        const d = await app()?.SelectDirectory('选择 ASR 模型存储目录', form.asrModelDir || 'C:\\_asr_models')
                        if (d) update('asrModelDir', d)
                      }}
                      className="apple-btn-secondary shrink-0 px-3 text-[12px]"
                    >
                      浏览
                    </button>
                    <button
                      type="button"
                      onClick={() => app()?.OpenPathInExplorer(form.asrModelDir || 'C:\\_asr_models')}
                      className="apple-btn-secondary shrink-0 px-2.5 text-[12px]"
                      title="打开模型目录"
                    >
                      <FolderOpen className="h-3.5 w-3.5" />
                    </button>
                  </div>
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">后台并发识别数（多文件与超长音频切片并发）</label>
                  <select
                    value={form.asrConcurrency || 2}
                    onChange={(e) => update('asrConcurrency', Number(e.target.value))}
                    className="apple-input w-full px-3 py-2 text-[12.5px]"
                  >
                    <option value={1}>1 路（低内存占用）</option>
                    <option value={2}>2 路（推荐默认）</option>
                    <option value={3}>3 路（高速）</option>
                    <option value={4}>4 路（多核满载）</option>
                    <option value={6}>6 路（极速批处理）</option>
                  </select>
                </div>
              </div>

              {/* Local Auto-Detect & One-Click China Mirror Installer */}
              <div className="mt-4 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-4">
                <div className="flex flex-wrap items-center justify-between gap-3">
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-2 text-[12.5px] font-medium text-[var(--ink-primary)]">
                      <span>本地模型自动检测（本地优先）</span>
                      {asrEnv?.ready && (
                        <span className="rounded-md border border-emerald-500/35 bg-emerald-500/10 px-2 py-0.5 text-[10.5px] text-emerald-600 dark:text-emerald-400">
                          已就绪 · 无需重复安装
                        </span>
                      )}
                    </div>
                    <p className="mt-1 text-[11.5px] text-[var(--ink-secondary)]">
                      {asrEnv ? asrEnv.summary : '正在检测本地 Python、FunASR 与 ModelScope 模型…'}
                    </p>
                    {asrEnv && (
                      <div className="mt-2 flex flex-wrap gap-2 text-[11px]">
                        <span className={`rounded-md border px-2 py-0.5 ${asrEnv.pythonOK ? 'border-emerald-500/30 text-emerald-600 dark:text-emerald-400' : 'border-red-500/30 text-red-500'}`}>
                          Python {asrEnv.pythonVersion || (asrEnv.pythonOK ? '已找到' : '缺失')}
                        </span>
                        <span className={`rounded-md border px-2 py-0.5 ${asrEnv.funasrInstalled ? 'border-emerald-500/30 text-emerald-600 dark:text-emerald-400' : 'border-[var(--border-hairline)] text-[var(--ink-tertiary)]'}`}>
                          funasr {asrEnv.funasrInstalled ? '已装' : '未装'}
                        </span>
                        <span className={`rounded-md border px-2 py-0.5 ${asrEnv.modelscopeInstalled ? 'border-emerald-500/30 text-emerald-600 dark:text-emerald-400' : 'border-[var(--border-hairline)] text-[var(--ink-tertiary)]'}`}>
                          modelscope {asrEnv.modelscopeInstalled ? '已装' : '未装'}
                        </span>
                        <span className={`rounded-md border px-2 py-0.5 ${asrEnv.fbankBackendOK ? 'border-emerald-500/30 text-emerald-600 dark:text-emerald-400' : 'border-amber-500/30 text-amber-600 dark:text-amber-400'}`}>
                          fbank后端 {asrEnv.fbankBackendOK ? '已装' : '缺失(kaldi)'}
                        </span>
                        <span className={`rounded-md border px-2 py-0.5 ${asrEnv.senseVoiceFound ? 'border-emerald-500/30 text-emerald-600 dark:text-emerald-400' : 'border-[var(--border-hairline)] text-[var(--ink-tertiary)]'}`}>
                          SenseVoiceSmall {asrEnv.senseVoiceFound ? '已存在' : '待下载'}
                        </span>
                        <span className={`rounded-md border px-2 py-0.5 ${asrEnv.vadFound ? 'border-emerald-500/30 text-emerald-600 dark:text-emerald-400' : 'border-[var(--border-hairline)] text-[var(--ink-tertiary)]'}`}>
                          FSMN-VAD {asrEnv.vadFound ? '已存在' : '待下载'}
                        </span>
                      </div>
                    )}
                    {asrEnv?.pythonVersionWarn && (
                      <div className="mt-2 rounded-lg border border-amber-500/30 bg-amber-500/10 px-2.5 py-1.5 text-[11px] text-amber-600 dark:text-amber-400">
                        {asrEnv.pythonVersionWarn}
                      </div>
                    )}
                  </div>

                  <div className="flex shrink-0 items-center gap-2">
                    <button
                      type="button"
                      onClick={handleCheckASR}
                      disabled={checkingASR || installingASR}
                      className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                    >
                      {checkingASR ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <RotateCcw className="h-3.5 w-3.5" />}
                      重新检测
                    </button>
                    <button
                      type="button"
                      onClick={handleInstallASR}
                      disabled={installingASR || Boolean(asrEnv?.ready && asrEnv?.vadFound)}
                      className="apple-btn-primary flex items-center gap-1.5 px-3.5 py-1.5 text-[12px] disabled:opacity-50"
                    >
                      {installingASR ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Download className="h-3.5 w-3.5" />}
                      {asrEnv?.ready && asrEnv?.vadFound ? '已安装就绪' : installingASR ? '国内源安装中…' : '一键国内源安装'}
                    </button>
                  </div>
                </div>

                {asrInstallProg && (
                  <div className="mt-3 space-y-1.5">
                    {asrInstallProg.percent > 0 && (
                      <div className="h-1.5 overflow-hidden rounded-full bg-[var(--bg-input)]">
                        <div className="h-full rounded-full bg-[var(--accent)]" style={{ width: `${Math.min(100, asrInstallProg.percent)}%` }} />
                      </div>
                    )}
                    <div className={`text-[11.5px] ${asrInstallProg.error ? 'text-red-500' : 'text-[var(--ink-secondary)]'}`}>
                      {asrInstallProg.error || asrInstallProg.message}
                    </div>
                  </div>
                )}
              </div>
            </section>
          </div>
        )}

        {activeTab === 'render' && (
          <div className="flex w-full flex-col gap-6 pb-8">
            {/* Auto Download Directory Card */}
            <section className="apple-card p-6">
              <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2.5">
                  <HardDriveDownload className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
                  <div>
                    <h2 className="text-[14.5px] font-semibold">AI 媒体自动下载目录</h2>
                    <p className="text-[11.5px] text-[var(--ink-secondary)]">
                      「AI 生成」对话成片与模型实测输出会自动保存至此目录，留空默认使用应用数据下的 ai_gallery 文件夹
                    </p>
                  </div>
                </div>
                <button
                  type="button"
                  onClick={() => app()?.OpenAutoDownloadDir()}
                  className="apple-btn-secondary flex items-center gap-1.5 px-3.5 py-1.5 text-[12px]"
                >
                  <FolderOpen className="h-3.5 w-3.5" />
                  打开目录
                </button>
              </div>

              <div className="flex flex-wrap gap-2">
                <input
                  value={form.autoDownloadDir || ''}
                  onChange={(e) => update('autoDownloadDir', e.target.value)}
                  placeholder={effectiveAutoDir ? `默认：${effectiveAutoDir}` : '留空使用默认 ai_gallery 目录'}
                  className="apple-input min-w-[260px] flex-1 px-3 py-2 font-mono text-[12px]"
                />
                <button
                  type="button"
                  onClick={async () => {
                    const p = await app()?.SelectDirectory('选择 AI 生成自动下载目录', form.autoDownloadDir || effectiveAutoDir)
                    if (p) update('autoDownloadDir', p)
                  }}
                  className="apple-btn-secondary flex shrink-0 items-center gap-1.5 px-3.5 py-2 text-[12px]"
                >
                  <FolderOpen className="h-3.5 w-3.5" />
                  选择目录
                </button>
                {form.autoDownloadDir && (
                  <button
                    type="button"
                    onClick={() => update('autoDownloadDir', '')}
                    className="apple-btn-secondary flex shrink-0 items-center gap-1.5 px-3 py-2 text-[12px]"
                  >
                    <RotateCcw className="h-3.5 w-3.5" />
                    恢复默认
                  </button>
                )}
              </div>
              {effectiveAutoDir && (
                <div className="mt-2.5 text-[11.5px] text-[var(--ink-tertiary)]">
                  当前生效目录：<span className="font-mono text-[var(--ink-secondary)]">{form.autoDownloadDir || effectiveAutoDir}</span>
                </div>
              )}
            </section>

            <div className="grid grid-cols-1 gap-6 xl:grid-cols-2">
              {/* FFmpeg Engine Card */}
              <section className="apple-card p-6">
                <div className="mb-4 flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <Cpu className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
                    <h2 className="text-[14.5px] font-semibold">FFmpeg 渲染引擎</h2>
                  </div>
                  <span className={`rounded-full px-2.5 py-0.5 text-[11px] font-medium ${mediaEnv?.ffmpegFound ? 'bg-emerald-500/12 text-emerald-600 dark:text-emerald-400' : 'bg-amber-500/12 text-amber-600 dark:text-amber-400'}`}>
                    {mediaEnv?.ffmpegFound ? `已就绪 · ${mediaEnv.recommendedEncoder}` : '未检测到 FFmpeg'}
                  </span>
                </div>

                <div className="grid grid-cols-1 gap-4">
                  <div>
                    <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">FFmpeg 路径</label>
                    <div className="flex gap-2">
                      <input value={form.ffmpegPath} onChange={(e) => update('ffmpegPath', e.target.value)} placeholder={mediaEnv?.ffmpegPath || '自动探测 bin/ffmpeg.exe'} className="apple-input flex-1 px-3 py-2 text-[12.5px]" />
                      <button
                        type="button"
                        onClick={async () => {
                          const p = await app()?.SelectExecutable('选择 ffmpeg.exe')
                          if (p) update('ffmpegPath', p)
                        }}
                        className="apple-btn-secondary shrink-0 px-3.5 text-[12px]"
                      >
                        选择
                      </button>
                    </div>
                  </div>
                  <div>
                    <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">编码器策略</label>
                    <AppleSelect
                      value={form.hwAccel}
                      onChange={(v) => update('hwAccel', v)}
                      options={[
                        { value: 'auto', label: '自动优选硬件加速' },
                        { value: 'h264_nvenc', label: 'NVIDIA NVENC' },
                        { value: 'h264_qsv', label: 'Intel QuickSync' },
                        { value: 'h264_amf', label: 'AMD AMF' },
                        { value: 'libx264', label: 'CPU libx264（通用稳定）' },
                      ]}
                    />
                  </div>
                </div>

                <div className="mt-5 flex flex-wrap items-center gap-3 border-t border-[var(--border-hairline)] pt-4">
                  <button
                    type="button"
                    onClick={handleInstallFFmpeg}
                    disabled={downloadingFF}
                    className="apple-btn-secondary flex items-center gap-1.5 px-3.5 py-1.5 text-[12px]"
                  >
                    {downloadingFF ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Download className="h-3.5 w-3.5" />}
                    {mediaEnv?.ffmpegFound ? '重新下载便携 FFmpeg 到 bin/' : '一键下载便携 FFmpeg 到 bin/'}
                  </button>
                  {ffProg && (
                    <span className="tabular-nums text-[12px] text-[var(--ink-secondary)]">
                      {ffProg.percent > 0 ? `${Math.round(ffProg.percent)}% · ` : ''}
                      {ffProg.message}
                    </span>
                  )}
                </div>
              </section>

              {/* Default Aspect & Subtitle Card */}
              <section className="apple-card p-6">
                <div className="mb-4">
                  <h2 className="text-[14.5px] font-semibold">默认画幅与字幕偏好</h2>
                  <p className="text-[11.5px] text-[var(--ink-secondary)]">新开视频项目时的默认输出比例与字幕字体</p>
                </div>
                <div className="grid grid-cols-1 gap-4">
                  <div>
                    <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">默认视频画幅</label>
                    <AppleSelect
                      value={form.defaultAspect || '9:16'}
                      onChange={(v) => update('defaultAspect', v)}
                      options={[
                        { value: '9:16', label: '9:16 竖屏（抖音 / 小红书 / 视频号）' },
                        { value: '16:9', label: '16:9 横屏（B站 / YouTube）' },
                      ]}
                    />
                  </div>
                  <div>
                    <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">默认字幕字体名称</label>
                    <input
                      value={form.defaultFont || ''}
                      onChange={(e) => update('defaultFont', e.target.value)}
                      placeholder="Microsoft YaHei"
                      className="apple-input w-full px-3 py-2 text-[12.5px]"
                    />
                    <p className="mt-1.5 text-[11px] text-[var(--ink-tertiary)]">
                      需为系统已安装字体名，如 Microsoft YaHei、PingFang SC 或 Noto Sans CJK SC
                    </p>
                  </div>
                </div>
              </section>
            </div>

            {/* Jianying Integration Card */}
            <section className="apple-card p-6">
              <div className="mb-4 flex items-center gap-2">
                <Scissors className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
                <div>
                  <h2 className="text-[14.5px] font-semibold">剪映联动配置</h2>
                  <p className="text-[11.5px] text-[var(--ink-secondary)]">
                    留空将自动探测本机 JianyingPro 草稿根目录与 device_id / iid 凭证
                  </p>
                </div>
              </div>
              <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                <div className="md:col-span-2">
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">剪映草稿根目录（可选覆盖）</label>
                  <div className="flex gap-2">
                    <input
                      value={form.jianyingDraftDir || ''}
                      onChange={(e) => update('jianyingDraftDir', e.target.value)}
                      placeholder="留空自动探测 JianyingPro Drafts"
                      className="apple-input flex-1 px-3 py-2 font-mono text-[12px]"
                    />
                    <button
                      type="button"
                      onClick={async () => {
                        const p = await app()?.SelectDirectory('选择剪映草稿根目录', form.jianyingDraftDir || '')
                        if (p) update('jianyingDraftDir', p)
                      }}
                      className="apple-btn-secondary flex shrink-0 items-center gap-1.5 px-3.5 text-[12px]"
                    >
                      <FolderOpen className="h-3.5 w-3.5" />
                      浏览
                    </button>
                  </div>
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">device_id（可选覆盖）</label>
                  <input
                    value={form.jianyingDeviceID || ''}
                    onChange={(e) => update('jianyingDeviceID', e.target.value)}
                    placeholder="留空自动探测本机剪映配置"
                    className="apple-input w-full px-3 py-2 font-mono text-[12px]"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">iid（可选覆盖）</label>
                  <input
                    value={form.jianyingIID || ''}
                    onChange={(e) => update('jianyingIID', e.target.value)}
                    placeholder="留空自动探测本机剪映配置"
                    className="apple-input w-full px-3 py-2 font-mono text-[12px]"
                  />
                </div>
              </div>
            </section>

            {/* Cover Skill Auto-Detection Card */}
            <section className="apple-card p-6">
              <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
                <div>
                  <h2 className="text-[14.5px] font-semibold">Canvas 封面制作 Skill 自动检测</h2>
                  <p className="text-[11.5px] text-[var(--ink-secondary)]">
                    外部 roy_cover.py / roy16x9 模板采用纯 HTML/Canvas 渲染，无需消耗生图 API；内置 Canvas 引擎始终可用
                  </p>
                </div>
                <button
                  type="button"
                  disabled={checkingCover}
                  onClick={async () => {
                    setCheckingCover(true)
                    try {
                      const st = await app()?.DetectCoverSkillEnv(form.coverSkillDir || '')
                      if (st) setCoverEnv(st)
                    } finally {
                      setCheckingCover(false)
                    }
                  }}
                  className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                >
                  {checkingCover ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <RotateCcw className="h-3.5 w-3.5" />}
                  重新检测
                </button>
              </div>
              <div className="space-y-3">
                <div className="flex gap-2">
                  <input
                    value={form.coverSkillDir || ''}
                    onChange={(e) => update('coverSkillDir', e.target.value)}
                    placeholder="留空自动探测 E:\BaiduNetdiskDownload\AI自动化视频工作流_引擎脚本"
                    className="apple-input flex-1 px-3 py-2 font-mono text-[12px]"
                  />
                  <button
                    type="button"
                    onClick={async () => {
                      const p = await app()?.SelectDirectory('选择外部封面脚本目录', form.coverSkillDir || '')
                      if (p) update('coverSkillDir', p)
                    }}
                    className="apple-btn-secondary flex shrink-0 items-center gap-1.5 px-3.5 text-[12px]"
                  >
                    <FolderOpen className="h-3.5 w-3.5" />
                    浏览
                  </button>
                </div>
                {coverEnv && (
                  <div className={`rounded-xl border px-3.5 py-2.5 text-[12px] ${
                    coverEnv.found
                      ? 'border-[var(--status-green)]/40 bg-[var(--status-green)]/10 text-[var(--status-green)]'
                      : 'border-[var(--border-hairline)] bg-[var(--bg-canvas)] text-[var(--ink-secondary)]'
                  }`}>
                    <div className="font-medium">{coverEnv.summary}</div>
                    {coverEnv.baseDir && (
                      <div className="mt-1 truncate font-mono text-[11px] opacity-80">目录：{coverEnv.baseDir}</div>
                    )}
                    <div className="mt-1 text-[11px] opacity-80">
                      roy_cover.py：{coverEnv.royCoverPy ? '已就绪' : '未找到'} ｜ template.html：{coverEnv.templateHTML ? '已就绪' : '未找到'} ｜ 内置 Canvas 引擎：已就绪（零生图消耗）
                    </div>
                  </div>
                )}
              </div>
            </section>
          </div>
        )}

        {activeTab === 'publish' && (
          <div className="grid w-full grid-cols-1 gap-6 pb-8 xl:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)]">
            {/* Native Publisher & Anti-Risk */}
            <section className="apple-card p-6">
              <div className="mb-4 flex items-center gap-2">
                <ShieldCheck className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
                <div>
                  <h2 className="text-[14.5px] font-semibold">原生自动发布引擎 & 风控</h2>
                  <p className="text-[11.5px] text-[var(--ink-secondary)]">零 Python 依赖，使用本机 Chrome / Edge 隔离 Profile</p>
                </div>
              </div>

              <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                <div className="md:col-span-2">
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">Chrome / Edge 浏览器路径（留空自动探测本机浏览器）</label>
                  <div className="flex gap-2">
                    <input
                      value={form.browserPath}
                      onChange={(e) => update('browserPath', e.target.value)}
                      placeholder="留空自动使用本机 Chrome 或 Edge"
                      className="apple-input flex-1 px-3 py-2 text-[12.5px]"
                    />
                    <button
                      type="button"
                      onClick={async () => {
                        const p = await app()?.SelectExecutable('选择 chrome.exe 或 msedge.exe')
                        if (p) update('browserPath', p)
                      }}
                      className="apple-btn-secondary shrink-0 px-3.5 text-[12px]"
                    >
                      选择
                    </button>
                  </div>
                </div>

                <label className="flex cursor-pointer items-center justify-between rounded-xl bg-[var(--bg-card-subtle)] px-3.5 py-3 text-[12.5px]">
                  <div>
                    <div className="font-medium">发布时显示浏览器窗口</div>
                    <div className="text-[10.5px] text-[var(--ink-tertiary)]">默认开启，便于观察或手工过验证</div>
                  </div>
                  <input
                    type="checkbox"
                    checked={!form.publishHeadless}
                    onChange={(e) => update('publishHeadless', !e.target.checked)}
                    className="h-4 w-4 accent-[var(--accent)]"
                  />
                </label>

                <label className="flex cursor-pointer items-center justify-between rounded-xl bg-[var(--bg-card-subtle)] px-3.5 py-3 text-[12.5px]">
                  <div>
                    <div className="font-medium">填完自动点击「发布」</div>
                    <div className="text-[10.5px] text-[var(--ink-tertiary)]">关闭则停在编辑页由你确认最后一步</div>
                  </div>
                  <input
                    type="checkbox"
                    checked={form.autoClickPublish}
                    onChange={(e) => update('autoClickPublish', e.target.checked)}
                    className="h-4 w-4 accent-[var(--accent)]"
                  />
                </label>

                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">发布间隔（最小 / 最大秒）</label>
                  <div className="flex items-center gap-2">
                    <input type="number" value={form.minDelaySec} onChange={(e) => update('minDelaySec', Number(e.target.value))} className="apple-input tabular-nums w-full px-3 py-2 text-[12.5px]" />
                    <span className="text-[var(--ink-tertiary)]">–</span>
                    <input type="number" value={form.maxDelaySec} onChange={(e) => update('maxDelaySec', Number(e.target.value))} className="apple-input tabular-nums w-full px-3 py-2 text-[12.5px]" />
                  </div>
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">单账号每日发布上限</label>
                  <input type="number" value={form.dailyLimitPerAccount} onChange={(e) => update('dailyLimitPerAccount', Number(e.target.value))} className="apple-input tabular-nums w-full px-3 py-2 text-[12.5px]" />
                </div>

                <div className="md:col-span-2">
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">全局网络代理（可选）</label>
                  <input
                    value={form.proxyURL}
                    onChange={(e) => update('proxyURL', e.target.value)}
                    placeholder="留空直连，如 http://127.0.0.1:7890"
                    className="apple-input w-full px-3 py-2 text-[12.5px]"
                  />
                </div>
              </div>
            </section>

            {/* Appearance Theme Card */}
            <section className="apple-card p-6">
              <div className="mb-4">
                <h2 className="text-[14.5px] font-semibold">外观主题</h2>
                <p className="text-[11.5px] text-[var(--ink-secondary)]">即时切换界面配色，降低长时创作眼部疲劳</p>
              </div>
              <div className="grid grid-cols-2 gap-3">
                <button
                  type="button"
                  onClick={() => handleSelectTheme('light')}
                  className={`flex flex-col items-start gap-3 rounded-xl border p-4 text-left transition-colors ${
                    form.theme !== 'dark'
                      ? 'border-[var(--accent)] bg-[var(--accent-soft)]'
                      : 'border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] hover:border-[var(--border-strong)]'
                  }`}
                >
                  <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-white text-[#18181B] shadow-xs">
                    <Sun className="h-4.5 w-4.5" />
                  </div>
                  <div>
                    <div className="text-[13px] font-semibold text-[var(--ink-primary)]">浅色纸感</div>
                    <div className="mt-0.5 text-[11px] text-[var(--ink-secondary)]">暖白低眩光画布</div>
                  </div>
                </button>
                <button
                  type="button"
                  onClick={() => handleSelectTheme('dark')}
                  className={`flex flex-col items-start gap-3 rounded-xl border p-4 text-left transition-colors ${
                    form.theme === 'dark'
                      ? 'border-[var(--accent)] bg-[var(--accent-soft)]'
                      : 'border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] hover:border-[var(--border-strong)]'
                  }`}
                >
                  <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-[#191B21] text-[#F4F4F6] shadow-xs">
                    <Moon className="h-4.5 w-4.5" />
                  </div>
                  <div>
                    <div className="text-[13px] font-semibold text-[var(--ink-primary)]">深色影棚</div>
                    <div className="mt-0.5 text-[11px] text-[var(--ink-secondary)]">低对比暗色剪辑台</div>
                  </div>
                </button>
              </div>
            </section>

            {/* MCP Service Card */}
            <section className="apple-card p-6 xl:col-span-2">
              <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-2">
                  <Plug className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
                  <div>
                    <h2 className="text-[14.5px] font-semibold">MCP 服务（外部 AI 操控 MochiClip）</h2>
                    <p className="text-[11.5px] text-[var(--ink-secondary)]">
                      让 Claude / Cursor / Antigravity 直接调用 MochiClip 创作、观点库、ASR 与剪映草稿能力
                    </p>
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  <span className="rounded-full border border-[var(--accent)]/35 bg-[var(--accent-soft)] px-2.5 py-0.5 tabular-nums text-[11px] font-medium text-[var(--accent)]">
                    {mcpStatus?.toolCount ?? 22} 个工具
                  </span>
                  <span
                    className={`rounded-full border px-2.5 py-0.5 text-[11px] font-medium ${
                      mcpStatus?.httpRunning
                        ? 'border-emerald-500/35 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
                        : 'border-[var(--border-hairline)] bg-[var(--bg-input)] text-[var(--ink-secondary)]'
                    }`}
                  >
                    {mcpStatus?.httpRunning ? `HTTP 运行中 · ${mcpStatus.httpPort}` : 'HTTP 未启用'}
                  </span>
                </div>
              </div>

              <div className="mb-4 grid grid-cols-1 gap-4 md:grid-cols-[1fr_200px]">
                <label className="flex cursor-pointer items-center justify-between rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-4 py-3 text-[12.5px]">
                  <div>
                    <div className="font-medium">启用本地 HTTP MCP 服务</div>
                    <div className="text-[11px] text-[var(--ink-tertiary)]">
                      监听 127.0.0.1 仅本机可访问，保存设置后立即热重启
                    </div>
                  </div>
                  <input
                    type="checkbox"
                    checked={Boolean(form.mcpHTTPEnabled)}
                    onChange={(e) => update('mcpHTTPEnabled', e.target.checked)}
                    className="h-4 w-4 accent-[var(--accent)]"
                  />
                </label>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">HTTP 端口</label>
                  <input
                    type="number"
                    min={1024}
                    max={65535}
                    value={form.mcpHTTPPort || 18765}
                    onChange={(e) => update('mcpHTTPPort', Number(e.target.value))}
                    className="apple-input w-full tabular-nums px-3 py-2 text-[12.5px]"
                  />
                </div>
              </div>

              <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
                <div>
                  <div className="mb-1.5 flex items-center justify-between text-[12px]">
                    <span className="font-medium text-[var(--ink-secondary)]">Stdio JSON（Claude / Cursor / Antigravity）</span>
                    <button
                      type="button"
                      onClick={() => handleCopySnippet('stdio', mcpStatus?.stdioConfigJSON || '')}
                      className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11px]"
                    >
                      {copiedMCP === 'stdio' ? <Check className="h-3 w-3 text-[var(--status-green)]" /> : <Copy className="h-3 w-3" />}
                      {copiedMCP === 'stdio' ? '已复制' : '复制'}
                    </button>
                  </div>
                  <pre className="max-h-44 overflow-auto rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3 font-mono text-[11px] leading-relaxed text-[var(--ink-primary)] select-text">
                    {mcpStatus?.stdioConfigJSON || '{\n  "mcpServers": {\n    "mochiclip": { "command": "MochiClip.exe", "args": ["--mcp"] }\n  }\n}'}
                  </pre>
                </div>
                <div>
                  <div className="mb-1.5 flex items-center justify-between text-[12px]">
                    <span className="font-medium text-[var(--ink-secondary)]">HTTP JSON（远程或并行连接）</span>
                    <button
                      type="button"
                      onClick={() => handleCopySnippet('http', mcpStatus?.httpConfigJSON || '')}
                      className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11px]"
                    >
                      {copiedMCP === 'http' ? <Check className="h-3 w-3 text-[var(--status-green)]" /> : <Copy className="h-3 w-3" />}
                      {copiedMCP === 'http' ? '已复制' : '复制'}
                    </button>
                  </div>
                  <pre className="max-h-44 overflow-auto rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3 font-mono text-[11px] leading-relaxed text-[var(--ink-primary)] select-text">
                    {mcpStatus?.httpConfigJSON || `{\n  "mcpServers": {\n    "mochiclip": { "url": "http://127.0.0.1:${form.mcpHTTPPort || 18765}/mcp" }\n  }\n}`}
                  </pre>
                </div>
              </div>
            </section>
          </div>
        )}
      </div>
    </div>
  )
}
