import { useMemo, useState } from 'react'
import { Grid2X2, Image as ImageIcon, Maximize2, Search, X } from 'lucide-react'
import type { AnimSkill } from '../types'

interface VisualSkillPickerProps {
  skills: AnimSkill[]
  value: string
  onChange: (id: string) => void
  label?: string
  emptyText?: string
  onManage?: () => void
  compact?: boolean
}

export function VisualSkillPicker({
  skills,
  value,
  onChange,
  label = '视觉 / 动画风格',
  emptyText = '请选择风格',
  onManage,
  compact = false,
}: VisualSkillPickerProps) {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [group, setGroup] = useState('ALL')
  const [zoomURL, setZoomURL] = useState('')

  const selected = skills.find((s) => s.id === value) || skills[0]

  const groups = useMemo(() => {
    const set = new Set<string>()
    for (const s of skills) {
      if (s.family) set.add(s.family)
    }
    return Array.from(set)
  }, [skills])

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return skills.filter((s) => {
      if (group !== 'ALL' && (s.family || '') !== group) return false
      if (!q) return true
      return (
        s.name.toLowerCase().includes(q) ||
        s.id.toLowerCase().includes(q) ||
        (s.category || '').toLowerCase().includes(q) ||
        (s.family || '').toLowerCase().includes(q) ||
        (s.description || '').toLowerCase().includes(q)
      )
    })
  }, [skills, query, group])

  return (
    <>
      <div className={`flex items-center justify-between gap-3 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] ${compact ? 'p-2' : 'p-2.5'}`}>
        <div className="flex min-w-0 flex-1 items-center gap-3">
          {selected?.preview ? (
            <button
              type="button"
              onClick={() => setZoomURL(selected.preview!)}
              title="点击放大查看效果图"
              className={`group relative shrink-0 overflow-hidden rounded-lg border border-[var(--border-hairline)] bg-black/20 ${compact ? 'h-11 w-20' : 'h-14 w-24'}`}
            >
              <img
                src={selected.preview}
                alt={selected.name}
                decoding="async"
                className="h-full w-full object-cover"
              />
            </button>
          ) : (
            <div className={`flex shrink-0 items-center justify-center rounded-lg border border-dashed border-[var(--border-hairline)] text-[var(--ink-tertiary)] ${compact ? 'h-11 w-20' : 'h-14 w-24'}`}>
              <ImageIcon className="h-4 w-4" />
            </div>
          )}

          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-1.5">
              <span className="truncate text-[12.5px] font-semibold text-[var(--ink-primary)]">
                {selected ? selected.name : emptyText}
              </span>
              {selected?.family && (
                <span className="shrink-0 rounded bg-[var(--accent-soft)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--accent)]">
                  {selected.family}
                </span>
              )}
              {selected?.category && !compact && (
                <span className="shrink-0 rounded bg-[var(--bg-input)] px-1.5 py-0.5 text-[10px] text-[var(--ink-secondary)]">
                  {selected.category}
                </span>
              )}
            </div>
            {!compact && (
              <p className="mt-0.5 line-clamp-1 text-[11px] text-[var(--ink-secondary)]">
                {selected?.description || '点击右侧切换全部画风与效果图'}
              </p>
            )}
          </div>
        </div>

        <div className="flex shrink-0 items-center gap-2">
          {onManage && !compact && (
            <button
              type="button"
              onClick={onManage}
              className="text-[11.5px] font-medium text-[var(--accent)] hover:underline"
            >
              管理
            </button>
          )}
          <button
            type="button"
            onClick={() => setOpen(true)}
            className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
          >
            <Grid2X2 className="h-3.5 w-3.5" />
            <span>切换画风 ({skills.length})</span>
          </button>
        </div>
      </div>

      {/* Lightweight flat modal gallery (zero backdrop-blur for 4K 240Hz smoothness) */}
      {open && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/65 p-5"
          onClick={() => setOpen(false)}
        >
          <div
            className="flex max-h-[86vh] w-full max-w-[1040px] flex-col overflow-hidden rounded-2xl border border-[var(--border-hairline)] bg-[var(--bg-card)]"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[var(--border-hairline)] px-5 py-3.5">
              <div>
                <h3 className="text-[15px] font-semibold text-[var(--ink-primary)]">{label}</h3>
                <p className="mt-0.5 text-[11.5px] text-[var(--ink-tertiary)]">
                  共 {skills.length} 款轻量 WebP 效果图，点击卡片即刻选中
                </p>
              </div>
              <div className="flex items-center gap-2">
                <div className="relative">
                  <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[var(--ink-tertiary)]" />
                  <input
                    type="text"
                    value={query}
                    onChange={(e) => setQuery(e.target.value)}
                    placeholder="搜索画风、编号、分类…"
                    className="apple-input w-56 py-1.5 pl-8 pr-3 text-[12px]"
                  />
                </div>
                <button
                  type="button"
                  onClick={() => setOpen(false)}
                  className="apple-btn-secondary p-1.5"
                  aria-label="关闭"
                >
                  <X className="h-4 w-4" />
                </button>
              </div>
            </div>

            {groups.length > 1 && (
              <div className="flex flex-wrap items-center gap-1.5 border-b border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-5 py-2.5">
                <button
                  type="button"
                  onClick={() => setGroup('ALL')}
                  className={`rounded-full px-3 py-1 text-[11.5px] font-medium ${
                    group === 'ALL' ? 'bg-[var(--accent)] text-white' : 'bg-[var(--bg-input)] text-[var(--ink-secondary)]'
                  }`}
                >
                  全部 ({skills.length})
                </button>
                {groups.map((g) => {
                  const cnt = skills.filter((s) => s.family === g).length
                  return (
                    <button
                      key={g}
                      type="button"
                      onClick={() => setGroup(g)}
                      className={`rounded-full px-3 py-1 text-[11.5px] font-medium ${
                        group === g ? 'bg-[var(--accent)] text-white' : 'bg-[var(--bg-input)] text-[var(--ink-secondary)]'
                      }`}
                    >
                      {g} ({cnt})
                    </button>
                  )
                })}
              </div>
            )}

            <div className="grid flex-1 grid-cols-2 gap-3 overflow-y-auto p-5 md:grid-cols-3 lg:grid-cols-4">
              {filtered.map((sk) => {
                const active = sk.id === value
                return (
                  <div
                    key={sk.id}
                    onClick={() => {
                      onChange(sk.id)
                      setOpen(false)
                    }}
                    className={`cursor-pointer overflow-hidden rounded-xl border text-left transition-colors ${
                      active
                        ? 'border-[var(--accent)] bg-[var(--accent-soft)]'
                        : 'border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] hover:border-[var(--border-strong)]'
                    }`}
                  >
                    <div className="relative aspect-video w-full overflow-hidden bg-black/20">
                      {sk.preview ? (
                        <img
                          src={sk.preview}
                          alt={sk.name}
                          loading="lazy"
                          decoding="async"
                          className="h-full w-full object-cover"
                        />
                      ) : (
                        <div className="flex h-full w-full items-center justify-center text-[var(--ink-tertiary)]">
                          <ImageIcon className="h-5 w-5" />
                        </div>
                      )}
                      {sk.preview && (
                        <button
                          type="button"
                          onClick={(e) => {
                            e.stopPropagation()
                            setZoomURL(sk.preview!)
                          }}
                          title="放大预览"
                          className="absolute right-1.5 top-1.5 rounded-md bg-black/65 p-1 text-white/90 hover:bg-black/85"
                        >
                          <Maximize2 className="h-3 w-3" />
                        </button>
                      )}
                    </div>
                    <div className="p-2.5">
                      <div className="line-clamp-1 text-[12px] font-semibold text-[var(--ink-primary)]">{sk.name}</div>
                      <div className="mt-1 flex items-center gap-1.5">
                        <span className="rounded bg-[var(--bg-input)] px-1.5 py-0.5 text-[10px] text-[var(--ink-secondary)]">
                          {sk.category}
                        </span>
                      </div>
                      <div className="mt-1 line-clamp-2 text-[10.5px] leading-relaxed text-[var(--ink-tertiary)]">
                        {sk.description}
                      </div>
                    </div>
                  </div>
                )
              })}
              {filtered.length === 0 && (
                <div className="col-span-full py-12 text-center text-[13px] text-[var(--ink-tertiary)]">
                  未找到匹配的画风，请换个关键词试试
                </div>
              )}
            </div>
          </div>
        </div>
      )}

      {zoomURL && (
        <div
          className="fixed inset-0 z-[60] flex items-center justify-center bg-black/85 p-6"
          onClick={() => setZoomURL('')}
        >
          <img src={zoomURL} alt="画风预览" className="max-h-full max-w-full rounded-xl object-contain" />
        </div>
      )}
    </>
  )
}
