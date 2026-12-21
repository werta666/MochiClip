import { useEffect, useMemo, useRef, useState } from 'react'
import {
  ArrowUpRight,
  AudioWaveform,
  Download,
  FolderOpen,
  Loader2,
  Mic,
  Play,
  RefreshCw,
  Search,
  Trash2,
} from 'lucide-react'
import { app, formatDuration } from '../api'
import type { ExportedAudioDTO, JianyingStatusDTO, VoiceOption } from '../types'

interface VoiceStudioProps {
  onSendAudioToStudio: (filePath: string) => void
}

type CategoryKey = 'all' | 'mandarin' | 'dialect' | 'en' | 'ja_ko' | 'jianying' | 'local'

const CATEGORIES: { id: CategoryKey; label: string }[] = [
  { id: 'all', label: '全部角色' },
  { id: 'mandarin', label: '普通话主力' },
  { id: 'dialect', label: '方言 / 粤语 / 台湾' },
  { id: 'en', label: '英文 / 多语种' },
  { id: 'ja_ko', label: '日语 / 韩语' },
  { id: 'jianying', label: '剪映 SAMI' },
  { id: 'local', label: '本地离线' },
]

function categorize(v: VoiceOption): CategoryKey {
  if (v.provider === 'jianying_sami') return 'jianying'
  if (v.provider === 'local_sapi') return 'local'
  const loc = v.language.toLowerCase()
  if (loc === 'zh-cn') return 'mandarin'
  if (loc.startsWith('zh-')) return 'dialect'
  if (loc.startsWith('en-')) return 'en'
  if (loc.startsWith('ja-') || loc.startsWith('ko-')) return 'ja_ko'
  return 'all'
}

