import { useEffect, useMemo, useState } from 'react'
import {
  AlertCircle,
  ArrowUpDown,
  AudioLines,
  BarChart3,
  Brain,
  Download,
  Eye,
  Flame,
  FolderOpen,
  Heart,
  Loader2,
  MessageCircle,
  RefreshCw,
  Search,
  Share2,
  Sparkles,
  TrendingUp,
  UserPlus,
  Users,
  Video,
  Wand2,
} from 'lucide-react'
import { app, formatDuration, onEvent } from '../api'
import { FALLBACK_PLATFORMS, platformLabel } from '../lib/platforms'
import type {
  AccountAIReport,
  AccountAnalyticsDTO,
  AccountDiagnosisReport,
  AccountRecord,
  AccountSnapshot,
  DouhotStatus,
  HotTrendItem,
  OpsRecommendation,
  PlatformSpec,
  WorksReviewReport,
} from '../types'

interface AnalyticsProps {
  onGoPublish: () => void
  onUseTopic: (topic: string) => void
  onSendVideoToASR?: (filePath: string) => void
}

type MainTab = 'account' | 'hot'
type HotSource = 'douyin_hot' | 'douyin_treasure'
type SortKey = 'publishedAt' | 'playCount' | 'likeCount' | 'commentCount' | 'finishRate' | 'bounceRate2s'

const SUPPORTED_PLATFORMS = new Set(['douyin', 'xiaohongshu', 'tencent'])

function formatNum(n: number): string {
  if (!Number.isFinite(n)) return '0'
  const abs = Math.abs(n)
  const sign = n < 0 ? '-' : ''
  if (abs >= 100000000) return `${sign}${(abs / 100000000).toFixed(1)}亿`
  if (abs >= 10000) return `${sign}${(abs / 10000).toFixed(1)}万`
  return n.toLocaleString('zh-CN')
}

function safeParseJSON<T>(raw?: string): T | null {
  if (!raw) return null
  try {
    return JSON.parse(raw) as T
  } catch {
    return null
  }
}

function AvatarBadge({
  src,
  name,
  size = 'md',
}: {
  src?: string
  name: string
  size?: 'sm' | 'md'
}) {
  const [failed, setFailed] = useState(false)
  useEffect(() => setFailed(false), [src])
  const dim = size === 'sm' ? 'h-8 w-8 text-[12px]' : 'h-12 w-12 text-[16px]'
  const initial = (name || '?').trim().slice(0, 1).toUpperCase()
  if (src && !failed) {
    return (
      <img
        src={src}
        alt={name}
        referrerPolicy="no-referrer"
        onError={() => setFailed(true)}
        className={`${dim} shrink-0 rounded-full border border-[var(--border-hairline)] object-cover`}
      />
    )
  }
  return (
    <div
      className={`${dim} flex shrink-0 items-center justify-center rounded-full border border-[var(--accent)]/25 bg-[var(--accent-soft)] font-semibold text-[var(--accent)]`}
    >
      {initial}
    </div>
  )
}

function hotLabelStyle(label: string): string {
  if (label === '爆') return 'bg-red-500/15 text-red-500'
  if (label === '热') return 'bg-amber-500/15 text-amber-600 dark:text-amber-400'
  if (label === '新' || label === '首发') return 'bg-emerald-500/15 text-emerald-600 dark:text-emerald-400'
  return 'bg-[var(--accent-soft)] text-[var(--accent)]'
}

