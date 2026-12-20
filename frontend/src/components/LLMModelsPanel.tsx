import { useEffect, useState } from 'react'
import {
  CheckCircle2,
  KeyRound,
  Loader2,
  Plus,
  RefreshCw,
  Save,
  Star,
  Trash2,
} from 'lucide-react'
import { app } from '../api'
import type { LLMModel, PresetItem } from '../types'

interface LLMModelsPanelProps {
  onModelsChanged?: (models: LLMModel[]) => void
}

function blankLLM(): LLMModel {
  return {
    id: '',
    name: '新对话模型',
    provider: 'custom',
    baseURL: '',
    apiKey: '',
    model: '',
    enabled: true,
    isDefault: false,
    createdAt: '',
    updatedAt: '',
  }
}

export function LLMModelsPanel({ onModelsChanged }: LLMModelsPanelProps) {
  const [presets, setPresets] = useState<PresetItem[]>([])
  const [models, setModels] = useState<LLMModel[]>([])
  const [editing, setEditing] = useState<LLMModel | null>(null)
  const [fetchedModels, setFetchedModels] = useState<string[]>([])

  const [fetching, setFetching] = useState(false)
  const [testing, setTesting] = useState(false)
  const [saving, setSaving] = useState(false)
  const [msg, setMsg] = useState('')
  const [isErr, setIsErr] = useState(false)

  async function reload(selectID?: string) {
    const list = (await app()?.ListLLMModels().catch(() => [])) || []
    setModels(list)
    onModelsChanged?.(list)
    if (selectID) {
      const hit = list.find((m) => m.id === selectID)
      if (hit) setEditing(hit)
    } else if (!editing) {
      setEditing(list[0] || blankLLM())
    }
  }

  useEffect(() => {
    app()?.GetLLMPresets().then((p) => p && setPresets(p)).catch(() => {})
    reload()
  }, [])

  function patch<K extends keyof LLMModel>(key: K, val: LLMModel[K]) {
    setEditing((prev) => (prev ? { ...prev, [key]: val } : prev))
    setMsg('')
    setIsErr(false)
  }

  async function handleFetchModels() {
    if (!editing?.baseURL.trim()) {
      setMsg('请先填写 Base URL（支持粘贴完整 /v1/chat/completions 地址）')
      setIsErr(true)
      return
    }
    setFetching(true)
    setMsg('')
    setIsErr(false)
    try {
      const list = await app()?.FetchLLMModels(editing.baseURL, editing.apiKey)
      if (list && list.length > 0) {
        setFetchedModels(list)
        if (!editing.model.trim()) {
          patch('model', list[0])
          if (!editing.name.trim() || editing.name === '新对话模型') {
            patch('name', list[0])
          }
        }
        setMsg(`已获取 ${list.length} 个可用模型，点击下方标签即可一键选中`)
      } else {
        setMsg('接口未返回任何可用模型')
        setIsErr(true)
      }
    } catch (e) {
      setMsg('获取模型列表失败：' + String(e))
      setIsErr(true)
    } finally {
      setFetching(false)
    }
  }

  async function handleTest() {
    if (!editing) return
    setTesting(true)
    setMsg('')
    setIsErr(false)
    try {
      const res = await app()?.TestLLM(editing.baseURL, editing.apiKey, editing.model)
      setMsg(res || '连接成功')
    } catch (e) {
      setMsg('连接失败：' + String(e))
      setIsErr(true)
    } finally {
      setTesting(false)
    }
  }

  async function handleSave() {
    if (!editing) return
    setSaving(true)
    setMsg('')
    setIsErr(false)
    try {
      const saved = await app()?.SaveLLMModel(editing)
      if (saved) {
        await reload(saved.id)
        setMsg(`已保存对话模型「${saved.name}」`)
      }
    } catch (e) {
      setMsg('保存失败：' + String(e))
      setIsErr(true)
    } finally {
      setSaving(false)
    }
  }

  async function handleSetDefault(id: string) {
    await app()?.SetDefaultLLMModel(id)
    await reload(id)
    setMsg('已设为默认对话模型')
    setIsErr(false)
  }

  async function handleDelete(id: string) {
    await app()?.DeleteLLMModel(id)
    const next = models.filter((m) => m.id !== id)
    setEditing(next[0] || blankLLM())
    await reload()
    setMsg('已删除模型')
    setIsErr(false)
  }

  return (
    <section className="apple-card p-6">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2.5">
          <KeyRound className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
          <div>
            <h2 className="text-[14.5px] font-semibold">AI 对话模型中心</h2>
            <p className="text-[11.5px] text-[var(--ink-secondary)]">
              星标默认模型用于文案/分镜/动画；每个生图和视频模型可单独指定 LLM 驱动参数拼装
            </p>
          </div>
        </div>
        <button
          type="button"
          onClick={() => {
            setEditing(blankLLM())
            setFetchedModels([])
            setMsg('填入地址和密钥后，可点「获取模型」拉取列表')
            setIsErr(false)
          }}
          className="apple-btn-primary flex items-center gap-1 px-3 py-1.5 text-[12px]"
        >
          <Plus className="h-3.5 w-3.5" />
          新建对话模型
        </button>
      </div>

      <div className="grid grid-cols-1 gap-5 lg:grid-cols-[290px_minmax(0,1fr)]">
        {/* Left list */}
        <div className="flex max-h-[420px] flex-col gap-2 overflow-y-auto pr-1">
          {models.length === 0 ? (
            <div className="rounded-xl border border-dashed border-[var(--border-hairline)] p-5 text-center text-[12px] text-[var(--ink-tertiary)]">
              暂无已保存的对话模型，右侧填写后保存即可
            </div>
          ) : (
            models.map((m) => {
              const active = editing?.id === m.id && m.id !== ''
              return (
                <div
                  key={m.id}
                  onClick={() => {
                    setEditing(m)
                    setFetchedModels([])
                    setMsg('')
                    setIsErr(false)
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
                      <div className="truncate text-[12.5px] font-semibold">{m.name}</div>
                      <div className="mt-1 truncate font-mono text-[10.5px] text-[var(--ink-secondary)]">{m.model}</div>
                    </div>
                    <div className="flex shrink-0 items-center gap-0.5">
                      <button
                        type="button"
                        title={m.isDefault ? '当前默认对话模型' : '设为默认'}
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
                        title="删除"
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

        {/* Right editor */}
        {editing && (
          <div className="flex flex-col gap-3.5 rounded-2xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-5">
            <div className="flex flex-wrap gap-1.5">
              {presets.map((p) => (
                <button
                  key={p.id}
                  type="button"
                  onClick={() =>
                    setEditing((prev) =>
                      prev
                        ? {
                            ...prev,
                            provider: p.id,
                            baseURL: p.baseURL || prev.baseURL,
                            model: p.model || prev.model,
                            name: prev.id ? prev.name : p.name,
                          }
                        : prev,
                    )
                  }
                  className={`rounded-full px-2.5 py-0.5 text-[11.5px] font-medium transition-colors ${
                    editing.provider === p.id
                      ? 'bg-[var(--accent)] text-white'
                      : 'bg-[var(--bg-input)] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                  }`}
                >
                  {p.name}
                </button>
              ))}
            </div>

            <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
              <div>
                <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">配置备注名</label>
                <input
                  value={editing.name}
                  onChange={(e) => patch('name', e.target.value)}
                  placeholder="例如：DeepSeek V4 主力"
                  className="apple-input w-full px-3 py-1.5 text-[12.5px]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">API Key</label>
                <input
                  type="password"
                  value={editing.apiKey}
                  onChange={(e) => patch('apiKey', e.target.value)}
                  placeholder="sk-..."
                  className="apple-input w-full px-3 py-1.5 text-[12.5px]"
                />
              </div>
              <div className="md:col-span-2">
                <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">Base URL（自动兼容 /v1 或完整 /v1/chat/completions）</label>
                <input
                  value={editing.baseURL}
                  onChange={(e) => patch('baseURL', e.target.value)}
                  placeholder="http://host:port/v1"
                  className="apple-input w-full px-3 py-1.5 font-mono text-[12px]"
                />
              </div>
              <div className="md:col-span-2">
                <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">模型 ID</label>
                <div className="flex gap-2">
                  <input
                    value={editing.model}
                    onChange={(e) => patch('model', e.target.value)}
                    placeholder="点击右侧「获取模型」自动拉取或手填"
                    className="apple-input flex-1 px-3 py-1.5 font-mono text-[12px]"
                  />
                  <button
                    type="button"
                    disabled={fetching}
                    onClick={handleFetchModels}
                    className="apple-btn-secondary flex shrink-0 items-center gap-1.5 px-3 py-1.5 text-[12px]"
                  >
                    <RefreshCw className={`h-3.5 w-3.5 ${fetching ? 'animate-spin' : ''}`} />
                    获取模型
                  </button>
                </div>
              </div>
            </div>

            {fetchedModels.length > 0 && (
              <div className="flex flex-wrap gap-1.5 rounded-xl bg-[var(--bg-card)] p-2.5">
                {fetchedModels.map((id) => (
                  <button
                    key={id}
                    type="button"
                    onClick={() => {
                      patch('model', id)
                      if (!editing.name.trim() || editing.name === '新对话模型') {
                        patch('name', id)
                      }
                    }}
                    className={`rounded-lg px-2.5 py-1 font-mono text-[11px] transition-colors ${
                      editing.model === id
                        ? 'bg-[var(--accent)] text-white'
                        : 'bg-[var(--bg-input)] text-[var(--ink-primary)] hover:bg-[var(--bg-hover)]'
                    }`}
                  >
                    {id}
                  </button>
                ))}
              </div>
            )}

            <div className="flex flex-wrap items-center gap-2 border-t border-[var(--border-hairline)] pt-3">
              <button
                type="button"
                onClick={handleTest}
                disabled={testing}
                className="apple-btn-secondary flex items-center gap-1 px-3 py-1.5 text-[12px]"
              >
                {testing && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
                测试连通性
              </button>
              <button
                type="button"
                onClick={handleSave}
                disabled={saving}
                className="apple-btn-primary flex items-center gap-1 px-4 py-1.5 text-[12px]"
              >
                {saving ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Save className="h-3.5 w-3.5" />}
                保存对话模型
              </button>
              {msg && (
                <span className={`flex items-center gap-1 text-[12px] ${isErr ? 'text-red-500' : 'text-[var(--ink-secondary)]'}`}>
                  {!isErr && msg.includes('成功') && <CheckCircle2 className="h-3.5 w-3.5 text-[var(--status-green)]" />}
                  {msg}
                </span>
              )}
            </div>
          </div>
        )}
      </div>
    </section>
  )
}
