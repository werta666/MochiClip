import { useEffect, useState } from 'react'
import {
  Bot,
  CheckCircle2,
  Film,
  FolderOpen,
  Image as ImageIcon,
  Loader2,
  Maximize2,
  Play,
  Plus,
  Save,
  Star,
  Trash2,
  Webhook,
  Wand2,
} from 'lucide-react'
import { app } from '../api'
import { AppleSelect } from './AppleSelect'
import { Lightbox } from './Lightbox'
import type { AssemblePreview, LLMModel, MediaModel, MediaModelTestResult, SizePreset } from '../types'

const FALLBACK_SIZES: SizePreset[] = [
  { value: '1080x1920', label: '1080×1920 (9:16 抖音/快手/视频号全屏高清)', aspectRatio: '9:16', width: 1080, height: 1920, category: 'portrait' },
  { value: '720x1280', label: '720×1280 (9:16 竖屏流畅版 · AI视频推荐)', aspectRatio: '9:16', width: 720, height: 1280, category: 'portrait' },
  { value: '768x1344', label: '768×1344 (9:16 竖版生图 · FLUX/SDXL)', aspectRatio: '9:16', width: 768, height: 1344, category: 'portrait' },
  { value: '1080x1440', label: '1080×1440 (3:4 小红书高清图文)', aspectRatio: '3:4', width: 1080, height: 1440, category: 'portrait' },
  { value: '768x1024', label: '768×1024 (3:4 小红书生图标准)', aspectRatio: '3:4', width: 768, height: 1024, category: 'portrait' },
  { value: '1024x1536', label: '1024×1536 (2:3 手机海报竖图)', aspectRatio: '2:3', width: 1024, height: 1536, category: 'portrait' },
  { value: '1080x1350', label: '1080×1350 (4:5 社媒竖版卡片)', aspectRatio: '4:5', width: 1080, height: 1350, category: 'portrait' },
  { value: '1024x1024', label: '1024×1024 (1:1 通用方图)', aspectRatio: '1:1', width: 1024, height: 1024, category: 'square' },
  { value: '1280x720', label: '1280×720 (16:9 横屏 · B站/YouTube)', aspectRatio: '16:9', width: 1280, height: 720, category: 'landscape' },
]

function blankModel(kind: 'image' | 'video'): MediaModel {
  if (kind === 'video') {
    return {
      id: '',
      name: '新 AI 视频模型',
      kind: 'video',
      vendor: 'custom',
      enabled: true,
      isDefault: false,
      execMode: 'async_callback',
      submitURL: '',
      submitMethod: 'POST',
      apiKey: '',
      headersJSON: '{}',
      statusURLTemplate: 'https://api.example.com/v1/tasks/{{task_id}}',
      statusMethod: 'GET',
      statusBodyTemplate: '{"requestId":"{{task_id}}"}',
      pollIntervalSec: 4,
      pollTimeoutSec: 300,
      callbackURL: '',
      defaultSize: '720x1280',
      defaultDurationSec: 5,
      minDurationSec: 2,
      maxDurationSec: 15,
      requestTemplateJSON: JSON.stringify(
        {
          model: 'your-video-model',
          prompt: '{{prompt}}',
          aspect_ratio: '{{aspect_ratio}}',
          size: '{{size}}',
          duration: 5,
          callback_url: '{{callback_url}}',
        },
        null,
        2,
      ),
      responseMappingJSON: '{}',
      useLLMAgent: true,
      agentLLMModelID: '',
      createdAt: '',
      updatedAt: '',
    }
  }
  return {
    id: '',
    name: '新 AI 生图模型',
    kind: 'image',
    vendor: 'custom',
    enabled: true,
    isDefault: false,
    execMode: 'sync',
    submitURL: '',
    submitMethod: 'POST',
    apiKey: '',
    headersJSON: '{}',
    statusURLTemplate: '',
    statusMethod: 'GET',
    statusBodyTemplate: '',
    pollIntervalSec: 3,
    pollTimeoutSec: 120,
    callbackURL: '',
    defaultSize: '768x1024',
    defaultDurationSec: 0,
    minDurationSec: 0,
    maxDurationSec: 0,
    requestTemplateJSON: JSON.stringify(
      {
        model: 'your-image-model',
        prompt: '{{prompt}}',
        size: '{{size}}',
        n: 1,
      },
      null,
      2,
    ),
    responseMappingJSON: '{}',
    useLLMAgent: true,
    agentLLMModelID: '',
    createdAt: '',
    updatedAt: '',
  }
}

