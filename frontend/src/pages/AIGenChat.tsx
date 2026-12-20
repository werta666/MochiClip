import { useEffect, useMemo, useRef, useState } from 'react'
import {
  AlertCircle,
  Check,
  ChevronDown,
  Film,
  FolderOpen,
  Image as ImageIcon,
  Layers,
  Loader2,
  Maximize2,
  Music2,
  Plus,
  RotateCcw,
  Sparkles,
  Trash2,
  Video,
  X,
} from 'lucide-react'
import { app, onEvent } from '../api'
import { Lightbox } from '../components/Lightbox'
import type {
  AIGenMessageDTO,
  AIGenTaskRequest,
  CopySkill,
  MediaModel,
  MediaRefDTO,
  MediaRefInput,
  SizePreset,
} from '../types'

interface AIGenChatProps {
  onGoSettings: () => void
}

interface StoredRef {
  kind: 'image' | 'video' | 'audio'
  name: string
  path?: string
  order?: number
}

interface LightboxState {
  open: boolean
  src: string
  kind: 'image' | 'video'
  title: string
  filePath?: string
}

interface PillOption {
  value: string
  label: string
  triggerLabel?: string
  hint?: string
}

interface PillSelectProps {
  value: string
  options: PillOption[]
  onChange: (value: string) => void
  placeholder: string
  openUp?: boolean
  menuWidthClass?: string
}

