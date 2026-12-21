import { useCallback, useEffect, useState } from 'react'
import {
  AlertCircle,
  AudioLines,
  Check,
  CheckCircle2,
  ChevronDown,
  ChevronUp,
  Clock,
  Copy,
  Download,
  FileAudio,
  Film,
  FolderOpen,
  Loader2,
  Play,
  Trash2,
  Wand2,
  X,
} from 'lucide-react'
import { app, formatDuration, onEvent } from '../api'
import type { AppSettings, AppToast, ASRJob, ASRModelEnvStatus, ASRProgressEvent } from '../types'

interface ASRStudioProps {
  settings: AppSettings
  injectedVideoPath?: string
  onConsumeInjectedVideo?: () => void
  injectedASRJobID?: string
  onConsumeInjectedASRJob?: () => void
  onGoHistory?: () => void
  onSendTranscriptToStudio: (topic: string, transcript: string) => void
  onNotify?: (t: Omit<AppToast, 'id'>) => void
}

function baseName(p: string): string {
  const parts = p.split(/[\\/]/)
  return parts[parts.length - 1] || p
}

function statusBadge(job: ASRJob): { label: string; cls: string } {
  if (job.status === 'completed') {
    return {
      label: '已完成',
      cls: 'border-emerald-500/35 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400',
    }
  }
  if (job.status === 'running') {
    return {
      label: `识别中 ${Math.round(job.progressPct || 0)}%`,
      cls: 'border-[var(--accent)]/40 bg-[var(--accent-soft)] text-[var(--accent)]',
    }
  }
  if (job.status === 'failed') {
    return {
      label: '失败',
      cls: 'border-red-500/35 bg-red-500/10 text-red-600 dark:text-red-400',
    }
  }
  return {
    label: '排队中',
    cls: 'border-[var(--border-hairline)] bg-[var(--bg-input)] text-[var(--ink-secondary)]',
  }
}