export function VoiceStudio({ onSendAudioToStudio }: VoiceStudioProps) {
  const [voices, setVoices] = useState<VoiceOption[]>([])
  const [category, setCategory] = useState<CategoryKey>('all')
  const [query, setQuery] = useState('')
  const [selectedID, setSelectedID] = useState('zh-CN-XiaoxiaoNeural')
  const [text, setText] = useState('你好，欢迎来到 MochiClip 配音工坊！这里内置微软 Edge 免费神经语音角色，一键就能把文案转成自然流畅的高清 MP3 音频。')
  const [rateNum, setRateNum] = useState(0)
  const [pitchNum, setPitchNum] = useState(0)

  const [loadingOnline, setLoadingOnline] = useState(false)
  const [previewingID, setPreviewingID] = useState<string | null>(null)
  const [exporting, setExporting] = useState(false)
  const [audios, setAudios] = useState<ExportedAudioDTO[]>([])
  const [notice, setNotice] = useState('')
  const [errorMsg, setErrorMsg] = useState('')
  const [jianyingStatus, setJianyingStatus] = useState<JianyingStatusDTO | null>(null)
  const audioRef = useRef<HTMLAudioElement | null>(null)

  async function refreshAudios() {
    const list = await app()?.ListExportedAudios().catch(() => [])
    setAudios(list || [])
  }

  useEffect(() => {
    app()?.ListVoices().then((v) => v && setVoices(v)).catch(() => {})
    app()?.GetJianyingStatus().then((st) => st && setJianyingStatus(st)).catch(() => {})
    refreshAudios()
  }, [])

  const jianyingReady = Boolean(jianyingStatus?.configFound)

  const visibleCategories = useMemo(
    () => CATEGORIES.filter((c) => c.id !== 'jianying' || jianyingReady),
    [jianyingReady],
  )

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return voices.filter((v) => {
      if (v.provider === 'jianying_sami' && !jianyingReady) return false
      if (category !== 'all' && categorize(v) !== category) return false
      if (!q) return true
      return (
        v.name.toLowerCase().includes(q) ||
        v.id.toLowerCase().includes(q) ||
        v.style.toLowerCase().includes(q) ||
        v.language.toLowerCase().includes(q)
      )
    })
  }, [voices, category, query, jianyingReady])

  const selectedVoice = voices.find((v) => v.id === selectedID) || voices[0]
  const rateStr = `${rateNum >= 0 ? '+' : ''}${rateNum}%`
  const pitchStr = `${pitchNum >= 0 ? '+' : ''}${pitchNum}Hz`

  async function handleFetchOnline() {
    setErrorMsg('')
    setNotice('')
    setLoadingOnline(true)
    try {
      const list = await app()?.FetchOnlineEdgeVoices()
      if (list && list.length > 0) {
        setVoices(list)
        setNotice(`已从微软同步 ${list.length} 个在线角色（含中/粤/台/英/日/韩）`)
      }
    } catch (e) {
      setErrorMsg('拉取在线列表失败：' + String(e))
    } finally {
      setLoadingOnline(false)
    }
  }

  async function handleAudition(v: VoiceOption) {
    setSelectedID(v.id)
    setErrorMsg('')
    setNotice('')
    setPreviewingID(v.id)
    try {
      const sample = v.language.startsWith('en')
        ? 'Hello! This is a free neural voice preview from MochiClip.'
        : v.language.startsWith('ja')
          ? 'こんにちは、MochiClip の無料音声プレビューです。'
          : '你好，我是内置的免费神经语音角色，现在为你试听效果。'
      if (v.provider === 'jianying_sami') {
        const res = await app()?.PreviewJianyingVoice(sample, v.id)
        if (res?.audioURL && audioRef.current) {
          audioRef.current.src = res.audioURL
          await audioRef.current.play()
        }
        if (res?.fallbackNote) setNotice(res.fallbackNote)
        return
      }
      const provider = v.provider === 'local_sapi' ? 'local_sapi' : 'edge'
      const res = await app()?.PreviewVoice(sample, provider, v.id, rateStr)
      if (res?.audioURL && audioRef.current) {
        audioRef.current.src = res.audioURL
        await audioRef.current.play()
      }
      if (res?.fallbackNote) setNotice(res.fallbackNote)
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setPreviewingID(null)
    }
  }

  async function handleExportMP3() {
    if (!selectedVoice || !text.trim()) {
      setErrorMsg('请选择角色并输入要合成的文案')
      return
    }
    setErrorMsg('')
    setNotice('')
    setExporting(true)
    try {
      const provider =
        selectedVoice.provider === 'jianying_sami'
          ? 'jianying_sami'
          : selectedVoice.provider === 'local_sapi'
            ? 'local_sapi'
            : 'edge'
      const res = await app()?.ExportVoiceAudio({
        text: text.trim(),
        provider,
        voice: selectedVoice.id,
        rate: rateStr,
        pitch: pitchStr,
      })
      if (res) {
        setNotice(`已免费生成 ${res.name}（${formatDuration(res.durationSec)} · ${(res.sizeBytes / 1024).toFixed(1)} KB）`)
        await refreshAudios()
        if (audioRef.current && res.audioURL) {
          audioRef.current.src = res.audioURL
          await audioRef.current.play().catch(() => {})
        }
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setExporting(false)
    }
  }

  return (
    <div className="flex h-full flex-col overflow-y-auto px-7 py-6">
      <audio ref={audioRef} className="hidden" />

      {/* Header */}
      <div className="mb-5 flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-[21px] font-semibold tracking-tight">配音工坊</h1>
          <p className="mt-0.5 text-[12.5px] text-[var(--ink-secondary)]">
            内置微软 Edge 免费 Neural 角色库（零 Key · 含普通话/方言/粤语/台湾腔/多语种/日语），一键转高清 MP3 音频
          </p>
        </div>
        <button
          type="button"
          onClick={handleFetchOnline}
          disabled={loadingOnline}
          className="apple-btn-secondary flex items-center gap-1.5 px-3.5 py-2 text-[12.5px]"
        >
          {loadingOnline ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <RefreshCw className="h-3.5 w-3.5" />}
          同步微软全量角色
        </button>
      </div>

      {errorMsg && (
        <div className="mb-4 rounded-xl border border-red-500/20 bg-red-500/10 px-4 py-2.5 text-[12.5px] text-red-600 dark:text-red-400">
          {errorMsg}
        </div>
      )}
      {notice && (
        <div className="mb-4 rounded-xl border border-[var(--accent)]/20 bg-[var(--accent-soft)] px-4 py-2 text-[12.5px] text-[var(--accent)]">
          {notice}
        </div>
      )}

      <div className="grid min-w-0 grid-cols-1 gap-5 xl:grid-cols-[minmax(0,1fr)_320px]">
        {/* Left: Generator + Character Gallery */}
        <div className="flex min-w-0 flex-col gap-5">
          {/* Text-to-MP3 Composer */}
          <section className="apple-card p-5">
            <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2">
                <Mic className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.8} />
                <span className="text-[14px] font-semibold">文案转免费音频</span>
              </div>
              {selectedVoice && (
                <span className="rounded-full bg-[var(--accent-soft)] px-2.5 py-0.5 text-[11.5px] font-medium text-[var(--accent)]">
                  当前角色：{selectedVoice.name.split('·')[0].trim()}
                </span>
              )}
            </div>

            <textarea
              rows={4}
              value={text}
              onChange={(e) => setText(e.target.value)}
              placeholder="输入任意口播文案、故事对白或播客文本，免费生成 MP3 音频…"
              className="apple-input w-full resize-none px-3.5 py-2.5 text-[13px] leading-relaxed"
            />

            <div className="mt-4 grid grid-cols-1 gap-4 md:grid-cols-2">
              <div>
                <div className="mb-1.5 flex items-center justify-between text-[12px] text-[var(--ink-secondary)]">
                  <span>语速调节</span>
                  <span className="tabular-nums font-medium text-[var(--ink-primary)]">{rateStr}</span>
                </div>
                <input type="range" min={-40} max={50} step={5} value={rateNum} onChange={(e) => setRateNum(Number(e.target.value))} className="apple-slider w-full" />
              </div>
              <div>
                <div className="mb-1.5 flex items-center justify-between text-[12px] text-[var(--ink-secondary)]">
                  <span>音调微调</span>
                  <span className="tabular-nums font-medium text-[var(--ink-primary)]">{pitchStr}</span>
                </div>
                <input type="range" min={-20} max={20} step={2} value={pitchNum} onChange={(e) => setPitchNum(Number(e.target.value))} className="apple-slider w-full" />
              </div>
            </div>

            <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
              <span className="tabular-nums text-[12px] text-[var(--ink-tertiary)]">
                约 {text.trim().length} 字 · 保存格式 24kHz MP3
              </span>
              <button
                type="button"
                onClick={handleExportMP3}
                disabled={exporting}
                className="apple-btn-primary flex items-center gap-2 px-5 py-2 text-[13px]"
              >
                {exporting ? <Loader2 className="h-4 w-4 animate-spin" /> : <Download className="h-4 w-4" />}
                {exporting ? '正在合成 MP3…' : '免费生成 MP3 音频'}
              </button>
            </div>
          </section>

          {/* Character Gallery */}
          <section className="apple-card p-5">
            <div className="mb-3.5 flex flex-wrap items-center justify-between gap-3">
              <div className="flex flex-wrap gap-1.5">
                {visibleCategories.map((c) => (
                  <button
                    key={c.id}
                    type="button"
                    onClick={() => setCategory(c.id)}
                    className={`rounded-full px-3 py-1 text-[11.5px] font-medium transition-colors ${
                      category === c.id
                        ? 'bg-[var(--cta-bg)] text-[var(--cta-ink)]'
                        : 'bg-[var(--bg-input)] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                    }`}
                  >
                    {c.label}
                  </button>
                ))}
              </div>
              <div className="relative w-48">
                <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[var(--ink-tertiary)]" />
                <input
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="搜角色/方言…"
                  className="apple-input w-full py-1.5 pl-8 pr-2.5 text-[12px]"
                />
              </div>
            </div>

            <div className="grid max-h-[420px] grid-cols-1 gap-2.5 overflow-y-auto pr-1 sm:grid-cols-2 lg:grid-cols-3">
              {filtered.map((v) => {
                const active = v.id === selectedID
                const playing = previewingID === v.id
                return (
                  <div
                    key={v.id}
                    onClick={() => setSelectedID(v.id)}
                    className={`group flex cursor-pointer items-center justify-between gap-2 rounded-xl border p-3 transition-colors ${
                      active
                        ? 'border-[var(--accent)] bg-[var(--accent-soft)]'
                        : 'border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] hover:border-[var(--border-strong)]'
                    }`}
                  >
                    <div className="min-w-0">
                      <div className="truncate text-[12.5px] font-semibold text-[var(--ink-primary)]">
                        {v.name.split('（')[0]}
                      </div>
                      <div className="mt-1 flex items-center gap-1.5">
                        <span className="rounded bg-[var(--bg-card)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--ink-secondary)]">
                          {v.gender === 'Male' ? '男' : '女'}
                        </span>
                        <span className="truncate text-[10.5px] text-[var(--ink-tertiary)]">
                          {v.style || v.language}
                        </span>
                      </div>
                    </div>
                    <button
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation()
                        handleAudition(v)
                      }}
                      title="试听此角色"
                      className={`flex h-7 w-7 shrink-0 items-center justify-center rounded-full border transition-colors ${
                        active
                          ? 'border-[var(--accent)] bg-[var(--accent)] text-white'
                          : 'border-[var(--border-strong)] bg-[var(--bg-card)] text-[var(--ink-primary)] hover:border-[var(--accent)] hover:text-[var(--accent)]'
                      }`}
                    >
                      {playing ? <Loader2 className="h-3 w-3 animate-spin" /> : <Play className="ml-0.5 h-3 w-3" />}
                    </button>
                  </div>
                )
              })}
            </div>
          </section>
        </div>

        {/* Right: Exported Audio Library */}
        <aside className="apple-card flex min-w-0 flex-col p-4 xl:self-start">
          <div className="mb-3 flex items-center justify-between">
            <div className="flex min-w-0 items-center gap-2">
              <AudioWaveform className="h-4 w-4 shrink-0 text-[var(--accent)]" strokeWidth={1.8} />
              <h2 className="truncate text-[14px] font-semibold">已生成音频（{audios.length}）</h2>
            </div>
          </div>

          {audios.length === 0 ? (
            <div className="rounded-xl border border-dashed border-[var(--border-strong)] py-12 text-center text-[12px] text-[var(--ink-tertiary)]">
              还没有导出音频<br />点击「免费生成 MP3 音频」开始
            </div>
          ) : (
            <div className="flex max-h-[600px] min-w-0 flex-col gap-3 overflow-y-auto pr-1">
              {audios.map((a) => (
                <div key={a.filePath} className="min-w-0 overflow-hidden rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3">
                  <div className="flex min-w-0 items-center justify-between gap-2">
                    <span className="min-w-0 truncate text-[12px] font-medium text-[var(--ink-primary)]">{a.name}</span>
                    <span className="tabular-nums shrink-0 text-[10.5px] text-[var(--ink-tertiary)]">
                      {(a.sizeBytes / 1024).toFixed(0)} KB
                    </span>
                  </div>
                  <audio src={a.audioURL} controls className="mt-2 h-8 w-full max-w-full" />
                  <div className="mt-2 flex flex-wrap items-center justify-between gap-2">
                    <div className="flex items-center gap-1">
                      <button
                        type="button"
                        onClick={() => app()?.OpenPathInExplorer(a.filePath)}
                        className="rounded-md p-1.5 text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)]"
                        title="定位文件"
                      >
                        <FolderOpen className="h-3.5 w-3.5" />
                      </button>
                      <button
                        type="button"
                        onClick={() => app()?.DeleteExportedAudio(a.filePath).then(refreshAudios)}
                        className="rounded-md p-1.5 text-[var(--ink-secondary)] hover:bg-red-500/10 hover:text-red-500"
                        title="删除"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </div>
                    <button
                      type="button"
                      onClick={() => onSendAudioToStudio(a.filePath)}
                      className="flex shrink-0 items-center gap-1 whitespace-nowrap rounded-lg bg-[var(--accent-soft)] px-2.5 py-1 text-[11px] font-medium text-[var(--accent)] hover:brightness-95"
                    >
                      送去创作台
                      <ArrowUpRight className="h-3 w-3" />
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </aside>
      </div>
    </div>
  )
}