export function Analytics({ onGoPublish, onUseTopic, onSendVideoToASR }: AnalyticsProps) {
  const [mainTab, setMainTab] = useState<MainTab>('account')
  const [platforms, setPlatforms] = useState<PlatformSpec[]>(FALLBACK_PLATFORMS)
  const [accounts, setAccounts] = useState<AccountRecord[]>([])
  const [snapshots, setSnapshots] = useState<Record<string, AccountSnapshot>>({})
  const [selectedID, setSelectedID] = useState<string>('')
  const [data, setData] = useState<AccountAnalyticsDTO | null>(null)
  const [reports, setReports] = useState<Record<string, AccountAIReport>>({})
  const [opsRec, setOpsRec] = useState<OpsRecommendation | null>(null)
  const [loading, setLoading] = useState(false)
  const [syncingID, setSyncingID] = useState<string | null>(null)
  const [analyzingType, setAnalyzingType] = useState<'account' | 'works' | null>(null)
  const [syncLog, setSyncLog] = useState<string>('')
  const [errorMsg, setErrorMsg] = useState<string>('')
  const [search, setSearch] = useState('')
  const [sortKey, setSortKey] = useState<SortKey>('publishedAt')

  // Hot trends state
  const [hotSource, setHotSource] = useState<HotSource>('douyin_hot')
  const [hotItems, setHotItems] = useState<HotTrendItem[]>([])
  const [hotLoading, setHotLoading] = useState(false)
  const [douhotKeyword, setDouhotKeyword] = useState('')
  const [selectedBoard, setSelectedBoard] = useState('全部')
  const [douhotLoggingIn, setDouhotLoggingIn] = useState(false)
  const [douhotStatus, setDouhotStatus] = useState<DouhotStatus>({ loggedIn: false, nickname: '', updatedAt: '' })
  const [downloadingKey, setDownloadingKey] = useState<string>('')
  const [downloadedFiles, setDownloadedFiles] = useState<Record<string, string>>({})

  async function handleDownloadHotVideo(it: HotTrendItem) {
    const key = `${it.rankIdx}-${it.boardName}-${it.title}`
    const dyAcc = accounts.find((a) => a.id === selectedID && a.platform === 'douyin') || accounts.find((a) => a.platform === 'douyin')
    setDownloadingKey(key)
    setErrorMsg('')
    try {
      const res = await app()?.DownloadHotTrendVideo(it.targetURL, it.title, dyAcc?.id || '')
      if (res?.filePath) {
        setDownloadedFiles((prev) => ({ ...prev, [key]: res.filePath }))
        setSyncLog(`已下载热点视频：${res.fileName}`)
      }
    } catch (e) {
      setSyncLog('')
      setErrorMsg('下载视频失败：' + String(e))
    } finally {
      setDownloadingKey('')
    }
  }

  async function loadAccounts() {
    const [plats, accs, snaps] = await Promise.all([
      app()?.ListSupportedPlatforms().catch(() => null) ?? null,
      app()?.ListAccounts().catch(() => []) ?? [],
      app()?.ListAnalyticsSnapshots().catch(() => []) ?? [],
    ])
    if (plats && plats.length > 0) setPlatforms(plats)
    const accList = accs || []
    setAccounts(accList)
    const map: Record<string, AccountSnapshot> = {}
    for (const s of snaps || []) map[s.accountID] = s
    setSnapshots(map)
    setSelectedID((prev) => {
      if (prev && accList.some((a) => a.id === prev)) return prev
      return accList.find((a) => SUPPORTED_PLATFORMS.has(a.platform))?.id || accList[0]?.id || ''
    })
  }

  async function loadAccountData(accountID: string) {
    if (!accountID) {
      setData(null)
      setReports({})
      return
    }
    setLoading(true)
    setErrorMsg('')
    try {
      const [dto, reps, ops] = await Promise.all([
        app()?.GetAccountAnalytics(accountID),
        app()?.GetAccountAIReports(accountID).catch(() => []) ?? [],
        app()?.GetAccountOpsRecommendations(accountID).catch(() => null) ?? null,
      ])
      if (ops) setOpsRec(ops)
      if (dto) {
        setData(dto)
        if (dto.snapshot) {
          setSnapshots((prev) => ({ ...prev, [accountID]: dto.snapshot! }))
        }
      }
      const rMap: Record<string, AccountAIReport> = {}
      for (const r of reps || []) rMap[r.reportType] = r
      setReports(rMap)
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setLoading(false)
    }
  }

  async function loadHot(source: HotSource) {
    try {
      const list = await app()?.ListHotTrends(source)
      setHotItems(list || [])
      if (source === 'douyin_treasure') {
        const dyAcc = accounts.find((a) => a.id === selectedID && a.platform === 'douyin') || accounts.find((a) => a.platform === 'douyin')
        if (dyAcc) {
          const st = await app()?.GetDouhotStatus(dyAcc.id)
          if (st) setDouhotStatus(st)
        }
      }
    } catch {
      setHotItems([])
    }
  }

  async function refreshHot(source: HotSource, keywordOverride?: string) {
    setHotLoading(true)
    setErrorMsg('')
    const kw = (keywordOverride ?? douhotKeyword).trim()
    setSyncLog(
      source === 'douyin_hot'
        ? '正在拉取抖音实时热榜…'
        : kw
          ? `正在打开抖音热点宝广场并搜索「${kw}」…`
          : '正在打开抖音热点宝广场获取榜单聚合…',
    )
    try {
      const dyAcc = accounts.find((a) => a.id === selectedID && a.platform === 'douyin') || accounts.find((a) => a.platform === 'douyin')
      const list = await app()?.RefreshHotTrends(source, dyAcc?.id || '', source === 'douyin_treasure' ? kw : '')
      setHotItems(list || [])
      setSelectedBoard('全部')
      if (source === 'douyin_treasure' && dyAcc) {
        const st = await app()?.GetDouhotStatus(dyAcc.id)
        if (st) setDouhotStatus(st)
      }
      setSyncLog(`已获取 ${list?.length || 0} 条${source === 'douyin_hot' ? '抖音热榜话题' : '抖音热点宝热点'}`)
    } catch (e) {
      if (source === 'douyin_treasure') {
        const dyAcc = accounts.find((a) => a.id === selectedID && a.platform === 'douyin') || accounts.find((a) => a.platform === 'douyin')
        if (dyAcc) {
          const st = await app()?.GetDouhotStatus(dyAcc.id)
          if (st) setDouhotStatus(st)
        }
      }
      setErrorMsg(String(e))
      setSyncLog('')
    } finally {
      setHotLoading(false)
    }
  }

  async function handleLoginDouhot() {
    if (douhotLoggingIn) return
    setDouhotLoggingIn(true)
    setErrorMsg('')
    setSyncLog('正在打开抖音热点宝登录窗口，请在浏览器中完成授权…')
    try {
      const dyAcc = accounts.find((a) => a.id === selectedID && a.platform === 'douyin') || accounts.find((a) => a.platform === 'douyin')
      const st = await app()?.LoginDouhot(dyAcc?.id || '')
      if (st) setDouhotStatus(st)
      setSyncLog(st?.nickname ? `抖音热点宝已登录（${st.nickname}），可直接输入关键词搜索` : '抖音热点宝授权登录成功，现在可以输入关键词搜索热点了')
    } catch (e) {
      setErrorMsg(String(e))
      setSyncLog('')
    } finally {
      setDouhotLoggingIn(false)
    }
  }

  useEffect(() => {
    loadAccounts()
  }, [])

  useEffect(() => {
    if (selectedID) loadAccountData(selectedID)
  }, [selectedID])

  useEffect(() => {
    if (mainTab === 'hot') {
      loadHot(hotSource)
    }
  }, [mainTab, hotSource])

  useEffect(() => {
    const offLog = onEvent<{ accountID: string; line: string }>('analytics:log', (evt) => {
      if (evt?.line) setSyncLog(evt.line)
    })
    const offUpd = onEvent<AccountAnalyticsDTO>('analytics:updated', (dto) => {
      if (!dto?.account?.id) return
      if (dto.snapshot) {
        setSnapshots((prev) => ({ ...prev, [dto.account.id]: dto.snapshot! }))
      }
      setAccounts((prev) => prev.map((a) => (a.id === dto.account.id ? dto.account : a)))
      if (dto.account.id === selectedID) setData(dto)
    })
    const offAcc = onEvent<AccountRecord>('account:updated', (acc) => {
      if (!acc?.id) return
      setAccounts((prev) => prev.map((a) => (a.id === acc.id ? acc : a)))
    })
    return () => {
      offLog()
      offUpd()
      offAcc()
    }
  }, [selectedID])

  const selectedAccount = accounts.find((a) => a.id === selectedID) || null
  const isSupported = selectedAccount ? SUPPORTED_PLATFORMS.has(selectedAccount.platform) : false
  const snap = data?.snapshot || (selectedID ? snapshots[selectedID] : null) || null

  async function handleSync() {
    if (!selectedAccount || !isSupported || syncingID) return
    setSyncingID(selectedAccount.id)
    setErrorMsg('')
    setSyncLog(`正在启动无头浏览器同步${platformLabel(platforms, selectedAccount.platform)}数据…`)
    try {
      const dto = await app()?.SyncAccountAnalytics(selectedAccount.id)
      if (dto) {
        setData(dto)
        if (dto.snapshot) {
          setSnapshots((prev) => ({ ...prev, [selectedAccount.id]: dto.snapshot! }))
        }
        setSyncLog(
          dto.warnings?.length
            ? dto.warnings[0]
            : `同步成功，已缓存 ${dto.works.length} 条作品数据`,
        )
      }
    } catch (e) {
      setErrorMsg(String(e))
      setSyncLog('')
    } finally {
      setSyncingID(null)
    }
  }

  async function handleRunAI(reportType: 'account' | 'works') {
    if (!selectedAccount || analyzingType) return
    setAnalyzingType(reportType)
    setErrorMsg('')
    try {
      const rep = await app()?.RunAccountAIAnalysis(selectedAccount.id, reportType)
      if (rep) {
        setReports((prev) => ({ ...prev, [reportType]: rep }))
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setAnalyzingType(null)
    }
  }

  const works = data?.works || []
  const maxPlay = useMemo(() => Math.max(1, ...works.map((w) => w.playCount || 0)), [works])
  const retentionWorksCount = useMemo(
    () => works.filter((w) => w.finishRate > 0 || w.bounceRate2s > 0 || w.avgPlaySec > 0 || w.finishRate5s > 0).length,
    [works],
  )
  const filteredWorks = useMemo(() => {
    const q = search.trim().toLowerCase()
    const list = q ? works.filter((w) => w.title.toLowerCase().includes(q)) : [...works]
    list.sort((a, b) => {
      if (sortKey === 'publishedAt') return (b.publishedAt || '').localeCompare(a.publishedAt || '')
      return (Number(b[sortKey]) || 0) - (Number(a[sortKey]) || 0)
    })
    return list
  }, [works, search, sortKey])

  const accountDiag = useMemo(
    () => safeParseJSON<AccountDiagnosisReport>(reports.account?.contentJSON),
    [reports.account?.contentJSON],
  )
  const worksReview = useMemo(
    () => safeParseJSON<WorksReviewReport>(reports.works?.contentJSON),
    [reports.works?.contentJSON],
  )

  const boardGroups = useMemo(() => {
    const counts = new Map<string, number>()
    for (const it of hotItems) {
      const b = it.boardName || (it.source === 'douyin_hot' ? '抖音热搜总榜' : '综合热榜')
      counts.set(b, (counts.get(b) || 0) + 1)
    }
    return [{ name: '全部', count: hotItems.length }, ...Array.from(counts.entries()).map(([name, count]) => ({ name, count }))]
  }, [hotItems])

  const visibleHotItems = useMemo(() => {
    if (selectedBoard === '全部') return hotItems
    return hotItems.filter((it) => (it.boardName || (it.source === 'douyin_hot' ? '抖音热搜总榜' : '综合热榜')) === selectedBoard)
  }, [hotItems, selectedBoard])

  const kpis = [
    { label: '近期播放', value: formatNum(snap?.recentPlayCount || 0), raw: snap?.recentPlayCount || 0, icon: Eye, color: '#3B82F6' },
    { label: '净增粉丝', value: `${(snap?.recentFansDelta || 0) > 0 ? '+' : ''}${formatNum(snap?.recentFansDelta || 0)}`, raw: snap?.recentFansDelta || 0, icon: UserPlus, color: '#10B981' },
    { label: '主页访问', value: formatNum(snap?.profileVisits || 0), raw: snap?.profileVisits || 0, icon: Users, color: '#8B5CF6' },
    { label: '近期点赞', value: formatNum(snap?.recentLikeCount || 0), raw: snap?.recentLikeCount || 0, icon: Heart, color: '#EC4899' },
    { label: '近期评论', value: formatNum(snap?.recentCommentCount || 0), raw: snap?.recentCommentCount || 0, icon: MessageCircle, color: '#F59E0B' },
    { label: '近期分享', value: formatNum(snap?.recentShareCount || 0), raw: snap?.recentShareCount || 0, icon: Share2, color: '#06B6D4' },
  ]

  return (
    <div className="h-full overflow-y-auto px-7 py-7">
      <div className="mx-auto flex w-full max-w-[1440px] flex-col gap-5">
        {/* Header */}
        <div className="flex flex-wrap items-center justify-between gap-4 border-b border-[var(--border-hairline)] pb-5">
          <div>
            <h1 className="text-[22px] font-semibold tracking-tight text-[var(--ink-primary)]">数据分析</h1>
            <p className="mt-1 text-[13px] text-[var(--ink-secondary)]">
              已适配抖音、小红书、视频号 · 多账号独立缓存 · AI 账号诊断、留存复盘与热榜追踪
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2.5">
            <div className="inline-flex rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-input)] p-1 text-[12.5px]">
              <button
                type="button"
                onClick={() => setMainTab('account')}
                className={`flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 font-medium transition-colors ${
                  mainTab === 'account'
                    ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]'
                    : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                }`}
              >
                <BarChart3 className="h-3.5 w-3.5" />
                账号分析
              </button>
              <button
                type="button"
                onClick={() => setMainTab('hot')}
                className={`flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 font-medium transition-colors ${
                  mainTab === 'hot'
                    ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]'
                    : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                }`}
              >
                <Flame className="h-3.5 w-3.5" />
                热榜追踪
              </button>
            </div>
            {mainTab === 'account' && selectedAccount && isSupported && (
              <button
                type="button"
                onClick={handleSync}
                disabled={syncingID !== null}
                className="flex items-center gap-1.5 rounded-lg bg-[var(--accent)] px-4 py-2 text-[12.5px] font-medium text-white transition-colors hover:bg-[var(--accent-hover)] disabled:opacity-50"
              >
                {syncingID === selectedAccount.id ? (
                  <Loader2 className="h-3.5 w-3.5 animate-spin" />
                ) : (
                  <RefreshCw className="h-3.5 w-3.5" />
                )}
                {syncingID === selectedAccount.id ? '同步中…' : '同步当前账号数据'}
              </button>
            )}
          </div>
        </div>

        {/* Status banners */}
        {errorMsg && (
          <div className="flex items-center gap-2 rounded-xl border border-red-500/25 bg-red-500/10 px-4 py-2.5 text-[12.5px] text-red-600 dark:text-red-400">
            <AlertCircle className="h-4 w-4 shrink-0" />
            <span className="flex-1 break-all">{errorMsg}</span>
            <button type="button" onClick={() => setErrorMsg('')} className="text-[11px] opacity-80 hover:opacity-100">
              关闭
            </button>
          </div>
        )}
        {syncLog && (
          <div className="flex items-center justify-between gap-3 rounded-xl border border-[var(--accent)]/25 bg-[var(--accent-soft)] px-4 py-2.5 text-[12.5px] text-[var(--accent)]">
            <div className="flex items-center gap-2">
              {syncingID || hotLoading ? (
                <Loader2 className="h-3.5 w-3.5 shrink-0 animate-spin" />
              ) : (
                <BarChart3 className="h-3.5 w-3.5 shrink-0" />
              )}
              <span>{syncLog}</span>
            </div>
            {!syncingID && !hotLoading && (
              <button type="button" onClick={() => setSyncLog('')} className="text-[11px] opacity-80 hover:opacity-100">
                关闭
              </button>
            )}
          </div>
        )}

        {mainTab === 'hot' ? (
          /* ================= HOT TRENDS TAB ================= */
          <div className="flex flex-col gap-4">
            <div className="apple-card flex flex-col gap-3 p-4">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex flex-wrap items-center gap-2.5">
                  <div className="inline-flex rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-input)] p-1 text-[12px]">
                    <button
                      type="button"
                      onClick={() => {
                        setHotSource('douyin_hot')
                        setSelectedBoard('全部')
                      }}
                      className={`flex items-center gap-1.5 rounded-lg px-3 py-1.5 font-medium transition-colors ${
                        hotSource === 'douyin_hot'
                          ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]'
                          : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                      }`}
                    >
                      <TrendingUp className="h-3.5 w-3.5" />
                      抖音热榜（实时飙升）
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        setHotSource('douyin_treasure')
                        setSelectedBoard('全部')
                      }}
                      className={`flex items-center gap-1.5 rounded-lg px-3 py-1.5 font-medium transition-colors ${
                        hotSource === 'douyin_treasure'
                          ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]'
                          : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                      }`}
                    >
                      <Flame className="h-3.5 w-3.5" />
                      抖音热点宝（热榜广场）
                    </button>
                  </div>
                  <span className="text-[11.5px] text-[var(--ink-tertiary)]">
                    {hotSource === 'douyin_hot'
                      ? '免登录直连热搜总榜，秒级更新'
                      : '对接 douhot.douyin.com 热榜广场：按关键词检索，保留时间与榜单聚合'}
                  </span>
                </div>

                <div className="flex items-center gap-2">
                  {hotSource === 'douyin_treasure' && (
                    <>
                      <span
                        className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-[11.5px] font-medium ${
                          douhotStatus.loggedIn
                            ? 'border-emerald-500/30 bg-emerald-500/12 text-emerald-600 dark:text-emerald-400'
                            : 'border-amber-500/30 bg-amber-500/10 text-amber-600 dark:text-amber-400'
                        }`}
                      >
                        <span
                          className={`h-1.5 w-1.5 rounded-full ${
                            douhotStatus.loggedIn ? 'bg-emerald-500' : 'bg-amber-500'
                          }`}
                        />
                        {douhotStatus.loggedIn
                          ? `已登录${douhotStatus.nickname ? ` · ${douhotStatus.nickname}` : ''}`
                          : '未登录热点宝'}
                      </span>
                      <button
                        type="button"
                        disabled={douhotLoggingIn}
                        onClick={handleLoginDouhot}
                        className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                      >
                        {douhotLoggingIn ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Users className="h-3.5 w-3.5" />}
                        {douhotStatus.loggedIn ? '重新授权' : '登录热点宝'}
                      </button>
                    </>
                  )}
                  <button
                    type="button"
                    disabled={hotLoading}
                    onClick={() => refreshHot(hotSource)}
                    className="flex items-center gap-1.5 rounded-lg bg-[var(--accent)] px-3.5 py-1.5 text-[12px] font-medium text-white transition-colors hover:bg-[var(--accent-hover)] disabled:opacity-50"
                  >
                    {hotLoading ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <RefreshCw className="h-3.5 w-3.5" />}
                    {hotSource === 'douyin_hot' ? '刷新榜单' : '获取当前广场'}
                  </button>
                </div>
              </div>

              {hotSource === 'douyin_treasure' && (
                <div className="flex flex-wrap items-center gap-2 border-t border-[var(--border-hairline)] pt-3">
                  <div className="relative min-w-[260px] flex-1">
                    <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[var(--ink-tertiary)]" />
                    <input
                      value={douhotKeyword}
                      onChange={(e) => setDouhotKeyword(e.target.value)}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') refreshHot('douyin_treasure', douhotKeyword)
                      }}
                      placeholder="输入关键词去抖音热点宝广场搜索（如：AI视频 / 极简桌面 / 冬至美食）…"
                      className="apple-input w-full py-2 pl-9 pr-3 text-[12.5px]"
                    />
                  </div>
                  <button
                    type="button"
                    disabled={hotLoading}
                    onClick={() => refreshHot('douyin_treasure', douhotKeyword)}
                    className="apple-btn-primary flex items-center gap-1.5 px-4 py-2 text-[12.5px]"
                  >
                    {hotLoading ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Search className="h-3.5 w-3.5" />}
                    搜索热点宝
                  </button>
                </div>
              )}

              {hotSource === 'douyin_treasure' && boardGroups.length > 1 && (
                <div className="flex flex-wrap items-center gap-1.5">
                  <span className="mr-1 text-[11.5px] text-[var(--ink-tertiary)]">榜单聚合：</span>
                  {boardGroups.map((bg) => (
                    <button
                      key={bg.name}
                      type="button"
                      onClick={() => setSelectedBoard(bg.name)}
                      className={`rounded-full border px-2.5 py-0.5 text-[11.5px] font-medium transition-colors ${
                        selectedBoard === bg.name
                          ? 'border-[var(--accent)] bg-[var(--accent-soft)] text-[var(--accent)]'
                          : 'border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                      }`}
                    >
                      {bg.name} ({bg.count})
                    </button>
                  ))}
                </div>
              )}
            </div>

            {visibleHotItems.length === 0 ? (
              <div className="apple-card flex flex-col items-center justify-center gap-3 py-16 text-center">
                <Flame className="h-8 w-8 text-[var(--ink-tertiary)]" strokeWidth={1.5} />
                <div className="text-[14px] font-medium text-[var(--ink-primary)]">
                  {hotSource === 'douyin_hot'
                    ? '尚未采集抖音热榜'
                    : '输入关键词搜索抖音热点宝热榜广场'}
                </div>
                {hotSource === 'douyin_treasure' ? (
                  <p className="max-w-md text-[12.5px] text-[var(--ink-secondary)]">
                    首次使用请先点击「登录热点宝」完成一次授权，再输入关键词即可精准获取并按时间与榜单聚合展示。
                  </p>
                ) : (
                  <button
                    type="button"
                    disabled={hotLoading}
                    onClick={() => refreshHot(hotSource)}
                    className="apple-btn-primary px-4 py-2 text-[12.5px]"
                  >
                    立即采集
                  </button>
                )}
              </div>
            ) : hotSource === 'douyin_hot' ? (
              <div className="apple-card overflow-hidden">
                <div className="divide-y divide-[var(--border-hairline)]">
                  {visibleHotItems.map((it) => {
                    const topCls =
                      it.rankIdx === 1
                        ? 'bg-red-500 text-white'
                        : it.rankIdx === 2
                          ? 'bg-amber-500 text-white'
                          : it.rankIdx === 3
                            ? 'bg-orange-500/85 text-white'
                            : 'bg-[var(--bg-input)] text-[var(--ink-secondary)]'
                    return (
                      <div
                        key={it.rankIdx}
                        className="flex items-center justify-between gap-4 px-5 py-3 transition-colors hover:bg-[var(--bg-hover)]"
                      >
                        <div className="flex min-w-0 flex-1 items-center gap-3.5">
                          <span className={`flex h-6 w-6 shrink-0 items-center justify-center rounded-md tabular-nums text-[11.5px] font-semibold ${topCls}`}>
                            {it.rankIdx}
                          </span>
                          <span className="truncate text-[13.5px] font-medium text-[var(--ink-primary)]">
                            {it.title}
                          </span>
                          {it.label && (
                            <span className={`shrink-0 rounded px-1.5 py-0.5 text-[10px] font-semibold ${hotLabelStyle(it.label)}`}>
                              {it.label}
                            </span>
                          )}
                        </div>
                        <div className="flex shrink-0 items-center gap-3">
                          {it.timeText && (
                            <span className="tabular-nums text-[11px] text-[var(--ink-tertiary)]">{it.timeText}</span>
                          )}
                          <span className="tabular-nums text-[12px] text-[var(--ink-tertiary)]">
                            {formatNum(it.hotValue)} 热度
                          </span>
                          <button
                            type="button"
                            onClick={() => onUseTopic(it.title)}
                            className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11.5px]"
                          >
                            <Wand2 className="h-3 w-3" />
                            采用去创作
                          </button>
                        </div>
                      </div>
                    )
                  })}
                </div>
              </div>
            ) : (
              <div className="apple-card overflow-hidden">
                <div className="divide-y divide-[var(--border-hairline)]">
                  {visibleHotItems.map((it) => (
                    <div
                      key={`${it.rankIdx}-${it.boardName}-${it.title}`}
                      className="flex flex-wrap items-center justify-between gap-4 px-5 py-3.5 transition-colors hover:bg-[var(--bg-hover)]"
                    >
                      <div className="flex min-w-0 flex-1 items-center gap-3.5">
                        <span className="flex h-6 w-6 shrink-0 items-center justify-center rounded-md bg-[var(--bg-input)] tabular-nums text-[11.5px] font-semibold text-[var(--ink-secondary)]">
                          {it.rankIdx}
                        </span>
                        {it.coverURL && (
                          <img
                            src={it.coverURL}
                            alt=""
                            referrerPolicy="no-referrer"
                            className="h-11 w-9 shrink-0 rounded-md border border-[var(--border-hairline)] object-cover"
                          />
                        )}
                        <div className="min-w-0 flex-1">
                          <div className="flex flex-wrap items-center gap-2">
                            <span className="truncate text-[13.5px] font-medium text-[var(--ink-primary)]">
                              {it.title}
                            </span>
                            {it.boardName && (
                              <span className="shrink-0 rounded-md border border-[var(--accent)]/25 bg-[var(--accent-soft)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--accent)]">
                                {it.boardName}
                              </span>
                            )}
                            {it.label && (
                              <span className={`shrink-0 rounded px-1.5 py-0.5 text-[10px] font-semibold ${hotLabelStyle(it.label)}`}>
                                {it.label}
                              </span>
                            )}
                          </div>
                          <div className="mt-1 flex flex-wrap items-center gap-2 tabular-nums text-[11px] text-[var(--ink-tertiary)]">
                            {it.timeText && <span>时间：{it.timeText}</span>}
                            {it.authorName && <span>· @{it.authorName}</span>}
                          </div>
                        </div>
                      </div>
                      <div className="flex shrink-0 flex-wrap items-center gap-2">
                        {(it.hotValue > 0 || it.likeCount > 0) && (
                          <span className="tabular-nums text-[12px] text-[var(--ink-secondary)]">
                            {formatNum(it.hotValue || it.likeCount)} 热度
                          </span>
                        )}
                        {it.targetURL && (() => {
                          const cardKey = `${it.rankIdx}-${it.boardName}-${it.title}`
                          const savedPath = downloadedFiles[cardKey]
                          const isDownloading = downloadingKey === cardKey
                          if (savedPath) {
                            return (
                              <>
                                <button
                                  type="button"
                                  onClick={() => app()?.OpenPathInExplorer(savedPath)}
                                  className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11.5px] text-[var(--status-green)]"
                                  title={savedPath}
                                >
                                  <FolderOpen className="h-3 w-3" />
                                  打开目录
                                </button>
                                {onSendVideoToASR && (
                                  <button
                                    type="button"
                                    onClick={() => onSendVideoToASR(savedPath)}
                                    className="apple-btn-primary flex items-center gap-1 px-2.5 py-1 text-[11.5px]"
                                  >
                                    <AudioLines className="h-3 w-3" />
                                    语音识别
                                  </button>
                                )}
                              </>
                            )
                          }
                          return (
                            <button
                              type="button"
                              disabled={isDownloading}
                              onClick={() => handleDownloadHotVideo(it)}
                              className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11.5px]"
                            >
                              {isDownloading ? (
                                <Loader2 className="h-3 w-3 animate-spin" />
                              ) : (
                                <Download className="h-3 w-3" />
                              )}
                              {isDownloading ? '下载中…' : '下载视频'}
                            </button>
                          )
                        })()}
                        <button
                          type="button"
                          onClick={() => onUseTopic(it.title.slice(0, 48))}
                          className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11.5px]"
                        >
                          <Wand2 className="h-3 w-3" />
                          采用去创作
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>
        ) : accounts.length === 0 ? (
          <div className="apple-card flex flex-col items-center justify-center gap-3 py-20 text-center">
            <div className="flex h-14 w-14 items-center justify-center rounded-2xl bg-[var(--bg-input)] text-[var(--ink-tertiary)]">
              <BarChart3 className="h-7 w-7" strokeWidth={1.5} />
            </div>
            <div className="text-[14.5px] font-medium text-[var(--ink-primary)]">暂无已绑定账号</div>
            <p className="text-[12.5px] text-[var(--ink-secondary)]">请先前往发布中心添加抖音、小红书或视频号并扫码登录</p>
            <button type="button" onClick={onGoPublish} className="apple-btn-primary mt-1 px-4 py-2 text-[12.5px]">
              前往发布中心
            </button>
          </div>
        ) : (
          /* ================= ACCOUNT ANALYTICS TAB ================= */
          <>
            {/* Account Switcher */}
            <section className="apple-card p-4">
              <div className="mb-3 flex items-center justify-between">
                <span className="text-[12.5px] font-semibold text-[var(--ink-secondary)]">
                  切换账号（{accounts.length}）
                </span>
                <span className="text-[11.5px] text-[var(--ink-tertiary)]">
                  点击秒切本地快照 · 已适配抖音 / 小红书 / 视频号
                </span>
              </div>
              <div className="flex flex-wrap gap-2.5">
                {accounts.map((acc) => {
                  const active = acc.id === selectedID
                  const cached = snapshots[acc.id]
                  const supported = SUPPORTED_PLATFORMS.has(acc.platform)
                  const dotColor =
                    acc.status === 'online'
                      ? 'bg-[var(--status-green)]'
                      : acc.status === 'pending'
                        ? 'bg-[var(--status-amber)]'
                        : 'bg-[var(--status-red)]'
                  return (
                    <button
                      key={acc.id}
                      type="button"
                      onClick={() => {
                        setSelectedID(acc.id)
                        setSyncLog('')
                        setErrorMsg('')
                      }}
                      className={`flex items-center gap-2.5 rounded-xl border px-3 py-2 text-left transition-colors ${
                        active
                          ? 'border-[var(--accent)] bg-[var(--accent-soft)]'
                          : 'border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] hover:border-[var(--border-strong)]'
                      }`}
                    >
                      <AvatarBadge src={cached?.avatarURL} name={cached?.nickname || acc.name} size="sm" />
                      <div className="min-w-0">
                        <div className="flex items-center gap-1.5 text-[12.5px] font-semibold text-[var(--ink-primary)]">
                          <span className={`h-1.5 w-1.5 shrink-0 rounded-full ${dotColor}`} />
                          <span className="max-w-[140px] truncate">{cached?.nickname || acc.name}</span>
                        </div>
                        <div className="mt-0.5 flex items-center gap-1.5 text-[10.5px] text-[var(--ink-tertiary)]">
                          <span>{platformLabel(platforms, acc.platform)}</span>
                          <span>/</span>
                          <span className={supported ? 'text-[var(--accent)]' : ''}>
                            {supported ? '已适配' : '待适配'}
                          </span>
                        </div>
                      </div>
                    </button>
                  )
                })}
              </div>
            </section>

            {selectedAccount && !isSupported ? (
              <div className="apple-card flex flex-col items-center justify-center gap-2.5 py-16 text-center">
                <Video className="h-7 w-7 text-[var(--ink-tertiary)]" strokeWidth={1.6} />
                <div className="text-[14px] font-medium text-[var(--ink-primary)]">
                  「{platformLabel(platforms, selectedAccount.platform)}」暂未适配数据分析
                </div>
                <p className="max-w-md text-[12.5px] text-[var(--ink-secondary)]">
                  目前已适配抖音、小红书与微信视频号；其他平台可先在发布中心管理登录态与发布任务。
                </p>
              </div>
            ) : loading ? (
              <div className="apple-card flex items-center justify-center gap-2 py-16 text-[13px] text-[var(--ink-secondary)]">
                <Loader2 className="h-4 w-4 animate-spin" />
                加载本地缓存快照…
              </div>
            ) : !snap ? (
              <div className="apple-card flex flex-col items-center justify-center gap-3 py-16 text-center">
                <BarChart3 className="h-8 w-8 text-[var(--ink-tertiary)]" strokeWidth={1.5} />
                <div className="text-[14.5px] font-medium text-[var(--ink-primary)]">
                  该账号尚未同步过数据
                </div>
                <p className="max-w-md text-[12.5px] text-[var(--ink-secondary)]">
                  将使用本账号独立的 Chrome Profile 以无头模式访问创作者中心，仅采集本人账号信息与作品指标。
                </p>
                <button
                  type="button"
                  onClick={handleSync}
                  disabled={syncingID !== null}
                  className="mt-1 flex items-center gap-1.5 rounded-lg bg-[var(--accent)] px-4 py-2 text-[12.5px] font-medium text-white transition-colors hover:bg-[var(--accent-hover)] disabled:opacity-50"
                >
                  {syncingID ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <RefreshCw className="h-3.5 w-3.5" />}
                  立即同步数据
                </button>
              </div>
            ) : (
              <>
                {/* Account Profile Summary */}
                <section className="apple-card flex flex-wrap items-center justify-between gap-5 p-5">
                  <div className="flex min-w-0 items-center gap-4">
                    <AvatarBadge src={snap.avatarURL} name={snap.nickname || selectedAccount?.name || ''} />
                    <div className="min-w-0">
                      <div className="flex flex-wrap items-center gap-2">
                        <h2 className="text-[17px] font-semibold tracking-tight text-[var(--ink-primary)]">
                          {snap.nickname || selectedAccount?.name}
                        </h2>
                        {snap.uniqueID && (
                          <span className="rounded-md border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-2 py-0.5 font-mono text-[11px] text-[var(--ink-secondary)]">
                            ID：{snap.uniqueID}
                          </span>
                        )}
                      </div>
                      <p className="mt-1 max-w-2xl truncate text-[12.5px] text-[var(--ink-secondary)]">
                        {snap.signature || '暂无简介'}
                      </p>
                      <div className="mt-1 tabular-nums text-[11px] text-[var(--ink-tertiary)]">
                        上次同步：{snap.fetchedAt.slice(0, 19).replace('T', ' ')}
                      </div>
                    </div>
                  </div>
                  <div className="flex flex-wrap items-center gap-6">
                    {[
                      { label: '粉丝', val: snap.followerCount },
                      { label: '关注', val: snap.followingCount },
                      { label: '总获赞', val: snap.totalLiked },
                      { label: '作品数', val: snap.workCount },
                    ].map((it) => (
                      <div key={it.label} className="text-right">
                        <div className="tabular-nums text-[18px] font-semibold text-[var(--ink-primary)]">
                          {formatNum(it.val)}
                        </div>
                        <div className="text-[11px] text-[var(--ink-tertiary)]">{it.label}</div>
                      </div>
                    ))}
                  </div>
                </section>

                {/* KPI Strip */}
                <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
                  {kpis.map((k) => {
                    const Icon = k.icon
                    return (
                      <div key={k.label} className="apple-card p-4">
                        <div className="flex items-center justify-between">
                          <span className="text-[11.5px] text-[var(--ink-secondary)]">{k.label}</span>
                          <Icon className="h-3.5 w-3.5" strokeWidth={1.9} style={{ color: k.color }} />
                        </div>
                        <div
                          title={k.raw.toLocaleString('zh-CN')}
                          className="mt-2 tabular-nums text-[20px] font-semibold tracking-tight text-[var(--ink-primary)]"
                        >
                          {k.value}
                        </div>
                      </div>
                    )
                  })}
                </div>

                {/* Dual AI Professional Analysis Panels */}
                <div className="grid grid-cols-1 gap-4 xl:grid-cols-2">
                  {/* AI 1: Account Diagnosis */}
                  <section className="apple-card flex flex-col gap-3.5 p-5">
                    <div className="flex items-center justify-between gap-3">
                      <div className="flex items-center gap-2.5">
                        <div className="flex h-8 w-8 items-center justify-center rounded-xl border border-blue-500/25 bg-blue-500/10 text-[#3B82F6]">
                          <Brain className="h-4 w-4" strokeWidth={1.85} />
                        </div>
                        <div>
                          <h3 className="text-[14px] font-semibold text-[var(--ink-primary)]">AI 账号诊断报告</h3>
                          <p className="text-[11px] text-[var(--ink-tertiary)]">
                            {reports.account?.modelName
                              ? `${reports.account.modelName} · ${reports.account.createdAt.slice(0, 16).replace('T', ' ')}`
                              : '基于定位、粉丝结构、互动与作品池输出 7 天增长方案'}
                          </p>
                        </div>
                      </div>
                      <button
                        type="button"
                        disabled={analyzingType !== null}
                        onClick={() => handleRunAI('account')}
                        className="apple-btn-secondary flex shrink-0 items-center gap-1.5 px-3 py-1.5 text-[12px]"
                      >
                        {analyzingType === 'account' ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Sparkles className="h-3.5 w-3.5" />}
                        {accountDiag ? '重新诊断' : '生成诊断'}
                      </button>
                    </div>

                    {!accountDiag ? (
                      <div className="rounded-xl border border-dashed border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-4 py-8 text-center text-[12.5px] text-[var(--ink-tertiary)]">
                        点击右上角「生成诊断」，AI 将结合当前账号资料与作品指标给出评分、短板与 3 个可直接开拍的选题
                      </div>
                    ) : (
                      <div className="flex flex-col gap-3 text-[12.5px]">
                        <div className="flex items-center gap-4 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3.5">
                          <div className="flex h-14 w-14 shrink-0 flex-col items-center justify-center rounded-xl border border-[var(--accent)]/30 bg-[var(--accent-soft)]">
                            <span className="tabular-nums text-[20px] font-bold leading-none text-[var(--accent)]">
                              {accountDiag.score}
                            </span>
                            <span className="mt-0.5 text-[9.5px] text-[var(--accent)]">健康分</span>
                          </div>
                          <div className="min-w-0 flex-1">
                            <span className="inline-block rounded-md bg-[var(--bg-card)] px-2 py-0.5 text-[11px] font-medium text-[var(--ink-primary)]">
                              {accountDiag.stage}
                            </span>
                            <p className="mt-1.5 leading-relaxed text-[var(--ink-secondary)]">{accountDiag.positioning}</p>
                          </div>
                        </div>

                        <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
                          <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3">
                            <div className="mb-1.5 text-[11.5px] font-semibold text-emerald-600 dark:text-emerald-400">核心优势</div>
                            <ul className="space-y-1 text-[12px] text-[var(--ink-secondary)]">
                              {(accountDiag.strengths || []).map((s, i) => (
                                <li key={i}>• {s}</li>
                              ))}
                            </ul>
                          </div>
                          <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3">
                            <div className="mb-1.5 text-[11.5px] font-semibold text-amber-600 dark:text-amber-400">待补短板</div>
                            <ul className="space-y-1 text-[12px] text-[var(--ink-secondary)]">
                              {(accountDiag.weaknesses || []).map((s, i) => (
                                <li key={i}>• {s}</li>
                              ))}
                            </ul>
                          </div>
                        </div>

                        <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3">
                          <div className="mb-1.5 text-[11.5px] font-semibold text-[var(--ink-primary)]">7 天执行清单</div>
                          <ol className="space-y-1 text-[12px] text-[var(--ink-secondary)]">
                            {(accountDiag.action_plan_7d || []).map((s, i) => (
                              <li key={i}>
                                <span className="mr-1.5 font-semibold text-[var(--accent)]">{i + 1}.</span>
                                {s}
                              </li>
                            ))}
                          </ol>
                          {accountDiag.posting_rhythm && (
                            <div className="mt-2 border-t border-[var(--border-hairline)] pt-2 text-[11.5px] text-[var(--ink-tertiary)]">
                              节奏建议：{accountDiag.posting_rhythm}
                            </div>
                          )}
                        </div>

                        {accountDiag.topic_ideas?.length > 0 && (
                          <div className="flex flex-col gap-2">
                            <div className="text-[11.5px] font-semibold text-[var(--ink-primary)]">推荐选题（一键填入创作台）</div>
                            {accountDiag.topic_ideas.map((idea, i) => (
                              <div
                                key={i}
                                className="flex items-start justify-between gap-3 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3"
                              >
                                <div className="min-w-0 flex-1">
                                  <div className="font-medium text-[var(--ink-primary)]">{idea.title}</div>
                                  <div className="mt-1 text-[11.5px] text-[var(--accent)]">钩子：{idea.hook}</div>
                                  <div className="mt-0.5 text-[11px] text-[var(--ink-tertiary)]">{idea.angle}</div>
                                </div>
                                <button
                                  type="button"
                                  onClick={() => onUseTopic(idea.title)}
                                  className="apple-btn-secondary shrink-0 px-2.5 py-1 text-[11.5px]"
                                >
                                  去创作
                                </button>
                              </div>
                            ))}
                          </div>
                        )}
                      </div>
                    )}
                  </section>

                  {/* AI 2: Retention Works Review */}
                  <section className="apple-card flex flex-col gap-3.5 p-5">
                    <div className="flex items-center justify-between gap-3">
                      <div className="flex items-center gap-2.5">
                        <div className="flex h-8 w-8 items-center justify-center rounded-xl border border-violet-500/25 bg-violet-500/10 text-[#8B5CF6]">
                          <TrendingUp className="h-4 w-4" strokeWidth={1.85} />
                        </div>
                        <div>
                          <h3 className="text-[14px] font-semibold text-[var(--ink-primary)]">AI 近期作品留存复盘</h3>
                          <p className="text-[11px] text-[var(--ink-tertiary)]">
                            {reports.works?.modelName
                              ? `${reports.works.modelName} · ${reports.works.createdAt.slice(0, 16).replace('T', ' ')}`
                              : `优先分析含完播率/2秒跳出率/均播的作品（当前 ${retentionWorksCount} 条）`}
                          </p>
                        </div>
                      </div>
                      <button
                        type="button"
                        disabled={analyzingType !== null}
                        onClick={() => handleRunAI('works')}
                        className="apple-btn-secondary flex shrink-0 items-center gap-1.5 px-3 py-1.5 text-[12px]"
                      >
                        {analyzingType === 'works' ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Sparkles className="h-3.5 w-3.5" />}
                        {worksReview ? '重新复盘' : '生成复盘'}
                      </button>
                    </div>

                    {!worksReview ? (
                      <div className="rounded-xl border border-dashed border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-4 py-8 text-center text-[12.5px] text-[var(--ink-tertiary)]">
                        点击右上角「生成复盘」，AI 将拆解 2 秒跳出率、5 秒完播、均播时长并直接给出前 3 秒改写钩子
                      </div>
                    ) : (
                      <div className="flex flex-col gap-3 text-[12.5px]">
                        <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3.5 leading-relaxed text-[var(--ink-secondary)]">
                          {worksReview.overall_summary}
                        </div>
                        <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
                          <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3">
                            <div className="mb-1 text-[11.5px] font-semibold text-pink-600 dark:text-pink-400">2 秒钩子诊断</div>
                            <p className="text-[12px] leading-relaxed text-[var(--ink-secondary)]">{worksReview.hook_diagnosis}</p>
                          </div>
                          <div className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3">
                            <div className="mb-1 text-[11.5px] font-semibold text-[var(--accent)]">完播与节奏诊断</div>
                            <p className="text-[12px] leading-relaxed text-[var(--ink-secondary)]">{worksReview.retention_diagnosis}</p>
                          </div>
                        </div>

                        {worksReview.work_items?.length > 0 && (
                          <div className="flex max-h-[280px] flex-col gap-2 overflow-y-auto pr-1">
                            {worksReview.work_items.map((wi, i) => (
                              <div key={i} className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3">
                                <div className="flex items-center justify-between gap-2">
                                  <span className="truncate font-medium text-[var(--ink-primary)]">{wi.title}</span>
                                  <span className="shrink-0 rounded bg-[var(--bg-card)] px-2 py-0.5 text-[10.5px] font-medium text-[var(--accent)]">
                                    {wi.verdict}
                                  </span>
                                </div>
                                {wi.issue && (
                                  <div className="mt-1.5 text-[11.5px] text-[var(--ink-secondary)]">
                                    问题：{wi.issue}
                                  </div>
                                )}
                                {wi.rewrite_hook && (
                                  <div className="mt-1 text-[11.5px] text-emerald-600 dark:text-emerald-400">
                                    改写钩子：{wi.rewrite_hook}
                                  </div>
                                )}
                                {wi.next_step && (
                                  <div className="mt-0.5 text-[11px] text-[var(--ink-tertiary)]">
                                    动作：{wi.next_step}
                                  </div>
                                )}
                              </div>
                            ))}
                          </div>
                        )}

                        {worksReview.reusable_template && (
                          <div className="rounded-xl border border-[var(--accent)]/25 bg-[var(--accent-soft)] p-3 text-[12px] leading-relaxed text-[var(--ink-primary)]">
                            <span className="font-semibold text-[var(--accent)]">可复用脚本模板：</span>
                            {worksReview.reusable_template}
                          </div>
                        )}
                      </div>
                    )}
                  </section>
                </div>

                {/* Post-publish Ops Diagnostics (TOP3 Pin / Low-play Cleanup / High-bounce Remake) */}
                {opsRec && (opsRec.top3Pin.length > 0 || opsRec.lowPerform.length > 0 || opsRec.remakeHook.length > 0) && (
                  <section className="apple-card grid grid-cols-1 gap-4 p-4 md:grid-cols-3">
                    <div className="space-y-1.5">
                      <div className="text-[12.5px] font-semibold text-emerald-600 dark:text-emerald-400">
                        TOP3 置顶与换三联封面建议
                      </div>
                      {opsRec.top3Pin.map((w, i) => (
                        <div key={w.workID} className="flex items-center justify-between gap-2 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-[11.5px]">
                          <span className="truncate">{i + 1}. {w.title || w.workID}</span>
                          <span className="shrink-0 tabular-nums text-[var(--ink-secondary)]">{formatNum(w.playCount)} 播</span>
                        </div>
                      ))}
                    </div>
                    <div className="space-y-1.5">
                      <div className="text-[12.5px] font-semibold text-amber-600 dark:text-amber-400">
                        低播待优化/清理候选（中位 {formatNum(opsRec.medianPlays)}）
                      </div>
                      {opsRec.lowPerform.length === 0 ? (
                        <div className="text-[11.5px] text-[var(--ink-tertiary)]">暂无明显低播作品</div>
                      ) : opsRec.lowPerform.slice(0, 4).map((w) => (
                        <div key={w.workID} className="flex items-center justify-between gap-2 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-[11.5px]">
                          <span className="truncate">{w.title || w.workID}</span>
                          <span className="shrink-0 tabular-nums text-[var(--ink-tertiary)]">{formatNum(w.playCount)} 播</span>
                        </div>
                      ))}
                    </div>
                    <div className="space-y-1.5">
                      <div className="text-[12.5px] font-semibold text-red-500">
                        高跳出/低完播建议重写钩子
                      </div>
                      {opsRec.remakeHook.length === 0 ? (
                        <div className="text-[11.5px] text-[var(--ink-tertiary)]">暂无触发阈值的作品</div>
                      ) : opsRec.remakeHook.slice(0, 4).map((w) => (
                        <div key={w.workID} className="flex items-center justify-between gap-2 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-[11.5px]">
                          <span className="truncate">{w.title || w.workID}</span>
                          <button type="button" onClick={() => onUseTopic(w.title)} className="shrink-0 text-[10.5px] text-[var(--accent)] hover:underline">
                            重制
                          </button>
                        </div>
                      ))}
                    </div>
                  </section>
                )}

                {/* Works Table */}
                <section className="apple-card overflow-hidden">
                  <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[var(--border-hairline)] px-5 py-3.5">
                    <h3 className="text-[13.5px] font-semibold text-[var(--ink-primary)]">
                      作品明细（{filteredWorks.length}）
                    </h3>
                    <div className="flex flex-wrap items-center gap-2">
                      <div className="relative">
                        <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[var(--ink-tertiary)]" />
                        <input
                          value={search}
                          onChange={(e) => setSearch(e.target.value)}
                          placeholder="筛选作品标题…"
                          className="apple-input w-48 py-1.5 pl-8 pr-2.5 text-[12px]"
                        />
                      </div>
                      <div className="inline-flex items-center gap-1 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-input)] p-0.5 text-[11.5px]">
                        <ArrowUpDown className="ml-1.5 h-3 w-3 text-[var(--ink-tertiary)]" />
                        {(
                          [
                            ['publishedAt', '最新'],
                            ['playCount', '播放'],
                            ['likeCount', '点赞'],
                            ['commentCount', '评论'],
                            ['finishRate', '完播率'],
                            ['bounceRate2s', '2s跳出'],
                          ] as [SortKey, string][]
                        ).map(([key, label]) => (
                          <button
                            key={key}
                            type="button"
                            onClick={() => setSortKey(key)}
                            className={`rounded-md px-2 py-1 font-medium transition-colors ${
                              sortKey === key
                                ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]'
                                : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                            }`}
                          >
                            {label}
                          </button>
                        ))}
                      </div>
                    </div>
                  </div>

                  {filteredWorks.length === 0 ? (
                    <div className="py-12 text-center text-[12.5px] text-[var(--ink-tertiary)]">
                      {works.length === 0 ? '暂未捕获到作品列表，请点击右上角重新同步' : '无匹配作品'}
                    </div>
                  ) : (
                    <div className="overflow-x-auto">
                      <table className="w-full min-w-[960px] border-collapse text-left text-[12.5px]">
                        <thead>
                          <tr className="border-b border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] text-[11.5px] text-[var(--ink-secondary)]">
                            <th className="px-5 py-2.5 font-medium">作品</th>
                            <th className="px-3 py-2.5 font-medium">状态</th>
                            <th className="px-3 py-2.5 text-right font-medium">播放</th>
                            <th className="px-3 py-2.5 text-right font-medium">点赞</th>
                            <th className="px-3 py-2.5 text-right font-medium">评论</th>
                            <th className="px-3 py-2.5 text-right font-medium">分享</th>
                            <th className="px-3 py-2.5 text-right font-medium">收藏</th>
                            <th className="px-3 py-2.5 text-right font-medium">完播 / 均播</th>
                            <th className="px-3 py-2.5 text-right font-medium">2秒跳出</th>
                            <th className="px-5 py-2.5 text-right font-medium">粉丝占比</th>
                          </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--border-hairline)]">
                          {filteredWorks.map((w) => {
                            const ratio = Math.max(2, Math.round(((w.playCount || 0) / maxPlay) * 100))
                            const extraTip = [
                              w.finishRate5s > 0 ? `5秒完播 ${w.finishRate5s.toFixed(1)}%` : '',
                              w.avgViewProportion > 0 ? `均播占比 ${w.avgViewProportion.toFixed(1)}%` : '',
                              w.coverShow > 0 ? `封面曝光 ${w.coverShow}` : '',
                              w.homepageVisits > 0 ? `主页访问 ${w.homepageVisits}` : '',
                            ]
                              .filter(Boolean)
                              .join(' · ')
                            return (
                              <tr key={w.workID} className="transition-colors hover:bg-[var(--bg-hover)]">
                                <td className="max-w-[340px] px-5 py-3">
                                  <div className="flex items-center gap-3">
                                    {w.coverURL ? (
                                      <img
                                        src={w.coverURL}
                                        alt=""
                                        referrerPolicy="no-referrer"
                                        className="h-12 w-9 shrink-0 rounded-md border border-[var(--border-hairline)] object-cover"
                                      />
                                    ) : (
                                      <div className="flex h-12 w-9 shrink-0 items-center justify-center rounded-md border border-[var(--border-hairline)] bg-[var(--bg-input)] text-[var(--ink-tertiary)]">
                                        <Video className="h-3.5 w-3.5" />
                                      </div>
                                    )}
                                    <div className="min-w-0 flex-1">
                                      <div className="line-clamp-2 font-medium leading-snug text-[var(--ink-primary)]">
                                        {w.title}
                                      </div>
                                      <div className="mt-1 flex items-center gap-2 tabular-nums text-[11px] text-[var(--ink-tertiary)]">
                                        <span>{w.publishedAt || '未知时间'}</span>
                                        {w.durationSec > 0 && <span>· {formatDuration(w.durationSec)}</span>}
                                      </div>
                                    </div>
                                  </div>
                                </td>
                                <td className="px-3 py-3">
                                  <span
                                    className={`rounded-md px-2 py-0.5 text-[11px] ${
                                      w.statusText === '私密'
                                        ? 'bg-amber-500/12 text-amber-600 dark:text-amber-400'
                                        : 'bg-[var(--bg-input)] text-[var(--ink-secondary)]'
                                    }`}
                                  >
                                    {w.statusText || '已发布'}
                                  </span>
                                </td>
                                <td className="px-3 py-3 text-right">
                                  {w.statusText === '私密' && w.playCount === 0 ? (
                                    <span title="创作者中心对私密作品隐藏播放量" className="text-[12px] text-[var(--ink-tertiary)]">
                                      —
                                    </span>
                                  ) : (
                                    <>
                                      <div className="tabular-nums font-semibold text-[var(--ink-primary)]">
                                        {formatNum(w.playCount)}
                                      </div>
                                      <div className="ml-auto mt-1 h-1 w-16 overflow-hidden rounded-full bg-[var(--bg-input)]">
                                        <div className="h-full rounded-full bg-[var(--accent)]" style={{ width: `${ratio}%` }} />
                                      </div>
                                    </>
                                  )}
                                </td>
                                <td className="px-3 py-3 text-right tabular-nums text-[var(--ink-secondary)]">
                                  {formatNum(w.likeCount)}
                                </td>
                                <td className="px-3 py-3 text-right tabular-nums text-[var(--ink-secondary)]">
                                  {formatNum(w.commentCount)}
                                </td>
                                <td className="px-3 py-3 text-right tabular-nums text-[var(--ink-secondary)]">
                                  {formatNum(w.shareCount)}
                                </td>
                                <td className="px-3 py-3 text-right tabular-nums text-[var(--ink-secondary)]">
                                  {formatNum(w.collectCount)}
                                </td>
                                <td
                                  title={extraTip || undefined}
                                  className="px-3 py-3 text-right tabular-nums text-[var(--ink-secondary)]"
                                >
                                  {w.finishRate > 0 ? `${w.finishRate.toFixed(1)}%` : '—'}
                                  {w.avgPlaySec > 0 ? ` / ${w.avgPlaySec.toFixed(1)}s` : ''}
                                </td>
                                <td className="px-3 py-3 text-right tabular-nums text-[var(--ink-secondary)]">
                                  {w.bounceRate2s > 0 ? `${w.bounceRate2s.toFixed(1)}%` : '—'}
                                </td>
                                <td className="px-5 py-3 text-right tabular-nums text-[var(--ink-secondary)]">
                                  {w.fanViewProportion > 0 ? `${w.fanViewProportion.toFixed(1)}%` : '—'}
                                </td>
                              </tr>
                            )
                          })}
                        </tbody>
                      </table>
                    </div>
                  )}
                </section>
              </>
            )}
          </>
        )}
      </div>
    </div>
  )
}
