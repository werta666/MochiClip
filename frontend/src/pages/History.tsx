import { useEffect, useMemo, useState } from 'react'
import {
  AlertTriangle,
  AudioLines,
  CheckCircle2,
  Clapperboard,
  Clock,
  Code2,
  Edit3,
  Eye,
  Film,
  Flame,
  FolderOpen,
  History as HistoryIcon,
  Image as ImageIcon,
  LayoutTemplate,
  Loader2,
  RefreshCw,
  ScanSearch,
  Search,
  Trash2,
} from 'lucide-react'
import { app, onEvent } from '../api'
import { ViralScoreModal } from '../components/ViralScoreModal'
import type { AppToast, ASRProgressEvent, CreationHistoryDTO, ViralEvalRequest } from '../types'

interface HistoryProps {
  refreshToken: number
  onRestoreToStudio: (item: CreationHistoryDTO) => void
  onOpenAnalysis: (analysisID: string) => void
  onOpenASRJob: (jobID: string) => void
  onNotify: (t: Omit<AppToast, 'id'>) => void
}

const STATUS_TABS: { id: string; label: string }[] = [
  { id: 'all', label: '全部状态' },
  { id: 'draft', label: '草稿编辑' },
  { id: 'running', label: '进行中' },
  { id: 'completed', label: '已完成' },
  { id: 'failed', label: '失败' },
]

const CATEGORY_TABS: { id: string; label: string; icon: typeof Film }[] = [
  { id: 'all', label: '全部分类', icon: HistoryIcon },
  { id: 'ai_video', label: 'AI 视频', icon: Clapperboard },
  { id: 'web_anim', label: '网页动画', icon: Code2 },
  { id: 'stock_mix', label: '语义混剪', icon: Film },
  { id: 'template_run', label: '按模板', icon: LayoutTemplate },
  { id: 'video_analyze', label: '爆款解析', icon: ScanSearch },
  { id: 'asr', label: '语音识别', icon: AudioLines },
  { id: 'post_studio', label: '爆款图文', icon: ImageIcon },
]

const MODE_LABELS: Record<string, { label: string; icon: typeof Film; badgeCls: string }> = {
  ai_video: { label: 'AI 视频', icon: Clapperboard, badgeCls: 'text-sky-600 dark:text-sky-400 border-sky-500/30 bg-sky-500/10' },
  web_anim: { label: '网页动画', icon: Code2, badgeCls: 'text-violet-600 dark:text-violet-400 border-violet-500/30 bg-violet-500/10' },
  stock_mix: { label: '语义混剪', icon: Film, badgeCls: 'text-blue-600 dark:text-blue-400 border-blue-500/30 bg-blue-500/10' },
  template_run: { label: '按模板', icon: LayoutTemplate, badgeCls: 'text-cyan-600 dark:text-cyan-400 border-cyan-500/30 bg-cyan-500/10' },
  video_analyze: { label: '爆款解析', icon: ScanSearch, badgeCls: 'text-amber-600 dark:text-amber-400 border-amber-500/30 bg-amber-500/10' },
  asr: { label: '语音识别', icon: AudioLines, badgeCls: 'text-emerald-600 dark:text-emerald-400 border-emerald-500/30 bg-emerald-500/10' },
  post_studio: { label: '爆款图文', icon: ImageIcon, badgeCls: 'text-pink-600 dark:text-pink-400 border-pink-500/30 bg-pink-500/10' },
}

function formatTime(raw: string): string {
  if (!raw) return ''
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return raw.slice(0, 16).replace('T', ' ')
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getMonth() + 1}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function statusBadge(status: CreationHistoryDTO['status']) {
  switch (status) {
    case 'completed':
      return { text: '已完成', cls: 'border-[var(--status-green)]/40 bg-[var(--status-green)]/10 text-[var(--status-green)]' }
    case 'running':
      return { text: '进行中', cls: 'border-[var(--accent)]/40 bg-[var(--accent-soft)] text-[var(--accent)]' }
    case 'failed':
      return { text: '失败', cls: 'border-red-500/40 bg-red-500/10 text-red-500' }
    default:
      return { text: '草稿', cls: 'border-[var(--border-hairline)] bg-[var(--bg-input)] text-[var(--ink-secondary)]' }
  }
}

