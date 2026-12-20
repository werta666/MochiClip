import { useEffect, useState } from 'react'
import {
  AlertTriangle,
  CheckCircle2,
  ChevronDown,
  ChevronUp,
  Loader2,
  Play,
  Plus,
  QrCode,
  RefreshCw,
  Trash2,
  XCircle,
} from 'lucide-react'
import { app, onEvent } from '../api'
import { FALLBACK_PLATFORMS, platformLabel } from '../lib/platforms'
import type { AccountRecord, PlatformSpec, PublishJobDTO, PublisherSetup } from '../types'

interface PublishProps {
  refreshToken: number
  onGoSettings: () => void
}

const STATUS_META: Record<string, { label: string; cls: string }> = {
  pending: { label: '待发布', cls: 'bg-[var(--bg-input)] text-[var(--ink-secondary)]' },
  scheduled: { label: '定时中', cls: 'bg-blue-500/12 text-[#2563EB] dark:text-[#4F8BFF]' },
  running: { label: '发布中', cls: 'bg-amber-500/14 text-amber-600 dark:text-amber-400' },
  success: { label: '已完成', cls: 'bg-emerald-500/12 text-emerald-600 dark:text-emerald-400' },
  failed: { label: '失败', cls: 'bg-red-500/12 text-red-600 dark:text-red-400' },
  cancelled: { label: '已取消', cls: 'bg-[var(--bg-input)] text-[var(--ink-tertiary)]' },
}