interface MediaModelsPanelProps {
  llmModels?: LLMModel[]
}

export function MediaModelsPanel({ llmModels: externalLLMs }: MediaModelsPanelProps) {
  const [kind, setKind] = useState<'image' | 'video'>('image')
  const [models, setModels] = useState<MediaModel[]>([])
  const [localLLMs, setLocalLLMs] = useState<LLMModel[]>([])
  const [sizes, setSizes] = useState<SizePreset[]>(FALLBACK_SIZES)
  const [editing, setEditing] = useState<MediaModel | null>(null)
  const [localWebhookBase, setLocalWebhookBase] = useState('')
  const [showAdvanced, setShowAdvanced] = useState(false)

  const [testPrompt, setTestPrompt] = useState('极简暖色桌面咖啡杯，晨光洒在木质桌面，手机竖屏质感')
  const [saving, setSaving] = useState(false)
  const [previewing, setPreviewing] = useState(false)
  const [previewRes, setPreviewRes] = useState<AssemblePreview | null>(null)
  const [testing, setTesting] = useState(false)
  const [testRes, setTestRes] = useState<MediaModelTestResult | null>(null)
  const [statusMsg, setStatusMsg] = useState('')
  const [lightboxOpen, setLightboxOpen] = useState(false)

  async function reload(selectID?: string) {
    const [list, szList] = await Promise.all([
      app()?.ListMediaModels('').catch(() => []) ?? [],
      app()?.GetMobileSizes().catch(() => null) ?? null,
    ])
    const all = list || []
    setModels(all)
    if (szList && szList.length > 0) setSizes(szList)
    const ofKind = all.filter((m) => m.kind === kind)
    if (selectID) {
      const hit = all.find((m) => m.id === selectID)
      if (hit) setEditing(hit)
    } else if (!editing || editing.kind !== kind) {
      setEditing(ofKind[0] || null)
    }
  }

  useEffect(() => {
    reload()
    app()?.GetLocalCallbackBaseURL().then((u) => u && setLocalWebhookBase(u)).catch(() => {})
    if (!externalLLMs) {
      app()?.ListLLMModels().then((ls) => ls && setLocalLLMs(ls)).catch(() => {})
    }
  }, [])

  const availableLLMs = externalLLMs && externalLLMs.length > 0 ? externalLLMs : localLLMs

  useEffect(() => {
    const ofKind = models.filter((m) => m.kind === kind)
    setEditing(ofKind[0] || null)
    setPreviewRes(null)
    setTestRes(null)
    setStatusMsg('')
  }, [kind])

  const filtered = models.filter((m) => m.kind === kind)
  const imgCount = models.filter((m) => m.kind === 'image').length
  const vidCount = models.filter((m) => m.kind === 'video').length

  function patch<K extends keyof MediaModel>(key: K, val: MediaModel[K]) {
    setEditing((prev) => (prev ? { ...prev, [key]: val } : prev))
    setStatusMsg('')
  }

  async function handleSave() {
    if (!editing) return
    setSaving(true)
    setStatusMsg('')
    try {
      const saved = await app()?.SaveMediaModel(editing)
      if (saved) {
        await reload(saved.id)
        setStatusMsg(`已保存模型「${saved.name}」`)
      }
    } catch (e) {
      setStatusMsg('保存失败：' + String(e))
    } finally {
      setSaving(false)
    }
  }

  async function handleSetDefault(id: string) {
    await app()?.SetDefaultMediaModel(id)
    await reload(id)
    setStatusMsg('已设为默认模型')
  }

  async function handleDelete(id: string) {
    await app()?.DeleteMediaModel(id)
    const next = models.filter((m) => m.id !== id && m.kind === kind)
    setEditing(next[0] || null)
    await reload()
    setStatusMsg('已删除模型')
  }

  async function handlePreviewAgent() {
    if (!editing) return
    setPreviewing(true)
    setPreviewRes(null)
    setStatusMsg('')
    try {
      const res = await app()?.PreviewMediaModelPayload(
        editing,
        testPrompt,
        editing.defaultSize,
        editing.defaultDurationSec || 5,
      )
      if (res) setPreviewRes(res)
    } catch (e) {
      setStatusMsg('参数预演失败：' + String(e))
    } finally {
      setPreviewing(false)
    }
  }

  async function handleTestRun() {
    if (!editing) return
    setTesting(true)
    setTestRes(null)
    setStatusMsg('')
    try {
      const res = await app()?.TestMediaModel(
        editing,
        testPrompt,
        editing.defaultSize,
        editing.defaultDurationSec || 5,
      )
      if (res) {
        setTestRes(res)
        setStatusMsg(res.message)
      }
    } catch (e) {
      setStatusMsg('实测调用失败：' + String(e))
    } finally {
      setTesting(false)
    }
  }

  function execBadge(mode: string, pollSec: number) {
    if (mode === 'async_callback') return `回调+轮询 ${pollSec}s`
    if (mode === 'async_poll') return `轮询 ${pollSec}s`
    return '同步直出'
  }

  return (
    <section className="apple-card p-6">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2.5">
          <Bot className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.8} />
          <div>
            <h2 className="text-[14.5px] font-semibold">AI 生图 / 视频多模型中心</h2>
            <p className="text-[11.5px] text-[var(--ink-secondary)]">
              支持回调、轮询与自定义 JSON 参数模板，内置 LLM Agent 自动拼装请求并支持配置时长范围
            </p>
          </div>
        </div>

        <div className="flex items-center gap-2">
          <div className="inline-flex rounded-xl bg-[var(--bg-input)] p-1 text-[12px]">
            <button
              type="button"
              onClick={() => setKind('image')}
              className={`flex items-center gap-1.5 rounded-lg px-3 py-1 font-medium transition-colors ${
                kind === 'image' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)] shadow-xs' : 'text-[var(--ink-secondary)]'
              }`}
            >
              <ImageIcon className="h-3.5 w-3.5" />
              AI 生图 ({imgCount})
            </button>
            <button
              type="button"
              onClick={() => setKind('video')}
              className={`flex items-center gap-1.5 rounded-lg px-3 py-1 font-medium transition-colors ${
                kind === 'video' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)] shadow-xs' : 'text-[var(--ink-secondary)]'
              }`}
            >
              <Film className="h-3.5 w-3.5" />
              AI 视频 ({vidCount})
            </button>
          </div>
          <button
            type="button"
            onClick={() => {
              setEditing(blankModel(kind))
              setPreviewRes(null)
              setTestRes(null)
              setStatusMsg('填写参数后点击「保存模型」即可加入列表')
            }}
            className="apple-btn-primary flex items-center gap-1 px-3 py-1.5 text-[12px]"
          >
            <Plus className="h-3.5 w-3.5" />
            新建模型
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-5 lg:grid-cols-[290px_minmax(0,1fr)]">
        {/* Left: Multi-model list */}
        <div className="flex max-h-[640px] flex-col gap-2 overflow-y-auto pr-1">
          {filtered.length === 0 ? (
            <div className="rounded-xl border border-dashed border-[var(--border-hairline)] p-6 text-center text-[12px] text-[var(--ink-tertiary)]">
              暂无{kind === 'video' ? '视频' : '生图'}模型，点击右上角「新建模型」添加
            </div>
          ) : (
            filtered.map((m) => {
              const active = editing?.id === m.id && m.id !== ''
              return (
                <div
                  key={m.id}
                  onClick={() => {
                    setEditing(m)
                    setPreviewRes(null)
                    setTestRes(null)
                    setStatusMsg('')
                  }}
                  role="button"
                  tabIndex={0}
                  onKeyDown={(e) => e.key === 'Enter' && setEditing(m)}
                  className={`cursor-pointer rounded-xl border p-3 transition-colors ${
                    active
                      ? 'border-[var(--accent)] bg-[var(--accent-soft)]'
                      : 'border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] hover:border-[var(--border-strong)]'
                  }`}
                >
                  <div className="flex items-start justify-between gap-2">
                    <div className="min-w-0">
                      <div className="flex items-center gap-1.5 truncate text-[12.5px] font-semibold">
                        <span className="truncate">{m.name}</span>
                      </div>
                      <div className="mt-1.5 flex flex-wrap gap-1 text-[10px]">
                        <span className="rounded bg-[var(--bg-input)] px-1.5 py-0.5 text-[var(--ink-secondary)]">
                          {execBadge(m.execMode, m.pollIntervalSec)}
                        </span>
                        <span className="rounded bg-[var(--bg-input)] px-1.5 py-0.5 tabular-nums text-[var(--ink-secondary)]">
                          {m.defaultSize}
                        </span>
                        {m.kind === 'video' && (m.minDurationSec > 0 || m.maxDurationSec > 0) && (
                          <span className="rounded bg-amber-500/12 px-1.5 py-0.5 tabular-nums text-amber-700 dark:text-amber-400">
                            {m.minDurationSec || 1}–{m.maxDurationSec || m.defaultDurationSec || 15}s
                          </span>
                        )}
                        {m.useLLMAgent && (
                          <span className="rounded bg-[var(--accent)]/12 px-1.5 py-0.5 text-[var(--accent)]">Agent</span>
                        )}
                      </div>
                    </div>
                    <div className="flex shrink-0 items-center gap-0.5">
                      <button
                        type="button"
                        title={m.isDefault ? '当前默认模型' : '设为默认'}
                        onClick={(e) => {
                          e.stopPropagation()
                          handleSetDefault(m.id)
                        }}
                        className={`rounded p-1 hover:bg-black/5 dark:hover:bg-white/10 ${
                          m.isDefault ? 'text-amber-500' : 'text-[var(--ink-tertiary)]'
                        }`}
                      >
                        <Star className={`h-3.5 w-3.5 ${m.isDefault ? 'fill-amber-400' : ''}`} />
                      </button>
                      <button
                        type="button"
                        title="删除模型"
                        onClick={(e) => {
                          e.stopPropagation()
                          handleDelete(m.id)
                        }}
                        className="rounded p-1 text-[var(--ink-tertiary)] hover:bg-red-500/10 hover:text-red-500"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </div>
                  </div>
                </div>
              )
            })
          )}
        </div>

        {/* Right: Active model editor */}
        {editing ? (
          <div className="flex flex-col gap-4 rounded-2xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-5">
            <div className="grid grid-cols-1 gap-3 md:grid-cols-3">
              <div>
                <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">模型名称</label>
                <input value={editing.name} onChange={(e) => patch('name', e.target.value)} className="apple-input w-full px-3 py-1.5 text-[12.5px]" />
              </div>
              <div>
                <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">厂商标识</label>
                <AppleSelect
                  value={editing.vendor}
                  onChange={(v) => patch('vendor', v)}
                  options={[
                    { value: 'siliconflow', label: 'SiliconFlow' },
                    { value: 'grsai', label: 'Grsai API' },
                    { value: 'openai', label: 'OpenAI / 兼容' },
                    { value: 'kling', label: '可灵 Kling' },
                    { value: 'volcengine', label: '豆包 / 火山方舟' },
                    { value: 'dashscope', label: '阿里通义万相' },
                    { value: 'minimax', label: 'MiniMax 海螺' },
                    { value: 'custom', label: '自定义厂商' },
                  ]}
                />
              </div>
              <div>
                <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">调用协议模式</label>
                <AppleSelect
                  value={editing.execMode}
                  onChange={(v) => patch('execMode', v as MediaModel['execMode'])}
                  options={[
                    { value: 'sync', label: '同步直出 (sync)' },
                    { value: 'async_poll', label: '异步轮询 (async_poll)' },
                    { value: 'async_callback', label: '异步回调+轮询 (callback)' },
                  ]}
                />
              </div>
            </div>

            <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
              <div className="md:col-span-2">
                <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">提交任务接口地址 (Submit URL)</label>
                <input value={editing.submitURL} onChange={(e) => patch('submitURL', e.target.value)} placeholder="https://api.example.com/v1/videos/text2video" className="apple-input w-full px-3 py-1.5 font-mono text-[12px]" />
              </div>
              <div>
                <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">API Key</label>
                <input type="password" value={editing.apiKey} onChange={(e) => patch('apiKey', e.target.value)} placeholder="sk-..." className="apple-input w-full px-3 py-1.5 text-[12.5px]" />
              </div>
              <div>
                <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">自定义请求头 JSON（可选）</label>
                <input value={editing.headersJSON} onChange={(e) => patch('headersJSON', e.target.value)} placeholder='{"X-DashScope-Async":"enable"}' className="apple-input w-full px-3 py-1.5 font-mono text-[12px]" />
              </div>
            </div>

            {/* Async Poll + Webhook Callback section */}
            {editing.execMode !== 'sync' && (
              <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3">
                <div className="mb-2.5 flex items-center gap-1.5 text-[12px] font-semibold text-[var(--ink-primary)]">
                  <Webhook className="h-3.5 w-3.5 text-[var(--accent)]" />
                  异步回调与轮询配置
                </div>
                <div className="grid grid-cols-1 gap-3 md:grid-cols-4">
                  <div className="md:col-span-3">
                    <label className="mb-1 block text-[11px] text-[var(--ink-secondary)]">轮询状态地址模板（用 {'{{task_id}}'} 占位）</label>
                    <input value={editing.statusURLTemplate} onChange={(e) => patch('statusURLTemplate', e.target.value)} placeholder="https://api.example.com/v1/tasks/{{task_id}}" className="apple-input w-full px-2.5 py-1.5 font-mono text-[11.5px]" />
                  </div>
                  <div>
                    <label className="mb-1 block text-[11px] text-[var(--ink-secondary)]">轮询方法</label>
                    <AppleSelect
                      value={editing.statusMethod || 'GET'}
                      onChange={(v) => patch('statusMethod', v)}
                      options={[
                        { value: 'GET', label: 'GET' },
                        { value: 'POST', label: 'POST' },
                      ]}
                    />
                  </div>
                  {editing.statusMethod === 'POST' && (
                    <div className="md:col-span-4">
                      <label className="mb-1 block text-[11px] text-[var(--ink-secondary)]">POST 轮询体模板</label>
                      <input value={editing.statusBodyTemplate} onChange={(e) => patch('statusBodyTemplate', e.target.value)} placeholder='{"requestId":"{{task_id}}"}' className="apple-input w-full px-2.5 py-1.5 font-mono text-[11.5px]" />
                    </div>
                  )}
                  <div>
                    <label className="mb-1 block text-[11px] text-[var(--ink-secondary)]">轮询间隔（秒）</label>
                    <input type="number" min={1} max={60} value={editing.pollIntervalSec} onChange={(e) => patch('pollIntervalSec', Math.max(1, Number(e.target.value) || 3))} className="apple-input w-full px-2.5 py-1.5 tabular-nums text-[12px]" />
                  </div>
                  <div>
                    <label className="mb-1 block text-[11px] text-[var(--ink-secondary)]">最大超时（秒）</label>
                    <input type="number" min={15} max={900} value={editing.pollTimeoutSec} onChange={(e) => patch('pollTimeoutSec', Math.max(15, Number(e.target.value) || 240))} className="apple-input w-full px-2.5 py-1.5 tabular-nums text-[12px]" />
                  </div>
                  <div className="md:col-span-2">
                    <div className="mb-1 flex items-center justify-between text-[11px] text-[var(--ink-secondary)]">
                      <span>回调地址 Callback / Webhook URL</span>
                      {localWebhookBase && (
                        <button
                          type="button"
                          onClick={() => patch('callbackURL', `${localWebhookBase}/${editing.id || 'default'}`)}
                          className="text-[10.5px] font-medium text-[var(--accent)] hover:underline"
                        >
                          填入本机回调
                        </button>
                      )}
                    </div>
                    <input value={editing.callbackURL} onChange={(e) => patch('callbackURL', e.target.value)} placeholder={editing.execMode === 'async_callback' ? '留空自动启用本机临时回调监听' : '可选'} className="apple-input w-full px-2.5 py-1.5 font-mono text-[11.5px]" />
                  </div>
                </div>
              </div>
            )}

            {/* Mobile-first size & duration range */}
            <div className="grid grid-cols-1 gap-3 xl:grid-cols-[minmax(0,1fr)_minmax(0,1.15fr)]">
              <div>
                <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">默认手机端主流尺寸</label>
                <AppleSelect
                  value={editing.defaultSize}
                  onChange={(v) => patch('defaultSize', v)}
                  options={sizes.map((s) => ({ value: s.value, label: s.label }))}
                />
              </div>
              {editing.kind === 'video' ? (
                <div className="grid grid-cols-3 gap-2.5">
                  <div>
                    <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">默认秒数</label>
                    <input
                      type="number"
                      min={1}
                      max={120}
                      value={editing.defaultDurationSec || 5}
                      onChange={(e) => patch('defaultDurationSec', Math.max(1, Number(e.target.value) || 5))}
                      className="apple-input w-full px-3 py-1.5 tabular-nums text-[12.5px]"
                    />
                  </div>
                  <div>
                    <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">最低秒数</label>
                    <input
                      type="number"
                      min={1}
                      max={120}
                      value={editing.minDurationSec || 0}
                      onChange={(e) => patch('minDurationSec', Math.max(0, Number(e.target.value) || 0))}
                      placeholder="如 2"
                      className="apple-input w-full px-3 py-1.5 tabular-nums text-[12.5px]"
                    />
                  </div>
                  <div>
                    <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">最大秒数</label>
                    <input
                      type="number"
                      min={1}
                      max={300}
                      value={editing.maxDurationSec || 0}
                      onChange={(e) => patch('maxDurationSec', Math.max(0, Number(e.target.value) || 0))}
                      placeholder="如 45"
                      className="apple-input w-full px-3 py-1.5 tabular-nums text-[12.5px]"
                    />
                  </div>
                </div>
              ) : (
                <div className="flex items-end">
                  <label className="flex cursor-pointer items-center gap-2 pb-1.5 text-[12px] text-[var(--ink-primary)]">
                    <input type="checkbox" checked={editing.enabled} onChange={(e) => patch('enabled', e.target.checked)} className="h-3.5 w-3.5 accent-[var(--accent)]" />
                    启用该模型
                  </label>
                </div>
              )}
            </div>
            {editing.kind === 'video' && (
              <div className="-mt-1 flex flex-wrap items-center justify-between gap-2 text-[11.5px] text-[var(--ink-tertiary)]">
                <span>
                  允许时长区间将同步显示在「AI 生成」与「创作台」中，并自动钳制超出范围的请求
                </span>
                <label className="flex cursor-pointer items-center gap-2 text-[12px] text-[var(--ink-primary)]">
                  <input type="checkbox" checked={editing.enabled} onChange={(e) => patch('enabled', e.target.checked)} className="h-3.5 w-3.5 accent-[var(--accent)]" />
                  启用该模型
                </label>
              </div>
            )}

            {/* Custom JSON Template + LLM Assembly Agent */}
            <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3">
              <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                <label className="flex cursor-pointer items-center gap-1.5 text-[12px] font-semibold text-[var(--accent)]">
                  <input type="checkbox" checked={editing.useLLMAgent} onChange={(e) => patch('useLLMAgent', e.target.checked)} className="h-3.5 w-3.5 accent-[var(--accent)]" />
                  启用内置 LLM 参数拼装 Agent
                </label>
                {editing.useLLMAgent && (
                  <div className="flex items-center gap-2">
                    <span className="text-[11px] text-[var(--ink-secondary)]">驱动模型</span>
                    <AppleSelect
                      value={editing.agentLLMModelID || ''}
                      onChange={(v) => patch('agentLLMModelID', v)}
                      className="w-56"
                      options={[
                        { value: '', label: '跟随默认对话模型' },
                        ...availableLLMs.map((lm) => ({
                          value: lm.id,
                          label: lm.name,
                          hint: lm.model,
                        })),
                      ]}
                    />
                  </div>
                )}
              </div>
              <div className="mb-1.5 text-[11px] text-[var(--ink-secondary)]">
                自定义请求参数 JSON 模板（支持粘贴任意厂商 JSON，可用 {'{{prompt}}'} {'{{size}}'} {'{{aspect_ratio}}'} {'{{duration}}'} {'{{callback_url}}'}）
              </div>
              <textarea
                rows={7}
                value={editing.requestTemplateJSON}
                onChange={(e) => patch('requestTemplateJSON', e.target.value)}
                className="apple-input w-full resize-y px-3 py-2 font-mono text-[11.5px] leading-relaxed"
              />
            </div>

            <button
              type="button"
              onClick={() => setShowAdvanced((v) => !v)}
              className="self-start text-[11.5px] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]"
            >
              {showAdvanced ? '收起高级字段映射' : '展开响应字段提取映射 JSON（留空自动智能识别）'}
            </button>
            {showAdvanced && (
              <textarea
                rows={3}
                value={editing.responseMappingJSON}
                onChange={(e) => patch('responseMappingJSON', e.target.value)}
                placeholder='{"taskIdPath":"data.task_id","statusPath":"data.status","outputUrlPath":"data.video_url"}'
                className="apple-input w-full resize-y px-3 py-2 font-mono text-[11.5px]"
              />
            )}

            {/* Test & Save toolbar */}
            <div className="flex flex-wrap items-center gap-2 border-t border-[var(--border-hairline)] pt-3">
              <input
                value={testPrompt}
                onChange={(e) => setTestPrompt(e.target.value)}
                placeholder="测试提示词"
                className="apple-input min-w-[200px] flex-1 px-3 py-1.5 text-[12px]"
              />
              <button type="button" onClick={handlePreviewAgent} disabled={previewing} className="apple-btn-secondary flex items-center gap-1 px-3 py-1.5 text-[12px]">
                {previewing ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Wand2 className="h-3.5 w-3.5" />}
                Agent 试拼装
              </button>
              <button type="button" onClick={handleTestRun} disabled={testing} className="apple-btn-secondary flex items-center gap-1 px-3 py-1.5 text-[12px]">
                {testing ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Play className="h-3.5 w-3.5" />}
                实测调用
              </button>
              <button type="button" onClick={handleSave} disabled={saving} className="apple-btn-primary flex items-center gap-1 px-4 py-1.5 text-[12px]">
                {saving ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Save className="h-3.5 w-3.5" />}
                保存模型
              </button>
            </div>

            {statusMsg && (
              <div className="flex items-center gap-1.5 text-[12px] text-[var(--ink-secondary)]">
                {testRes?.ok && <CheckCircle2 className="h-3.5 w-3.5 text-[var(--status-green)]" />}
                <span>{statusMsg}</span>
              </div>
            )}

            {previewRes && (
              <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3">
                <div className="mb-1.5 flex items-center justify-between text-[11.5px]">
                  <span className="font-semibold text-[var(--accent)]">
                    {previewRes.usedAgent ? 'LLM Agent 智能拼装结果' : '模板确定性拼装结果'}
                  </span>
                  <span className="text-[var(--ink-tertiary)]">{previewRes.note}</span>
                </div>
                <pre className="max-h-48 overflow-auto rounded-lg bg-[var(--bg-input)] p-2.5 font-mono text-[11px] leading-relaxed">
                  {previewRes.assembledJSON}
                </pre>
              </div>
            )}

            {testRes?.ok && testRes.mediaURL && (
              <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card)] p-3.5">
                <div className="mb-2.5 flex flex-wrap items-center justify-between gap-2">
                  <span className="text-[12px] font-medium text-[var(--ink-secondary)]">
                    测试输出预览（{editing.kind === 'video' ? '点击按钮可全屏观看' : '点击图片可全屏放大'}）
                  </span>
                  <div className="flex flex-wrap items-center gap-2">
                    <button
                      type="button"
                      onClick={() => app()?.OpenAutoDownloadDir()}
                      className="apple-btn-secondary flex items-center gap-1.5 px-2.5 py-1 text-[11.5px]"
                    >
                      <FolderOpen className="h-3.5 w-3.5" />
                      打开自动下载目录
                    </button>
                    {testRes.filePath && (
                      <button
                        type="button"
                        onClick={() => app()?.OpenPathInExplorer(testRes.filePath)}
                        className="apple-btn-secondary flex items-center gap-1.5 px-2.5 py-1 text-[11.5px]"
                      >
                        定位文件
                      </button>
                    )}
                    <button
                      type="button"
                      onClick={() => setLightboxOpen(true)}
                      className="apple-btn-secondary flex items-center gap-1.5 px-2.5 py-1 text-[11.5px]"
                    >
                      <Maximize2 className="h-3.5 w-3.5" />
                      全屏看
                    </button>
                  </div>
                </div>
                {editing.kind === 'video' ? (
                  <video src={testRes.mediaURL} controls className="max-h-64 rounded-lg bg-black" />
                ) : (
                  <button
                    type="button"
                    onClick={() => setLightboxOpen(true)}
                    className="group relative inline-block cursor-zoom-in overflow-hidden rounded-lg border border-[var(--border-hairline)]"
                    title="点击全屏查看"
                  >
                    <img src={testRes.mediaURL} alt="模型测试输出" className="max-h-64 object-contain" />
                  </button>
                )}
              </div>
            )}
          </div>
        ) : (
          <div className="flex items-center justify-center rounded-2xl border border-dashed border-[var(--border-hairline)] p-10 text-[12.5px] text-[var(--ink-tertiary)]">
            请在左侧选择模型，或点击右上角「新建模型」
          </div>
        )}
      </div>

      <Lightbox
        open={lightboxOpen && Boolean(testRes?.mediaURL)}
        src={testRes?.mediaURL || ''}
        kind={editing?.kind === 'video' ? 'video' : 'image'}
        title={editing ? `${editing.name} · 测试输出` : '测试输出'}
        filePath={testRes?.filePath}
        onClose={() => setLightboxOpen(false)}
      />
    </section>
  )
}
