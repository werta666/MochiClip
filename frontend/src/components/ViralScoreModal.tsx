import { useState } from 'react'
import {
  AlertTriangle,
  CheckCircle2,
  Flame,
  FolderOpen,
  Loader2,
  RefreshCw,
  Sparkles,
  TrendingUp,
  X,
} from 'lucide-react'
import { app } from '../api'
import type { ViralEvalRequest, ViralOptimizeResult, ViralScoreReport, ViralShotInput } from '../types'

interface ViralScoreModalProps {
  open: boolean
  onClose: () => void
  initialRequest: ViralEvalRequest
  initialVideoPath?: string
  onApplyOptimized?: (patch: {
    title?: string
    tags?: string[]
    script?: string
    shots?: ViralShotInput[]
  }) => void
}

function scoreColor(score: number): string {
  if (score >= 85) return 'text-[var(--status-green)]'
  if (score >= 75) return 'text-[var(--accent)]'
  if (score >= 60) return 'text-amber-500'
  return 'text-red-500'
}

function barBg(score: number): string {
  if (score >= 85) return 'bg-[var(--status-green)]'
  if (score >= 75) return 'bg-[var(--accent)]'
  if (score >= 60) return 'bg-amber-500'
  return 'bg-red-500'
}

export function ViralScoreModal({
  open,
  onClose,
  initialRequest,
  initialVideoPath = '',
  onApplyOptimized,
}: ViralScoreModalProps) {
  const [videoPath, setVideoPath] = useState(initialVideoPath)
  const [targetScore, setTargetScore] = useState(85)
  const [maxRounds, setMaxRounds] = useState(2)
  const [loadingEval, setLoadingEval] = useState(false)
  const [loadingOpt, setLoadingOpt] = useState(false)
  const [report, setReport] = useState<ViralScoreReport | null>(null)
  const [optResult, setOptResult] = useState<ViralOptimizeResult | null>(null)
  const [activeRoundIdx, setActiveRoundIdx] = useState<number>(0)
  const [errorMsg, setErrorMsg] = useState('')

  if (!open) return null

  const displayedReport = optResult ? optResult.rounds[activeRoundIdx]?.report || report : report
  const displayedRound = optResult ? optResult.rounds[activeRoundIdx] : null

  async function handleEvaluate() {
    setErrorMsg('')
    setOptResult(null)
    setLoadingEval(true)
    try {
      const res = await app()?.EvaluateViralScore(initialRequest, videoPath)
      if (res) setReport(res)
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setLoadingEval(false)
    }
  }

  async function handleAutoOptimize() {
    setErrorMsg('')
    setLoadingOpt(true)
    try {
      const res = await app()?.AutoOptimizeViralContent(
        {
          ...initialRequest,
          targetScore,
          maxRounds,
        },
        videoPath,
      )
      if (res) {
        setOptResult(res)
        const bestIdx = res.rounds.reduce((bi, r, i, arr) => (r.score >= arr[bi].score ? i : bi), 0)
        setActiveRoundIdx(bestIdx)
        setReport(res.rounds[bestIdx]?.report || null)
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setLoadingOpt(false)
    }
  }

  function handleApplyBest() {
    if (!optResult || !onApplyOptimized) return
    const round = optResult.rounds[activeRoundIdx]
    onApplyOptimized({
      title: round?.title || optResult.bestTitle,
      tags: round?.tags || optResult.bestTags,
      script: round?.script || optResult.bestScript,
      shots: round?.shots && round.shots.length > 0 ? round.shots : optResult.bestShots,
    })
    onClose()
  }

  return (
    <div className="fixed inset-0 z-[100] flex items-center justify-center bg-black/55 p-4">
      <div className="flex max-h-[90vh] w-full max-w-4xl flex-col overflow-hidden rounded-2xl border border-[var(--border-hairline)] bg-[var(--bg-card)]">
        {/* Header */}
        <div className="flex items-center justify-between border-b border-[var(--border-hairline)] px-5 py-3.5">
          <div className="flex items-center gap-2">
            <Flame className="h-4.5 w-4.5 text-[var(--accent)]" strokeWidth={1.9} />
            <div>
              <h2 className="text-[14.5px] font-semibold text-[var(--ink-primary)]">视频热度推测与自动迭代评分</h2>
              <p className="text-[11px] text-[var(--ink-tertiary)]">
                融合抖音/TikTok 算法权重（黄金3秒、节奏密度、情绪曲线、收藏诱因、视听契合）
              </p>
            </div>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded-lg p-1.5 text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)] hover:text-[var(--ink-primary)]"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        {/* Body */}
        <div className="flex-1 space-y-4 overflow-y-auto px-5 py-4">
          {/* Input Summary + Optional Local Video Inspect */}
          <div className="grid grid-cols-1 gap-3 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-3.5 md:grid-cols-[1fr_auto]">
            <div className="min-w-0 space-y-1 text-[12px]">
              <div className="truncate font-medium text-[var(--ink-primary)]">
                主题：{initialRequest.topic || initialRequest.title || '未命名内容'}
              </div>
              <div className="truncate text-[11.5px] text-[var(--ink-secondary)]">
                模式：{initialRequest.mode} ｜ 分镜：{initialRequest.shots.length} 镜 ｜ 目标时长：{initialRequest.targetDurationSec || 30}s
              </div>
              <div className="flex flex-wrap items-center gap-2 pt-1">
                <button
                  type="button"
                  onClick={async () => {
                    const p = await app()?.SelectVideoFile()
                    if (p) setVideoPath(p)
                  }}
                  className="apple-btn-secondary flex items-center gap-1.5 px-2.5 py-1 text-[11px]"
                >
                  <FolderOpen className="h-3.5 w-3.5" />
                  <span className="max-w-[240px] truncate">
                    {videoPath ? `已绑定成片：${videoPath.split(/[\\/]/).pop()}` : '可选：挂载本地成片做抽帧与节奏实测'}
                  </span>
                </button>
                {videoPath && (
                  <button
                    type="button"
                    onClick={() => setVideoPath('')}
                    className="text-[11px] text-[var(--ink-tertiary)] hover:text-[var(--ink-primary)]"
                  >
                    清除
                  </button>
                )}
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-2 md:flex-col md:items-end">
              <div className="flex items-center gap-2 text-[11.5px] text-[var(--ink-secondary)]">
                <span>目标分</span>
                <select
                  value={targetScore}
                  onChange={(e) => setTargetScore(Number(e.target.value))}
                  className="apple-input px-2 py-1 text-[11.5px]"
                >
                  <option value={80}>80 分</option>
                  <option value={85}>85 分</option>
                  <option value={90}>90 分</option>
                </select>
                <span>轮数</span>
                <select
                  value={maxRounds}
                  onChange={(e) => setMaxRounds(Number(e.target.value))}
                  className="apple-input px-2 py-1 text-[11.5px]"
                >
                  <option value={1}>1 轮</option>
                  <option value={2}>2 轮</option>
                  <option value={3}>3 轮</option>
                </select>
              </div>
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  onClick={handleEvaluate}
                  disabled={loadingEval || loadingOpt}
                  className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                >
                  {loadingEval ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <TrendingUp className="h-3.5 w-3.5" />}
                  {loadingEval ? '评估中…' : '仅评估打分'}
                </button>
                {onApplyOptimized && (
                  <button
                    type="button"
                    onClick={handleAutoOptimize}
                    disabled={loadingEval || loadingOpt}
                    className="apple-btn-primary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                  >
                    {loadingOpt ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Sparkles className="h-3.5 w-3.5" />}
                    {loadingOpt ? '多轮迭代优化中…' : '自动迭代至达标'}
                  </button>
                )}
              </div>
            </div>
          </div>

          {errorMsg && (
            <div className="flex items-center gap-2 rounded-xl border border-red-500/30 bg-red-500/10 px-3.5 py-2 text-[12px] text-red-500">
              <AlertTriangle className="h-4 w-4 shrink-0" />
              <span className="flex-1">{errorMsg}</span>
            </div>
          )}

          {/* Round switcher after auto-optimize */}
          {optResult && optResult.rounds.length > 0 && (
            <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-3">
              <div className="mb-2 flex flex-wrap items-center justify-between gap-2 text-[12px]">
                <div className="flex items-center gap-2 font-medium text-[var(--ink-primary)]">
                  {optResult.reachedTarget ? (
                    <CheckCircle2 className="h-4 w-4 text-[var(--status-green)]" />
                  ) : (
                    <RefreshCw className="h-4 w-4 text-[var(--accent)]" />
                  )}
                  <span>
                    迭代轨迹：{optResult.initialScore} 分 升级至 {optResult.finalScore} 分
                    {optResult.reachedTarget ? '（已达标）' : '（已保留最高分版本）'}
                  </span>
                </div>
                {onApplyOptimized && (
                  <button
                    type="button"
                    onClick={handleApplyBest}
                    className="apple-btn-primary px-3 py-1 text-[11.5px]"
                  >
                    应用第 {displayedRound?.round ?? 0} 轮版本到创作台
                  </button>
                )}
              </div>
              <div className="flex flex-wrap gap-2">
                {optResult.rounds.map((r, i) => (
                  <button
                    key={r.round}
                    type="button"
                    onClick={() => setActiveRoundIdx(i)}
                    className={`rounded-lg border px-2.5 py-1.5 text-left text-[11.5px] ${
                      activeRoundIdx === i
                        ? 'border-[var(--accent)] bg-[var(--accent-soft)] text-[var(--ink-primary)]'
                        : 'border-[var(--border-hairline)] bg-[var(--bg-card)] text-[var(--ink-secondary)]'
                    }`}
                  >
                    <span className="font-semibold">第 {r.round} 轮</span>
                    <span className={`ml-1.5 tabular-nums font-bold ${scoreColor(r.score)}`}>{r.score}</span>
                    {r.round > 0 && (
                      <span className={`ml-1 tabular-nums text-[10.5px] ${r.delta >= 0 ? 'text-[var(--status-green)]' : 'text-red-500'}`}>
                        ({r.delta >= 0 ? `+${r.delta}` : r.delta})
                      </span>
                    )}
                  </button>
                ))}
              </div>
              {displayedRound && displayedRound.round > 0 && (
                <div className="mt-2.5 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card)] p-2.5 text-[11.5px]">
                  <div className="font-medium text-[var(--accent)]">本轮升级：{displayedRound.changesSummary}</div>
                  {displayedRound.title && <div className="mt-1 text-[var(--ink-primary)]">标题：{displayedRound.title}</div>}
                  {displayedRound.script && (
                    <div className="mt-1 whitespace-pre-wrap text-[var(--ink-secondary)]">{displayedRound.script}</div>
                  )}
                </div>
              )}
            </div>
          )}

          {/* Evaluation report body */}
          {displayedReport ? (
            <div className="space-y-4">
              {/* Top score card */}
              <div className="grid grid-cols-1 gap-3 md:grid-cols-[170px_1fr]">
                <div className="flex flex-col items-center justify-center rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-4">
                  <div className={`tabular-nums text-[44px] font-bold leading-none ${scoreColor(displayedReport.overallScore)}`}>
                    {displayedReport.overallScore}
                  </div>
                  <div className="mt-2 rounded-full bg-[var(--bg-card)] px-2.5 py-0.5 text-[11px] font-medium text-[var(--ink-primary)]">
                    {displayedReport.predictedTier}
                  </div>
                </div>
                <div className="flex flex-col justify-between rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-4">
                  <p className="text-[13px] font-medium leading-relaxed text-[var(--ink-primary)]">
                    {displayedReport.summary}
                  </p>
                  <div className="mt-3 flex flex-wrap gap-2 text-[11px] text-[var(--ink-secondary)]">
                    <span className="rounded-md bg-[var(--bg-card)] px-2 py-1 tabular-nums">
                      字数 {displayedReport.metrics.totalChars}
                    </span>
                    <span className="rounded-md bg-[var(--bg-card)] px-2 py-1 tabular-nums">
                      时长 {displayedReport.metrics.durationSec}s
                    </span>
                    <span className="rounded-md bg-[var(--bg-card)] px-2 py-1 tabular-nums">
                      语速 {displayedReport.metrics.charsPerSec} 字/秒
                    </span>
                    <span className="rounded-md bg-[var(--bg-card)] px-2 py-1 tabular-nums">
                      首句 {displayedReport.metrics.hook3sChars} 字
                    </span>
                    <span className="rounded-md bg-[var(--bg-card)] px-2 py-1 tabular-nums">
                      镜数 {displayedReport.metrics.shotCount}（均 {displayedReport.metrics.avgShotSec}s）
                    </span>
                    {displayedReport.metrics.hasVideoInspect && (
                      <span className="rounded-md border border-[var(--accent)]/30 bg-[var(--accent-soft)] px-2 py-1 text-[var(--accent)]">
                        {displayedReport.metrics.usedVideoTransfer ? '视频直传 Base64 实测' : '已含成片抽帧实测'}
                      </span>
                    )}
                  </div>
                </div>
              </div>

              {/* Retention Decay Prediction (HKRR / Stimulus-Clock Model) */}
              {(typeof displayedReport.predictedCompletionRate === 'number' ||
                typeof displayedReport.predicted5sBounceRate === 'number' ||
                (displayedReport.retentionCurve && displayedReport.retentionCurve.length > 0)) && (
                <div className="space-y-3 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-4">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="text-[12px] font-semibold text-[var(--ink-primary)]">
                      留存预测与兴趣节点衰弱曲线
                    </div>
                    <span className="rounded-md border border-[var(--border-hairline)] bg-[var(--bg-card)] px-2 py-0.5 text-[10.5px] text-[var(--ink-tertiary)]">
                      {displayedReport.retentionModel || 'attention-decay-hkrr-v1'} · 人类注意力衰弱模型
                    </span>
                  </div>

                  <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-3">
                    <div className="rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card)] px-3.5 py-2.5">
                      <div className="text-[10.5px] text-[var(--ink-tertiary)]">预测完播率</div>
                      <div className={`mt-0.5 tabular-nums text-[22px] font-bold leading-tight ${
                        (displayedReport.predictedCompletionRate ?? 0) >= 35
                          ? 'text-[var(--status-green)]'
                          : (displayedReport.predictedCompletionRate ?? 0) >= 18
                            ? 'text-amber-500'
                            : 'text-red-500'
                      }`}>
                        {(displayedReport.predictedCompletionRate ?? 0).toFixed(1)}%
                      </div>
                    </div>
                    <div className="rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card)] px-3.5 py-2.5">
                      <div className="text-[10.5px] text-[var(--ink-tertiary)]">预测 5 秒跳出率</div>
                      <div className={`mt-0.5 tabular-nums text-[22px] font-bold leading-tight ${
                        (displayedReport.predicted5sBounceRate ?? 100) <= 40
                          ? 'text-[var(--status-green)]'
                          : (displayedReport.predicted5sBounceRate ?? 100) <= 58
                            ? 'text-amber-500'
                            : 'text-red-500'
                      }`}>
                        {(displayedReport.predicted5sBounceRate ?? 0).toFixed(1)}%
                      </div>
                    </div>
                    <div className="rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card)] px-3.5 py-2.5">
                      <div className="text-[10.5px] text-[var(--ink-tertiary)]">预测 5 秒留存</div>
                      <div className="mt-0.5 tabular-nums text-[22px] font-bold leading-tight text-[var(--accent)]">
                        {Math.max(0, 100 - (displayedReport.predicted5sBounceRate ?? 0)).toFixed(1)}%
                      </div>
                    </div>
                  </div>

                  {displayedReport.retentionCurve && displayedReport.retentionCurve.length >= 2 && (() => {
                    const pts = displayedReport.retentionCurve
                    const maxSec = Math.max(pts[pts.length - 1].sec, displayedReport.metrics.durationSec || 10, 1)
                    const W = 680
                    const H = 150
                    const PL = 36
                    const PR = 16
                    const PT = 14
                    const PB = 26
                    const cw = W - PL - PR
                    const ch = H - PT - PB
                    const xOf = (sec: number) => PL + (Math.min(Math.max(sec, 0), maxSec) / maxSec) * cw
                    const yOf = (ret: number) => PT + (1 - Math.min(Math.max(ret, 0), 100) / 100) * ch
                    const lineD = pts.map((p, i) => `${i === 0 ? 'M' : 'L'}${xOf(p.sec).toFixed(1)},${yOf(p.retention).toFixed(1)}`).join(' ')
                    const areaD = `${lineD} L${xOf(pts[pts.length - 1].sec).toFixed(1)},${(PT + ch).toFixed(1)} L${xOf(pts[0].sec).toFixed(1)},${(PT + ch).toFixed(1)} Z`
                    return (
                      <div className="space-y-2">
                        <svg viewBox={`0 0 ${W} ${H}`} className="w-full rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card)]">
                          {[0, 25, 50, 75, 100].map((v) => (
                            <g key={v}>
                              <line x1={PL} y1={yOf(v)} x2={W - PR} y2={yOf(v)} stroke="currentColor" strokeOpacity="0.09" strokeDasharray="3 3" />
                              <text x={PL - 6} y={yOf(v) + 3} textAnchor="end" fontSize="9.5" fill="currentColor" fillOpacity="0.45">{v}%</text>
                            </g>
                          ))}
                          <path d={areaD} fill="#3B82F6" fillOpacity="0.14" />
                          <path d={lineD} fill="none" stroke="#3B82F6" strokeWidth="2.2" strokeLinejoin="round" strokeLinecap="round" />
                          {pts.map((p, i) => {
                            const cx = xOf(p.sec)
                            const cy = yOf(p.retention)
                            const dotColor = p.risk === 'danger' ? '#EF4444' : p.risk === 'warn' ? '#F59E0B' : '#10B981'
                            return (
                              <g key={i}>
                                <circle cx={cx} cy={cy} r="4" fill={dotColor} stroke="#0f172a" strokeWidth="1" />
                                <text x={cx} y={H - 8} textAnchor="middle" fontSize="9.5" fill="currentColor" fillOpacity="0.55">
                                  {p.sec}s
                                </text>
                              </g>
                            )
                          })}
                        </svg>
                        <div className="grid grid-cols-1 gap-1.5 sm:grid-cols-2">
                          {pts.map((p, i) => (
                            <div
                              key={i}
                              className="flex items-start gap-2 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card)] px-2.5 py-1.5 text-[11px]"
                            >
                              <span className={`mt-1 h-2 w-2 shrink-0 rounded-full ${
                                p.risk === 'danger' ? 'bg-red-500' : p.risk === 'warn' ? 'bg-amber-500' : 'bg-[var(--status-green)]'
                              }`} />
                              <div className="min-w-0 flex-1">
                                <div className="flex items-center gap-1.5 font-medium text-[var(--ink-primary)]">
                                  <span className="tabular-nums">{p.sec}s</span>
                                  <span>{p.phase}</span>
                                  <span className="ml-auto tabular-nums text-[var(--ink-secondary)]">{p.retention.toFixed(0)}%</span>
                                </div>
                                {p.note && <div className="truncate text-[10.5px] text-[var(--ink-tertiary)]">{p.note}</div>}
                              </div>
                            </div>
                          ))}
                        </div>
                      </div>
                    )
                  })()}
                </div>
              )}

              {/* 5 Dimensions */}
              <div className="space-y-2.5 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-4">
                <div className="text-[12px] font-semibold text-[var(--ink-primary)]">五维热度拆解</div>
                {displayedReport.dimensions.map((d) => (
                  <div key={d.key} className="space-y-1">
                    <div className="flex items-center justify-between text-[12px]">
                      <span className="font-medium text-[var(--ink-primary)]">
                        {d.name} <span className="text-[10.5px] text-[var(--ink-tertiary)]">（权重 {d.weight}%）</span>
                      </span>
                      <span className={`tabular-nums font-semibold ${scoreColor(d.score)}`}>{d.score}</span>
                    </div>
                    <div className="h-1.5 overflow-hidden rounded-full bg-[var(--bg-input)]">
                      <div className={`h-full rounded-full ${barBg(d.score)}`} style={{ width: `${d.score}%` }} />
                    </div>
                    <div className="text-[11.5px] text-[var(--ink-secondary)]">{d.comment}</div>
                  </div>
                ))}
              </div>

              {/* Flaws & Fixes */}
              <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-3.5">
                  <div className="mb-2 text-[12px] font-semibold text-red-500">致命硬伤（易卡初始池）</div>
                  {displayedReport.fatalFlaws.length === 0 ? (
                    <div className="text-[11.5px] text-[var(--ink-tertiary)]">未发现明显硬伤</div>
                  ) : (
                    <ul className="space-y-1.5 text-[11.5px] text-[var(--ink-secondary)]">
                      {displayedReport.fatalFlaws.map((f, idx) => (
                        <li key={idx}>· {f}</li>
                      ))}
                    </ul>
                  )}
                </div>
                <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-3.5">
                  <div className="mb-2 text-[12px] font-semibold text-[var(--accent)]">可执行优化清单</div>
                  {displayedReport.actionableFixes.length === 0 ? (
                    <div className="text-[11.5px] text-[var(--ink-tertiary)]">暂无额外建议</div>
                  ) : (
                    <ul className="space-y-1.5 text-[11.5px] text-[var(--ink-secondary)]">
                      {displayedReport.actionableFixes.map((f, idx) => (
                        <li key={idx}>{idx + 1}. {f}</li>
                      ))}
                    </ul>
                  )}
                </div>
              </div>
            </div>
          ) : (
            <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-[var(--border-hairline)] py-12 text-center text-[12.5px] text-[var(--ink-tertiary)]">
              点击上方「仅评估打分」诊断当前文案与分镜，或点击「自动迭代至达标」让 LLM 自动多轮改写冲高分
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
