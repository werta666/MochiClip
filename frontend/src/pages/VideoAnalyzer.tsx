import { useEffect, useState } from 'react'
import {
  AlertCircle,
  Check,
  ChevronDown,
  ChevronUp,
  Clapperboard,
  Copy,
  Download,
  FileJson,
  FolderOpen,
  History as HistoryIcon,
  Loader2,
  ScanSearch,
  Sparkles,
} from 'lucide-react'
import { app } from '../api'
import type { AppToast, VideoAnalysisResult, VideoCloneBlueprint } from '../types'

interface VideoAnalyzerProps {
  injectedAnalysisID?: string
  onConsumeInjectedAnalysis?: () => void
  onGoHistory?: () => void
  onCloneToAIVideo: (bp: VideoCloneBlueprint) => void
  onCloneToStudio: (bp: VideoCloneBlueprint) => void
  onNotify: (t: Omit<AppToast, 'id'>) => void
}

const BEAT_LABELS: Record<string, string> = {
  hook: '黄金钩子',
  setup: '铺垫背景',
  value: '核心干货',
  twist: '情绪反转',
  cta: '互动引导',
}

export function VideoAnalyzer({
  injectedAnalysisID,
  onConsumeInjectedAnalysis,
  onGoHistory,
  onCloneToAIVideo,
  onCloneToStudio,
  onNotify,
}: VideoAnalyzerProps) {
  const [videoPath, setVideoPath] = useState('')
  const [enableRemake, setEnableRemake] = useState(true)
  const [remakeTopic, setRemakeTopic] = useState('')
  const [showAdvanced, setShowAdvanced] = useState(false)
  const [manualTranscript, setManualTranscript] = useState('')
  const [enableASR, setEnableASR] = useState(false)
  const [asrModel, setAsrModel] = useState('whisper-1')
  const [maxFrames, setMaxFrames] = useState(8)
  const [transferMode, setTransferMode] = useState<'frames' | 'video'>('frames')

  const [analyzing, setAnalyzing] = useState(false)
  const [errorMsg, setErrorMsg] = useState('')
  const [result, setResult] = useState<VideoAnalysisResult | null>(null)
  const [activeTab, setActiveTab] = useState<'breakdown' | 'clone'>('breakdown')
  const [copiedKey, setCopiedKey] = useState('')
  const [lightboxURL, setLightboxURL] = useState('')

  // Clean start: only load a historical analysis when explicitly opened from 「历史进度」.
  useEffect(() => {
    if (!injectedAnalysisID) return
    app()
      ?.ListVideoAnalyses()
      .then((list) => {
        const hit = list?.find((x) => x.id === injectedAnalysisID)
        if (hit) {
          setResult(hit)
          setActiveTab(hit.remakeEnabled && hit.cloneBlueprint ? 'clone' : 'breakdown')
        }
      })
      .finally(() => onConsumeInjectedAnalysis?.())
  }, [injectedAnalysisID, onConsumeInjectedAnalysis])

  async function handlePickVideo() {
    const p = await app()?.SelectVideoFile()
    if (p) {
      setVideoPath(p)
      setErrorMsg('')
    }
  }

  async function handleAnalyze() {
    if (!videoPath.trim()) {
      setErrorMsg('请先选择要解析的本地视频文件')
      return
    }
    setErrorMsg('')
    setAnalyzing(true)
    try {
      const res = await app()?.AnalyzeReferenceVideo({
        videoPath,
        enableRemake,
        remakeTopic: remakeTopic.trim(),
        manualTranscript: manualTranscript.trim(),
        enableASR,
        asrBaseURL: '',
        asrAPIKey: '',
        asrModel: asrModel.trim() || 'whisper-1',
        maxFrames,
        transferMode,
      })
      if (res) {
        setResult(res)
        setActiveTab(res.remakeEnabled && res.cloneBlueprint ? 'clone' : 'breakdown')
        onNotify({
          kind: 'success',
          title: '视频爆款拆解完成',
          message: res.remakeEnabled ? '已存入历史进度（含 AI 复刻 JSON 蓝图）' : '已存入历史进度',
          actionLabel: '历史进度',
          onAction: () => onGoHistory?.(),
        })
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setAnalyzing(false)
    }
  }

  async function copyText(key: string, text: string) {
    try {
      await navigator.clipboard.writeText(text)
      setCopiedKey(key)
      window.setTimeout(() => setCopiedKey(''), 1500)
    } catch {
      onNotify({ kind: 'error', title: '复制失败', message: '无法写入剪贴板' })
    }
  }

  async function handleExportJSON() {
    if (!result?.cloneJSON) return
    try {
      const name = `${(result.breakdown.title || 'mochi-clone').replace(/[^\w\u4e00-\u9fa5-]+/g, '_')}.json`
      const saved = await app()?.SaveTextFile(name, result.cloneJSON)
      if (saved) {
        onNotify({ kind: 'success', title: 'JSON 已导出', message: saved })
      }
    } catch (e) {
      onNotify({ kind: 'error', title: '导出失败', message: String(e) })
    }
  }

  return (
    <div className="flex h-full min-w-0 flex-col overflow-hidden">
      <div className="flex shrink-0 flex-wrap items-center justify-between gap-3 border-b border-[var(--border-hairline)] px-6 py-4">
        <div className="min-w-0">
          <h1 className="flex items-center gap-2 text-[20px] font-semibold tracking-tight text-[var(--ink-primary)]">
            <ScanSearch className="h-5 w-5 shrink-0 text-[var(--accent)]" strokeWidth={1.8} />
            爆款解析 &amp; AI 复刻
          </h1>
          <p className="mt-0.5 text-[12px] text-[var(--ink-secondary)]">
            FFmpeg 切镜/响度 + 多模态 LLM（支持视频直传 Base64 / 关键帧），结果自动归档至「历史进度」
          </p>
        </div>
        {onGoHistory && (
          <button
            type="button"
            onClick={onGoHistory}
            className="apple-btn-secondary flex shrink-0 items-center gap-1.5 px-3 py-1.5 text-[12px]"
          >
            <HistoryIcon className="h-3.5 w-3.5" />
            历史进度
          </button>
        )}
      </div>

      <div className="min-w-0 flex-1 overflow-y-auto px-6 py-5">
        <div className="flex w-full min-w-0 flex-col gap-5">
          {/* Input Card */}
          <section className="apple-card min-w-0 p-4">
            <div className="flex flex-wrap items-center gap-2.5">
              <button
                type="button"
                onClick={handlePickVideo}
                className="apple-btn-secondary flex min-w-0 max-w-full items-center gap-2 px-3.5 py-2 text-[12.5px]"
              >
                <FolderOpen className="h-4 w-4 shrink-0 text-[var(--accent)]" />
                <span className="max-w-[260px] truncate">
                  {videoPath ? videoPath.split(/[\\/]/).pop() : '选择本地参考视频 (.mp4 / .mov)...'}
                </span>
              </button>

              <label className="flex cursor-pointer items-center gap-2 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-3 py-2 text-[12px]">
                <input
                  type="checkbox"
                  checked={enableRemake}
                  onChange={(e) => setEnableRemake(e.target.checked)}
                  className="h-3.5 w-3.5 accent-[var(--accent)]"
                />
                <span className="whitespace-nowrap font-medium text-[var(--ink-primary)]">AI 复刻 JSON</span>
              </label>

              <div className="inline-flex shrink-0 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-input)] p-1 text-[11.5px]">
                <button
                  type="button"
                  onClick={() => setTransferMode('frames')}
                  className={`whitespace-nowrap rounded-lg px-2.5 py-1 font-medium transition-colors ${
                    transferMode === 'frames' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'
                  }`}
                >
                  抽帧关键帧
                </button>
                <button
                  type="button"
                  onClick={() => setTransferMode('video')}
                  className={`whitespace-nowrap rounded-lg px-2.5 py-1 font-medium transition-colors ${
                    transferMode === 'video' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'
                  }`}
                >
                  视频直传 Base64
                </button>
              </div>

              <button
                type="button"
                onClick={handleAnalyze}
                disabled={analyzing || !videoPath}
                className="apple-btn-primary ml-auto flex shrink-0 items-center gap-1.5 whitespace-nowrap px-4 py-2 text-[12.5px]"
              >
                {analyzing ? <Loader2 className="h-4 w-4 animate-spin" /> : <Sparkles className="h-4 w-4" />}
                {analyzing ? '解析中…' : '开始解析视频'}
              </button>
            </div>

            {enableRemake && (
              <div className="mt-3">
                <input
                  type="text"
                  value={remakeTopic}
                  onChange={(e) => setRemakeTopic(e.target.value)}
                  placeholder="可选：填写你想替换的新主题 / 行业（如：手工咖啡店引流）；留空则按原片结构生成原创复刻版"
                  className="apple-input w-full px-3.5 py-2 text-[12.5px]"
                />
              </div>
            )}

            <button
              type="button"
              onClick={() => setShowAdvanced((v) => !v)}
              className="mt-3 flex items-center gap-1 text-[11.5px] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]"
            >
              {showAdvanced ? <ChevronUp className="h-3.5 w-3.5" /> : <ChevronDown className="h-3.5 w-3.5" />}
              高级参数（手动文案、Whisper ASR 开关、抽帧数量）
            </button>

            {showAdvanced && (
              <div className="mt-2.5 grid grid-cols-1 gap-3 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3.5 md:grid-cols-2">
                <div className="space-y-2">
                  <div className="flex flex-wrap items-center gap-4 text-[12px]">
                    <label className="flex items-center gap-1.5">
                      <input type="checkbox" checked={enableASR} onChange={(e) => setEnableASR(e.target.checked)} className="h-3.5 w-3.5 accent-[var(--accent)]" />
                      调用 Whisper ASR 音频转写
                    </label>
                    <label className="flex items-center gap-1.5">
                      ASR 模型
                      <input value={asrModel} onChange={(e) => setAsrModel(e.target.value)} className="apple-input w-28 px-2 py-1 text-[11.5px]" />
                    </label>
                    <label className="flex items-center gap-1.5">
                      抽帧数
                      <select value={maxFrames} onChange={(e) => setMaxFrames(Number(e.target.value))} className="apple-input px-2 py-1 text-[11.5px]">
                        <option value={6}>6 帧</option>
                        <option value={8}>8 帧</option>
                        <option value={12}>12 帧</option>
                      </select>
                    </label>
                  </div>
                  <div className="text-[11px] text-[var(--ink-tertiary)]">
                    说明：若 LLM 接口不支持图片或未开启 ASR，会自动优雅降级为「物理切镜节奏 + 花字/手动文案」解析。
                  </div>
                </div>
                <textarea
                  rows={3}
                  value={manualTranscript}
                  onChange={(e) => setManualTranscript(e.target.value)}
                  placeholder="可选：手动粘贴已知口播文案（优先级高于 ASR，可提升拆解准确度）"
                  className="apple-input resize-none px-3 py-2 text-[12px]"
                />
              </div>
            )}

            {errorMsg && (
              <div className="mt-3 flex items-center gap-2 rounded-xl border border-red-500/30 bg-red-500/10 px-3.5 py-2 text-[12px] text-red-500">
                <AlertCircle className="h-4 w-4 shrink-0" />
                <span className="flex-1 break-all">{errorMsg}</span>
              </div>
            )}
          </section>

          {/* Active Result */}
          {result && (
            <section className="apple-card p-5">
              {/* Telemetry bar */}
              <div className="mb-4 flex flex-wrap items-center justify-between gap-3 border-b border-[var(--border-hairline)] pb-3.5">
                <div className="min-w-0">
                  <h2 className="truncate text-[16px] font-semibold text-[var(--ink-primary)]">
                    {result.breakdown.title || result.fileName}
                  </h2>
                  <div className="mt-1 flex flex-wrap gap-2 text-[11px] text-[var(--ink-secondary)]">
                    <span className="rounded-md bg-[var(--bg-input)] px-2 py-0.5 tabular-nums">
                      时长 {result.telemetry.durationSec}s
                    </span>
                    <span className="rounded-md bg-[var(--bg-input)] px-2 py-0.5 tabular-nums">
                      {result.telemetry.width}×{result.telemetry.height} ({result.telemetry.aspect})
                    </span>
                    <span className="rounded-md bg-[var(--bg-input)] px-2 py-0.5 tabular-nums">
                      {result.telemetry.shotCount} 镜 / 均 {result.telemetry.avgShotSec}s
                    </span>
                    <span className="rounded-md bg-[var(--bg-input)] px-2 py-0.5 tabular-nums">
                      前3s切镜 {result.telemetry.first3sCuts} 次
                    </span>
                    <span className="rounded-md border border-[var(--accent)]/30 bg-[var(--accent-soft)] px-2 py-0.5 text-[var(--accent)]">
                      {result.telemetry.pacingLabel}
                    </span>
                    {result.telemetry.hasAudio && (
                      <span className="rounded-md bg-[var(--bg-input)] px-2 py-0.5 tabular-nums">
                        音量 {result.telemetry.meanVolumeDB}dB · 静音 {(result.telemetry.silenceRatio * 100).toFixed(0)}%
                      </span>
                    )}
                    {result.visionMode === 'base64_video' && (
                      <span className="rounded-md border border-emerald-500/35 bg-emerald-500/10 px-2 py-0.5 tabular-nums text-emerald-600 dark:text-emerald-400">
                        视频直传 Base64 · {((result.base64TotalKB || 0) / 1024).toFixed(2)} MB
                      </span>
                    )}
                    {result.visionMode === 'base64_frames' && (
                      <span className="rounded-md border border-emerald-500/35 bg-emerald-500/10 px-2 py-0.5 tabular-nums text-emerald-600 dark:text-emerald-400">
                        Base64 视觉传输 {result.framesSentCount || result.keyframes.length} 帧 · {result.base64TotalKB || 0} KB
                      </span>
                    )}
                    {result.visionMode === 'text_fallback' && (
                      <span className="rounded-md border border-amber-500/35 bg-amber-500/10 px-2 py-0.5 text-amber-600 dark:text-amber-400">
                        模型未接收 Base64 图 · 已降级文本
                      </span>
                    )}
                  </div>
                </div>

                <div className="inline-flex shrink-0 flex-wrap rounded-xl bg-[var(--bg-input)] p-1 text-[11.5px]">
                  <button
                    type="button"
                    onClick={() => setActiveTab('breakdown')}
                    className={`whitespace-nowrap rounded-lg px-2.5 py-1 font-medium ${activeTab === 'breakdown' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'}`}
                  >
                    爆款拆解报告
                  </button>
                  <button
                    type="button"
                    onClick={() => setActiveTab('clone')}
                    disabled={!result.cloneBlueprint}
                    className={`whitespace-nowrap rounded-lg px-2.5 py-1 font-medium disabled:opacity-40 ${activeTab === 'clone' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'}`}
                  >
                    AI 复刻 JSON
                  </button>
                </div>
              </div>

              {result.warnings && result.warnings.length > 0 && (
                <div className="mb-3 rounded-lg border border-amber-500/30 bg-amber-500/10 px-3 py-2 text-[11.5px] text-amber-600 dark:text-amber-400">
                  {result.warnings.join(' ｜ ')}
                </div>
              )}

              {/* Keyframe strip */}
              {result.keyframes && result.keyframes.length > 0 && (
                <div className="mb-4">
                  <div className="mb-1.5 text-[11.5px] font-medium text-[var(--ink-secondary)]">
                    关键抽帧时间轴（点击放大）
                  </div>
                  <div className="flex gap-2 overflow-x-auto pb-1">
                    {result.keyframes.map((kf) => (
                      <button
                        key={kf.index}
                        type="button"
                        onClick={() => kf.imageURL && setLightboxURL(kf.imageURL)}
                        className="group relative h-24 w-36 shrink-0 overflow-hidden rounded-lg border border-[var(--border-hairline)] bg-black/20"
                      >
                        {kf.imageURL && <img src={kf.imageURL} alt={`帧 ${kf.index}`} className="h-full w-full object-cover" loading="lazy" />}
                        <span className="absolute bottom-1 right-1 rounded bg-black/75 px-1.5 py-0.5 tabular-nums text-[10px] text-white">
                          {kf.timeSec.toFixed(1)}s
                        </span>
                      </button>
                    ))}
                  </div>
                </div>
              )}

              {activeTab === 'breakdown' ? (
                <div className="space-y-4">
                  <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                    <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3.5">
                      <div className="mb-1 text-[11.5px] font-semibold text-[var(--accent)]">黄金 3 秒钩子拆解</div>
                      <p className="text-[12.5px] leading-relaxed text-[var(--ink-primary)]">{result.breakdown.hook3sAnalysis || '—'}</p>
                    </div>
                    <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3.5">
                      <div className="mb-1 text-[11.5px] font-semibold text-[var(--accent)]">叙事公式与情绪曲线</div>
                      <p className="text-[12.5px] leading-relaxed text-[var(--ink-primary)]">{result.breakdown.narrativeFormula || '—'}</p>
                      {result.breakdown.emotionCurve && (
                        <p className="mt-1 text-[11.5px] text-[var(--ink-secondary)]">情绪：{result.breakdown.emotionCurve}</p>
                      )}
                    </div>
                  </div>

                  {/* Transcript */}
                  <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3.5">
                    <div className="mb-1.5 flex items-center justify-between">
                      <span className="text-[11.5px] font-semibold text-[var(--ink-primary)]">
                        完整文案提取（来源：{result.transcriptSource}）
                      </span>
                      {result.breakdown.transcript && (
                        <button
                          type="button"
                          onClick={() => copyText('transcript', result.breakdown.transcript)}
                          className="apple-btn-secondary flex items-center gap-1 px-2 py-0.5 text-[11px]"
                        >
                          {copiedKey === 'transcript' ? <Check className="h-3 w-3 text-[var(--status-green)]" /> : <Copy className="h-3 w-3" />}
                          {copiedKey === 'transcript' ? '已复制' : '复制文案'}
                        </button>
                      )}
                    </div>
                    <p className="whitespace-pre-wrap text-[12.5px] leading-relaxed text-[var(--ink-secondary)]">
                      {result.breakdown.transcript || '未提取到口播文本'}
                    </p>
                  </div>

                  {/* Highlights / Visual / Pacing / Viral Reasons */}
                  <div className="grid grid-cols-1 gap-3 md:grid-cols-2 lg:grid-cols-4">
                    {[
                      { title: '爆款原因', list: result.breakdown.viralReasons },
                      { title: '内容亮点', list: result.breakdown.contentHighlights },
                      { title: '视觉画风', list: result.breakdown.visualStyleTraits },
                      { title: '剪辑节奏', list: result.breakdown.editingPacingTraits },
                    ].map((blk) => (
                      <div key={blk.title} className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3">
                        <div className="mb-1.5 text-[11.5px] font-semibold text-[var(--ink-primary)]">{blk.title}</div>
                        <ul className="space-y-1 text-[11.5px] text-[var(--ink-secondary)]">
                          {(blk.list || []).length > 0 ? blk.list.map((x, i) => <li key={i}>· {x}</li>) : <li>—</li>}
                        </ul>
                      </div>
                    ))}
                  </div>

                  {/* Shot timeline table */}
                  {result.breakdown.shots && result.breakdown.shots.length > 0 && (
                    <div className="overflow-x-auto rounded-xl border border-[var(--border-hairline)]">
                      <table className="w-full text-left text-[12px]">
                        <thead className="bg-[var(--bg-input)] text-[11px] text-[var(--ink-secondary)]">
                          <tr>
                            <th className="px-3 py-2">镜号 / 时段</th>
                            <th className="px-3 py-2">结构位</th>
                            <th className="px-3 py-2">画面描述</th>
                            <th className="px-3 py-2">口播 / 花字</th>
                            <th className="px-3 py-2">运镜与音效</th>
                          </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--border-hairline)]">
                          {result.breakdown.shots.map((sh) => (
                            <tr key={sh.index} className="bg-[var(--bg-card)]">
                              <td className="whitespace-nowrap px-3 py-2 tabular-nums text-[var(--ink-primary)]">
                                #{sh.index} · {sh.startSec.toFixed(1)}–{sh.endSec.toFixed(1)}s
                              </td>
                              <td className="px-3 py-2">
                                <span className="rounded bg-[var(--accent-soft)] px-1.5 py-0.5 text-[10.5px] text-[var(--accent)]">
                                  {BEAT_LABELS[sh.beatRole] || sh.beatRole}
                                </span>
                              </td>
                              <td className="px-3 py-2 text-[var(--ink-secondary)]">{sh.visualDesc}</td>
                              <td className="px-3 py-2 text-[var(--ink-primary)]">
                                {sh.narration || sh.onScreenText || '—'}
                              </td>
                              <td className="px-3 py-2 text-[11.5px] text-[var(--ink-tertiary)]">
                                {[sh.cameraMotion, sh.audioCue].filter(Boolean).join(' · ') || '—'}
                              </td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  )}
                </div>
              ) : result.cloneBlueprint ? (
                <div className="space-y-4">
                  {/* Handoff action bar */}
                  <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-[var(--accent)]/30 bg-[var(--accent-soft)] p-3.5">
                    <div className="text-[12px]">
                      <div className="font-semibold text-[var(--ink-primary)]">
                        复刻主题：{result.cloneBlueprint.remake.topic}
                      </div>
                      <div className="mt-0.5 text-[11.5px] text-[var(--ink-secondary)]">
                        推荐模式：{result.cloneBlueprint.sourceDNA.recommendedMode} ｜ 分镜：{result.cloneBlueprint.remake.shots.length} 镜 ｜ 资产：{result.cloneBlueprint.remake.assets.length} 项
                      </div>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                      <button
                        type="button"
                        onClick={() => copyText('json', result.cloneJSON)}
                        className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1.5 text-[11.5px]"
                      >
                        {copiedKey === 'json' ? <Check className="h-3.5 w-3.5 text-[var(--status-green)]" /> : <Copy className="h-3.5 w-3.5" />}
                        {copiedKey === 'json' ? '已复制' : '复制 JSON'}
                      </button>
                      <button
                        type="button"
                        onClick={handleExportJSON}
                        className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1.5 text-[11.5px]"
                      >
                        <Download className="h-3.5 w-3.5" />
                        导出 .json
                      </button>
                      <button
                        type="button"
                        onClick={() => onCloneToStudio(result.cloneBlueprint!)}
                        className="apple-btn-secondary flex items-center gap-1 px-3 py-1.5 text-[11.5px]"
                      >
                        <Sparkles className="h-3.5 w-3.5" />
                        复刻到创作台
                      </button>
                      <button
                        type="button"
                        onClick={() => onCloneToAIVideo(result.cloneBlueprint!)}
                        className="apple-btn-primary flex items-center gap-1 px-3 py-1.5 text-[11.5px]"
                      >
                        <Clapperboard className="h-3.5 w-3.5" />
                        一键复刻到 AI 视频
                      </button>
                    </div>
                  </div>

                  {/* Shot cards */}
                  <div className="grid grid-cols-1 gap-2.5 md:grid-cols-2">
                    {result.cloneBlueprint.remake.shots.map((sh) => (
                      <div key={sh.index} className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3 text-[12px]">
                        <div className="mb-1 flex items-center justify-between">
                          <span className="font-semibold text-[var(--ink-primary)]">
                            #{sh.index} · {BEAT_LABELS[sh.beatRole] || sh.beatRole} ({sh.durationSec}s)
                          </span>
                          {sh.continuityFromPrev && (
                            <span className="rounded bg-[var(--accent-soft)] px-1.5 py-0.5 text-[10px] text-[var(--accent)]">衔接上镜</span>
                          )}
                        </div>
                        <div className="text-[var(--ink-primary)]">{sh.narration}</div>
                        <div className="mt-1 font-mono text-[11px] text-[var(--ink-tertiary)]">{sh.videoPrompt}</div>
                      </div>
                    ))}
                  </div>

                  {/* Raw JSON preview */}
                  <div className="overflow-hidden rounded-xl border border-[var(--border-hairline)] bg-[#0f1117]">
                    <div className="flex items-center gap-1.5 border-b border-white/10 px-3.5 py-2 text-[11px] text-white/70">
                      <FileJson className="h-3.5 w-3.5" />
                      mochi-clone/1.0 完整结构化蓝图 JSON
                    </div>
                    <pre className="max-h-[420px] overflow-auto p-3.5 font-mono text-[11.5px] leading-relaxed text-emerald-300">
                      {result.cloneJSON}
                    </pre>
                  </div>
                </div>
              ) : null}
            </section>
          )}

          {!result && (
            <div className="flex flex-col items-center justify-center rounded-2xl border border-dashed border-[var(--border-hairline)] py-16 text-center">
              <ScanSearch className="mb-2 h-8 w-8 text-[var(--ink-tertiary)] opacity-50" />
              <div className="text-[13.5px] font-medium text-[var(--ink-secondary)]">选择参考视频即可开始全新拆解</div>
              <div className="mt-1 text-[12px] text-[var(--ink-tertiary)]">
                历史解析结果已统一归档至「历史进度 → 爆款解析」，点击即可回看或一键复刻
              </div>
            </div>
          )}
        </div>
      </div>

      {lightboxURL && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/85 p-6" onClick={() => setLightboxURL('')}>
          <img src={lightboxURL} alt="关键帧大图" className="max-h-full max-w-full rounded-xl object-contain" />
        </div>
      )}
    </div>
  )
}
