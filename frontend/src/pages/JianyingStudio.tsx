import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import {
  AlertTriangle,
  CheckCircle2,
  FileAudio,
  FileOutput,
  Film,
  FolderOpen,
  Loader2,
  Lock,
  LockOpen,
  Mic,
  Play,
  RefreshCw,
  Save,
  Scissors,
  Search,
  X,
} from 'lucide-react'
import { app, formatDuration } from '../api'
import { JianyingRulePanel } from '../components/JianyingRulePanel'
import type {
  AppToast,
  AutoExportJianyingResult,
  BatchCloneJianyingResult,
  BGMTrack,
  DraftInspection,
  DraftMediaClip,
  DraftSummary,
  ExportDraftResult,
  JianyingStatusDTO,
  SpeakerOption,
  TextEdit,
  VoiceOption,
} from '../types'

interface JianyingStudioProps {
  defaultDraftDir?: string
  onNotify?: (t: Omit<AppToast, 'id'>) => void
}

type TabKey = 'drafts' | 'rules' | 'batch' | 'voices' | 'export'

export function JianyingStudio({ defaultDraftDir, onNotify }: JianyingStudioProps) {
  const [tab, setTab] = useState<TabKey>('drafts')
  const [status, setStatus] = useState<JianyingStatusDTO | null>(null)
  const [loadingStatus, setLoadingStatus] = useState(false)
  const [errorMsg, setErrorMsg] = useState('')

  // Drafts tab
  const [drafts, setDrafts] = useState<DraftSummary[]>([])
  const [loadingDrafts, setLoadingDrafts] = useState(false)
  const [inspectingPath, setInspectingPath] = useState('')
  const [autoExportingPath, setAutoExportingPath] = useState('')
  const [autoExportResult, setAutoExportResult] = useState<AutoExportJianyingResult | null>(null)
  const [autoExportOutDir, setAutoExportOutDir] = useState('')
  const [inspection, setInspection] = useState<DraftInspection | null>(null)
  const [textDrafts, setTextDrafts] = useState<Record<string, string>>({})
  const [savingTexts, setSavingTexts] = useState(false)

  // Voices tab
  const [speakers, setSpeakers] = useState<SpeakerOption[]>([])
  const [speakerSearch, setSpeakerSearch] = useState('')
  const [sampleText, setSampleText] = useState('你好，这是剪映云端音色试听效果测试。')
  const [previewingSpeaker, setPreviewingSpeaker] = useState('')
  const [previewAudioURL, setPreviewAudioURL] = useState('')
  const [previewNote, setPreviewNote] = useState('')
  const audioRef = useRef<HTMLAudioElement | null>(null)

  // Export tab
  const [exportName, setExportName] = useState('MochiClip_导出草稿')
  const [exportAspect, setExportAspect] = useState<'9:16' | '16:9'>('9:16')
  const [exportGapMs, setExportGapMs] = useState(180)
  const [exportOverwrite, setExportOverwrite] = useState(true)
  const [clipPaths, setClipPaths] = useState<string[]>([])
  const [voicePath, setVoicePath] = useState('')
  const [bgmPath, setBgmPath] = useState('')
  const [scriptText, setScriptText] = useState('')
  const [exporting, setExporting] = useState(false)
  const [exportResult, setExportResult] = useState<ExportDraftResult | null>(null)

  // Batch Template Clone tab
  const [tplDir, setTplDir] = useState('')
  const [batchPrefix, setBatchPrefix] = useState('批量成片')
  const [batchScriptsText, setBatchScriptsText] = useState('第一句强钩子开场\n第二句痛点解析\n第三句行动引导\n---\n另一条爆款开头\n核心方法拆解\n关注收藏不迷路')
  const [batchEnableTTS, setBatchEnableTTS] = useState(true)
  const [batchVoice, setBatchVoice] = useState('sami:zh_male_vopyounan')
  const [batchRate, setBatchRate] = useState('+0%')
  const [batchGapMs, setBatchGapMs] = useState(180)
  const [batchBGM, setBatchBGM] = useState('')
  const [batchBGMVol, setBatchBGMVol] = useState(0.2)
  const [voices, setVoices] = useState<VoiceOption[]>([])
  const [bgmList, setBgmList] = useState<BGMTrack[]>([])
  const [batchRunning, setBatchRunning] = useState(false)
  const [batchResult, setBatchResult] = useState<BatchCloneJianyingResult | null>(null)

  const refreshStatusAndDrafts = useCallback(async () => {
    setLoadingStatus(true)
    setErrorMsg('')
    try {
      const st = await app()?.GetJianyingStatus()
      if (st) {
        setStatus(st)
        const root = defaultDraftDir || st.draftsRoot
        setLoadingDrafts(true)
        try {
          const list = (await app()?.ListJianyingDrafts(root)) || []
          setDrafts(list)
        } finally {
          setLoadingDrafts(false)
        }
      }
    } catch (e) {
      setErrorMsg('检测剪映环境失败：' + String(e))
    } finally {
      setLoadingStatus(false)
    }
  }, [defaultDraftDir])

  const loadSpeakers = useCallback(async () => {
    try {
      const list = (await app()?.ListJianyingSpeakers()) || []
      setSpeakers(list)
    } catch {
      setSpeakers([])
    }
  }, [])

  useEffect(() => {
    refreshStatusAndDrafts()
    loadSpeakers()
    app()?.ListVoices().then((v) => v && setVoices(v)).catch(() => {})
    app()?.ListBGMTracks().then((b) => b && setBgmList(b)).catch(() => {})
  }, [refreshStatusAndDrafts, loadSpeakers])

  async function handleInspect(d: DraftSummary) {
    setInspectingPath(d.path)
    setErrorMsg('')
    try {
      const res = await app()?.InspectJianyingDraft(d.path)
      if (res) {
        setInspection(res)
        const map: Record<string, string> = {}
        for (const t of res.texts || []) {
          map[`${t.materialID}#${t.index}`] = t.text
        }
        setTextDrafts(map)
      }
    } catch (e) {
      setErrorMsg('解析草稿失败：' + String(e))
    } finally {
      setInspectingPath('')
    }
  }

  async function handleAutoExportDraft(d: DraftSummary) {
    setAutoExportingPath(d.path)
    setAutoExportResult(null)
    setErrorMsg('')
    try {
      const res = await app()?.AutoExportJianyingDraft({
        draftName: d.name,
        draftPath: d.path,
        outputDir: autoExportOutDir.trim() || undefined,
        returnHome: true,
        timeoutSec: 300,
      })
      if (res) {
        setAutoExportResult(res)
        onNotify?.({
          kind: 'success',
          title: '剪映自动导出完成',
          message: `${res.draftName} → ${res.outputPath || '已完成'}`,
        })
      }
    } catch (e) {
      setErrorMsg('自动导出失败：' + String(e))
    } finally {
      setAutoExportingPath('')
    }
  }

  async function handleSaveDraftTexts() {
    if (!inspection) return
    const edits: TextEdit[] = []
    for (const t of inspection.texts || []) {
      const key = `${t.materialID}#${t.index}`
      const next = textDrafts[key]
      if (next !== undefined && next !== t.text) {
        edits.push({ materialID: t.materialID, index: t.index, text: next })
      }
    }
    if (edits.length === 0) {
      onNotify?.({ kind: 'info', title: '没有改动', message: '请先修改任意一条字幕或文本后再保存。' })
      return
    }
    setSavingTexts(true)
    setErrorMsg('')
    try {
      const res = await app()?.UpdateJianyingDraftTexts(inspection.path, edits)
      onNotify?.({
        kind: 'success',
        title: `已回写 ${res?.updatedCount ?? edits.length} 条文本`,
        message: res?.backupPath ? `自动备份：${res.backupPath}` : '已保存回草稿',
      })
      const refreshed = await app()?.InspectJianyingDraft(inspection.path)
      if (refreshed) {
        setInspection(refreshed)
        const map: Record<string, string> = {}
        for (const t of refreshed.texts || []) map[`${t.materialID}#${t.index}`] = t.text
        setTextDrafts(map)
      }
    } catch (e) {
      setErrorMsg('回写草稿失败：' + String(e))
    } finally {
      setSavingTexts(false)
    }
  }

  const filteredSpeakers = useMemo(() => {
    const kw = speakerSearch.trim().toLowerCase()
    if (!kw) return speakers
    return speakers.filter((s) =>
      `${s.name} ${s.id} ${s.style} ${s.language} ${s.gender}`.toLowerCase().includes(kw),
    )
  }, [speakers, speakerSearch])

  async function handlePreviewVoice(sp: SpeakerOption) {
    if (!sampleText.trim()) return
    setPreviewingSpeaker(sp.id)
    setPreviewNote('')
    setErrorMsg('')
    try {
      const res = await app()?.PreviewJianyingVoice(sampleText.trim(), sp.id)
      if (res?.audioURL) {
        setPreviewAudioURL(res.audioURL)
        setPreviewNote(res.fallbackNote || `音色：${sp.name}（${res.providerUsed}）`)
        window.setTimeout(() => {
          audioRef.current?.play().catch(() => {})
        }, 60)
      }
    } catch (e) {
      setErrorMsg('试听失败：' + String(e))
    } finally {
      setPreviewingSpeaker('')
    }
  }

  async function handlePickClips() {
    const vids = (await app()?.SelectMediaFiles('video').catch(() => [])) || []
    if (vids.length > 0) setClipPaths((prev) => Array.from(new Set([...prev, ...vids])))
  }

  async function handlePickImages() {
    const imgs = (await app()?.SelectMediaFiles('image').catch(() => [])) || []
    if (imgs.length > 0) setClipPaths((prev) => Array.from(new Set([...prev, ...imgs])))
  }

  async function handleExportDraft() {
    if (!exportName.trim()) {
      setErrorMsg('请填写草稿名称')
      return
    }
    const paragraphs = scriptText
      .split(/\r?\n/)
      .map((l) => l.trim())
      .filter(Boolean)
      .map((text) => ({ text, audioPath: '', durationSec: 0 }))

    const clips: DraftMediaClip[] = clipPaths.map((p) => ({
      path: p,
      isImage: /\.(jpe?g|png|webp|bmp)$/i.test(p),
      durationSec: 0,
      startSec: 0,
      width: 0,
      height: 0,
    }))

    setExporting(true)
    setErrorMsg('')
    setExportResult(null)
    try {
      const res = await app()?.ExportToJianyingDraft({
        rootDir: defaultDraftDir || status?.draftsRoot || '',
        draftName: exportName.trim(),
        width: exportAspect === '9:16' ? 1080 : 1920,
        height: exportAspect === '9:16' ? 1920 : 1080,
        fps: 30,
        overwrite: exportOverwrite,
        gapMs: Math.max(0, Number(exportGapMs) || 180),
        videoClips: clips,
        voiceAudio: voicePath ? { path: voicePath, durationSec: 0, startSec: 0, volume: 1, name: '配音' } : null,
        bgmAudio: bgmPath ? { path: bgmPath, durationSec: 0, startSec: 0, volume: 0.22, name: 'BGM' } : null,
        paragraphs,
      })
      if (res) {
        setExportResult(res)
        onNotify?.({
          kind: 'success',
          title: '剪映草稿导出成功',
          message: `已写入 ${res.draftPath}`,
          actionLabel: '打开目录',
          onAction: () => app()?.OpenPathInExplorer(res.draftPath),
        })
        refreshStatusAndDrafts()
      }
    } catch (e) {
      setErrorMsg('导出剪映草稿失败：' + String(e))
    } finally {
      setExporting(false)
    }
  }

  return (
    <div className="h-full overflow-y-auto px-7 py-6">
      <div className="mx-auto flex w-full max-w-[1280px] flex-col gap-5 pb-10">
        {/* Header */}
        <div className="flex flex-wrap items-end justify-between gap-4 border-b border-[var(--border-hairline)] pb-4">
          <div>
            <div className="flex items-center gap-2">
              <Scissors className="h-5 w-5 text-[var(--accent)]" strokeWidth={1.85} />
              <h1 className="text-[21px] font-semibold tracking-tight">剪映联动</h1>
            </div>
            <p className="mt-1 text-[12.5px] text-[var(--ink-secondary)]">
              自动探测本机剪映草稿箱与设备凭证，支持加密草稿查看回写、SAMI 音色试听与一键导出工程
            </p>
          </div>
          <div className="inline-flex rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-input)] p-1 text-[12.5px]">
            {(
              [
                { id: 'drafts', label: '本地草稿箱 & 编辑' },
                { id: 'rules', label: '规则自动剪辑 & 云端库' },
                { id: 'batch', label: '模板批量克隆' },
                { id: 'voices', label: '剪映音色试听' },
                { id: 'export', label: '一键导出草稿' },
              ] as const
            ).map((t) => (
              <button
                key={t.id}
                type="button"
                onClick={() => setTab(t.id)}
                className={`rounded-lg px-3.5 py-1.5 font-medium transition-colors ${
                  tab === t.id
                    ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]'
                    : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                }`}
              >
                {t.label}
              </button>
            ))}
          </div>
        </div>

        {/* Status Strip */}
        <section className="apple-card flex flex-wrap items-center justify-between gap-3 px-5 py-3.5">
          <div className="flex min-w-0 flex-wrap items-center gap-4 text-[12px]">
            <div className="flex min-w-0 items-center gap-2">
              <span
                className={`h-2 w-2 shrink-0 rounded-full ${
                  status?.draftsRootExists ? 'bg-[var(--status-green)]' : 'bg-[var(--status-amber)]'
                }`}
              />
              <span className="shrink-0 text-[var(--ink-tertiary)]">草稿目录：</span>
              <span className="truncate font-mono text-[var(--ink-primary)]" title={status?.draftsRoot}>
                {status?.draftsRoot || '未检测到'}
              </span>
              <span
                className={`shrink-0 rounded-full border px-2 py-0.5 text-[10.5px] font-medium ${
                  status?.draftsRootExists
                    ? 'border-emerald-500/35 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
                    : 'border-amber-500/35 bg-amber-500/10 text-amber-600 dark:text-amber-400'
                }`}
              >
                {status?.draftsRootExists ? '已存在' : '未找到'}
              </span>
            </div>

            <div className="flex items-center gap-2">
              <span className="text-[var(--ink-tertiary)]">凭证：</span>
              <span
                className={`rounded-full border px-2 py-0.5 text-[10.5px] font-medium ${
                  status?.configFound
                    ? 'border-emerald-500/35 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
                    : 'border-[var(--border-hairline)] bg-[var(--bg-input)] text-[var(--ink-secondary)]'
                }`}
              >
                {status?.configFound ? `device_id/iid 已探测` : '未探测到 device_id/iid'}
              </span>
            </div>

            <div className="tabular-nums text-[var(--ink-secondary)]">
              音色数：<span className="font-semibold text-[var(--ink-primary)]">{status?.speakerCount ?? speakers.length}</span>
            </div>
          </div>

          <div className="flex shrink-0 items-center gap-2">
            <button
              type="button"
              disabled={loadingStatus}
              onClick={refreshStatusAndDrafts}
              className="apple-btn-secondary flex items-center gap-1 px-3 py-1.5 text-[12px]"
            >
              <RefreshCw className={`h-3.5 w-3.5 ${loadingStatus ? 'animate-spin' : ''}`} />
              刷新
            </button>
            <button
              type="button"
              disabled={!status?.draftsRoot}
              onClick={() => status?.draftsRoot && app()?.OpenPathInExplorer(status.draftsRoot)}
              className="apple-btn-secondary flex items-center gap-1 px-3 py-1.5 text-[12px]"
            >
              <FolderOpen className="h-3.5 w-3.5" />
              打开草稿目录
            </button>
          </div>
        </section>

        {errorMsg && (
          <div className="flex items-center justify-between gap-3 rounded-xl border border-red-500/35 bg-red-500/10 px-4 py-2.5 text-[12.5px] text-red-600 dark:text-red-400">
            <span>{errorMsg}</span>
            <button type="button" onClick={() => setErrorMsg('')} className="rounded p-0.5 hover:bg-red-500/15">
              <X className="h-3.5 w-3.5" />
            </button>
          </div>
        )}

        {autoExportResult && (
          <div className="rounded-xl border border-emerald-500/35 bg-emerald-500/10 px-4 py-3 text-[12px] text-emerald-700 dark:text-emerald-300">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2 font-medium">
                <CheckCircle2 className="h-4 w-4 shrink-0" />
                <span>自动导出成功：{autoExportResult.draftName}</span>
                {autoExportResult.durationSec > 0 && (
                  <span className="tabular-nums opacity-80">· {formatDuration(autoExportResult.durationSec)}</span>
                )}
                {autoExportResult.fileSize > 0 && (
                  <span className="tabular-nums opacity-80">· {(autoExportResult.fileSize / (1024 * 1024)).toFixed(2)} MB</span>
                )}
                <span className="tabular-nums opacity-80">· 耗时 {autoExportResult.elapsedSec.toFixed(1)}s</span>
              </div>
              <div className="flex items-center gap-2">
                {autoExportResult.outputPath && (
                  <button
                    type="button"
                    onClick={() => app()?.OpenPathInExplorer(autoExportResult.outputPath)}
                    className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11px]"
                  >
                    <FolderOpen className="h-3 w-3" />
                    打开成片位置
                  </button>
                )}
                <button type="button" onClick={() => setAutoExportResult(null)} className="rounded p-0.5 hover:bg-emerald-500/15">
                  <X className="h-3.5 w-3.5" />
                </button>
              </div>
            </div>
            {autoExportResult.outputPath && (
              <div className="mt-1 truncate font-mono text-[11px] opacity-90">{autoExportResult.outputPath}</div>
            )}
          </div>
        )}

        {/* TAB A: Drafts & Decrypt Edit */}
        {tab === 'drafts' && (
          <div className="grid grid-cols-1 gap-5 xl:grid-cols-[minmax(0,1fr)_minmax(0,1.2fr)]">
            <section className="apple-card overflow-hidden">
              <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-5 py-3">
                <h2 className="text-[14px] font-semibold">本机剪映草稿列表</h2>
                <div className="flex items-center gap-2">
                  <button
                    type="button"
                    title="选择自动导出 MP4 保存目录（避免 C 盘空间不足）"
                    onClick={async () => {
                      const dir = await app()?.SelectDirectory('选择导出 MP4 保存目录', autoExportOutDir)
                      if (dir) setAutoExportOutDir(dir)
                    }}
                    className="apple-btn-secondary max-w-[180px] truncate px-2 py-1 text-[11px]"
                  >
                    {autoExportOutDir ? `存至：${autoExportOutDir.split(/[\\/]/).pop()}` : '默认导出目录'}
                  </button>
                  <span className="tabular-nums text-[11.5px] text-[var(--ink-tertiary)]">{drafts.length} 个草稿</span>
                </div>
              </div>
              {loadingDrafts ? (
                <div className="flex items-center justify-center py-16 text-[12.5px] text-[var(--ink-tertiary)]">
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  扫描草稿目录…
                </div>
              ) : drafts.length === 0 ? (
                <div className="py-16 text-center text-[12.5px] text-[var(--ink-tertiary)]">
                  未扫描到剪映草稿，可在「设置 → 渲染与下载 / 剪映联动」手动指定草稿目录
                </div>
              ) : (
                <div className="max-h-[600px] divide-y divide-[var(--border-hairline)] overflow-y-auto">
                  {drafts.map((d) => {
                    const selected = inspection?.path === d.path
                    return (
                      <div
                        key={d.path}
                        className={`flex flex-wrap items-center justify-between gap-3 px-5 py-3.5 transition-colors ${
                          selected ? 'bg-[var(--accent-soft)]' : 'hover:bg-[var(--bg-hover)]'
                        }`}
                      >
                        <div className="min-w-0 flex-1">
                          <div className="flex items-center gap-2">
                            <span className="truncate text-[13.5px] font-medium text-[var(--ink-primary)]">
                              {d.name}
                            </span>
                            <span
                              className={`inline-flex shrink-0 items-center gap-1 rounded-full border px-2 py-0.5 text-[10.5px] font-medium ${
                                d.isEncrypted
                                  ? 'border-amber-500/35 bg-amber-500/10 text-amber-600 dark:text-amber-400'
                                  : 'border-emerald-500/35 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
                              }`}
                            >
                              {d.isEncrypted ? <Lock className="h-2.5 w-2.5" /> : <LockOpen className="h-2.5 w-2.5" />}
                              {d.isEncrypted ? '加密草稿' : '明文草稿'}
                            </span>
                          </div>
                          <div className="mt-1 flex flex-wrap items-center gap-2 tabular-nums text-[11px] text-[var(--ink-tertiary)]">
                            <span>{d.trackCount} 轨道</span>
                            <span>·</span>
                            <span>{d.segmentCount} 片段</span>
                            {d.durationSec > 0 && (
                              <>
                                <span>·</span>
                                <span>{formatDuration(d.durationSec)}</span>
                              </>
                            )}
                            {d.modifiedAt && (
                              <>
                                <span>·</span>
                                <span>{d.modifiedAt.slice(0, 16).replace('T', ' ')}</span>
                              </>
                            )}
                          </div>
                        </div>
                        <div className="flex shrink-0 items-center gap-1.5">
                          <button
                            type="button"
                            disabled={!!autoExportingPath}
                            onClick={() => handleAutoExportDraft(d)}
                            title="Win32 + Win10/11 原生 OCR 自动打开剪映 11.x 导出 MP4（执行期间请勿动鼠标）"
                            className="apple-btn-primary flex shrink-0 items-center gap-1 px-2.5 py-1.5 text-[11.5px]"
                          >
                            {autoExportingPath === d.path ? (
                              <Loader2 className="h-3 w-3 animate-spin" />
                            ) : (
                              <FileOutput className="h-3 w-3" />
                            )}
                            {autoExportingPath === d.path ? '导出中…' : '自动导出'}
                          </button>
                          <button
                            type="button"
                            disabled={inspectingPath === d.path}
                            onClick={() => handleInspect(d)}
                            className="apple-btn-secondary flex shrink-0 items-center gap-1 px-3 py-1.5 text-[11.5px]"
                          >
                            {inspectingPath === d.path && <Loader2 className="h-3 w-3 animate-spin" />}
                            解析查看
                          </button>
                        </div>
                      </div>
                    )
                  })}
                </div>
              )}
            </section>

            <section className="apple-card flex flex-col overflow-hidden">
              <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-5 py-3">
                <h2 className="truncate text-[14px] font-semibold">
                  {inspection ? `草稿详情：${inspection.name}` : '草稿解析与字幕编辑'}
                </h2>
                {inspection && inspection.texts && inspection.texts.length > 0 && (
                  <button
                    type="button"
                    disabled={savingTexts}
                    onClick={handleSaveDraftTexts}
                    className="apple-btn-primary flex items-center gap-1 px-3 py-1.5 text-[11.5px]"
                  >
                    {savingTexts ? <Loader2 className="h-3 w-3 animate-spin" /> : <Save className="h-3 w-3" />}
                    保存回草稿（自动备份 .mochi.bak）
                  </button>
                )}
              </div>

              {!inspection ? (
                <div className="flex flex-1 items-center justify-center py-20 text-[12.5px] text-[var(--ink-tertiary)]">
                  在左侧点击任意草稿的「解析查看」查看轨道结构并编辑字幕文案
                </div>
              ) : (
                <div className="flex max-h-[600px] flex-col gap-4 overflow-y-auto p-5">
                  {inspection.warning && (
                    <div className="flex items-start gap-2 rounded-xl border border-amber-500/35 bg-amber-500/10 p-3 text-[12px] text-amber-700 dark:text-amber-300">
                      <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0" />
                      <span>{inspection.warning}</span>
                    </div>
                  )}

                  {/* Track Summary */}
                  <div className="flex flex-wrap gap-2">
                    <span className="rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-2.5 py-1 tabular-nums text-[11.5px]">
                      轨道 {inspection.trackCount}
                    </span>
                    <span className="rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-2.5 py-1 tabular-nums text-[11.5px]">
                      片段 {inspection.segmentCount}
                    </span>
                    <span className="rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-2.5 py-1 tabular-nums text-[11.5px]">
                      时长 {formatDuration(inspection.durationSec)}
                    </span>
                    {(inspection.tracks || []).map((t) => (
                      <span
                        key={t.id}
                        className="rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-input)] px-2.5 py-1 text-[11px] text-[var(--ink-secondary)]"
                      >
                        {t.name || t.type} ({t.segmentCount})
                      </span>
                    ))}
                  </div>

                  {/* Editable Texts */}
                  <div className="flex flex-col gap-2.5">
                    <div className="text-[12.5px] font-semibold text-[var(--ink-primary)]">
                      字幕 / 文本素材（{inspection.texts?.length || 0} 条）
                    </div>
                    {(!inspection.texts || inspection.texts.length === 0) ? (
                      <div className="rounded-xl border border-dashed border-[var(--border-hairline)] py-8 text-center text-[12px] text-[var(--ink-tertiary)]">
                        未解析出可编辑文本素材（若为高版本未知加密草稿请参考上方提示）
                      </div>
                    ) : (
                      inspection.texts.map((t) => {
                        const key = `${t.materialID}#${t.index}`
                        return (
                          <div key={key} className="flex items-start gap-2.5">
                            <span className="mt-2 flex h-5 w-6 shrink-0 items-center justify-center rounded bg-[var(--bg-input)] tabular-nums text-[10.5px] text-[var(--ink-tertiary)]">
                              {t.index + 1}
                            </span>
                            <input
                              value={textDrafts[key] ?? t.text}
                              onChange={(e) => setTextDrafts((prev) => ({ ...prev, [key]: e.target.value }))}
                              className="apple-input flex-1 px-3 py-1.5 text-[12.5px]"
                            />
                          </div>
                        )
                      })
                    )}
                  </div>
                </div>
              )}
            </section>
          </div>
        )}

        {/* TAB B: Voices Preview */}
        {tab === 'voices' && (
          <section className="apple-card flex flex-col gap-4 p-5">
            <div className="flex flex-wrap items-end gap-3">
              <div className="min-w-[260px] flex-1">
                <label className="mb-1 block text-[12px] font-medium text-[var(--ink-secondary)]">试听文案</label>
                <input
                  value={sampleText}
                  onChange={(e) => setSampleText(e.target.value)}
                  className="apple-input w-full px-3 py-2 text-[13px]"
                  placeholder="输入要试听的中文句子…"
                />
              </div>
              <div className="relative w-56">
                <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[var(--ink-tertiary)]" />
                <input
                  value={speakerSearch}
                  onChange={(e) => setSpeakerSearch(e.target.value)}
                  placeholder="筛选音色/风格…"
                  className="apple-input w-full py-2 pl-8 pr-3 text-[12.5px]"
                />
              </div>
            </div>

            {previewAudioURL && (
              <div className="flex flex-wrap items-center gap-3 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3">
                <audio ref={audioRef} controls src={previewAudioURL} className="h-9 flex-1 min-w-[220px]" />
                {previewNote && <span className="text-[12px] text-[var(--ink-secondary)]">{previewNote}</span>}
              </div>
            )}

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {filteredSpeakers.map((sp) => (
                <div
                  key={sp.id}
                  className="flex items-center justify-between gap-3 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3.5"
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-1.5">
                      <Mic className="h-3.5 w-3.5 shrink-0 text-[var(--accent)]" />
                      <span className="truncate text-[13px] font-semibold text-[var(--ink-primary)]">{sp.name}</span>
                    </div>
                    <div className="mt-1 flex flex-wrap items-center gap-1.5 text-[11px] text-[var(--ink-tertiary)]">
                      <span>{sp.gender}</span>
                      <span>·</span>
                      <span>{sp.style}</span>
                      <span className="font-mono text-[10.5px] opacity-75">{sp.id}</span>
                    </div>
                  </div>
                  <button
                    type="button"
                    disabled={previewingSpeaker === sp.id}
                    onClick={() => handlePreviewVoice(sp)}
                    className="apple-btn-secondary flex shrink-0 items-center gap-1 px-3 py-1.5 text-[11.5px]"
                  >
                    {previewingSpeaker === sp.id ? (
                      <Loader2 className="h-3 w-3 animate-spin" />
                    ) : (
                      <Play className="h-3 w-3" />
                    )}
                    试听音色
                  </button>
                </div>
              ))}
              {filteredSpeakers.length === 0 && (
                <div className="py-12 text-center text-[12.5px] text-[var(--ink-tertiary)] sm:col-span-2 lg:col-span-3">
                  未找到匹配的剪映音色
                </div>
              )}
            </div>
          </section>
        )}

        {/* TAB C: One-click Export to Jianying Draft */}
        {tab === 'export' && (
          <section className="apple-card p-6">
            <div className="mb-5 flex items-center gap-2">
              <FileOutput className="h-4.5 w-4.5 text-[var(--accent)]" />
              <div>
                <h2 className="text-[15px] font-semibold">一键导出到剪映草稿</h2>
                <p className="text-[12px] text-[var(--ink-secondary)]">
                  直接生成标准 `draft_content.json` / `draft_meta_info.json` 工程，打开剪映即可二次精剪
                </p>
              </div>
            </div>

            <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
              <div className="md:col-span-2">
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">草稿名称 *</label>
                <input
                  value={exportName}
                  onChange={(e) => setExportName(e.target.value)}
                  className="apple-input w-full px-3 py-2 text-[13px]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">画幅比例</label>
                <div className="grid grid-cols-2 gap-1.5 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-input)] p-1 text-[12px]">
                  <button
                    type="button"
                    onClick={() => setExportAspect('9:16')}
                    className={`rounded-lg py-1.5 font-medium transition-colors ${
                      exportAspect === '9:16' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'
                    }`}
                  >
                    9:16 竖屏
                  </button>
                  <button
                    type="button"
                    onClick={() => setExportAspect('16:9')}
                    className={`rounded-lg py-1.5 font-medium transition-colors ${
                      exportAspect === '16:9' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'
                    }`}
                  >
                    16:9 横屏
                  </button>
                </div>
              </div>

              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">段落间隔（ms）</label>
                <input
                  type="number"
                  min={0}
                  max={2000}
                  value={exportGapMs}
                  onChange={(e) => setExportGapMs(Number(e.target.value))}
                  className="apple-input w-full tabular-nums px-3 py-2 text-[12.5px]"
                />
              </div>

              <label className="flex cursor-pointer items-center gap-2 self-end rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-3.5 py-2 text-[12.5px] md:col-span-2">
                <input
                  type="checkbox"
                  checked={exportOverwrite}
                  onChange={(e) => setExportOverwrite(e.target.checked)}
                  className="h-4 w-4 accent-[var(--accent)]"
                />
                若同名草稿已存在则覆盖重写
              </label>

              {/* Media Clips */}
              <div className="md:col-span-3">
                <div className="mb-1.5 flex flex-wrap items-center justify-between gap-2">
                  <label className="text-[12px] text-[var(--ink-secondary)]">视频 / 图片素材（可选，按顺序铺轨）</label>
                  <div className="flex gap-2">
                    <button type="button" onClick={handlePickClips} className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11.5px]">
                      <Film className="h-3 w-3" />
                      添加视频
                    </button>
                    <button type="button" onClick={handlePickImages} className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11.5px]">
                      添加图片
                    </button>
                    {clipPaths.length > 0 && (
                      <button
                        type="button"
                        onClick={() => setClipPaths([])}
                        className="text-[11.5px] text-[var(--ink-tertiary)] hover:text-[var(--ink-primary)]"
                      >
                        清空
                      </button>
                    )}
                  </div>
                </div>
                <div className="min-h-[48px] rounded-xl border border-dashed border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-2.5">
                  {clipPaths.length === 0 ? (
                    <span className="text-[11.5px] text-[var(--ink-tertiary)]">未选择素材（也可只导出字幕与音频草稿）</span>
                  ) : (
                    <div className="flex flex-wrap gap-1.5">
                      {clipPaths.map((p) => (
                        <span
                          key={p}
                          className="inline-flex items-center gap-1 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card)] px-2 py-1 text-[11px]"
                        >
                          <span className="max-w-[220px] truncate">{p.split(/[\\/]/).pop()}</span>
                          <button
                            type="button"
                            onClick={() => setClipPaths((prev) => prev.filter((x) => x !== p))}
                            className="text-[var(--ink-tertiary)] hover:text-red-500"
                          >
                            <X className="h-3 w-3" />
                          </button>
                        </span>
                      ))}
                    </div>
                  )}
                </div>
              </div>

              {/* Voice & BGM */}
              <div className="md:col-span-3 grid grid-cols-1 gap-4 md:grid-cols-2">
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">主配音音频（可选）</label>
                  <div className="flex gap-2">
                    <input
                      value={voicePath}
                      onChange={(e) => setVoicePath(e.target.value)}
                      placeholder="留空不添加主配音轨"
                      className="apple-input flex-1 px-3 py-2 text-[12px]"
                    />
                    <button
                      type="button"
                      onClick={async () => {
                        const p = await app()?.SelectAudioFile().catch(() => '')
                        if (p) setVoicePath(p)
                      }}
                      className="apple-btn-secondary flex shrink-0 items-center gap-1 px-3 text-[12px]"
                    >
                      <FileAudio className="h-3.5 w-3.5" />
                      选择
                    </button>
                  </div>
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">背景音乐 BGM（可选）</label>
                  <div className="flex gap-2">
                    <input
                      value={bgmPath}
                      onChange={(e) => setBgmPath(e.target.value)}
                      placeholder="留空不添加 BGM 轨"
                      className="apple-input flex-1 px-3 py-2 text-[12px]"
                    />
                    <button
                      type="button"
                      onClick={async () => {
                        const p = await app()?.SelectAudioFile().catch(() => '')
                        if (p) setBgmPath(p)
                      }}
                      className="apple-btn-secondary flex shrink-0 items-center gap-1 px-3 text-[12px]"
                    >
                      <FileAudio className="h-3.5 w-3.5" />
                      选择
                    </button>
                  </div>
                </div>
              </div>

              <div className="md:col-span-3">
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">字幕 / 分段文案（每行一段）</label>
                <textarea
                  rows={6}
                  value={scriptText}
                  onChange={(e) => setScriptText(e.target.value)}
                  placeholder={'第一句开场钩子\n第二句核心观点\n第三句行动引导'}
                  className="apple-input w-full resize-y px-3 py-2 text-[12.5px] leading-relaxed"
                />
              </div>
            </div>

            <div className="mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-[var(--border-hairline)] pt-4">
              <div className="text-[12px] text-[var(--ink-tertiary)]">
                目标根目录：<span className="font-mono text-[var(--ink-secondary)]">{defaultDraftDir || status?.draftsRoot || '自动探测'}</span>
              </div>
              <button
                type="button"
                disabled={exporting || !exportName.trim()}
                onClick={handleExportDraft}
                className="apple-btn-primary flex items-center gap-1.5 px-5 py-2 text-[13px]"
              >
                {exporting ? <Loader2 className="h-4 w-4 animate-spin" /> : <FileOutput className="h-4 w-4" />}
                立即导出到剪映草稿
              </button>
            </div>

            {exportResult && (
              <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-emerald-500/35 bg-emerald-500/10 p-4 text-[12.5px]">
                <div className="flex min-w-0 items-start gap-2">
                  <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
                  <div className="min-w-0">
                    <div className="font-semibold text-[var(--ink-primary)]">
                      导出完成：{exportResult.draftName}（{exportResult.trackCount} 轨 / {exportResult.segmentCount} 片段 / {exportResult.subtitleCount} 条字幕）
                    </div>
                    <div className="mt-0.5 truncate font-mono text-[11.5px] text-[var(--ink-secondary)]" title={exportResult.draftPath}>
                      {exportResult.draftPath}
                    </div>
                  </div>
                </div>
                <button
                  type="button"
                  onClick={() => app()?.OpenPathInExplorer(exportResult.draftPath)}
                  className="apple-btn-secondary flex shrink-0 items-center gap-1 px-3 py-1.5 text-[12px]"
                >
                  <FolderOpen className="h-3.5 w-3.5" />
                  打开草稿目录
                </button>
              </div>
            )}
          </section>
        )}

        {tab === 'rules' && (
          <JianyingRulePanel
            defaultDraftDir={defaultDraftDir || status?.draftsRoot}
            onNotify={onNotify}
            onDraftsChanged={refreshStatusAndDrafts}
          />
        )}

        {tab === 'batch' && (
          <section className="apple-card flex flex-col gap-4 p-5">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <h2 className="text-[15px] font-semibold text-[var(--ink-primary)]">
                  明文剪映模板 · 批量文案/节奏自动克隆
                </h2>
                <p className="mt-0.5 text-[12px] text-[var(--ink-secondary)]">
                  保留模板原有轨道、字体、描边、位置与特效；按 <code className="rounded bg-[var(--bg-input)] px-1">---</code> 拆分多条文案，一键批量配音并克隆生成独立剪映草稿
                </p>
              </div>
              <span className="rounded-lg border border-amber-500/35 bg-amber-500/10 px-2.5 py-1 text-[11px] text-amber-600 dark:text-amber-400">
                仅支持明文草稿模板（加密草稿 e0005 请先在剪映 5.9 另存为明文）
              </span>
            </div>

            <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">选择母版明文草稿</label>
                <select
                  value={tplDir}
                  onChange={(e) => setTplDir(e.target.value)}
                  className="apple-input w-full px-3 py-2 text-[12.5px]"
                >
                  <option value="">请选择一个明文草稿作为模板…</option>
                  {drafts.filter((d) => !d.isEncrypted).map((d) => (
                    <option key={d.path} value={d.path}>
                      {d.name}（{d.trackCount} 轨 · {d.segmentCount} 片段）
                    </option>
                  ))}
                </select>
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">输出草稿名称前缀</label>
                <input
                  value={batchPrefix}
                  onChange={(e) => setBatchPrefix(e.target.value)}
                  placeholder="例如：情感干货批量"
                  className="apple-input w-full px-3 py-2 text-[12.5px]"
                />
              </div>
            </div>

            <div className="grid grid-cols-1 gap-3 md:grid-cols-4">
              <label className="flex items-center gap-2 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-3 py-2 text-[12px]">
                <input
                  type="checkbox"
                  checked={batchEnableTTS}
                  onChange={(e) => setBatchEnableTTS(e.target.checked)}
                  className="h-3.5 w-3.5 accent-[var(--accent)]"
                />
                自动合成 AI 配音
              </label>
              <select
                value={batchVoice}
                disabled={!batchEnableTTS}
                onChange={(e) => setBatchVoice(e.target.value)}
                className="apple-input px-2.5 py-2 text-[12px]"
              >
                {speakers.length > 0 && (
                  <optgroup label="剪映云端音色 (SAMI)">
                    {speakers.map((s) => (
                      <option key={s.id} value={`sami:${s.id}`}>[剪映] {s.name}</option>
                    ))}
                  </optgroup>
                )}
                <optgroup label="免费 Edge / 本地音色">
                  {voices.map((v) => (
                    <option key={v.id} value={v.id}>{v.name}</option>
                  ))}
                </optgroup>
              </select>
              <select
                value={batchRate}
                disabled={!batchEnableTTS}
                onChange={(e) => setBatchRate(e.target.value)}
                className="apple-input px-2.5 py-2 text-[12px]"
              >
                {['-15%', '-5%', '+0%', '+10%', '+20%', '+30%'].map((r) => (
                  <option key={r} value={r}>语速 {r}</option>
                ))}
              </select>
              <input
                type="number"
                min={0}
                max={800}
                step={20}
                value={batchGapMs}
                onChange={(e) => setBatchGapMs(Number(e.target.value))}
                className="apple-input px-3 py-2 text-[12px]"
                placeholder="句间停顿 ms"
                title="字幕行间节奏停顿(ms)"
              />
            </div>

            <div className="flex flex-wrap items-center gap-2.5">
              <select
                value={bgmList.some((b) => b.filePath === batchBGM) ? batchBGM : ''}
                onChange={(e) => setBatchBGM(e.target.value)}
                className="apple-input min-w-[200px] px-3 py-1.5 text-[12px]"
              >
                <option value="">保留原模板 BGM（或从 BGM 库选）</option>
                {bgmList.map((b) => (
                  <option key={b.id} value={b.filePath}>[{b.category}] {b.name}</option>
                ))}
              </select>
              <button
                type="button"
                onClick={async () => {
                  const p = await app()?.SelectAudioFile()
                  if (p) setBatchBGM(p)
                }}
                className="apple-btn-secondary px-3 py-1.5 text-[12px]"
              >
                {batchBGM ? `BGM：${batchBGM.split(/[\\/]/).pop()}` : '本地选 BGM'}
              </button>
              {batchBGM && (
                <>
                  <input
                    type="range"
                    min={0}
                    max={1}
                    step={0.02}
                    value={batchBGMVol}
                    onChange={(e) => setBatchBGMVol(Number(e.target.value))}
                    className="apple-slider w-28"
                  />
                  <span className="tabular-nums text-[11.5px] text-[var(--ink-secondary)]">{Math.round(batchBGMVol * 100)}%</span>
                  <button type="button" onClick={() => setBatchBGM('')} className="text-[11px] text-[var(--ink-tertiary)]">清除</button>
                </>
              )}
            </div>

            <div>
              <label className="mb-1 flex items-center justify-between text-[12px] text-[var(--ink-secondary)]">
                <span>批量文案列表（每条之间用单独一行 <code className="rounded bg-[var(--bg-input)] px-1">---</code> 分隔，每条内按换行切字幕）</span>
                <span className="tabular-nums text-[var(--accent)]">
                  共 {batchScriptsText.split(/^---$/m).map((s) => s.trim()).filter(Boolean).length} 条
                </span>
              </label>
              <textarea
                rows={8}
                value={batchScriptsText}
                onChange={(e) => setBatchScriptsText(e.target.value)}
                className="apple-input w-full resize-y px-3 py-2 font-mono text-[12px] leading-relaxed"
              />
            </div>

            <div className="flex justify-end">
              <button
                type="button"
                disabled={batchRunning || !tplDir}
                onClick={async () => {
                  const scripts = batchScriptsText.split(/^---$/m).map((s) => s.trim()).filter(Boolean)
                  if (scripts.length === 0) return
                  setBatchRunning(true)
                  setBatchResult(null)
                  setErrorMsg('')
                  try {
                    const res = await app()?.BatchCloneJianyingTemplates({
                      templateDir: tplDir,
                      rootDir: defaultDraftDir || status?.draftsRoot || '',
                      namePrefix: batchPrefix.trim() || '批量草稿',
                      scripts,
                      voice: batchVoice,
                      rate: batchRate,
                      gapMs: batchGapMs,
                      bgmPath: batchBGM,
                      bgmVolume: batchBGMVol,
                      enableTTS: batchEnableTTS,
                      overwrite: true,
                    })
                    if (res) {
                      setBatchResult(res)
                      onNotify?.({
                        kind: res.created.length > 0 ? 'success' : 'error',
                        title: `批量克隆完成：成功 ${res.created.length} 个`,
                        message: res.errors.length > 0 ? `${res.errors.length} 条存在异常` : '打开剪映即可直接预览精剪',
                      })
                      refreshStatusAndDrafts()
                    }
                  } catch (e) {
                    setErrorMsg('批量克隆失败：' + String(e))
                  } finally {
                    setBatchRunning(false)
                  }
                }}
                className="apple-btn-primary flex items-center gap-2 px-5 py-2 text-[13px]"
              >
                {batchRunning ? <Loader2 className="h-4 w-4 animate-spin" /> : <FileOutput className="h-4 w-4" />}
                {batchRunning ? '批量克隆生成中…' : '一键批量克隆剪映草稿'}
              </button>
            </div>

            {batchResult && (
              <div className="space-y-2 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-3.5 text-[12px]">
                <div className="font-semibold text-[var(--status-green)]">
                  已生成 {batchResult.created.length} 个草稿{batchResult.errors.length > 0 ? `，失败 ${batchResult.errors.length} 条` : ''}
                </div>
                {batchResult.created.map((c) => (
                  <div key={c.draftPath} className="flex items-center justify-between gap-2 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card)] px-3 py-1.5">
                    <span className="truncate font-medium">{c.draftName}（{c.durationSec.toFixed(1)}s · {c.subtitleCount} 条字幕）</span>
                    <button type="button" onClick={() => app()?.OpenPathInExplorer(c.draftPath)} className="shrink-0 text-[11px] text-[var(--accent)] hover:underline">
                      打开目录
                    </button>
                  </div>
                ))}
                {batchResult.errors.map((er, i) => (
                  <div key={i} className="text-[11.5px] text-red-500">{er}</div>
                ))}
              </div>
            )}
          </section>
        )}
      </div>
    </div>
  )
}