export function ASRStudio({
  settings,
  injectedVideoPath,
  onConsumeInjectedVideo,
  injectedASRJobID,
  onConsumeInjectedASRJob,
  onGoHistory,
  onSendTranscriptToStudio,
  onNotify,
}: ASRStudioProps) {
  const [selectedPaths, setSelectedPaths] = useState<string[]>([])
  const [engine, setEngine] = useState<'api' | 'local_funasr'>(
    settings.asrEngine === 'local_funasr' ? 'local_funasr' : 'api',
  )
  const [model, setModel] = useState(
    settings.asrModel || (settings.asrEngine === 'local_funasr' ? 'iic/SenseVoiceSmall' : 'FunAudioLLM/SenseVoiceSmall'),
  )
  const [submitting, setSubmitting] = useState(false)
  const [jobs, setJobs] = useState<ASRJob[]>([])
  const [loadingJobs, setLoadingJobs] = useState(false)
  const [expandedID, setExpandedID] = useState<string>('')
  const [previewTab, setPreviewTab] = useState<'txt' | 'srt'>('txt')
  const [copiedID, setCopiedID] = useState<string>('')
  const [errorMsg, setErrorMsg] = useState('')
  const [localEnv, setLocalEnv] = useState<ASRModelEnvStatus | null>(null)

  // Clean entry: keep only active (queued/running) tasks, or the specific job restored from 「历史进度」.
  const loadJobs = useCallback(async () => {
    setLoadingJobs(true)
    try {
      const list = (await app()?.ListASRJobs()) || []
      setJobs((prev) => {
        const keepIds = new Set(prev.filter((j) => j.status === 'queued' || j.status === 'running').map((j) => j.id))
        if (injectedASRJobID) keepIds.add(injectedASRJobID)
        if (expandedID) keepIds.add(expandedID)
        return list.filter((j) => j.status === 'queued' || j.status === 'running' || keepIds.has(j.id))
      })
    } catch (e) {
      setErrorMsg('加载识别记录失败：' + String(e))
    } finally {
      setLoadingJobs(false)
    }
  }, [injectedASRJobID, expandedID])

  useEffect(() => {
    if (!injectedASRJobID) return
    app()
      ?.ListASRJobs()
      .then((list) => {
        const hit = list?.find((j) => j.id === injectedASRJobID)
        if (hit) {
          setJobs((prev) => [hit, ...prev.filter((x) => x.id !== hit.id)])
          setExpandedID(hit.id)
        }
      })
      .finally(() => onConsumeInjectedASRJob?.())
  }, [injectedASRJobID, onConsumeInjectedASRJob])

  useEffect(() => {
    loadJobs()
    app()
      ?.DetectLocalASREnv(settings.asrPythonPath || '', settings.asrModelDir || '')
      .then((st) => {
        if (!st) return
        setLocalEnv(st)
        // Local-first: automatically prefer local FunASR when detected ready on disk.
        if (st.ready) {
          setEngine('local_funasr')
          setModel('iic/SenseVoiceSmall')
        }
      })
      .catch(() => {})
  }, [loadJobs])

  useEffect(() => {
    if (!injectedVideoPath) return
    setSelectedPaths((prev) => (prev.includes(injectedVideoPath) ? prev : [...prev, injectedVideoPath]))
    onConsumeInjectedVideo?.()
  }, [injectedVideoPath, onConsumeInjectedVideo])

  useEffect(() => {
    return onEvent<ASRProgressEvent>('asr:progress', (evt) => {
      setJobs((prev) => {
        const idx = prev.findIndex((j) => j.id === evt.jobID)
        if (idx === -1) {
          loadJobs()
          return prev
        }
        const next = [...prev]
        next[idx] = {
          ...next[idx],
          status: evt.status,
          progressPct: evt.percent,
          transcript: evt.transcript || next[idx].transcript,
          errorMsg: evt.error || (evt.status === 'failed' ? next[idx].errorMsg : ''),
        }
        return next
      })
      if (evt.status === 'completed' || evt.status === 'failed') {
        loadJobs()
      }
    })
  }, [loadJobs])

  function switchEngine(next: 'api' | 'local_funasr') {
    setEngine(next)
    if (next === 'local_funasr' && (!model || model === 'FunAudioLLM/SenseVoiceSmall' || model === 'whisper-1')) {
      setModel('iic/SenseVoiceSmall')
    } else if (next === 'api' && (!model || model === 'iic/SenseVoiceSmall')) {
      setModel(settings.asrModel || 'FunAudioLLM/SenseVoiceSmall')
    }
  }

  async function pickVideos() {
    const paths = (await app()?.SelectMediaFiles('video').catch(() => [])) || []
    if (paths.length === 0) return
    setSelectedPaths((prev) => Array.from(new Set([...prev, ...paths])))
  }

  async function pickAudio() {
    const p = await app()?.SelectAudioFile().catch(() => '')
    if (!p) return
    setSelectedPaths((prev) => (prev.includes(p) ? prev : [...prev, p]))
  }

  async function handleStartQueue() {
    if (selectedPaths.length === 0) {
      setErrorMsg('请先选择至少一个视频或音频文件')
      return
    }
    setSubmitting(true)
    setErrorMsg('')
    try {
      const created = (await app()?.StartASRJobs(selectedPaths, engine, model.trim())) || []
      setSelectedPaths([])
      onNotify?.({
        kind: 'info',
        title: '已加入后台识别队列',
        message: `共 ${created.length} 个任务，切换页面不会中断识别。`,
      })
      await loadJobs()
    } catch (e) {
      setErrorMsg('启动识别任务失败：' + String(e))
    } finally {
      setSubmitting(false)
    }
  }

  async function handleCopy(job: ASRJob) {
    const text = previewTab === 'srt' && expandedID === job.id ? job.srtContent || job.transcript : job.transcript
    if (!text) return
    try {
      await navigator.clipboard.writeText(text)
      setCopiedID(job.id)
      window.setTimeout(() => setCopiedID(''), 1800)
    } catch {
      setErrorMsg('复制失败，请手动选中复制')
    }
  }

  async function handleExport(job: ASRJob, format: 'txt' | 'srt') {
    setErrorMsg('')
    try {
      const outPath = await app()?.ExportASRSubtitle(job.id, format)
      if (outPath) {
        onNotify?.({
          kind: 'success',
          title: `已导出 .${format}`,
          message: outPath,
          actionLabel: '打开位置',
          onAction: () => app()?.OpenPathInExplorer(outPath),
        })
      }
    } catch (e) {
      setErrorMsg(`导出 .${format} 失败：` + String(e))
    }
  }

  async function handleDelete(job: ASRJob) {
    try {
      await app()?.DeleteASRJob(job.id)
      setJobs((prev) => prev.filter((x) => x.id !== job.id))
      if (expandedID === job.id) setExpandedID('')
    } catch (e) {
      setErrorMsg('删除失败：' + String(e))
    }
  }

  return (
    <div className="h-full overflow-y-auto px-7 py-6">
      <div className="mx-auto flex w-full max-w-[1280px] flex-col gap-5 pb-10">
        <div className="flex flex-wrap items-end justify-between gap-4 border-b border-[var(--border-hairline)] pb-4">
          <div>
            <div className="flex items-center gap-2">
              <AudioLines className="h-5 w-5 text-[var(--accent)]" strokeWidth={1.85} />
              <h1 className="text-[21px] font-semibold tracking-tight">语音识别（ASR）</h1>
            </div>
            <p className="mt-1 text-[12.5px] text-[var(--ink-secondary)]">
              批量提取音视频文案与 SRT 字幕时间轴，后台队列执行，完成后自动通知
            </p>
          </div>
          <div className="flex items-center gap-2.5 text-[12px] text-[var(--ink-tertiary)]">
            <span className="tabular-nums">
              当前会话 {jobs.length} 条 · 进行中 {jobs.filter((j) => j.status === 'running' || j.status === 'queued').length} 条
            </span>
            {onGoHistory && (
              <button
                type="button"
                onClick={onGoHistory}
                className="apple-btn-secondary px-3 py-1.5 text-[12px]"
              >
                历史进度
              </button>
            )}
          </div>
        </div>

        {errorMsg && (
          <div className="flex items-center justify-between gap-3 rounded-xl border border-red-500/35 bg-red-500/10 px-4 py-2.5 text-[12.5px] text-red-600 dark:text-red-400">
            <span>{errorMsg}</span>
            <button type="button" onClick={() => setErrorMsg('')} className="rounded p-0.5 hover:bg-red-500/15">
              <X className="h-3.5 w-3.5" />
            </button>
          </div>
        )}

        {/* Top Control Card */}
        <section className="apple-card p-5">
          <div className="grid grid-cols-1 gap-4 lg:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)]">
            <div className="flex flex-col gap-3">
              <div className="flex flex-wrap items-center gap-2">
                <button type="button" onClick={pickVideos} className="apple-btn-secondary flex items-center gap-1.5 px-3.5 py-2 text-[12.5px]">
                  <Film className="h-3.5 w-3.5" />
                  选择视频（可多选）
                </button>
                <button type="button" onClick={pickAudio} className="apple-btn-secondary flex items-center gap-1.5 px-3.5 py-2 text-[12.5px]">
                  <FileAudio className="h-3.5 w-3.5" />
                  选择音频文件
                </button>
                {selectedPaths.length > 0 && (
                  <button
                    type="button"
                    onClick={() => setSelectedPaths([])}
                    className="px-2 py-1 text-[11.5px] text-[var(--ink-tertiary)] hover:text-[var(--ink-primary)]"
                  >
                    清空 ({selectedPaths.length})
                  </button>
                )}
              </div>

              <div className="min-h-[84px] rounded-xl border border-dashed border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3">
                {selectedPaths.length === 0 ? (
                  <div className="flex h-[60px] items-center justify-center text-[12px] text-[var(--ink-tertiary)]">
                    待识别队列为空，点击上方按钮添加 mp4 / mov / mp3 / wav 等文件
                  </div>
                ) : (
                  <div className="flex flex-wrap gap-2">
                    {selectedPaths.map((p) => (
                      <span
                        key={p}
                        className="inline-flex max-w-full items-center gap-1.5 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card)] px-2.5 py-1 text-[11.5px] text-[var(--ink-primary)]"
                        title={p}
                      >
                        <span className="truncate max-w-[260px]">{baseName(p)}</span>
                        <button
                          type="button"
                          onClick={() => setSelectedPaths((prev) => prev.filter((x) => x !== p))}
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

            <div className="flex flex-col justify-between gap-3">
              <div className="flex flex-col gap-3">
                <div>
                  <label className="mb-1.5 block text-[12px] font-medium text-[var(--ink-secondary)]">识别引擎</label>
                  <div className="grid grid-cols-2 gap-1.5 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-input)] p-1 text-[12px]">
                    <button
                      type="button"
                      onClick={() => switchEngine('api')}
                      className={`rounded-lg py-1.5 font-medium transition-colors ${
                        engine === 'api'
                          ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]'
                          : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                      }`}
                    >
                      云端 SenseVoice / Whisper API
                    </button>
                    <button
                      type="button"
                      onClick={() => switchEngine('local_funasr')}
                      className={`rounded-lg py-1.5 font-medium transition-colors ${
                        engine === 'local_funasr'
                          ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]'
                          : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                      }`}
                    >
                      本地 FunASR SenseVoice-Small
                    </button>
                  </div>
                </div>

                <div>
                  <label className="mb-1 block text-[12px] font-medium text-[var(--ink-secondary)]">模型名称</label>
                  <input
                    value={model}
                    onChange={(e) => setModel(e.target.value)}
                    placeholder={engine === 'api' ? 'FunAudioLLM/SenseVoiceSmall 或 whisper-1' : 'iic/SenseVoiceSmall'}
                    className="apple-input w-full px-3 py-2 font-mono text-[12px]"
                  />
                  <p className="mt-1 text-[11px] text-[var(--ink-tertiary)]">
                    {engine === 'api'
                      ? `并发 ${settings.asrConcurrency || 2} 路执行；超长音频（>18MB）自动切片并发转写。API 参数在「设置 → 语音与素材」配置。`
                      : `并发 ${settings.asrConcurrency || 2} 路执行；内置 FSMN-VAD 自动切分长音频并剥离富文本标签。${localEnv?.ready ? '本机模型已就绪（本地优先）。' : '请先在「设置 → 语音与素材」一键国内源安装模型。'}`}
                  </p>
                </div>
              </div>

              <button
                type="button"
                disabled={submitting || selectedPaths.length === 0}
                onClick={handleStartQueue}
                className="apple-btn-primary flex w-full items-center justify-center gap-1.5 py-2.5 text-[13px]"
              >
                {submitting ? <Loader2 className="h-4 w-4 animate-spin" /> : <Play className="h-4 w-4" />}
                加入后台识别队列{selectedPaths.length > 0 ? `（${selectedPaths.length} 个文件）` : ''}
              </button>
            </div>
          </div>
        </section>

        {/* Background Job History */}
        <section className="flex flex-col gap-3">
          <h2 className="text-[14.5px] font-semibold text-[var(--ink-primary)]">识别任务与历史记录</h2>

          {loadingJobs && jobs.length === 0 ? (
            <div className="apple-card flex items-center justify-center py-16 text-[12.5px] text-[var(--ink-tertiary)]">
              <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              加载任务列表…
            </div>
          ) : jobs.length === 0 ? (
            <div className="apple-card flex flex-col items-center justify-center gap-2 py-16 text-center text-[12.5px] text-[var(--ink-tertiary)]">
              <AudioLines className="h-7 w-7 opacity-50" strokeWidth={1.5} />
              <span>暂无识别任务，在上方选择文件加入队列即可开始</span>
            </div>
          ) : (
            jobs.map((job) => {
              const badge = statusBadge(job)
              const expanded = expandedID === job.id
              const canPreview = job.status === 'completed' || Boolean(job.transcript)
              return (
                <div key={job.id} className="apple-card overflow-hidden">
                  <div
                    className="flex flex-wrap items-center justify-between gap-3 px-5 py-3.5 transition-colors hover:bg-[var(--bg-hover)]"
                  >
                    <button
                      type="button"
                      onClick={() => {
                        setExpandedID((prev) => (prev === job.id ? '' : job.id))
                        setPreviewTab('txt')
                      }}
                      className="flex min-w-0 flex-1 items-center gap-3 text-left"
                    >
                      <span className={`inline-flex shrink-0 items-center gap-1 rounded-full border px-2.5 py-0.5 text-[11px] font-medium ${badge.cls}`}>
                        {job.status === 'running' && <Loader2 className="h-3 w-3 animate-spin" />}
                        {job.status === 'completed' && <CheckCircle2 className="h-3 w-3" />}
                        {job.status === 'failed' && <AlertCircle className="h-3 w-3" />}
                        {job.status === 'queued' && <Clock className="h-3 w-3" />}
                        {badge.label}
                      </span>

                      <div className="min-w-0 flex-1">
                        <div className="truncate text-[13.5px] font-medium text-[var(--ink-primary)]" title={job.sourcePath}>
                          {job.fileName || baseName(job.sourcePath)}
                        </div>
                        <div className="mt-0.5 flex flex-wrap items-center gap-2 tabular-nums text-[11px] text-[var(--ink-tertiary)]">
                          <span>{job.engine === 'local_funasr' ? '本地 FunASR' : '云端 API'}</span>
                          <span>·</span>
                          <span className="font-mono">{job.model}</span>
                          {job.durationSec > 0 && (
                            <>
                              <span>·</span>
                              <span>{formatDuration(job.durationSec)}</span>
                            </>
                          )}
                          {job.createdAt && (
                            <>
                              <span>·</span>
                              <span>{job.createdAt.slice(0, 19).replace('T', ' ')}</span>
                            </>
                          )}
                        </div>
                      </div>

                      {expanded ? (
                        <ChevronUp className="h-4 w-4 shrink-0 text-[var(--ink-tertiary)]" />
                      ) : (
                        <ChevronDown className="h-4 w-4 shrink-0 text-[var(--ink-tertiary)]" />
                      )}
                    </button>

                    <div className="flex shrink-0 flex-wrap items-center gap-1.5">
                      {canPreview && (
                        <>
                          <button
                            type="button"
                            onClick={() => handleCopy(job)}
                            className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11.5px]"
                          >
                            {copiedID === job.id ? <Check className="h-3 w-3 text-[var(--status-green)]" /> : <Copy className="h-3 w-3" />}
                            {copiedID === job.id ? '已复制' : '复制文案'}
                          </button>
                          <button
                            type="button"
                            onClick={() => handleExport(job, 'txt')}
                            className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11.5px]"
                          >
                            <Download className="h-3 w-3" />
                            .txt
                          </button>
                          <button
                            type="button"
                            onClick={() => handleExport(job, 'srt')}
                            className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11.5px]"
                          >
                            <Download className="h-3 w-3" />
                            .srt
                          </button>
                          <button
                            type="button"
                            onClick={() =>
                              onSendTranscriptToStudio(
                                (job.fileName || '语音识别文案').replace(/\.[^.]+$/, ''),
                                job.transcript,
                              )
                            }
                            className="apple-btn-primary flex items-center gap-1 px-2.5 py-1 text-[11.5px]"
                          >
                            <Wand2 className="h-3 w-3" />
                            发送到创作台
                          </button>
                        </>
                      )}
                      <button
                        type="button"
                        onClick={() => handleDelete(job)}
                        className="flex h-7 w-7 items-center justify-center rounded-lg text-[var(--ink-tertiary)] transition-colors hover:bg-red-500/10 hover:text-red-500"
                        title="删除记录"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </div>
                  </div>

                  {/* Running Progress Bar */}
                  {job.status === 'running' && (
                    <div className="h-1 w-full bg-[var(--bg-input)]">
                      <div
                        className="h-full bg-[var(--accent)] transition-colors"
                        style={{ width: `${Math.max(4, Math.min(100, job.progressPct || 0))}%` }}
                      />
                    </div>
                  )}

                  {/* Error Banner */}
                  {job.status === 'failed' && job.errorMsg && (
                    <div className="border-t border-[var(--border-hairline)] bg-red-500/5 px-5 py-2.5 text-[12px] text-red-600 dark:text-red-400">
                      失败原因：{job.errorMsg}
                    </div>
                  )}

                  {/* Expanded Transcript / SRT Preview */}
                  {expanded && canPreview && (
                    <div className="border-t border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-5">
                      <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
                        <div className="inline-flex rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-input)] p-0.5 text-[11.5px]">
                          <button
                            type="button"
                            onClick={() => setPreviewTab('txt')}
                            className={`rounded-md px-3 py-1 font-medium transition-colors ${
                              previewTab === 'txt' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'
                            }`}
                          >
                            全文文案
                          </button>
                          <button
                            type="button"
                            onClick={() => setPreviewTab('srt')}
                            className={`rounded-md px-3 py-1 font-medium transition-colors ${
                              previewTab === 'srt' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'
                            }`}
                          >
                            SRT 时间轴
                          </button>
                        </div>

                        {(job.outputTxtPath || job.outputSrtPath) && (
                          <button
                            type="button"
                            onClick={() => app()?.OpenPathInExplorer(job.outputSrtPath || job.outputTxtPath)}
                            className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11px]"
                          >
                            <FolderOpen className="h-3 w-3" />
                            打开已导出文件
                          </button>
                        )}
                      </div>

                      <pre className="max-h-[320px] overflow-y-auto whitespace-pre-wrap break-words rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4 font-mono text-[12px] leading-relaxed text-[var(--ink-primary)] select-text">
                        {previewTab === 'srt'
                          ? job.srtContent || '（暂无 SRT 时间轴内容）'
                          : job.transcript || '（空文案）'}
                      </pre>
                    </div>
                  )}
                </div>
              )
            })
          )}
        </section>
      </div>
    </div>
  )
}
