import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  Check,
  CheckCircle2,
  Circle,
  Download,
  FileUp,
  Lightbulb,
  Loader2,
  Pencil,
  Plus,
  Search,
  Sparkles,
  Trash2,
  Wand2,
  X,
} from 'lucide-react'
import { app } from '../api'
import type {
  AppToast,
  GenerateViewpointsRequest,
  ViewpointItem,
  ViewpointLibrary,
} from '../types'

interface ViewpointsProps {
  onUseViewpoint: (topic: string, script: string) => void
  onNotify?: (t: Omit<AppToast, 'id'>) => void
}

type StatusFilter = 'all' | 'pending' | 'used'

const EMPTY_LIB: ViewpointLibrary = {
  id: '',
  name: '',
  positioning: '',
  boundaries: '',
  itemFormat: '标题——一句话核心钩子/知识点/反常识结论',
  description: '',
  itemCount: 0,
  usedCount: 0,
  createdAt: '',
  updatedAt: '',
}

const EMPTY_ITEM: ViewpointItem = {
  id: '',
  libraryID: '',
  groupLabel: 'A 基础常识',
  sortOrder: 0,
  title: '',
  content: '',
  hook: '',
  trivia: '',
  status: 'pending',
  linkedVideoID: '',
  createdAt: '',
  updatedAt: '',
}

function parseGroupList(raw: string): string[] {
  return raw
    .split(/[,\n，；;]+/)
    .map((s) => s.trim())
    .filter(Boolean)
}