function PillSelect({
  value,
  options,
  onChange,
  placeholder,
  openUp = true,
  menuWidthClass = 'w-60',
}: PillSelectProps) {
  const [open, setOpen] = useState(false)
  const rootRef = useRef<HTMLDivElement | null>(null)
  const current = options.find((o) => o.value === value)

  useEffect(() => {
    if (!open) return
    function onDocClick(e: MouseEvent) {
      if (rootRef.current && !rootRef.current.contains(e.target as Node)) setOpen(false)
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('mousedown', onDocClick)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onDocClick)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  return (
    <div ref={rootRef} className="relative">
      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        className="flex h-8 max-w-[190px] items-center gap-1 rounded-full border border-[var(--border-hairline)] bg-[var(--bg-input)] px-3 text-[12px] font-medium text-[var(--ink-primary)] transition-colors hover:border-[var(--border-strong)] hover:bg-[var(--bg-hover)]"
      >
        <span className="truncate">{current?.triggerLabel || current?.label || placeholder}</span>
        <ChevronDown
          className={`h-3 w-3 shrink-0 text-[var(--ink-tertiary)] transition-transform ${open ? 'rotate-180' : ''}`}
          strokeWidth={1.9}
        />
      </button>

      {open && (
        <div
          className={`absolute left-0 z-50 max-h-60 ${menuWidthClass} overflow-y-auto rounded-xl border border-[var(--border-strong)] bg-[var(--bg-card)] p-1 ${
            openUp ? 'bottom-full mb-1.5' : 'top-full mt-1.5'
          }`}
          style={{ boxShadow: 'var(--shadow-float)' }}
        >
          {options.map((opt) => {
            const active = opt.value === value
            return (
              <button
                key={opt.value}
                type="button"
                onClick={() => {
                  onChange(opt.value)
                  setOpen(false)
                }}
                className={`flex w-full items-center justify-between gap-2 rounded-lg px-2.5 py-1.5 text-left text-[12px] transition-colors ${
                  active
                    ? 'bg-[#0891b2] text-white'
                    : 'text-[var(--ink-primary)] hover:bg-[var(--bg-hover)]'
                }`}
              >
                <div className="min-w-0">
                  <div className="truncate font-medium">{opt.label}</div>
                  {opt.hint && (
                    <div className={`truncate text-[10.5px] ${active ? 'text-white/80' : 'text-[var(--ink-tertiary)]'}`}>
                      {opt.hint}
                    </div>
                  )}
                </div>
                {active && <Check className="h-3.5 w-3.5 shrink-0" strokeWidth={2.2} />}
              </button>
            )
          })}
        </div>
      )}
    </div>
  )
}

const FALLBACK_SIZES: SizePreset[] = [
  { value: '1080x1920', label: '1080×1920 (9:16 竖屏高清)', aspectRatio: '9:16', width: 1080, height: 1920, category: 'portrait' },
  { value: '768x1344', label: '768×1344 (9:16 竖屏)', aspectRatio: '9:16', width: 768, height: 1344, category: 'portrait' },
  { value: '1080x1440', label: '1080×1440 (3:4 小红书)', aspectRatio: '3:4', width: 1080, height: 1440, category: 'portrait' },
  { value: '768x1024', label: '768×1024 (3:4 标准)', aspectRatio: '3:4', width: 768, height: 1024, category: 'portrait' },
  { value: '1024x1024', label: '1024×1024 (1:1 方形)', aspectRatio: '1:1', width: 1024, height: 1024, category: 'square' },
  { value: '1280x720', label: '1280×720 (16:9 横屏)', aspectRatio: '16:9', width: 1280, height: 720, category: 'landscape' },
]

const STARTER_PROMPTS: Record<'image' | 'video', { short: string; full: string }[]> = {
  image: [
    { short: '晨光咖啡桌面', full: '极简奶油风桌面咖啡杯与晨光百叶窗阴影，竖屏摄影质感，景深柔和' },
    { short: '@图片1 雨夜街头', full: '将 @图片1 的主体置于雨夜霓虹东京街头，电影级冷暖对比光效' },
  ],
  video: [
    { short: '阳光花瓶慢推', full: '镜头缓缓推近窗台上的白色陶瓷花瓶，阳光尘埃缓慢漂浮，氛围宁静治愈' },
    { short: '@图片1 樱花回头', full: '参考 @图片1 的角色形象，在樱花街道回头微笑，微风吹动发丝，电影慢镜头' },
  ],
}

function getDurationBounds(model?: MediaModel): { min: number; max: number } {
  const min = model?.minDurationSec && model.minDurationSec > 0 ? model.minDurationSec : 1
  const max = model?.maxDurationSec && model.maxDurationSec > 0 ? Math.max(min, model.maxDurationSec) : Math.max(min, 45)
  return { min, max }
}

function clampDuration(val: number, min: number, max: number): number {
  const n = Number.isFinite(val) ? Math.round(val) : min
  return Math.max(min, Math.min(max, n))
}

function toRefInput(ref: MediaRefDTO): MediaRefInput {
  return { kind: ref.kind, name: ref.name, path: ref.path }
}

function parseInputRefs(raw: string): StoredRef[] {
  if (!raw) return []
  try {
    const parsed = JSON.parse(raw)
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

function formatModeLabel(execMode?: MediaModel['execMode']): string {
  if (execMode === 'sync') return '同步'
  if (execMode === 'async_callback') return '回调+轮询'
  return '轮询'
}

function sortMessagesAsc(list: AIGenMessageDTO[]): AIGenMessageDTO[] {
  return [...list].sort((a, b) => (a.createdAt || '').localeCompare(b.createdAt || ''))
}

function renderPromptWithMentions(text: string) {
  const parts = text.split(/(@(?:图片|图|image)\d+)/gi)
  return parts.map((part, idx) =>
    /^@(?:图片|图|image)\d+$/i.test(part) ? (
      <span
        key={idx}
        className="mx-0.5 inline-block rounded-md bg-[#0891b2]/15 px-1.5 py-0.5 font-medium text-[#0891b2] dark:text-[#22d3ee]"
      >
        {part}
      </span>
    ) : (
      <span key={idx}>{part}</span>
    ),
  )
}

export function AIGenChat({ onGoSettings }: AIGenChatProps) {
  const [mode, setMode] = useState<'image' | 'video'>('image')
  const [imageModels, setImageModels] = useState<MediaModel[]>([])
  const [videoModels, setVideoModels] = useState<MediaModel[]>([])
  const [selectedImageModelID, setSelectedImageModelID] = useState('')
  const [selectedVideoModelID, setSelectedVideoModelID] = useState('')
  const [sizes, setSizes] = useState<SizePreset[]>(FALLBACK_SIZES)
  const [size, setSize] = useState('1080x1920')
  const [durationStr, setDurationStr] = useState('5')
  const [copySkills, setCopySkills] = useState<CopySkill[]>([])
  const [copySkillID, setCopySkillID] = useState('')

  const [messages, setMessages] = useState<AIGenMessageDTO[]>([])
  const [logs, setLogs] = useState<Record<string, string>>({})

  const [prompt, setPrompt] = useState('')
  const [firstLastMode, setFirstLastMode] = useState(false)
  const [refImages, setRefImages] = useState<MediaRefDTO[]>([])
  const [refVideos, setRefVideos] = useState<MediaRefDTO[]>([])
  const [refAudios, setRefAudios] = useState<MediaRefDTO[]>([])
  const [firstFrame, setFirstFrame] = useState<MediaRefDTO | null>(null)
  const [lastFrame, setLastFrame] = useState<MediaRefDTO | null>(null)

  const [assetMenuOpen, setAssetMenuOpen] = useState(false)
  const [uploading, setUploading] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [confirmClear, setConfirmClear] = useState(false)
  const [errorMsg, setErrorMsg] = useState('')
  const [lightbox, setLightbox] = useState<LightboxState>({ open: false, src: '', kind: 'image', title: '' })

  // @mention state
  const [mentionQuery, setMentionQuery] = useState<string | null>(null)
  const [mentionStart, setMentionStart] = useState(-1)
  const [mentionIndex, setMentionIndex] = useState(0)

  const textareaRef = useRef<HTMLTextAreaElement | null>(null)
  const scrollEndRef = useRef<HTMLDivElement | null>(null)
  const clearTimerRef = useRef<number | null>(null)
  const assetMenuRef = useRef<HTMLDivElement | null>(null)

  const isEmpty = messages.length === 0
  const activeModels = mode === 'image' ? imageModels : videoModels
  const activeModelID = mode === 'image' ? selectedImageModelID : selectedVideoModelID
  const activeModel = activeModels.find((m) => m.id === activeModelID) || activeModels[0]
  const durBounds = getDurationBounds(mode === 'video' ? activeModel : undefined)
  const supportsMentions = mode === 'image' || !firstLastMode

  const mentionOptions = useMemo(() => {
    if (mentionQuery === null || !supportsMentions || refImages.length === 0) return []
    const q = mentionQuery.toLowerCase()
    return refImages
      .map((img, i) => ({ index: i + 1, label: `图片${i + 1}`, img }))
      .filter(
        ({ index, label, img }) =>
          !q ||
          label.includes(q) ||
          String(index).includes(q) ||
          img.name.toLowerCase().includes(q),
      )
  }, [mentionQuery, supportsMentions, refImages])

  useEffect(() => {
    app()?.ListMediaModels('image').then((ms) => {
      if (!ms) return
      const list = ms.some((m) => m.enabled) ? ms.filter((m) => m.enabled) : ms
      setImageModels(list)
      if (list.length > 0) {
        const def = list.find((m) => m.isDefault) || list[0]
        setSelectedImageModelID(def.id)
        if (def.defaultSize) setSize(def.defaultSize)
      }
    }).catch(() => {})

    app()?.ListMediaModels('video').then((ms) => {
      if (!ms) return
      const list = ms.some((m) => m.enabled) ? ms.filter((m) => m.enabled) : ms
      setVideoModels(list)
      if (list.length > 0) {
        const def = list.find((m) => m.isDefault) || list[0]
        setSelectedVideoModelID(def.id)
        const bounds = getDurationBounds(def)
        setDurationStr(String(clampDuration(def.defaultDurationSec || bounds.min, bounds.min, bounds.max)))
      }
    }).catch(() => {})

    app()?.GetMobileSizes().then((list) => {
      if (list && list.length > 0) setSizes(list)
    }).catch(() => {})

    app()?.ListAIGenMessages().then((list) => {
      if (list) setMessages(sortMessagesAsc(list))
    }).catch(() => {})

    app()?.ListCopySkills().then((list) => {
      if (list) setCopySkills(list)
    }).catch(() => {})
  }, [])

  useEffect(() => {
    const offUpdate = onEvent<AIGenMessageDTO>('aigen:updated', (msg) => {
      if (!msg?.id) return
      setMessages((prev) => {
        const idx = prev.findIndex((m) => m.id === msg.id)
        if (idx === -1) return sortMessagesAsc([...prev, msg])
        const next = [...prev]
        next[idx] = msg
        return next
      })
      if (msg.status !== 'running') {
        setLogs((prev) => {
          if (!(msg.id in prev)) return prev
          const copy = { ...prev }
          delete copy[msg.id]
          return copy
        })
      }
    })
    const offLog = onEvent<{ id: string; line: string }>('aigen:log', (evt) => {
      if (!evt?.id) return
      setLogs((prev) => ({ ...prev, [evt.id]: evt.line }))
    })
    return () => {
      offUpdate()
      offLog()
    }
  }, [])

  useEffect(() => {
    if (!isEmpty) {
      scrollEndRef.current?.scrollIntoView({ behavior: 'auto' })
    }
  }, [messages.length, isEmpty])

  useEffect(() => {
    if (!assetMenuOpen) return
    function onDocClick(e: MouseEvent) {
      if (assetMenuRef.current && !assetMenuRef.current.contains(e.target as Node)) setAssetMenuOpen(false)
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') setAssetMenuOpen(false)
    }
    document.addEventListener('mousedown', onDocClick)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onDocClick)
      document.removeEventListener('keydown', onKey)
    }
  }, [assetMenuOpen])

  useEffect(() => {
    return () => {
      if (clearTimerRef.current !== null) window.clearTimeout(clearTimerRef.current)
    }
  }, [])

  function handleModeSwitch(nextMode: 'image' | 'video') {
    setMode(nextMode)
    setErrorMsg('')
    setMentionQuery(null)
    setAssetMenuOpen(false)
    const nextList = nextMode === 'image' ? imageModels : videoModels
    const nextID = nextMode === 'image' ? selectedImageModelID : selectedVideoModelID
    const chosen = nextList.find((m) => m.id === nextID) || nextList[0]
    if (chosen) {
      if (chosen.defaultSize) setSize(chosen.defaultSize)
      if (nextMode === 'video') {
        const bounds = getDurationBounds(chosen)
        setDurationStr((prev) => String(clampDuration(Number(prev) || chosen.defaultDurationSec || bounds.min, bounds.min, bounds.max)))
      }
    }
  }

  function handleModelChange(id: string) {
    if (mode === 'image') {
      setSelectedImageModelID(id)
      const m = imageModels.find((x) => x.id === id)
      if (m?.defaultSize) setSize(m.defaultSize)
    } else {
      setSelectedVideoModelID(id)
      const m = videoModels.find((x) => x.id === id)
      if (m) {
        if (m.defaultSize) setSize(m.defaultSize)
        const bounds = getDurationBounds(m)
        const cur = Number(durationStr) || m.defaultDurationSec || bounds.min
        setDurationStr(String(clampDuration(cur, bounds.min, bounds.max)))
      }
    }
  }

  function syncMentionFromCaret(value: string, caret: number) {
    if (!supportsMentions || refImages.length === 0) {
      setMentionQuery(null)
      return
    }
    const before = value.slice(0, caret)
    const match = before.match(/@([^@\s]*)$/)
    if (!match) {
      setMentionQuery(null)
      return
    }
    setMentionStart(caret - match[0].length)
    setMentionQuery(match[1])
    setMentionIndex(0)
  }

  function insertTextAtCaret(snippet: string, replaceFrom?: number) {
    const el = textareaRef.current
    const start = replaceFrom !== undefined ? replaceFrom : el?.selectionStart ?? prompt.length
    const end = el?.selectionEnd ?? prompt.length
    const next = prompt.slice(0, start) + snippet + prompt.slice(end)
    setPrompt(next)
    setMentionQuery(null)
    setMentionStart(-1)
    requestAnimationFrame(() => {
      if (!el) return
      const pos = start + snippet.length
      el.focus()
      el.setSelectionRange(pos, pos)
    })
  }

  function handlePromptChange(value: string, caret: number) {
    setPrompt(value)
    syncMentionFromCaret(value, caret)
  }

  function handlePromptKeyDown(e: React.KeyboardEvent<HTMLTextAreaElement>) {
    if (mentionOptions.length > 0) {
      if (e.key === 'ArrowDown') {
        e.preventDefault()
        setMentionIndex((i) => (i + 1) % mentionOptions.length)
        return
      }
      if (e.key === 'ArrowUp') {
        e.preventDefault()
        setMentionIndex((i) => (i - 1 + mentionOptions.length) % mentionOptions.length)
        return
      }
      if (e.key === 'Enter' || e.key === 'Tab') {
        e.preventDefault()
        const pick = mentionOptions[mentionIndex] || mentionOptions[0]
        if (pick) insertTextAtCaret(`@${pick.label} `, mentionStart)
        return
      }
      if (e.key === 'Escape') {
        e.preventDefault()
        setMentionQuery(null)
        return
      }
    }
    if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) {
      e.preventDefault()
      handleSubmit()
    }
  }

  async function pickRefs(kind: 'image' | 'video' | 'audio', target?: 'first' | 'last') {
    const api = app()
    if (!api) return
    setAssetMenuOpen(false)
    setErrorMsg('')
    try {
      const paths = await api.SelectMediaFiles(kind)
      if (!paths || paths.length === 0) return
      setUploading(true)
      const picked = target ? [paths[0]] : paths
      const refs = await api.ImportMediaRefs(picked, kind)
      if (!refs || refs.length === 0) return
      if (target === 'first') {
        setFirstFrame(refs[0])
      } else if (target === 'last') {
        setLastFrame(refs[0])
      } else if (kind === 'image') {
        setRefImages((prev) => [...prev, ...refs])
      } else if (kind === 'video') {
        setRefVideos((prev) => [...prev, ...refs])
      } else {
        setRefAudios((prev) => [...prev, ...refs])
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setUploading(false)
    }
  }

  async function handleSubmit() {
    const api = app()
    if (!api || submitting) return
    const trimmed = prompt.trim()
    if (!activeModel) {
      setErrorMsg(`请先在「偏好设置 → AI 模型」配置${mode === 'image' ? '生图' : '视频'}模型`)
      return
    }
    if (!trimmed) {
      setErrorMsg('请输入提示词')
      return
    }
    if (mode === 'video' && firstLastMode && !firstFrame) {
      setErrorMsg('首尾帧模式请至少上传首帧图片')
      return
    }

    const finalDuration =
      mode === 'video'
        ? clampDuration(Number(durationStr) || activeModel.defaultDurationSec || durBounds.min, durBounds.min, durBounds.max)
        : 0
    if (mode === 'video') setDurationStr(String(finalDuration))

    const useFirstLast = mode === 'video' && firstLastMode
    const req: AIGenTaskRequest = {
      mode,
      modelID: activeModel.id,
      copySkillID: copySkillID || undefined,
      prompt: trimmed,
      size,
      durationSec: finalDuration,
      firstLastMode: useFirstLast,
      images: useFirstLast ? [] : refImages.map(toRefInput),
      videos: mode === 'video' && !useFirstLast ? refVideos.map(toRefInput) : [],
      audios: mode === 'video' && !useFirstLast ? refAudios.map(toRefInput) : [],
      firstFrame: useFirstLast && firstFrame ? toRefInput(firstFrame) : null,
      lastFrame: useFirstLast && lastFrame ? toRefInput(lastFrame) : null,
    }

    setErrorMsg('')
    setSubmitting(true)
    try {
      const created = await api.StartAIGenTask(req)
      if (created) {
        setMessages((prev) => (prev.some((m) => m.id === created.id) ? prev : sortMessagesAsc([...prev, created])))
      }
      setPrompt('')
      setMentionQuery(null)
      requestAnimationFrame(() => scrollEndRef.current?.scrollIntoView({ behavior: 'auto' }))
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setSubmitting(false)
    }
  }

  async function handleClearAll() {
    if (!confirmClear) {
      setConfirmClear(true)
      if (clearTimerRef.current !== null) window.clearTimeout(clearTimerRef.current)
      clearTimerRef.current = window.setTimeout(() => setConfirmClear(false), 3000)
      return
    }
    setConfirmClear(false)
    await app()?.ClearAIGenMessages().catch((e) => setErrorMsg(String(e)))
    setMessages([])
    setLogs({})
  }

  async function handleDeleteOne(id: string) {
    await app()?.DeleteAIGenMessage(id).catch((e) => setErrorMsg(String(e)))
    setMessages((prev) => prev.filter((m) => m.id !== id))
    setLogs((prev) => {
      if (!(id in prev)) return prev
      const next = { ...prev }
      delete next[id]
      return next
    })
  }

  function handleReuse(msg: AIGenMessageDTO) {
    setMode(msg.mode)
    setPrompt(msg.prompt)
    if (msg.size) setSize(msg.size)
    if (msg.mode === 'image') {
      if (imageModels.some((m) => m.id === msg.modelID)) setSelectedImageModelID(msg.modelID)
    } else {
      if (videoModels.some((m) => m.id === msg.modelID)) setSelectedVideoModelID(msg.modelID)
      const chosen = videoModels.find((m) => m.id === msg.modelID) || videoModels[0]
      const bounds = getDurationBounds(chosen)
      setDurationStr(String(clampDuration(msg.durationSec || bounds.min, bounds.min, bounds.max)))
      setFirstLastMode(Boolean(msg.firstLastMode))
    }
    requestAnimationFrame(() => textareaRef.current?.focus())
  }

  const sizeOptions: PillOption[] = useMemo(() => {
    const base: PillOption[] = sizes.map((s) => ({
      value: s.value,
      label: s.label,
      triggerLabel: s.aspectRatio || s.value,
      hint: s.value,
    }))
    if (size && !base.some((o) => o.value === size)) {
      base.unshift({ value: size, label: size, triggerLabel: size, hint: '当前' })
    }
    return base
  }, [sizes, size])

  const modelOptions: PillOption[] = activeModels.map((m) => {
    if (mode === 'video') {
      const { min, max } = getDurationBounds(m)
      return {
        value: m.id,
        label: `${m.name} [${min}–${max} 秒]`,
        triggerLabel: m.name,
        hint: `${formatModeLabel(m.execMode)} · 允许时长 ${min}–${max} 秒`,
      }
    }
    return {
      value: m.id,
      label: m.name,
      triggerLabel: m.name,
      hint: `${formatModeLabel(m.execMode)}${m.defaultSize ? ` · ${m.defaultSize}` : ''}`,
    }
  })

  const hasRefChips =
    supportsMentions &&
    (refImages.length > 0 || (mode === 'video' && (refVideos.length > 0 || refAudios.length > 0)))

  const composerCard = (
    <div
      className="relative w-full rounded-[20px] border border-[var(--border-hairline)] bg-[var(--bg-card)] px-4 pb-3 pt-4"
      style={{ boxShadow: 'var(--shadow-float)' }}
    >
      {/* Delicate top accent highlight line */}
      <span
        aria-hidden="true"
        className="pointer-events-none absolute -top-px left-10 right-10 h-px"
        style={{
          background: 'linear-gradient(90deg, transparent, #06b6d4, #6366f1, #f59e0b, transparent)',
        }}
      />

      {errorMsg && (
        <div className="mb-2.5 flex items-center gap-2 rounded-lg bg-red-500/10 px-3 py-1.5 text-[12px] text-red-600 dark:text-red-400">
          <AlertCircle className="h-3.5 w-3.5 shrink-0" />
          <span className="flex-1 break-all">{errorMsg}</span>
          <button type="button" onClick={() => setErrorMsg('')} className="text-[11px] opacity-75 hover:opacity-100">
            关闭
          </button>
        </div>
      )}

      {/* Top Row: Compact Square Asset Tile(s) + Spacious Borderless Textarea */}
      <div className="flex items-start gap-3.5">
        {mode === 'video' && firstLastMode ? (
          <div className="flex shrink-0 items-center gap-2 pt-0.5">
            {[
              { key: 'first' as const, label: '首帧', item: firstFrame, clear: () => setFirstFrame(null) },
              { key: 'last' as const, label: '尾帧', item: lastFrame, clear: () => setLastFrame(null) },
            ].map((slot) => (
              <div key={slot.key} className="relative h-[68px] w-[68px]">
                {slot.item ? (
                  <>
                    <button
                      type="button"
                      onClick={() => pickRefs('image', slot.key)}
                      title={`更换${slot.label}：${slot.item.name}`}
                      className="h-full w-full overflow-hidden rounded-2xl border border-[var(--border-strong)] bg-[var(--bg-input)]"
                    >
                      <img src={slot.item.previewURL} alt={slot.label} className="h-full w-full object-cover" />
                    </button>
                    <span className="pointer-events-none absolute bottom-1 left-1 rounded bg-black/70 px-1 py-0.5 text-[9.5px] font-medium leading-none text-white">
                      {slot.label}
                    </span>
                    <button
                      type="button"
                      onClick={slot.clear}
                      title={`移除${slot.label}`}
                      className="absolute -right-1.5 -top-1.5 flex h-5 w-5 items-center justify-center rounded-full border border-[var(--border-hairline)] bg-[var(--bg-card)] text-[var(--ink-secondary)] hover:text-red-500"
                    >
                      <X className="h-3 w-3" />
                    </button>
                  </>
                ) : (
                  <button
                    type="button"
                    disabled={uploading}
                    onClick={() => pickRefs('image', slot.key)}
                    className="flex h-full w-full flex-col items-center justify-center gap-1 rounded-2xl border border-dashed border-[var(--border-strong)] bg-[var(--bg-input)] text-[11px] font-medium text-[var(--ink-secondary)] transition-colors hover:border-[#0891b2] hover:text-[var(--ink-primary)]"
                  >
                    <Plus className="h-4 w-4 text-[var(--ink-tertiary)]" strokeWidth={1.8} />
                    <span>{slot.label}</span>
                  </button>
                )}
              </div>
            ))}
          </div>
        ) : (
          <div ref={assetMenuRef} className="relative shrink-0 pt-0.5">
            <button
              type="button"
              disabled={uploading}
              onClick={() => {
                if (mode === 'image') {
                  pickRefs('image')
                } else {
                  setAssetMenuOpen((v) => !v)
                }
              }}
              title={mode === 'image' ? '添加参考图（支持多选）' : '添加参考素材'}
              className="flex h-[68px] w-[68px] -rotate-2 flex-col items-center justify-center gap-1 rounded-2xl border border-[var(--border-strong)] bg-[var(--bg-input)] text-[11px] font-medium text-[var(--ink-secondary)] transition-transform hover:rotate-0 hover:text-[var(--ink-primary)]"
            >
              {uploading ? (
                <Loader2 className="h-4 w-4 animate-spin text-[#0891b2]" />
              ) : (
                <Plus className="h-4 w-4 text-[var(--ink-tertiary)]" strokeWidth={1.9} />
              )}
              <span>素材</span>
            </button>

            {mode === 'video' && assetMenuOpen && (
              <div
                className={`absolute left-0 z-50 w-36 rounded-xl border border-[var(--border-strong)] bg-[var(--bg-card)] p-1 ${
                  isEmpty ? 'top-full mt-2' : 'bottom-full mb-2'
                }`}
                style={{ boxShadow: 'var(--shadow-float)' }}
              >
                <button
                  type="button"
                  onClick={() => pickRefs('image')}
                  className="flex w-full items-center gap-2 rounded-lg px-2.5 py-1.5 text-left text-[12px] text-[var(--ink-primary)] hover:bg-[var(--bg-hover)]"
                >
                  <ImageIcon className="h-3.5 w-3.5 text-[#0891b2]" />
                  参考图片
                </button>
                <button
                  type="button"
                  onClick={() => pickRefs('video')}
                  className="flex w-full items-center gap-2 rounded-lg px-2.5 py-1.5 text-left text-[12px] text-[var(--ink-primary)] hover:bg-[var(--bg-hover)]"
                >
                  <Film className="h-3.5 w-3.5 text-[#0891b2]" />
                  参考视频
                </button>
                <button
                  type="button"
                  onClick={() => pickRefs('audio')}
                  className="flex w-full items-center gap-2 rounded-lg px-2.5 py-1.5 text-left text-[12px] text-[var(--ink-primary)] hover:bg-[var(--bg-hover)]"
                >
                  <Music2 className="h-3.5 w-3.5 text-[#0891b2]" />
                  参考音频
                </button>
              </div>
            )}
          </div>
        )}

        {/* Textarea + @mention popup */}
        <div className="relative min-w-0 flex-1">
          {mentionOptions.length > 0 && (
            <div
              className="absolute bottom-full left-0 z-50 mb-2 w-64 overflow-hidden rounded-xl border border-[var(--border-strong)] bg-[var(--bg-card)] p-1"
              style={{ boxShadow: 'var(--shadow-float)' }}
            >
              {mentionOptions.map((opt, idx) => (
                <button
                  key={`${opt.img.path}-${opt.index}`}
                  type="button"
                  onMouseDown={(e) => {
                    e.preventDefault()
                    insertTextAtCaret(`@${opt.label} `, mentionStart)
                  }}
                  className={`flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-[12px] ${
                    idx === mentionIndex
                      ? 'bg-[#0891b2] text-white'
                      : 'text-[var(--ink-primary)] hover:bg-[var(--bg-hover)]'
                  }`}
                >
                  <img src={opt.img.previewURL} alt={opt.label} className="h-7 w-7 shrink-0 rounded object-cover" />
                  <div className="min-w-0 flex-1">
                    <div className="font-medium">@{opt.label}</div>
                    <div className={`truncate text-[10.5px] ${idx === mentionIndex ? 'text-white/80' : 'text-[var(--ink-tertiary)]'}`}>
                      {opt.img.name}
                    </div>
                  </div>
                </button>
              ))}
            </div>
          )}

          <textarea
            ref={textareaRef}
            rows={isEmpty ? 3 : 2}
            value={prompt}
            onChange={(e) => handlePromptChange(e.target.value, e.target.selectionStart ?? e.target.value.length)}
            onClick={(e) => syncMentionFromCaret(prompt, (e.target as HTMLTextAreaElement).selectionStart ?? prompt.length)}
            onKeyDown={handlePromptKeyDown}
            placeholder={
              mode === 'image'
                ? '描述你想生成的画面…（上传多图后输入 @图片1 指定顺序，Ctrl+Enter 发送）'
                : firstLastMode
                  ? '描述从首帧到尾帧的运镜与动作变化…（Ctrl+Enter 发送）'
                  : '描述视频画面、运镜与动作…（支持 @图片1 引用参考图，Ctrl+Enter 发送）'
            }
            className="w-full resize-none border-0 bg-transparent px-0.5 py-1 text-[13.5px] leading-relaxed text-[var(--ink-primary)] outline-none placeholder:text-[var(--ink-tertiary)]"
          />

          {/* Compact uploaded reference chip row */}
          {hasRefChips && (
            <div className="mt-1.5 flex flex-wrap items-center gap-1.5">
              {refImages.map((img, i) => (
                <div
                  key={`${img.path}-${i}`}
                  className="flex items-center gap-1 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-input)] p-0.5 pr-1.5"
                >
                  <button
                    type="button"
                    onClick={() => insertTextAtCaret(`@图片${i + 1} `)}
                    title={`点击插入 @图片${i + 1}`}
                    className="flex items-center gap-1.5 text-left"
                  >
                    <img src={img.previewURL} alt={img.name} className="h-6 w-6 rounded-md object-cover" />
                    <span className="text-[11px] font-medium text-[#0891b2] dark:text-[#22d3ee]">图片{i + 1}</span>
                  </button>
                  <button
                    type="button"
                    onClick={() => setRefImages((prev) => prev.filter((_, idx) => idx !== i))}
                    title="移除"
                    className="text-[var(--ink-tertiary)] hover:text-red-500"
                  >
                    <X className="h-3 w-3" />
                  </button>
                </div>
              ))}

              {mode === 'video' &&
                refVideos.map((v, i) => (
                  <div
                    key={`${v.path}-${i}`}
                    className="flex items-center gap-1 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-input)] px-2 py-1 text-[11px]"
                  >
                    <Film className="h-3 w-3 text-[#0891b2]" />
                    <span className="max-w-[110px] truncate text-[var(--ink-secondary)]">{v.name}</span>
                    <button
                      type="button"
                      onClick={() => setRefVideos((prev) => prev.filter((_, idx) => idx !== i))}
                      className="text-[var(--ink-tertiary)] hover:text-red-500"
                    >
                      <X className="h-3 w-3" />
                    </button>
                  </div>
                ))}

              {mode === 'video' &&
                refAudios.map((a, i) => (
                  <div
                    key={`${a.path}-${i}`}
                    className="flex items-center gap-1 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-input)] px-2 py-1 text-[11px]"
                  >
                    <Music2 className="h-3 w-3 text-[#0891b2]" />
                    <span className="max-w-[110px] truncate text-[var(--ink-secondary)]">{a.name}</span>
                    <button
                      type="button"
                      onClick={() => setRefAudios((prev) => prev.filter((_, idx) => idx !== i))}
                      className="text-[var(--ink-tertiary)] hover:text-red-500"
                    >
                      <X className="h-3 w-3" />
                    </button>
                  </div>
                ))}
            </div>
          )}
        </div>
      </div>

      {/* Bottom Compact Pill Toolbar */}
      <div className="mt-3 flex flex-wrap items-center justify-between gap-2 pt-2">
        <div className="flex flex-wrap items-center gap-1.5">
          {/* Segmented Mode Pill */}
          <div className="inline-flex h-8 items-center rounded-full border border-[var(--border-hairline)] bg-[var(--bg-input)] p-0.5 text-[11.5px]">
            <button
              type="button"
              onClick={() => handleModeSwitch('image')}
              className={`flex h-full items-center gap-1 rounded-full px-2.5 font-medium transition-colors ${
                mode === 'image'
                  ? 'bg-[var(--bg-card)] text-[var(--ink-primary)] shadow-xs'
                  : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
              }`}
            >
              <ImageIcon className="h-3 w-3" strokeWidth={1.8} />
              生图
            </button>
            <button
              type="button"
              onClick={() => handleModeSwitch('video')}
              className={`flex h-full items-center gap-1 rounded-full px-2.5 font-medium transition-colors ${
                mode === 'video'
                  ? 'bg-[var(--bg-card)] text-[var(--ink-primary)] shadow-xs'
                  : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
              }`}
            >
              <Video className="h-3 w-3" strokeWidth={1.8} />
              视频
            </button>
          </div>

          {/* Model Pill */}
          {activeModels.length > 0 ? (
            <PillSelect
              value={activeModel?.id || ''}
              onChange={handleModelChange}
              options={modelOptions}
              placeholder="选择模型"
              openUp={!isEmpty}
              menuWidthClass="w-72"
            />
          ) : (
            <button
              type="button"
              onClick={onGoSettings}
              className="flex h-8 items-center gap-1 rounded-full border border-[#0891b2]/40 bg-[#0891b2]/10 px-3 text-[12px] font-medium text-[#0891b2] transition-colors hover:bg-[#0891b2]/15 dark:text-[#22d3ee]"
            >
              <Sparkles className="h-3 w-3" />
              配置{mode === 'image' ? '生图' : '视频'}模型
            </button>
          )}

          {/* Size Pill */}
          <PillSelect
            value={size}
            onChange={setSize}
            options={sizeOptions}
            placeholder="尺寸"
            openUp={!isEmpty}
            menuWidthClass="w-56"
          />

          {/* Copy Skill Pill */}
          {copySkills.length > 0 && (
            <PillSelect
              value={copySkillID}
              onChange={setCopySkillID}
              options={[
                { value: '', label: '不用 Skill' },
                ...copySkills.map((sk) => ({
                  value: sk.id,
                  label: sk.name,
                  hint: sk.category,
                })),
              ]}
              placeholder="文案 Skill"
              openUp={!isEmpty}
              menuWidthClass="w-60"
            />
          )}

          {/* Video-only First/Last Mode Pill */}
          {mode === 'video' && (
            <button
              type="button"
              onClick={() => {
                setFirstLastMode((v) => !v)
                setMentionQuery(null)
                setAssetMenuOpen(false)
              }}
              className={`flex h-8 items-center gap-1 rounded-full border px-2.5 text-[11.5px] font-medium transition-colors ${
                firstLastMode
                  ? 'border-[#0891b2] bg-[#0891b2]/12 text-[#0891b2] dark:text-[#22d3ee]'
                  : 'border-[var(--border-hairline)] bg-[var(--bg-input)] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
              }`}
            >
              <Layers className="h-3 w-3" strokeWidth={1.8} />
              首尾帧
            </button>
          )}

          {/* Video Duration Pill */}
          {mode === 'video' && (
            <div className="flex h-8 items-center gap-1.5 rounded-full border border-[var(--border-hairline)] bg-[var(--bg-input)] px-2.5 text-[11.5px]">
              <input
                type="number"
                min={durBounds.min}
                max={durBounds.max}
                value={durationStr}
                onChange={(e) => setDurationStr(e.target.value)}
                onBlur={() =>
                  setDurationStr(
                    String(
                      clampDuration(
                        Number(durationStr) || activeModel?.defaultDurationSec || durBounds.min,
                        durBounds.min,
                        durBounds.max,
                      ),
                    ),
                  )
                }
                aria-label="视频时长秒数"
                className="w-9 rounded bg-transparent text-center font-medium tabular-nums text-[var(--ink-primary)] outline-none"
              />
              <span className="tabular-nums text-[var(--ink-tertiary)]">
                秒 · {durBounds.min}–{durBounds.max} 秒
              </span>
            </div>
          )}
        </div>

        {/* Vibrant Cyan CTA */}
        <button
          type="button"
          onClick={handleSubmit}
          disabled={submitting || !prompt.trim()}
          className="flex h-9 shrink-0 items-center gap-1.5 rounded-full bg-[#0891b2] px-5 text-[13px] font-medium text-white transition-colors hover:bg-[#06b6d4] disabled:cursor-not-allowed disabled:opacity-45"
        >
          {submitting ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Sparkles className="h-3.5 w-3.5" strokeWidth={1.9} />}
          生成
        </button>
      </div>
    </div>
  )

  return (
    <div className="relative flex h-full flex-col bg-[var(--bg-canvas)]">
      {/* Subtle Top-Right Actions (no heavy top bar) */}
      <div className="absolute right-5 top-3.5 z-20 flex items-center gap-1.5">
        <button
          type="button"
          onClick={() => app()?.OpenAutoDownloadDir()}
          className="flex h-7 items-center gap-1 rounded-full border border-[var(--border-hairline)] bg-[var(--bg-card)] px-2.5 text-[11.5px] font-medium text-[var(--ink-secondary)] transition-colors hover:border-[var(--border-strong)] hover:text-[var(--ink-primary)]"
        >
          <FolderOpen className="h-3 w-3" strokeWidth={1.7} />
          打开下载目录
        </button>
        <button
          type="button"
          onClick={handleClearAll}
          disabled={isEmpty}
          className={`flex h-7 items-center gap-1 rounded-full border px-2.5 text-[11.5px] font-medium transition-colors disabled:opacity-40 ${
            confirmClear
              ? 'border-red-500/40 bg-red-500/10 text-red-600 dark:text-red-400'
              : 'border-[var(--border-hairline)] bg-[var(--bg-card)] text-[var(--ink-secondary)] hover:border-[var(--border-strong)] hover:text-[var(--ink-primary)]'
          }`}
        >
          <Trash2 className="h-3 w-3" strokeWidth={1.7} />
          {confirmClear ? '确认清空' : '清空记录'}
        </button>
      </div>

      {isEmpty ? (
        /* Centered Empty State */
        <div className="mx-auto flex w-full max-w-[780px] flex-1 flex-col items-center justify-center px-4 pb-10">
          <h1 className="mb-5 text-[22px] font-semibold tracking-tight text-[var(--ink-primary)]">AI 生成</h1>
          {composerCard}
          <div className="mt-4 flex flex-wrap items-center justify-center gap-2">
            {STARTER_PROMPTS[mode].map((sample) => (
              <button
                key={sample.short}
                type="button"
                onClick={() => {
                  setPrompt(sample.full)
                  textareaRef.current?.focus()
                }}
                className="rounded-full border border-[var(--border-hairline)] bg-[var(--bg-card)] px-3 py-1 text-[11.5px] text-[var(--ink-secondary)] transition-colors hover:border-[var(--border-strong)] hover:text-[var(--ink-primary)]"
              >
                {sample.short}
              </button>
            ))}
          </div>
        </div>
      ) : (
        /* Chat Timeline + Centered Floating Bottom Composer */
        <>
          <div className="flex-1 overflow-y-auto px-4 pb-4 pt-12">
            <div className="mx-auto flex max-w-[780px] flex-col gap-6">
              {messages.map((msg) => {
                const refs = parseInputRefs(msg.inputRefsJSON)
                const liveLine = logs[msg.id]
                const isVideo = msg.mode === 'video'
                return (
                  <div key={msg.id} className="flex flex-col gap-3">
                    {/* User Prompt Bubble */}
                    <div className="ml-auto max-w-[84%] rounded-2xl rounded-tr-md border border-[var(--border-hairline)] bg-[var(--bg-card)] px-4 py-3">
                      <div className="mb-1.5 flex flex-wrap items-center gap-1.5 text-[10.5px] text-[var(--ink-tertiary)]">
                        <span className="rounded bg-[var(--bg-input)] px-1.5 py-0.5 font-medium text-[var(--ink-secondary)]">
                          {isVideo ? '视频' : '生图'}
                        </span>
                        <span>{msg.modelName || msg.modelID}</span>
                        <span>·</span>
                        <span className="tabular-nums">{msg.size}</span>
                        {isVideo && msg.durationSec > 0 && (
                          <>
                            <span>·</span>
                            <span className="tabular-nums">{msg.durationSec}s</span>
                          </>
                        )}
                        {isVideo && msg.firstLastMode && (
                          <span className="rounded bg-[#0891b2]/15 px-1.5 py-0.5 font-medium text-[#0891b2] dark:text-[#22d3ee]">
                            首尾帧
                          </span>
                        )}
                      </div>

                      <div className="whitespace-pre-wrap break-words text-[13px] leading-relaxed text-[var(--ink-primary)]">
                        {renderPromptWithMentions(msg.prompt)}
                      </div>

                      {refs.length > 0 && (
                        <div className="mt-2.5 flex flex-wrap gap-1.5">
                          {refs.map((r, i) => (
                            <span
                              key={`${r.kind}-${r.name}-${i}`}
                              className="inline-flex items-center gap-1 rounded-md bg-[var(--bg-input)] px-2 py-0.5 text-[11px] text-[var(--ink-secondary)]"
                            >
                              {r.kind === 'image' ? (
                                <ImageIcon className="h-3 w-3 text-[#0891b2]" />
                              ) : r.kind === 'video' ? (
                                <Film className="h-3 w-3 text-[#0891b2]" />
                              ) : (
                                <Music2 className="h-3 w-3 text-[#0891b2]" />
                              )}
                              <span className="max-w-[140px] truncate">
                                {r.kind === 'image' && r.order ? `图片${r.order} · ${r.name}` : r.name}
                              </span>
                            </span>
                          ))}
                        </div>
                      )}
                    </div>

                    {/* Assistant Output Bubble */}
                    <div className="mr-auto flex max-w-[88%] items-start gap-2.5">
                      <div className="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-[#0891b2]/12 text-[#0891b2] dark:text-[#22d3ee]">
                        {msg.status === 'running' ? (
                          <Loader2 className="h-3.5 w-3.5 animate-spin" />
                        ) : (
                          <Sparkles className="h-3.5 w-3.5" strokeWidth={1.8} />
                        )}
                      </div>

                      <div className="min-w-0 rounded-2xl rounded-tl-md border border-[var(--border-hairline)] bg-[var(--bg-card)] px-4 py-3">
                        {msg.status === 'running' && (
                          <div className="flex flex-col gap-1">
                            <div className="text-[12.5px] font-medium text-[var(--ink-primary)]">
                              正在生成{isVideo ? '视频' : '图片'}…
                            </div>
                            <div className="max-w-[500px] break-all text-[11.5px] text-[var(--ink-secondary)]">
                              {liveLine || '任务已提交，等待模型响应…'}
                            </div>
                          </div>
                        )}

                        {msg.status === 'succeeded' && (
                          <div className="flex flex-col gap-2.5">
                            {isVideo ? (
                              <video
                                controls
                                preload="metadata"
                                src={msg.outputURL}
                                className="max-h-[380px] max-w-[360px] w-fit self-start rounded-xl bg-black"
                              />
                            ) : (
                              <button
                                type="button"
                                onClick={() =>
                                  setLightbox({
                                    open: true,
                                    src: msg.outputURL,
                                    kind: 'image',
                                    title: msg.prompt.slice(0, 48),
                                    filePath: msg.outputPath,
                                  })
                                }
                                className="group relative w-fit self-start overflow-hidden rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)]"
                              >
                                <img
                                  src={msg.outputURL}
                                  alt={msg.prompt}
                                  className="max-h-[360px] max-w-[320px] cursor-zoom-in object-contain"
                                />
                                <span className="absolute bottom-2 right-2 rounded-md bg-black/70 px-1.5 py-0.5 text-[10px] text-white opacity-0 transition-opacity group-hover:opacity-100">
                                  全屏查看
                                </span>
                              </button>
                            )}

                            <div className="flex flex-wrap items-center gap-2 text-[11px] text-[var(--ink-secondary)]">
                              <span className="tabular-nums text-[var(--ink-tertiary)]">
                                {(msg.elapsedMs / 1000).toFixed(1)}s
                              </span>
                              {msg.usedAgent && (
                                <span className="rounded bg-[#0891b2]/15 px-1.5 py-0.5 font-medium text-[#0891b2] dark:text-[#22d3ee]">
                                  Agent
                                </span>
                              )}
                              <button
                                type="button"
                                onClick={() =>
                                  setLightbox({
                                    open: true,
                                    src: msg.outputURL,
                                    kind: isVideo ? 'video' : 'image',
                                    title: msg.prompt.slice(0, 48),
                                    filePath: msg.outputPath,
                                  })
                                }
                                className="inline-flex items-center gap-1 rounded-md bg-[var(--bg-input)] px-2 py-1 hover:text-[var(--ink-primary)]"
                              >
                                <Maximize2 className="h-3 w-3" />
                                全屏
                              </button>
                              {msg.outputPath && (
                                <button
                                  type="button"
                                  onClick={() => app()?.OpenPathInExplorer(msg.outputPath)}
                                  className="inline-flex items-center gap-1 rounded-md bg-[var(--bg-input)] px-2 py-1 hover:text-[var(--ink-primary)]"
                                >
                                  <FolderOpen className="h-3 w-3" />
                                  打开所在文件夹
                                </button>
                              )}
                              <button
                                type="button"
                                onClick={() => handleReuse(msg)}
                                className="inline-flex items-center gap-1 rounded-md bg-[var(--bg-input)] px-2 py-1 hover:text-[var(--ink-primary)]"
                              >
                                <RotateCcw className="h-3 w-3" />
                                复用提示词
                              </button>
                              <button
                                type="button"
                                onClick={() => handleDeleteOne(msg.id)}
                                title="删除此记录"
                                className="inline-flex items-center rounded-md p-1 text-[var(--ink-tertiary)] hover:bg-red-500/10 hover:text-red-500"
                              >
                                <Trash2 className="h-3 w-3" />
                              </button>
                            </div>
                          </div>
                        )}

                        {msg.status === 'failed' && (
                          <div className="flex flex-col gap-2">
                            <div className="flex items-start gap-2 text-[12.5px] text-red-600 dark:text-red-400">
                              <AlertCircle className="mt-0.5 h-4 w-4 shrink-0" strokeWidth={1.7} />
                              <span className="max-w-[500px] break-all">{msg.errorMsg || '生成失败'}</span>
                            </div>
                            <div className="flex items-center gap-2 text-[11px] text-[var(--ink-secondary)]">
                              <button
                                type="button"
                                onClick={() => handleReuse(msg)}
                                className="inline-flex items-center gap-1 rounded-md bg-[var(--bg-input)] px-2 py-1 hover:text-[var(--ink-primary)]"
                              >
                                <RotateCcw className="h-3 w-3" />
                                复用提示词
                              </button>
                              <button
                                type="button"
                                onClick={() => handleDeleteOne(msg.id)}
                                title="删除此记录"
                                className="inline-flex items-center rounded-md p-1 text-[var(--ink-tertiary)] hover:bg-red-500/10 hover:text-red-500"
                              >
                                <Trash2 className="h-3 w-3" />
                              </button>
                            </div>
                          </div>
                        )}
                      </div>
                    </div>
                  </div>
                )
              })}
              <div ref={scrollEndRef} />
            </div>
          </div>

          {/* Centered Floating Bottom Composer */}
          <div className="shrink-0 px-4 pb-5 pt-2">
            <div className="mx-auto max-w-[780px]">{composerCard}</div>
          </div>
        </>
      )}

      <Lightbox
        open={lightbox.open}
        src={lightbox.src}
        kind={lightbox.kind}
        title={lightbox.title}
        filePath={lightbox.filePath}
        onClose={() => setLightbox((prev) => ({ ...prev, open: false }))}
      />
    </div>
  )
}