export function History({ refreshToken, onRestoreToStudio, onOpenAnalysis, onOpenASRJob, onNotify }: HistoryProps) {
  const [statusFilter, setStatusFilter] = useState('all')
  const [modeFilter, setModeFilter] = useState('all')
  const [keyword, setKeyword] = useState('')
  const [items, setItems] = useState<CreationHistoryDTO[]>([])
  const [loading, setLoading] = useState(false)
  const [viralTarget, setViralTarget] = useState<{ req: ViralEvalRequest; videoPath: string } | null>(null)

  async function load() {
    setLoading(true)
    try {
      const list = await app()?.ListCreationHistory(statusFilter, modeFilter)
      setItems(list || [])
    } catch (e) {
      onNotify({ kind: 'error', title: '加载历史进度失败', message: String(e) })
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [statusFilter, modeFilter, refreshToken])

  // Keep ASR background progress reflected live inside History.
  useEffect(() => {
    return onEvent<ASRProgressEvent>('asr:progress', (evt) => {
      setItems((prev) =>
        prev.map((it) =>
          it.id === `hist-${evt.jobID}`
            ? {
                ...it,
                status: evt.status === 'queued' ? 'draft' : evt.status,
                progressPct: evt.percent,
                progressNote: evt.error || (evt.status === 'completed' ? '转写完成' : `识别中 ${evt.percent}%`),
              }
            : it,
        ),
      )
      if (evt.status === 'completed' || evt.status === 'failed') {
        load()
      }
    })
  }, [statusFilter, modeFilter])

  const filtered = useMemo(() => {
    const kw = keyword.trim().toLowerCase()
    if (!kw) return items
    return items.filter(
      (it) =>
        (it.title || '').toLowerCase().includes(kw) ||
        (it.progressNote || '').toLowerCase().includes(kw) ||
        (it.assetsSummary || '').toLowerCase().includes(kw),
    )
  }, [items, keyword])

  const runningCount = items.filter((i) => i.status === 'running').length
  const completedCount = items.filter((i) => i.status === 'completed').length

  async function handleDelete(item: CreationHistoryDTO) {
    try {
      await app()?.DeleteCreationHistory(item.id)
      setItems((prev) => prev.filter((x) => x.id !== item.id))
      onNotify({ kind: 'info', title: '已移除记录', message: item.title || item.id })
    } catch (e) {
      onNotify({ kind: 'error', title: '删除失败', message: String(e) })
    }
  }

  function handlePrimaryAction(item: CreationHistoryDTO) {
    if (item.mode === 'video_analyze') {
      onOpenAnalysis(item.id.replace(/^hist-/, ''))
      return
    }
    if (item.mode === 'asr') {
      onOpenASRJob(item.id.replace(/^hist-/, ''))
      return
    }
    onRestoreToStudio(item)
  }

  function handleOpenViral(item: CreationHistoryDTO) {
    let script = ''
    let title = item.title
    let tags: string[] = []
    let targetDur = 30
    try {
      const p = JSON.parse(item.payloadJSON || '{}')
      if (typeof p.script === 'string') script = p.script
      if (typeof p.douyinTitle === 'string' && p.douyinTitle) title = p.douyinTitle
      if (Array.isArray(p.douyinTags)) tags = p.douyinTags
      if (p.targetDuration) targetDur = Number(p.targetDuration) || 30
    } catch {
      // ignore
    }
    setViralTarget({
      req: {
        mode: item.mode,
        topic: item.title,
        title,
        tags,
        script,
        targetDurationSec: targetDur,
        shots: [],
      },
      videoPath: item.outputPath || '',
    })
  }

  return (
    <div className="flex h-full min-w-0 flex-col overflow-hidden">
      <div className="shrink-0 border-b border-[var(--border-hairline)] px-6 py-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h1 className="flex items-center gap-2 text-[20px] font-semibold tracking-tight text-[var(--ink-primary)]">
              <HistoryIcon className="h-5 w-5 text-[var(--accent)]" strokeWidth={1.8} />
              历史进度
            </h1>
            <p className="mt-0.5 text-[12px] text-[var(--ink-secondary)]">
              统一管理创作台、AI 视频、爆款解析与语音识别全部后台任务（当前显示 {filtered.length} 条 · 进行中 {runningCount} · 已完成 {completedCount}）
            </p>
          </div>
          <div className="flex items-center gap-2">
            <div className="relative">
              <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[var(--ink-tertiary)]" />
              <input
                type="text"
                value={keyword}
                onChange={(e) => setKeyword(e.target.value)}
                placeholder="搜索标题或备注..."
                className="apple-input w-48 py-1.5 pl-8 pr-2.5 text-[12px]"
              />
            </div>
            <button
              type="button"
              onClick={load}
              disabled={loading}
              className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
            >
              {loading ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <RefreshCw className="h-3.5 w-3.5" />}
              刷新
            </button>
          </div>
        </div>

        {/* Category Pills */}
        <div className="mt-3.5 flex flex-wrap gap-1.5">
          {CATEGORY_TABS.map((cat) => {
            const Icon = cat.icon
            const active = modeFilter === cat.id
            return (
              <button
                key={cat.id}
                type="button"
                onClick={() => setModeFilter(cat.id)}
                className={`inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-[12px] font-medium transition-colors ${
                  active
                    ? 'border-[var(--accent)] bg-[var(--accent-soft)] text-[var(--accent)]'
                    : 'border-[var(--border-hairline)] bg-[var(--bg-card)] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                }`}
              >
                <Icon className="h-3.5 w-3.5" />
                {cat.label}
              </button>
            )
          })}
        </div>

        {/* Status Filter Strip */}
        <div className="mt-2.5 flex flex-wrap items-center gap-1.5">
          {STATUS_TABS.map((t) => (
            <button
              key={t.id}
              type="button"
              onClick={() => setStatusFilter(t.id)}
              className={`rounded-md px-2.5 py-1 text-[11.5px] font-medium transition-colors ${
                statusFilter === t.id
                  ? 'bg-[var(--ink-primary)] text-[var(--bg-canvas)]'
                  : 'bg-[var(--bg-input)] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
              }`}
            >
              {t.label}
            </button>
          ))}
        </div>
      </div>

      {/* Records List */}
      <div className="min-w-0 flex-1 overflow-y-auto px-6 py-4">
        {loading && items.length === 0 ? (
          <div className="flex items-center justify-center py-20 text-[13px] text-[var(--ink-tertiary)]">
            <Loader2 className="mr-2 h-4 w-4 animate-spin" /> 加载历史记录中…
          </div>
        ) : filtered.length === 0 ? (
          <div className="flex flex-col items-center justify-center rounded-2xl border border-dashed border-[var(--border-hairline)] py-20 text-center">
            <HistoryIcon className="mb-2 h-8 w-8 text-[var(--ink-tertiary)] opacity-50" />
            <div className="text-[13.5px] font-medium text-[var(--ink-secondary)]">暂无符合筛选条件的记录</div>
            <div className="mt-1 text-[12px] text-[var(--ink-tertiary)]">
              创作台、AI 视频、爆款解析与语音识别任务完成后会自动汇总在此
            </div>
          </div>
        ) : (
          <div className="grid grid-cols-1 gap-3 lg:grid-cols-2 2xl:grid-cols-3">
            {filtered.map((item) => {
              const badge = statusBadge(item.status)
              const modeInfo = MODE_LABELS[item.mode] || { label: item.mode, icon: Film, badgeCls: 'border-[var(--border-hairline)] bg-[var(--bg-input)] text-[var(--ink-secondary)]' }
              const ModeIcon = modeInfo.icon
              const primaryLabel =
                item.mode === 'video_analyze' ? '查看拆解' : item.mode === 'asr' ? '查看转写' : '继续编辑'
              const PrimaryIcon = item.mode === 'video_analyze' || item.mode === 'asr' ? Eye : Edit3
              return (
                <article key={item.id} className="apple-card flex min-w-0 flex-col justify-between gap-2.5 p-3.5">
                  <div className="flex min-w-0 gap-3">
                    <div className="flex h-20 w-16 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-input)]">
                      {item.thumbURL ? (
                        <img src={item.thumbURL} alt={item.title} className="h-full w-full object-cover" loading="lazy" />
                      ) : (
                        <ModeIcon className="h-5 w-5 text-[var(--ink-tertiary)]" strokeWidth={1.6} />
                      )}
                    </div>

                    <div className="min-w-0 flex-1 space-y-1">
                      <div className="flex flex-wrap items-center gap-1.5">
                        <span className={`rounded border px-1.5 py-0.5 text-[10px] font-medium ${modeInfo.badgeCls}`}>
                          {modeInfo.label}
                        </span>
                        <span className={`rounded border px-1.5 py-0.5 text-[10px] font-medium ${badge.cls}`}>
                          {badge.text}
                          {item.progressPct > 0 && item.status !== 'completed' ? ` ${item.progressPct}%` : ''}
                        </span>
                        <span className="ml-auto inline-flex items-center gap-1 tabular-nums text-[10.5px] text-[var(--ink-tertiary)]">
                          <Clock className="h-3 w-3" />
                          {formatTime(item.updatedAt || item.createdAt)}
                        </span>
                      </div>

                      <h3 className="truncate text-[13px] font-semibold text-[var(--ink-primary)]" title={item.title}>
                        {item.title || '未命名任务'}
                      </h3>

                      <div className="flex items-center gap-1.5 text-[11px]">
                        {item.assetsReady ? (
                          <CheckCircle2 className="h-3 w-3 shrink-0 text-[var(--status-green)]" />
                        ) : (
                          <AlertTriangle className="h-3 w-3 shrink-0 text-amber-500" />
                        )}
                        <span className={item.assetsReady ? 'truncate text-[var(--ink-secondary)]' : 'truncate text-amber-500'}>
                          {item.assetsSummary || item.progressNote}
                        </span>
                      </div>

                      {item.status === 'running' && (
                        <div className="h-1.5 overflow-hidden rounded-full bg-[var(--bg-input)]">
                          <div className="h-full rounded-full bg-[var(--accent)]" style={{ width: `${Math.max(4, item.progressPct)}%` }} />
                        </div>
                      )}
                    </div>
                  </div>

                  <div className="flex flex-wrap items-center justify-between gap-2 border-t border-[var(--border-hairline)] pt-2">
                    <span className="min-w-0 flex-1 truncate text-[10.5px] text-[var(--ink-tertiary)]">
                      {item.progressNote || item.id}
                    </span>
                    <div className="flex shrink-0 items-center gap-1.5">
                      {item.outputPath && (item.mode === 'ai_video' || item.mode === 'web_anim' || item.mode === 'stock_mix' || item.mode === 'template_run' || item.mode === 'video_analyze') && (
                        <button
                          type="button"
                          onClick={() => handleOpenViral(item)}
                          className="apple-btn-secondary flex items-center gap-1 px-2 py-1 text-[11px]"
                          title="直接将整条视频 Base64 传给模型做热度评估"
                        >
                          <Flame className="h-3 w-3 text-[var(--accent)]" />
                          热度评估
                        </button>
                      )}
                      <button
                        type="button"
                        onClick={() => app()?.OpenHistoryAssetsDir(item.id)}
                        className="apple-btn-secondary flex items-center gap-1 px-2 py-1 text-[11px]"
                        title="打开目录"
                      >
                        <FolderOpen className="h-3 w-3" />
                      </button>
                      <button
                        type="button"
                        onClick={() => handlePrimaryAction(item)}
                        className="apple-btn-primary flex items-center gap-1 px-2.5 py-1 text-[11px]"
                      >
                        <PrimaryIcon className="h-3 w-3" />
                        {primaryLabel}
                      </button>
                      <button
                        type="button"
                        onClick={() => handleDelete(item)}
                        className="rounded-lg p-1 text-[var(--ink-tertiary)] hover:bg-red-500/10 hover:text-red-500"
                        title="移除记录"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </div>
                  </div>
                </article>
              )
            })}
          </div>
        )}
      </div>

      {viralTarget && (
        <ViralScoreModal
          open={Boolean(viralTarget)}
          onClose={() => setViralTarget(null)}
          initialRequest={viralTarget.req}
          initialVideoPath={viralTarget.videoPath}
        />
      )}
    </div>
  )
}