export function Viewpoints({ onUseViewpoint, onNotify }: ViewpointsProps) {
  const [libraries, setLibraries] = useState<ViewpointLibrary[]>([])
  const [activeLibID, setActiveLibID] = useState<string>('')
  const [items, setItems] = useState<ViewpointItem[]>([])
  const [loadingLibs, setLoadingLibs] = useState(false)
  const [loadingItems, setLoadingItems] = useState(false)

  // Filters
  const [statusFilter, setStatusFilter] = useState<StatusFilter>('all')
  const [groupFilter, setGroupFilter] = useState<string>('全部')
  const [search, setSearch] = useState('')

  // Inline header edit
  const [editingHeader, setEditingHeader] = useState(false)
  const [headerDraft, setHeaderDraft] = useState<ViewpointLibrary>(EMPTY_LIB)
  const [savingHeader, setSavingHeader] = useState(false)

  // Create / rename library modal
  const [libModal, setLibModal] = useState<ViewpointLibrary | null>(null)
  const [savingLib, setSavingLib] = useState(false)

  // Import Markdown modal
  const [importOpen, setImportOpen] = useState(false)
  const [importName, setImportName] = useState('')
  const [importMD, setImportMD] = useState('')
  const [importing, setImporting] = useState(false)

  // AI batch generate modal
  const [aiOpen, setAiOpen] = useState(false)
  const [aiTopic, setAiTopic] = useState('')
  const [aiPositioning, setAiPositioning] = useState('')
  const [aiBoundaries, setAiBoundaries] = useState('')
  const [aiItemFormat, setAiItemFormat] = useState('标题——一句话钩子/反常识/实用结论')
  const [aiGroupsText, setAiGroupsText] = useState('A 基础常识, B 冷知识, C 避坑指南')
  const [aiCountPerGroup, setAiCountPerGroup] = useState(8)
  const [aiExtraPrompt, setAiExtraPrompt] = useState('')
  const [aiAppendToCurrent, setAiAppendToCurrent] = useState(false)
  const [generatingAI, setGeneratingAI] = useState(false)

  // Add/edit single item modal
  const [itemModal, setItemModal] = useState<ViewpointItem | null>(null)
  const [savingItem, setSavingItem] = useState(false)

  const [notice, setNotice] = useState('')
  const [errorMsg, setErrorMsg] = useState('')

  const flash = useCallback((msg: string) => {
    setNotice(msg)
    window.setTimeout(() => setNotice(''), 2600)
  }, [])

  const loadLibraries = useCallback(async (selectID?: string) => {
    setLoadingLibs(true)
    try {
      const list = (await app()?.ListViewpointLibraries()) || []
      setLibraries(list)
      setActiveLibID((prev) => {
        if (selectID && list.some((l) => l.id === selectID)) return selectID
        if (prev && list.some((l) => l.id === prev)) return prev
        return list[0]?.id || ''
      })
    } catch (e) {
      setErrorMsg('加载观点库失败：' + String(e))
    } finally {
      setLoadingLibs(false)
    }
  }, [])

  const loadItems = useCallback(async (libID: string) => {
    if (!libID) {
      setItems([])
      return
    }
    setLoadingItems(true)
    try {
      const list = (await app()?.ListViewpointItems(libID, '', '')) || []
      setItems(list)
    } catch (e) {
      setErrorMsg('加载观点条目失败：' + String(e))
    } finally {
      setLoadingItems(false)
    }
  }, [])

  useEffect(() => {
    loadLibraries()
  }, [loadLibraries])

  useEffect(() => {
    loadItems(activeLibID)
    setGroupFilter('全部')
    setEditingHeader(false)
  }, [activeLibID, loadItems])

  const activeLib = useMemo(
    () => libraries.find((l) => l.id === activeLibID) || null,
    [libraries, activeLibID],
  )

  const groupNames = useMemo(() => {
    const seen = new Set<string>()
    const ordered: string[] = []
    for (const it of items) {
      const g = (it.groupLabel || '未分组').trim()
      if (!seen.has(g)) {
        seen.add(g)
        ordered.push(g)
      }
    }
    return ordered
  }, [items])

  const stats = useMemo(() => {
    const total = items.length
    const used = items.filter((i) => i.status === 'used').length
    return { total, used, pending: total - used }
  }, [items])

  const filteredItems = useMemo(() => {
    const kw = search.trim().toLowerCase()
    return items.filter((it) => {
      if (statusFilter !== 'all' && it.status !== statusFilter) return false
      const g = (it.groupLabel || '未分组').trim()
      if (groupFilter !== '全部' && g !== groupFilter) return false
      if (kw) {
        const hay = `${it.title} ${it.content} ${it.hook} ${it.trivia} ${g}`.toLowerCase()
        if (!hay.includes(kw)) return false
      }
      return true
    })
  }, [items, statusFilter, groupFilter, search])

  const groupedItems = useMemo(() => {
    const map = new Map<string, ViewpointItem[]>()
    for (const it of filteredItems) {
      const g = (it.groupLabel || '未分组').trim()
      const arr = map.get(g) || []
      arr.push(it)
      map.set(g, arr)
    }
    return Array.from(map.entries())
  }, [filteredItems])

  function startEditHeader() {
    if (!activeLib) return
    setHeaderDraft({ ...activeLib })
    setEditingHeader(true)
  }

  async function saveHeader() {
    if (!headerDraft.name.trim()) return
    setSavingHeader(true)
    setErrorMsg('')
    try {
      const saved = await app()?.SaveViewpointLibrary(headerDraft)
      setEditingHeader(false)
      flash('观点库定位与规则已保存')
      await loadLibraries(saved?.id || headerDraft.id)
    } catch (e) {
      setErrorMsg('保存失败：' + String(e))
    } finally {
      setSavingHeader(false)
    }
  }

  async function handleSaveLibModal() {
    if (!libModal || !libModal.name.trim()) return
    setSavingLib(true)
    setErrorMsg('')
    try {
      const saved = await app()?.SaveViewpointLibrary(libModal)
      setLibModal(null)
      flash(libModal.id ? '已更新观点库' : '已新建观点库')
      await loadLibraries(saved?.id)
    } catch (e) {
      setErrorMsg('保存观点库失败：' + String(e))
    } finally {
      setSavingLib(false)
    }
  }

  async function handleDeleteLib(lib: ViewpointLibrary) {
    if (!window.confirm(`确定删除观点库「${lib.name}」及其全部条目吗？`)) return
    try {
      await app()?.DeleteViewpointLibrary(lib.id)
      flash('已删除观点库')
      await loadLibraries()
    } catch (e) {
      setErrorMsg('删除失败：' + String(e))
    }
  }

  async function handleExportMarkdown() {
    if (!activeLib) return
    setErrorMsg('')
    try {
      const md = await app()?.ExportViewpointsMarkdown(activeLib.id)
      if (!md) return
      const savedPath = await app()?.SaveTextFile(`${activeLib.name}_观点库.md`, md)
      if (savedPath) {
        onNotify?.({
          kind: 'success',
          title: 'Markdown 已导出',
          message: savedPath,
          actionLabel: '打开位置',
          onAction: () => app()?.OpenPathInExplorer(savedPath),
        })
        flash('已导出 Markdown 文件')
      }
    } catch (e) {
      setErrorMsg('导出失败：' + String(e))
    }
  }

  function handleReadLocalMD(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0]
    if (!file) return
    if (!importName.trim()) {
      setImportName(file.name.replace(/\.(md|markdown|txt)$/i, '').replace(/_观点库$/, ''))
    }
    const reader = new FileReader()
    reader.onload = () => {
      setImportMD(String(reader.result || ''))
    }
    reader.readAsText(file, 'utf-8')
    e.target.value = ''
  }

  async function handleImportMarkdown() {
    if (!importMD.trim()) {
      setErrorMsg('请先粘贴或选择 Markdown 内容')
      return
    }
    setImporting(true)
    setErrorMsg('')
    try {
      const lib = await app()?.ImportViewpointsMarkdown(importMD, importName.trim())
      setImportOpen(false)
      setImportMD('')
      setImportName('')
      if (lib) {
        flash(`已导入「${lib.name}」，共 ${lib.itemCount} 条观点`)
        await loadLibraries(lib.id)
        await loadItems(lib.id)
      }
    } catch (e) {
      setErrorMsg('导入失败：' + String(e))
    } finally {
      setImporting(false)
    }
  }

  function openAIModal() {
    setAiTopic(activeLib?.name || '')
    setAiPositioning(activeLib?.positioning || '')
    setAiBoundaries(activeLib?.boundaries || '')
    setAiItemFormat(activeLib?.itemFormat || '标题——一句话核心钩子/反常识/实用结论')
    setAiGroupsText(groupNames.length > 0 ? groupNames.join(', ') : 'A 基础常识, B 冷知识, C 避坑指南')
    setAiAppendToCurrent(Boolean(activeLib))
    setAiOpen(true)
  }

  async function handleGenerateAI() {
    if (!aiTopic.trim()) {
      setErrorMsg('请填写主题名称')
      return
    }
    const groups = parseGroupList(aiGroupsText)
    if (groups.length === 0) {
      setErrorMsg('请至少填写一个分组')
      return
    }
    setGeneratingAI(true)
    setErrorMsg('')
    try {
      const req: GenerateViewpointsRequest = {
        topic: aiTopic.trim(),
        positioning: aiPositioning.trim(),
        boundaries: aiBoundaries.trim(),
        itemFormat: aiItemFormat.trim(),
        groupLabels: groups,
        countPerGroup: Math.max(1, Math.min(30, Number(aiCountPerGroup) || 8)),
        extraPrompt: aiExtraPrompt.trim(),
      }
      const targetID = aiAppendToCurrent && activeLib ? activeLib.id : ''
      const lib = await app()?.GenerateViewpointsAI(req, targetID)
      setAiOpen(false)
      if (lib) {
        onNotify?.({
          kind: 'success',
          title: 'AI 观点生成完成',
          message: `已写入「${lib.name}」，当前共 ${lib.itemCount} 条观点`,
        })
        await loadLibraries(lib.id)
        await loadItems(lib.id)
      }
    } catch (e) {
      setErrorMsg('AI 生成观点失败：' + String(e))
    } finally {
      setGeneratingAI(false)
    }
  }

  async function handleToggleStatus(it: ViewpointItem) {
    const next: 'pending' | 'used' = it.status === 'used' ? 'pending' : 'used'
    try {
      await app()?.UpdateViewpointItemStatus(it.id, next, it.linkedVideoID || '')
      setItems((prev) => prev.map((x) => (x.id === it.id ? { ...x, status: next } : x)))
      setLibraries((prev) =>
        prev.map((l) =>
          l.id === it.libraryID
            ? { ...l, usedCount: Math.max(0, l.usedCount + (next === 'used' ? 1 : -1)) }
            : l,
        ),
      )
    } catch (e) {
      setErrorMsg('更新状态失败：' + String(e))
    }
  }

  async function handleSaveItem() {
    if (!itemModal || !activeLib) return
    if (!itemModal.title.trim()) {
      setErrorMsg('请输入观点标题')
      return
    }
    setSavingItem(true)
    setErrorMsg('')
    try {
      await app()?.SaveViewpointItem({
        ...itemModal,
        libraryID: activeLib.id,
        groupLabel: itemModal.groupLabel.trim() || 'A 基础常识',
      })
      setItemModal(null)
      flash(itemModal.id ? '观点已更新' : '已新增观点')
      await Promise.all([loadItems(activeLib.id), loadLibraries(activeLib.id)])
    } catch (e) {
      setErrorMsg('保存观点失败：' + String(e))
    } finally {
      setSavingItem(false)
    }
  }

  async function handleDeleteItem(it: ViewpointItem) {
    if (!activeLib) return
    try {
      await app()?.DeleteViewpointItem(it.id)
      setItems((prev) => prev.filter((x) => x.id !== it.id))
      await loadLibraries(activeLib.id)
      flash('已删除条目')
    } catch (e) {
      setErrorMsg('删除条目失败：' + String(e))
    }
  }

  async function handleEnterStudio(it: ViewpointItem) {
    const topicText = it.title.trim()
    const parts = [it.hook, it.content, it.trivia ? `延伸冷知识：${it.trivia}` : ''].filter(
      (s) => s && s.trim(),
    )
    const scriptText = parts.length > 0 ? `${topicText}\n\n${parts.join('\n')}` : topicText
    if (it.status !== 'used') {
      await app()?.UpdateViewpointItemStatus(it.id, 'used', it.linkedVideoID || '').catch(() => {})
    }
    onUseViewpoint(topicText, scriptText)
  }

  return (
    <div className="flex h-full min-h-0 overflow-hidden bg-[var(--bg-canvas)]">
      {/* Left Library Rail */}
      <aside className="flex w-[248px] shrink-0 flex-col border-r border-[var(--border-hairline)] bg-[var(--bg-sidebar)] p-4">
        <div className="mb-3 flex items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <Lightbulb className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.85} />
            <span className="text-[14px] font-semibold text-[var(--ink-primary)]">观点库</span>
          </div>
          <button
            type="button"
            onClick={() => setLibModal({ ...EMPTY_LIB })}
            className="apple-btn-secondary flex h-7 items-center gap-1 px-2 text-[11.5px]"
            title="新建观点库"
          >
            <Plus className="h-3.5 w-3.5" />
            新建
          </button>
        </div>

        <button
          type="button"
          onClick={openAIModal}
          className="apple-btn-primary mb-2 flex w-full items-center justify-center gap-1.5 py-2 text-[12.5px]"
        >
          <Sparkles className="h-3.5 w-3.5" />
          AI 批量生成爆款观点
        </button>

        <div className="mb-4 grid grid-cols-2 gap-1.5">
          <button
            type="button"
            onClick={() => {
              setImportName('')
              setImportMD('')
              setImportOpen(true)
            }}
            className="apple-btn-secondary flex items-center justify-center gap-1 py-1.5 text-[11.5px]"
          >
            <FileUp className="h-3 w-3" />
            导入 MD
          </button>
          <button
            type="button"
            disabled={!activeLib}
            onClick={handleExportMarkdown}
            className="apple-btn-secondary flex items-center justify-center gap-1 py-1.5 text-[11.5px]"
          >
            <Download className="h-3 w-3" />
            导出 MD
          </button>
        </div>

        <div className="mb-1.5 px-1 text-[10.5px] font-semibold tracking-wider text-[var(--ink-tertiary)] uppercase">
          我的主题库 ({libraries.length})
        </div>

        <div className="flex flex-1 flex-col gap-1.5 overflow-y-auto pr-0.5">
          {loadingLibs && libraries.length === 0 ? (
            <div className="flex items-center justify-center py-8 text-[12px] text-[var(--ink-tertiary)]">
              <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
              加载中…
            </div>
          ) : libraries.length === 0 ? (
            <div className="rounded-xl border border-dashed border-[var(--border-hairline)] p-4 text-center text-[11.5px] leading-relaxed text-[var(--ink-tertiary)]">
              还没有观点库。可点击上方「AI 批量生成」或「导入 MD」。
            </div>
          ) : (
            libraries.map((lib) => {
              const active = lib.id === activeLibID
              const pending = Math.max(0, lib.itemCount - lib.usedCount)
              return (
                <div
                  key={lib.id}
                  className={`group rounded-xl border p-2.5 transition-colors ${
                    active
                      ? 'border-[var(--accent)]/50 bg-[var(--bg-card)]'
                      : 'border-transparent bg-transparent hover:border-[var(--border-hairline)] hover:bg-[var(--bg-card)]/60'
                  }`}
                >
                  <button
                    type="button"
                    onClick={() => setActiveLibID(lib.id)}
                    className="w-full text-left"
                  >
                    <div className="flex items-center justify-between gap-2">
                      <span className="truncate text-[13px] font-medium text-[var(--ink-primary)]">
                        {lib.name}
                      </span>
                      <span className="shrink-0 tabular-nums text-[10.5px] text-[var(--ink-tertiary)]">
                        {lib.itemCount}
                      </span>
                    </div>
                    <div className="mt-1 flex items-center gap-2 tabular-nums text-[10.5px] text-[var(--ink-tertiary)]">
                      <span className="text-[var(--accent)]">待写 {pending}</span>
                      <span>·</span>
                      <span>已用 {lib.usedCount}</span>
                    </div>
                  </button>
                  <div className="mt-1.5 flex items-center justify-end gap-1 opacity-0 transition-opacity group-hover:opacity-100">
                    <button
                      type="button"
                      onClick={() => setLibModal({ ...lib })}
                      className="rounded p-1 text-[var(--ink-tertiary)] hover:bg-[var(--bg-hover)] hover:text-[var(--ink-primary)]"
                      title="重命名/编辑"
                    >
                      <Pencil className="h-3 w-3" />
                    </button>
                    <button
                      type="button"
                      onClick={() => handleDeleteLib(lib)}
                      className="rounded p-1 text-[var(--ink-tertiary)] hover:bg-red-500/10 hover:text-red-500"
                      title="删除观点库"
                    >
                      <Trash2 className="h-3 w-3" />
                    </button>
                  </div>
                </div>
              )
            })
          )}
        </div>
      </aside>

      {/* Main Content Area */}
      <div className="flex min-w-0 flex-1 flex-col overflow-y-auto px-7 py-6">
        <div className="mx-auto flex w-full max-w-[1280px] flex-col gap-5 pb-10">
          {errorMsg && (
            <div className="flex items-center justify-between gap-3 rounded-xl border border-red-500/35 bg-red-500/10 px-4 py-2.5 text-[12.5px] text-red-600 dark:text-red-400">
              <span>{errorMsg}</span>
              <button type="button" onClick={() => setErrorMsg('')} className="rounded p-0.5 hover:bg-red-500/15">
                <X className="h-3.5 w-3.5" />
              </button>
            </div>
          )}
          {notice && (
            <div className="rounded-xl border border-[var(--accent)]/30 bg-[var(--accent-soft)] px-4 py-2 text-[12.5px] text-[var(--accent)]">
              {notice}
            </div>
          )}

          {!activeLib ? (
            <div className="apple-card flex flex-col items-center justify-center gap-3 py-24 text-center">
              <div className="flex h-14 w-14 items-center justify-center rounded-2xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] text-[var(--accent)]">
                <Lightbulb className="h-7 w-7" strokeWidth={1.6} />
              </div>
              <h2 className="text-[16px] font-semibold text-[var(--ink-primary)]">搭建你的爆款观点库</h2>
              <p className="max-w-md text-[12.5px] leading-relaxed text-[var(--ink-secondary)]">
                按主题沉淀「定位 / 边界 / 分组 / 编号观点」，一键导入或导出 Markdown，随时将待写观点送入创作台成片。
              </p>
              <div className="mt-2 flex items-center gap-2.5">
                <button type="button" onClick={openAIModal} className="apple-btn-primary flex items-center gap-1.5 px-4 py-2 text-[12.5px]">
                  <Sparkles className="h-3.5 w-3.5" />
                  AI 批量生成
                </button>
                <button
                  type="button"
                  onClick={() => {
                    setImportName('')
                    setImportMD('')
                    setImportOpen(true)
                  }}
                  className="apple-btn-secondary flex items-center gap-1.5 px-4 py-2 text-[12.5px]"
                >
                  <FileUp className="h-3.5 w-3.5" />
                  导入 Markdown
                </button>
                <button
                  type="button"
                  onClick={() => setLibModal({ ...EMPTY_LIB })}
                  className="apple-btn-secondary flex items-center gap-1.5 px-4 py-2 text-[12.5px]"
                >
                  <Plus className="h-3.5 w-3.5" />
                  新建空白库
                </button>
              </div>
            </div>
          ) : (
            <>
              {/* Top Library Header Card (Positioning / Boundaries / ItemFormat / Stats) */}
              <section className="apple-card p-5">
                <div className="flex flex-wrap items-start justify-between gap-4">
                  <div className="min-w-0 flex-1">
                    {editingHeader ? (
                      <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                        <div className="md:col-span-2">
                          <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">观点库名称</label>
                          <input
                            value={headerDraft.name}
                            onChange={(e) => setHeaderDraft({ ...headerDraft, name: e.target.value })}
                            className="apple-input w-full px-3 py-1.5 text-[13.5px] font-semibold"
                          />
                        </div>
                        <div>
                          <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">定位</label>
                          <textarea
                            rows={2}
                            value={headerDraft.positioning}
                            onChange={(e) => setHeaderDraft({ ...headerDraft, positioning: e.target.value })}
                            placeholder="例：面向新手养宠人的科学喂养与日常避坑账号"
                            className="apple-input w-full resize-none px-3 py-1.5 text-[12px]"
                          />
                        </div>
                        <div>
                          <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">边界</label>
                          <textarea
                            rows={2}
                            value={headerDraft.boundaries}
                            onChange={(e) => setHeaderDraft({ ...headerDraft, boundaries: e.target.value })}
                            placeholder="例：不做医疗处方推荐、不做焦虑营销、只讲可验证常识"
                            className="apple-input w-full resize-none px-3 py-1.5 text-[12px]"
                          />
                        </div>
                        <div className="md:col-span-2">
                          <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">每条格式</label>
                          <input
                            value={headerDraft.itemFormat}
                            onChange={(e) => setHeaderDraft({ ...headerDraft, itemFormat: e.target.value })}
                            className="apple-input w-full px-3 py-1.5 text-[12px]"
                          />
                        </div>
                        <div className="flex items-center gap-2 md:col-span-2">
                          <button
                            type="button"
                            disabled={savingHeader}
                            onClick={saveHeader}
                            className="apple-btn-primary flex items-center gap-1.5 px-3.5 py-1.5 text-[12px]"
                          >
                            {savingHeader ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Check className="h-3.5 w-3.5" />}
                            保存规则
                          </button>
                          <button
                            type="button"
                            onClick={() => setEditingHeader(false)}
                            className="apple-btn-secondary px-3.5 py-1.5 text-[12px]"
                          >
                            取消
                          </button>
                        </div>
                      </div>
                    ) : (
                      <>
                        <div className="flex flex-wrap items-center gap-2.5">
                          <h1 className="text-[20px] font-semibold tracking-tight text-[var(--ink-primary)]">
                            {activeLib.name}
                          </h1>
                          <button
                            type="button"
                            onClick={startEditHeader}
                            className="flex items-center gap-1 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-2 py-0.5 text-[11px] text-[var(--ink-secondary)] transition-colors hover:border-[var(--border-strong)] hover:text-[var(--ink-primary)]"
                          >
                            <Pencil className="h-3 w-3" />
                            编辑规则
                          </button>
                        </div>
                        <div className="mt-3 grid grid-cols-1 gap-2.5 text-[12px] md:grid-cols-3">
                          <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-3 py-2">
                            <div className="text-[10.5px] font-semibold text-[var(--ink-tertiary)]">定位</div>
                            <div className="mt-0.5 leading-relaxed text-[var(--ink-primary)]">
                              {activeLib.positioning || '未设置（点击「编辑规则」补充）'}
                            </div>
                          </div>
                          <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-3 py-2">
                            <div className="text-[10.5px] font-semibold text-[var(--ink-tertiary)]">边界</div>
                            <div className="mt-0.5 leading-relaxed text-[var(--ink-primary)]">
                              {activeLib.boundaries || '未设置（点击「编辑规则」补充）'}
                            </div>
                          </div>
                          <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-3 py-2">
                            <div className="text-[10.5px] font-semibold text-[var(--ink-tertiary)]">每条格式</div>
                            <div className="mt-0.5 leading-relaxed text-[var(--ink-primary)]">
                              {activeLib.itemFormat || '标题——钩子/内容'}
                            </div>
                          </div>
                        </div>
                      </>
                    )}
                  </div>

                  {/* Counters */}
                  <div className="flex shrink-0 items-center gap-2">
                    <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-3.5 py-2 text-center">
                      <div className="tabular-nums text-[18px] font-semibold text-[var(--ink-primary)]">{stats.total}</div>
                      <div className="text-[10.5px] text-[var(--ink-tertiary)]">总数</div>
                    </div>
                    <div className="rounded-xl border border-[var(--accent)]/30 bg-[var(--accent-soft)] px-3.5 py-2 text-center">
                      <div className="tabular-nums text-[18px] font-semibold text-[var(--accent)]">{stats.pending}</div>
                      <div className="text-[10.5px] text-[var(--accent)]">待写</div>
                    </div>
                    <div className="rounded-xl border border-emerald-500/30 bg-emerald-500/10 px-3.5 py-2 text-center">
                      <div className="tabular-nums text-[18px] font-semibold text-emerald-600 dark:text-emerald-400">
                        {stats.used}
                      </div>
                      <div className="text-[10.5px] text-emerald-600 dark:text-emerald-400">已用</div>
                    </div>
                  </div>
                </div>
              </section>

              {/* Toolbar: Status pills + Group filter + Search + Add Item */}
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex flex-wrap items-center gap-2">
                  <div className="inline-flex rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-input)] p-1 text-[12px]">
                    {(
                      [
                        { id: 'all', label: `全部 (${stats.total})` },
                        { id: 'pending', label: `待写观点 (${stats.pending})` },
                        { id: 'used', label: `已用 (${stats.used})` },
                      ] as const
                    ).map((opt) => (
                      <button
                        key={opt.id}
                        type="button"
                        onClick={() => setStatusFilter(opt.id)}
                        className={`rounded-lg px-3 py-1 font-medium transition-colors ${
                          statusFilter === opt.id
                            ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]'
                            : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                        }`}
                      >
                        {opt.label}
                      </button>
                    ))}
                  </div>

                  {groupNames.length > 0 && (
                    <div className="flex flex-wrap items-center gap-1.5">
                      {['全部', ...groupNames].map((g) => (
                        <button
                          key={g}
                          type="button"
                          onClick={() => setGroupFilter(g)}
                          className={`rounded-full border px-2.5 py-1 text-[11.5px] transition-colors ${
                            groupFilter === g
                              ? 'border-[var(--accent)] bg-[var(--accent-soft)] font-medium text-[var(--accent)]'
                              : 'border-[var(--border-hairline)] bg-[var(--bg-card)] text-[var(--ink-secondary)] hover:border-[var(--border-strong)]'
                          }`}
                        >
                          {g}
                        </button>
                      ))}
                    </div>
                  )}
                </div>

                <div className="flex items-center gap-2">
                  <div className="relative">
                    <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[var(--ink-tertiary)]" />
                    <input
                      value={search}
                      onChange={(e) => setSearch(e.target.value)}
                      placeholder="搜索观点 / 钩子…"
                      className="apple-input w-48 py-1.5 pl-8 pr-3 text-[12px]"
                    />
                  </div>
                  <button
                    type="button"
                    onClick={() =>
                      setItemModal({
                        ...EMPTY_ITEM,
                        libraryID: activeLib.id,
                        groupLabel: groupFilter !== '全部' ? groupFilter : groupNames[0] || 'A 基础常识',
                        sortOrder: items.length + 1,
                      })
                    }
                    className="apple-btn-secondary flex items-center gap-1 px-3 py-1.5 text-[12px]"
                  >
                    <Plus className="h-3.5 w-3.5" />
                    新增条目
                  </button>
                </div>
              </div>

              {/* Grouped Numbered Viewpoint List */}
              {loadingItems ? (
                <div className="apple-card flex items-center justify-center py-16 text-[12.5px] text-[var(--ink-tertiary)]">
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  加载观点条目…
                </div>
              ) : groupedItems.length === 0 ? (
                <div className="apple-card flex flex-col items-center justify-center gap-2 py-16 text-center text-[12.5px] text-[var(--ink-secondary)]">
                  <p>{items.length === 0 ? '当前观点库暂无条目。' : '没有符合当前筛选条件的观点。'}</p>
                  {items.length === 0 && (
                    <button
                      type="button"
                      onClick={openAIModal}
                      className="apple-btn-primary mt-1 flex items-center gap-1.5 px-3.5 py-1.5 text-[12px]"
                    >
                      <Sparkles className="h-3.5 w-3.5" />
                      用 AI 生成一批观点
                    </button>
                  )}
                </div>
              ) : (
                <div className="flex flex-col gap-4">
                  {groupedItems.map(([group, list]) => (
                    <section key={group} className="apple-card overflow-hidden">
                      <div className="flex items-center justify-between border-b border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-5 py-3">
                        <h3 className="text-[14px] font-semibold text-[var(--ink-primary)]">{group}</h3>
                        <span className="tabular-nums text-[11.5px] text-[var(--ink-tertiary)]">
                          {list.length} 条 · 待写 {list.filter((i) => i.status !== 'used').length}
                        </span>
                      </div>
                      <div className="divide-y divide-[var(--border-hairline)]">
                        {list.map((it, idx) => {
                          const isUsed = it.status === 'used'
                          const num = it.sortOrder > 0 ? it.sortOrder : idx + 1
                          const desc = it.hook || it.content
                          return (
                            <div
                              key={it.id}
                              className="flex flex-wrap items-start justify-between gap-3 px-5 py-3.5 transition-colors hover:bg-[var(--bg-hover)]"
                            >
                              <div className="flex min-w-0 flex-1 items-start gap-3">
                                <span className="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-md border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] tabular-nums text-[11.5px] font-semibold text-[var(--ink-secondary)]">
                                  {num}
                                </span>
                                <div className="min-w-0 flex-1">
                                  <div className="flex flex-wrap items-baseline gap-x-1.5 gap-y-0.5 text-[13.5px] leading-snug">
                                    <span
                                      className={`font-semibold ${
                                        isUsed
                                          ? 'text-[var(--ink-secondary)] line-through decoration-[var(--border-strong)]'
                                          : 'text-[var(--ink-primary)]'
                                      }`}
                                    >
                                      {it.title}
                                    </span>
                                    {desc && (
                                      <span className="text-[12.5px] text-[var(--ink-secondary)]">
                                        ——{desc}
                                      </span>
                                    )}
                                  </div>
                                  {it.hook && it.content && it.content !== it.hook && (
                                    <p className="mt-1 text-[12px] leading-relaxed text-[var(--ink-secondary)]">
                                      {it.content}
                                    </p>
                                  )}
                                  {it.trivia && (
                                    <p className="mt-1 text-[11.5px] text-[var(--ink-tertiary)]">
                                      冷知识/补充：{it.trivia}
                                    </p>
                                  )}
                                </div>
                              </div>

                              <div className="flex shrink-0 items-center gap-1.5">
                                <button
                                  type="button"
                                  onClick={() => handleToggleStatus(it)}
                                  className={`flex items-center gap-1 rounded-full border px-2.5 py-1 text-[11px] font-medium transition-colors ${
                                    isUsed
                                      ? 'border-emerald-500/35 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
                                      : 'border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] text-[var(--ink-secondary)] hover:border-[var(--accent)] hover:text-[var(--accent)]'
                                  }`}
                                  title="切换待写 / 已用状态"
                                >
                                  {isUsed ? (
                                    <CheckCircle2 className="h-3 w-3" />
                                  ) : (
                                    <Circle className="h-3 w-3" />
                                  )}
                                  {isUsed ? '已用' : '待写'}
                                </button>
                                <button
                                  type="button"
                                  onClick={() => setItemModal({ ...it })}
                                  className="flex h-7 w-7 items-center justify-center rounded-lg text-[var(--ink-tertiary)] transition-colors hover:bg-[var(--bg-input)] hover:text-[var(--ink-primary)]"
                                  title="编辑"
                                >
                                  <Pencil className="h-3.5 w-3.5" />
                                </button>
                                <button
                                  type="button"
                                  onClick={() => handleDeleteItem(it)}
                                  className="flex h-7 w-7 items-center justify-center rounded-lg text-[var(--ink-tertiary)] transition-colors hover:bg-red-500/10 hover:text-red-500"
                                  title="删除"
                                >
                                  <Trash2 className="h-3.5 w-3.5" />
                                </button>
                                <button
                                  type="button"
                                  onClick={() => handleEnterStudio(it)}
                                  className="apple-btn-primary flex items-center gap-1 px-2.5 py-1 text-[11.5px]"
                                >
                                  <Wand2 className="h-3 w-3" />
                                  进入创作
                                </button>
                              </div>
                            </div>
                          )
                        })}
                      </div>
                    </section>
                  ))}
                </div>
              )}
            </>
          )}
        </div>
      </div>

      {/* Create/Rename Library Modal */}
      {libModal && (
        <div className="fixed inset-0 z-[100] flex items-center justify-center bg-black/40 p-4">
          <div className="apple-card w-full max-w-lg p-6">
            <div className="mb-4 flex items-center justify-between">
              <h3 className="text-[15px] font-semibold">{libModal.id ? '编辑观点库' : '新建观点库'}</h3>
              <button type="button" onClick={() => setLibModal(null)} className="rounded p-1 text-[var(--ink-tertiary)] hover:bg-[var(--bg-hover)]">
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="flex flex-col gap-3">
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">名称</label>
                <input
                  value={libModal.name}
                  onChange={(e) => setLibModal({ ...libModal, name: e.target.value })}
                  placeholder="例：小狗开饭啦"
                  className="apple-input w-full px-3 py-2 text-[13px]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">定位</label>
                <textarea
                  rows={2}
                  value={libModal.positioning}
                  onChange={(e) => setLibModal({ ...libModal, positioning: e.target.value })}
                  placeholder="账号人设、受众与核心价值"
                  className="apple-input w-full resize-none px-3 py-2 text-[12.5px]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">边界</label>
                <textarea
                  rows={2}
                  value={libModal.boundaries}
                  onChange={(e) => setLibModal({ ...libModal, boundaries: e.target.value })}
                  placeholder="不写什么、避免哪些误导或红线"
                  className="apple-input w-full resize-none px-3 py-2 text-[12.5px]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">每条格式</label>
                <input
                  value={libModal.itemFormat}
                  onChange={(e) => setLibModal({ ...libModal, itemFormat: e.target.value })}
                  className="apple-input w-full px-3 py-2 text-[12.5px]"
                />
              </div>
            </div>
            <div className="mt-5 flex justify-end gap-2">
              <button type="button" onClick={() => setLibModal(null)} className="apple-btn-secondary px-4 py-1.5 text-[12.5px]">
                取消
              </button>
              <button
                type="button"
                disabled={savingLib || !libModal.name.trim()}
                onClick={handleSaveLibModal}
                className="apple-btn-primary flex items-center gap-1.5 px-4 py-1.5 text-[12.5px]"
              >
                {savingLib && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
                保存
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Import Markdown Modal */}
      {importOpen && (
        <div className="fixed inset-0 z-[100] flex items-center justify-center bg-black/40 p-4">
          <div className="apple-card w-full max-w-2xl p-6">
            <div className="mb-4 flex items-center justify-between">
              <h3 className="text-[15px] font-semibold">导入 Markdown 观点库</h3>
              <button type="button" onClick={() => setImportOpen(false)} className="rounded p-1 text-[var(--ink-tertiary)] hover:bg-[var(--bg-hover)]">
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="flex flex-col gap-3">
              <div className="flex flex-wrap items-end gap-3">
                <div className="min-w-[200px] flex-1">
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">观点库名称（可选，留空自动从标题提取）</label>
                  <input
                    value={importName}
                    onChange={(e) => setImportName(e.target.value)}
                    placeholder="例：小狗开饭啦"
                    className="apple-input w-full px-3 py-2 text-[12.5px]"
                  />
                </div>
                <label className="apple-btn-secondary flex cursor-pointer items-center gap-1.5 px-3.5 py-2 text-[12px]">
                  <FileUp className="h-3.5 w-3.5" />
                  读取 .md 文件
                  <input type="file" accept=".md,.markdown,.txt" onChange={handleReadLocalMD} className="hidden" />
                </label>
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">
                  Markdown 内容（兼容「定位 / 边界 / 每条格式」头部与 `## A 基础常识`、`1. 标题——钩子` 结构）
                </label>
                <textarea
                  rows={12}
                  value={importMD}
                  onChange={(e) => setImportMD(e.target.value)}
                  placeholder={'# 小狗开饭啦 观点库\n定位：面向新手养狗人\n边界：不做医疗处方\n\n## A 基础常识\n1. 狗狗一天到底该吃几顿——幼犬和成犬完全不一样'}
                  className="apple-input w-full resize-y px-3 py-2 font-mono text-[12px] leading-relaxed"
                />
              </div>
            </div>
            <div className="mt-5 flex justify-end gap-2">
              <button type="button" onClick={() => setImportOpen(false)} className="apple-btn-secondary px-4 py-1.5 text-[12.5px]">
                取消
              </button>
              <button
                type="button"
                disabled={importing || !importMD.trim()}
                onClick={handleImportMarkdown}
                className="apple-btn-primary flex items-center gap-1.5 px-4 py-1.5 text-[12.5px]"
              >
                {importing && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
                开始导入
              </button>
            </div>
          </div>
        </div>
      )}

      {/* AI Batch Generate Modal */}
      {aiOpen && (
        <div className="fixed inset-0 z-[100] flex items-center justify-center bg-black/40 p-4">
          <div className="apple-card w-full max-w-2xl p-6">
            <div className="mb-4 flex items-center justify-between">
              <div className="flex items-center gap-2">
                <Sparkles className="h-4 w-4 text-[var(--accent)]" />
                <h3 className="text-[15px] font-semibold">AI 批量生成爆款观点</h3>
              </div>
              <button type="button" onClick={() => setAiOpen(false)} className="rounded p-1 text-[var(--ink-tertiary)] hover:bg-[var(--bg-hover)]">
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="grid grid-cols-1 gap-3.5 md:grid-cols-2">
              <div className="md:col-span-2">
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">主题 *</label>
                <input
                  value={aiTopic}
                  onChange={(e) => setAiTopic(e.target.value)}
                  placeholder="例：小狗开饭啦 / 新手租房避坑 / 职场沟通"
                  className="apple-input w-full px-3 py-2 text-[13px]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">定位</label>
                <textarea
                  rows={2}
                  value={aiPositioning}
                  onChange={(e) => setAiPositioning(e.target.value)}
                  placeholder="目标受众与账号价值"
                  className="apple-input w-full resize-none px-3 py-2 text-[12.5px]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">边界</label>
                <textarea
                  rows={2}
                  value={aiBoundaries}
                  onChange={(e) => setAiBoundaries(e.target.value)}
                  placeholder="禁区、避免营销感或违规说法"
                  className="apple-input w-full resize-none px-3 py-2 text-[12.5px]"
                />
              </div>
              <div className="md:col-span-2">
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">分组（逗号或换行分隔）</label>
                <input
                  value={aiGroupsText}
                  onChange={(e) => setAiGroupsText(e.target.value)}
                  placeholder="A 基础常识, B 冷知识, C 避坑指南"
                  className="apple-input w-full px-3 py-2 text-[12.5px]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">每组条数</label>
                <input
                  type="number"
                  min={1}
                  max={30}
                  value={aiCountPerGroup}
                  onChange={(e) => setAiCountPerGroup(Number(e.target.value))}
                  className="apple-input w-full tabular-nums px-3 py-2 text-[12.5px]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">每条格式</label>
                <input
                  value={aiItemFormat}
                  onChange={(e) => setAiItemFormat(e.target.value)}
                  className="apple-input w-full px-3 py-2 text-[12.5px]"
                />
              </div>
              <div className="md:col-span-2">
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">补充要求（可选）</label>
                <input
                  value={aiExtraPrompt}
                  onChange={(e) => setAiExtraPrompt(e.target.value)}
                  placeholder="例：多给反常识对比、口语化、适合 30-45 秒口播"
                  className="apple-input w-full px-3 py-2 text-[12.5px]"
                />
              </div>
              {activeLib && (
                <label className="flex cursor-pointer items-center gap-2 text-[12px] text-[var(--ink-secondary)] md:col-span-2">
                  <input
                    type="checkbox"
                    checked={aiAppendToCurrent}
                    onChange={(e) => setAiAppendToCurrent(e.target.checked)}
                    className="h-4 w-4 accent-[var(--accent)]"
                  />
                  追加到当前观点库「{activeLib.name}」（取消勾选则新建独立观点库）
                </label>
              )}
            </div>
            <div className="mt-5 flex justify-end gap-2">
              <button type="button" onClick={() => setAiOpen(false)} className="apple-btn-secondary px-4 py-1.5 text-[12.5px]">
                取消
              </button>
              <button
                type="button"
                disabled={generatingAI || !aiTopic.trim()}
                onClick={handleGenerateAI}
                className="apple-btn-primary flex items-center gap-1.5 px-4 py-1.5 text-[12.5px]"
              >
                {generatingAI ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Sparkles className="h-3.5 w-3.5" />}
                {generatingAI ? '正在生成…' : '立即生成'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Add/Edit Single Item Modal */}
      {itemModal && (
        <div className="fixed inset-0 z-[100] flex items-center justify-center bg-black/40 p-4">
          <div className="apple-card w-full max-w-lg p-6">
            <div className="mb-4 flex items-center justify-between">
              <h3 className="text-[15px] font-semibold">{itemModal.id ? '编辑观点条目' : '新增观点条目'}</h3>
              <button type="button" onClick={() => setItemModal(null)} className="rounded p-1 text-[var(--ink-tertiary)] hover:bg-[var(--bg-hover)]">
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="flex flex-col gap-3">
              <div className="grid grid-cols-[1fr_92px] gap-2.5">
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">所属分组</label>
                  <input
                    value={itemModal.groupLabel}
                    onChange={(e) => setItemModal({ ...itemModal, groupLabel: e.target.value })}
                    placeholder="A 基础常识"
                    className="apple-input w-full px-3 py-2 text-[12.5px]"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">编号</label>
                  <input
                    type="number"
                    value={itemModal.sortOrder}
                    onChange={(e) => setItemModal({ ...itemModal, sortOrder: Number(e.target.value) })}
                    className="apple-input w-full tabular-nums px-3 py-2 text-[12.5px]"
                  />
                </div>
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">观点标题 *</label>
                <input
                  value={itemModal.title}
                  onChange={(e) => setItemModal({ ...itemModal, title: e.target.value })}
                  placeholder="例：给狗泡狗粮千万别用滚烫开水"
                  className="apple-input w-full px-3 py-2 text-[12.5px]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">核心钩子（可选）</label>
                <input
                  value={itemModal.hook}
                  onChange={(e) => setItemModal({ ...itemModal, hook: e.target.value })}
                  placeholder="一句话破题或反常识悬念"
                  className="apple-input w-full px-3 py-2 text-[12.5px]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">展开内容 / 结论（可选）</label>
                <textarea
                  rows={3}
                  value={itemModal.content}
                  onChange={(e) => setItemModal({ ...itemModal, content: e.target.value })}
                  className="apple-input w-full resize-none px-3 py-2 text-[12.5px]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">冷知识 / 补充（可选）</label>
                <input
                  value={itemModal.trivia}
                  onChange={(e) => setItemModal({ ...itemModal, trivia: e.target.value })}
                  className="apple-input w-full px-3 py-2 text-[12.5px]"
                />
              </div>
            </div>
            <div className="mt-5 flex justify-end gap-2">
              <button type="button" onClick={() => setItemModal(null)} className="apple-btn-secondary px-4 py-1.5 text-[12.5px]">
                取消
              </button>
              <button
                type="button"
                disabled={savingItem || !itemModal.title.trim()}
                onClick={handleSaveItem}
                className="apple-btn-primary flex items-center gap-1.5 px-4 py-1.5 text-[12.5px]"
              >
                {savingItem && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
                保存条目
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