export function Publish({ refreshToken, onGoSettings }: PublishProps) {
  const [setup, setSetup] = useState<PublisherSetup | null>(null)
  const [platforms, setPlatforms] = useState<PlatformSpec[]>(FALLBACK_PLATFORMS)
  const [accounts, setAccounts] = useState<AccountRecord[]>([])
  const [jobs, setJobs] = useState<PublishJobDTO[]>([])
  const [expandedID, setExpandedID] = useState<string | null>(null)
  const [loginLog, setLoginLog] = useState<{ accountID: string; line: string } | null>(null)
  const [checkingID, setCheckingID] = useState<string | null>(null)

  const [newPlatform, setNewPlatform] = useState<string>('douyin')
  const [newName, setNewName] = useState('')
  const [showAdd, setShowAdd] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  async function reload() {
    const [st, plats, accs, js] = await Promise.all([
      app()?.GetPublisherSetup().catch(() => null) ?? null,
      app()?.ListSupportedPlatforms().catch(() => null) ?? null,
      app()?.ListAccounts().catch(() => []) ?? [],
      app()?.ListPublishJobs().catch(() => []) ?? [],
    ])
    setSetup(st)
    if (plats && plats.length > 0) setPlatforms(plats)
    setAccounts(accs || [])
    setJobs(js || [])
  }

  useEffect(() => {
    reload()
  }, [refreshToken])

  useEffect(() => {
    const off1 = onEvent<AccountRecord>('account:updated', () => reload())
    const off2 = onEvent<PublishJobDTO>('publish:updated', () => reload())
    const off3 = onEvent<{ accountID: string; line: string }>('publish:log', (evt) => {
      if (evt?.line) setLoginLog(evt)
    })
    return () => {
      off1()
      off2()
      off3()
    }
  }, [])

  async function handleAddAccount() {
    if (!newName.trim()) return
    setSubmitting(true)
    try {
      const acc = await app()?.AddAccountAndLogin(newPlatform, newName.trim())
      if (acc) {
        setLoginLog({ accountID: acc.id, line: '正在启动本机浏览器，准备加载扫码页面…' })
      }
      setNewName('')
      setShowAdd(false)
      reload()
    } finally {
      setSubmitting(false)
    }
  }

  async function handleRelogin(acc: AccountRecord) {
    setLoginLog({ accountID: acc.id, line: `正在为「${acc.name}」启动浏览器重新扫码…` })
    await app()?.ReloginAccount(acc.id)
    reload()
  }

  async function handleCheckAuth(acc: AccountRecord) {
    setCheckingID(acc.id)
    setLoginLog({ accountID: acc.id, line: `正在通过无头浏览器在线核验「${acc.name}」登录态…` })
    try {
      await app()?.CheckAccountAuth(acc.id)
      await reload()
    } finally {
      setCheckingID(null)
    }
  }

  return (
    <div className="flex h-full flex-col gap-5 overflow-y-auto px-7 py-6">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-[21px] font-semibold tracking-tight">发布中心</h1>
          <p className="mt-0.5 text-[12.5px] text-[var(--ink-secondary)]">
            原生 Go + Chrome 自动化引擎 · 全量复刻 {platforms.length} 大平台 · 独立 Profile 隔离与真实在线登录态校验
          </p>
        </div>
        <button
          type="button"
          onClick={() => setShowAdd(true)}
          className="apple-btn-primary flex items-center gap-1.5 px-4 py-2 text-[12.5px]"
        >
          <Plus className="h-3.5 w-3.5" />
          添加账号扫码登录
        </button>
      </div>

      {/* Native engine readiness bar */}
      {setup && (
        <div
          className={`apple-card flex items-center justify-between gap-3 px-4 py-3 text-[12.5px] ${
            setup.ready
              ? 'border border-emerald-500/20 bg-emerald-500/[0.06]'
              : 'border border-amber-500/25 bg-amber-500/[0.06]'
          }`}
        >
          <div className="flex items-center gap-2.5">
            {setup.ready ? (
              <CheckCircle2 className="h-4 w-4 shrink-0 text-[var(--status-green)]" strokeWidth={1.8} />
            ) : (
              <AlertTriangle className="h-4 w-4 shrink-0 text-[var(--status-amber)]" strokeWidth={1.8} />
            )}
            <span className="text-[var(--ink-primary)]">{setup.message}</span>
          </div>
          {!setup.ready && (
            <button type="button" onClick={onGoSettings} className="apple-btn-secondary px-3 py-1 text-[12px]">
              配置浏览器路径
            </button>
          )}
        </div>
      )}

      {/* Real-time login feedback banner */}
      {loginLog && (
        <div className="flex items-center justify-between gap-3 rounded-xl border border-[var(--accent)]/25 bg-[var(--accent-soft)] px-4 py-2.5 text-[12.5px] text-[var(--accent)]">
          <div className="flex items-center gap-2">
            {loginLog.line.includes('正在') || loginLog.line.includes('请在弹出') ? (
              <Loader2 className="h-3.5 w-3.5 shrink-0 animate-spin" />
            ) : (
              <QrCode className="h-3.5 w-3.5 shrink-0" />
            )}
            <span>{loginLog.line}</span>
          </div>
          <button type="button" onClick={() => setLoginLog(null)} className="text-[11px] opacity-75 hover:opacity-100">
            关闭
          </button>
        </div>
      )}

      {/* Accounts Strip */}
      <section className="apple-card p-4">
        <div className="mb-3 text-[12.5px] font-semibold text-[var(--ink-secondary)]">已绑定账号（{accounts.length}）</div>
        {accounts.length === 0 ? (
          <div className="py-5 text-center text-[12.5px] text-[var(--ink-tertiary)]">
            暂无绑定账号，点击右上角「添加账号扫码登录」，将直接弹出本机 Chrome 扫码页
          </div>
        ) : (
          <div className="flex flex-wrap gap-3">
            {accounts.map((acc) => {
              const dotColor =
                acc.status === 'online'
                  ? 'bg-[var(--status-green)]'
                  : acc.status === 'pending'
                    ? 'bg-[var(--status-amber)] animate-pulse'
                    : 'bg-[var(--status-red)]'
              return (
                <div
                  key={acc.id}
                  className="flex items-center gap-3 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-3.5 py-2.5"
                >
                  <span className={`h-2.5 w-2.5 shrink-0 rounded-full ${dotColor}`} />
                  <div>
                    <div className="flex items-center gap-1.5 text-[13px] font-medium">
                      <span>{acc.name}</span>
                      <span className="rounded bg-[var(--bg-input)] px-1.5 py-0.5 text-[10px] text-[var(--ink-secondary)]">
                        {platformLabel(platforms, acc.platform)}
                      </span>
                    </div>
                    <div className="text-[11px] text-[var(--ink-tertiary)]">
                      {acc.status === 'online' ? '独立凭证正常' : acc.status === 'pending' ? '等待扫码登录…' : '需重新扫码'}
                    </div>
                  </div>
                  <div className="ml-2 flex items-center gap-1">
                    <button
                      type="button"
                      onClick={() => handleRelogin(acc)}
                      title="弹出浏览器重新扫码登录"
                      className="rounded-md p-1.5 text-[var(--accent)] hover:bg-[var(--accent-soft)]"
                    >
                      <QrCode className="h-3.5 w-3.5" />
                    </button>
                    <button
                      type="button"
                      disabled={checkingID === acc.id}
                      onClick={() => handleCheckAuth(acc)}
                      title="在线核验登录凭证并刷新 Cookie"
                      className="rounded-md p-1.5 text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)] disabled:opacity-50"
                    >
                      <RefreshCw className={`h-3.5 w-3.5 ${checkingID === acc.id ? 'animate-spin text-[var(--accent)]' : ''}`} />
                    </button>
                    <button
                      type="button"
                      onClick={() => app()?.DeleteAccount(acc.id).then(reload)}
                      title="移除账号与本地凭证"
                      className="rounded-md p-1.5 text-[var(--ink-secondary)] hover:bg-red-500/10 hover:text-red-500"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                </div>
              )
            })}
          </div>
        )}
      </section>

      {/* Queue List */}
      <section className="apple-card overflow-hidden">
        <div className="border-b border-[var(--border-hairline)] px-5 py-3 text-[12.5px] font-semibold text-[var(--ink-secondary)]">
          发布任务队列（{jobs.length}）
        </div>
        {jobs.length === 0 ? (
          <div className="py-12 text-center text-[12.5px] text-[var(--ink-tertiary)]">
            队列为空 · 在「成片库」打开视频或图文帖子即可一键推送至此
          </div>
        ) : (
          <div className="divide-y divide-[var(--border-hairline)]">
            {jobs.map((job) => {
              const meta = STATUS_META[job.status] || STATUS_META.pending
              const expanded = expandedID === job.id
              return (
                <div key={job.id} className="px-5 py-3.5">
                  <div className="flex items-center justify-between gap-4">
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center gap-2">
                        <span className="rounded-md bg-[var(--bg-input)] px-1.5 py-0.5 text-[10.5px] font-medium">
                          {platformLabel(platforms, job.platform)} · {job.mode === 'images' ? '图文' : '视频'}
                        </span>
                        <span className="truncate text-[13px] font-medium">{job.title || '未命名任务'}</span>
                        <span className={`rounded-full px-2 py-0.5 text-[10.5px] font-medium ${meta.cls}`}>
                          {meta.label}
                        </span>
                      </div>
                      <div className="mt-1 tabular-nums text-[11.5px] text-[var(--ink-tertiary)]">
                        {job.scheduledAt
                          ? `计划时间：${job.scheduledAt.slice(0, 16).replace('T', ' ')}`
                          : `创建于：${job.createdAt.slice(0, 16).replace('T', ' ')}`}
                        {job.errorMsg ? ` · ${job.errorMsg}` : ''}
                      </div>
                    </div>

                    <div className="flex items-center gap-1.5">
                      {(job.status === 'pending' || job.status === 'scheduled' || job.status === 'failed') && (
                        <button
                          type="button"
                          onClick={() => app()?.RunPublishJobNow(job.id)}
                          className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11.5px]"
                        >
                          <Play className="h-3 w-3" />
                          立即执行
                        </button>
                      )}
                      {(job.status === 'pending' || job.status === 'scheduled') && (
                        <button
                          type="button"
                          onClick={() => app()?.CancelPublishJob(job.id).then(reload)}
                          className="rounded-lg p-1.5 text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)]"
                          title="取消任务"
                        >
                          <XCircle className="h-4 w-4" />
                        </button>
                      )}
                      <button
                        type="button"
                        onClick={() => setExpandedID(expanded ? null : job.id)}
                        className="rounded-lg p-1.5 text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)]"
                        title="查看日志与失败截图"
                      >
                        {expanded ? <ChevronUp className="h-4 w-4" /> : <ChevronDown className="h-4 w-4" />}
                      </button>
                    </div>
                  </div>

                  {expanded && (
                    <div className="mt-3 rounded-xl bg-[var(--bg-card-subtle)] p-3 text-[11.5px]">
                      <pre className="max-h-48 overflow-auto whitespace-pre-wrap font-mono text-[var(--ink-secondary)]">
                        {job.logText || '暂无执行日志'}
                      </pre>
                      {job.screenshotURL && (
                        <img
                          src={job.screenshotURL}
                          alt="失败现场截图"
                          className="mt-3 max-h-60 rounded-lg border border-[var(--border-hairline)]"
                        />
                      )}
                    </div>
                  )}
                </div>
              )
            })}
          </div>
        )}
      </section>

      {/* Add account modal */}
      {showAdd && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/55 p-6">
          <div className="apple-card w-full max-w-lg p-5" style={{ boxShadow: 'var(--shadow-float)' }}>
            <h3 className="text-[15px] font-semibold">添加发布账号</h3>
            <p className="mt-1 text-[12px] text-[var(--ink-secondary)]">
              支持 {platforms.length} 大平台原生扫码/网页登录，每个账号独立隔离 Chrome Profile 与 Cookie 备份
            </p>

            <div className="mt-4 flex flex-col gap-3">
              <div className="grid max-h-64 grid-cols-3 gap-2 overflow-y-auto pr-0.5">
                {platforms.map((p) => {
                  const active = newPlatform === p.id
                  return (
                    <button
                      key={p.id}
                      type="button"
                      onClick={() => setNewPlatform(p.id)}
                      className={`flex flex-col items-start rounded-xl border px-3 py-2 text-left transition-colors ${
                        active
                          ? 'border-[var(--accent)] bg-[var(--accent-soft)] text-[var(--accent)]'
                          : 'border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] text-[var(--ink-primary)] hover:bg-[var(--bg-hover)]'
                      }`}
                    >
                      <span className="text-[12.5px] font-medium leading-tight">{p.name}</span>
                      <span className="mt-1 flex gap-1 text-[9.5px] opacity-75">
                        {p.supportsVideo && <span className="rounded bg-black/5 px-1 py-0.5 dark:bg-white/10">视频</span>}
                        {p.supportsImages && <span className="rounded bg-black/5 px-1 py-0.5 dark:bg-white/10">图文</span>}
                      </span>
                    </button>
                  )
                })}
              </div>
              <input
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && handleAddAccount()}
                placeholder={`账号备注名（如：${platformLabel(platforms, newPlatform)}主号）`}
                className="apple-input w-full px-3 py-2 text-[13px]"
              />
            </div>

            <div className="mt-5 flex justify-end gap-2">
              <button type="button" onClick={() => setShowAdd(false)} className="apple-btn-secondary px-4 py-1.5 text-[12.5px]">
                取消
              </button>
              <button
                type="button"
                disabled={submitting || !newName.trim()}
                onClick={handleAddAccount}
                className="apple-btn-primary px-4 py-1.5 text-[12.5px]"
              >
                {submitting ? '正在拉起浏览器…' : '创建并弹出扫码'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
