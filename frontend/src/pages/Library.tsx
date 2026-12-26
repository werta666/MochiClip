import { useEffect, useState } from 'react'
import { Check, Copy, Film, FolderOpen, Image as ImageIcon, Loader2, Maximize2, Send, ShieldCheck, Trash2, X } from 'lucide-react'
import { app, formatDuration, parseTags } from '../api'
import { AppleSelect } from '../components/AppleSelect'
import { Lightbox } from '../components/Lightbox'
import { FALLBACK_PLATFORMS, platformLabel } from '../lib/platforms'
import type { AccountRecord, PlatformSpec, PostDTO, QCReport, VideoDTO } from '../types'

interface LibraryProps {
  refreshToken: number
  onJobCreated: () => void
}

export function Library({ refreshToken, onJobCreated }: LibraryProps) {
  const [tab, setTab] = useState<'videos' | 'posts'>('videos')
  const [videos, setVideos] = useState<VideoDTO[]>([])
  const [posts, setPosts] = useState<PostDTO[]>([])
  const [accounts, setAccounts] = useState<AccountRecord[]>([])
  const [platforms, setPlatforms] = useState<PlatformSpec[]>(FALLBACK_PLATFORMS)
  const [selected, setSelected] = useState<VideoDTO | null>(null)
  const [selectedPost, setSelectedPost] = useState<PostDTO | null>(null)
  const [copiedKey, setCopiedKey] = useState('')

  const [dyTitle, setDyTitle] = useState('')
  const [dyTags, setDyTags] = useState('')
  const [xhsTitle, setXhsTitle] = useState('')
  const [xhsBody, setXhsBody] = useState('')
  const [xhsTags, setXhsTags] = useState('')

  const [showPublishModal, setShowPublishModal] = useState(false)
  const [publishMode, setPublishMode] = useState<'video' | 'images'>('video')
  const [pubAccountID, setPubAccountID] = useState('')
  const [pubScheduledAt, setPubScheduledAt] = useState('')
  const [notice, setNotice] = useState('')
  const [qcRunning, setQcRunning] = useState(false)
  const [qcReport, setQcReport] = useState<QCReport | null>(null)
  const [lightbox, setLightbox] = useState<{ src: string; kind: 'image' | 'video'; title: string; filePath?: string } | null>(null)

  async function reload() {
    const [vs, ps, accs, plats] = await Promise.all([
      app()?.ListVideos().catch(() => []) ?? [],
      app()?.ListPosts().catch(() => []) ?? [],
      app()?.ListAccounts().catch(() => []) ?? [],
      app()?.ListSupportedPlatforms().catch(() => null) ?? null,
    ])
    setVideos(vs || [])
    setPosts(ps || [])
    setAccounts(accs || [])
    if (plats && plats.length > 0) setPlatforms(plats)
    if (accs && accs.length > 0 && !pubAccountID) {
      setPubAccountID(accs[0].id)
    }
  }

  function firstPostPath(p: PostDTO): string {
    const paths = parseTags(p.imagePathsJSON)
    return paths[0] || ''
  }

  useEffect(() => {
    reload()
  }, [refreshToken])

  function openInspector(v: VideoDTO) {
    setSelected(v)
    setDyTitle(v.douyinTitle)
    setDyTags(parseTags(v.douyinTags).join(', '))
    setXhsTitle(v.xhsTitle)
    setXhsBody(v.xhsBody)
    setXhsTags(parseTags(v.xhsTags).join(', '))
    setQcReport(null)
    setNotice('')
  }

  async function saveCopy() {
    if (!selected) return
    const dyArr = dyTags.split(/[,，]/).map((s) => s.trim()).filter(Boolean)
    const xhsArr = xhsTags.split(/[,，]/).map((s) => s.trim()).filter(Boolean)
    await app()?.UpdateVideoCopy(
      selected.id,
      dyTitle,
      JSON.stringify(dyArr),
      xhsTitle,
      xhsBody,
      JSON.stringify(xhsArr),
    )
    setNotice('文案已保存')
    reload()
  }

  async function handleDeleteVideo(id: string) {
    await app()?.DeleteVideo(id)
    if (selected?.id === id) setSelected(null)
    reload()
  }

  async function handleDeletePost(id: string) {
    await app()?.DeletePost(id)
    if (selectedPost?.id === id) setSelectedPost(null)
    reload()
  }

  async function copyText(key: string, text: string) {
    await navigator.clipboard.writeText(text)
    setCopiedKey(key)
    setTimeout(() => setCopiedKey(''), 1400)
  }

  async function handleCreatePublishJob() {
    if (!pubAccountID) return
    const acc = accounts.find((a) => a.id === pubAccountID)
    if (!acc) return
    const scheduled = pubScheduledAt ? new Date(pubScheduledAt).toISOString() : ''

    if (publishMode === 'images' && selectedPost) {
      await app()?.CreatePublishJob({
        videoID: selectedPost.id,
        accountID: acc.id,
        mode: 'images',
        title: selectedPost.title,
        body: selectedPost.body,
        tags: parseTags(selectedPost.tagsJSON),
        scheduledAt: scheduled,
      })
    } else if (selected) {
      const isXHS = acc.platform === 'xiaohongshu'
      const title = isXHS ? xhsTitle || dyTitle : dyTitle || xhsTitle
      const body = isXHS ? xhsBody : ''
      const tags = (isXHS ? xhsTags : dyTags).split(/[,，]/).map((s) => s.trim()).filter(Boolean)
      await app()?.CreatePublishJob({
        videoID: selected.id,
        accountID: acc.id,
        mode: 'video',
        title,
        body,
        tags,
        scheduledAt: scheduled,
      })
    } else {
      return
    }
    setShowPublishModal(false)
    setNotice('已加入发布队列')
    onJobCreated()
  }

  return (
    <div className="flex h-full flex-col overflow-y-auto px-7 py-6">
      <div className="mb-5 flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-[21px] font-semibold tracking-tight">成片库</h1>
          <p className="mt-0.5 text-[12.5px] text-[var(--ink-secondary)]">
            {videos.length} 条视频成片 · {posts.length} 组图文帖子（每条成片独立文件夹归档）
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={() => app()?.OpenOutputsDir()}
            className="apple-btn-secondary flex shrink-0 items-center gap-1.5 px-3 py-1.5 text-[12px]"
            title="在资源管理器打开成品总目录"
          >
            <FolderOpen className="h-3.5 w-3.5" />
            打开成品目录
          </button>

          <div className="inline-flex shrink-0 rounded-xl bg-[var(--bg-input)] p-1 text-[12px]">
            <button
              type="button"
              onClick={() => setTab('videos')}
              className={`flex items-center gap-1.5 whitespace-nowrap rounded-lg px-3 py-1.5 font-medium transition-colors ${
                tab === 'videos' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'
              }`}
            >
              <Film className="h-3.5 w-3.5" />
              视频成片 ({videos.length})
            </button>
            <button
              type="button"
              onClick={() => setTab('posts')}
              className={`flex items-center gap-1.5 whitespace-nowrap rounded-lg px-3 py-1.5 font-medium transition-colors ${
                tab === 'posts' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'
              }`}
            >
              <ImageIcon className="h-3.5 w-3.5" />
              图文帖子 ({posts.length})
            </button>
          </div>
        </div>
      </div>

      {tab === 'videos' ? (
        videos.length === 0 ? (
          <div className="apple-card flex flex-1 flex-col items-center justify-center gap-3 py-20 text-center">
            <div className="flex h-14 w-14 items-center justify-center rounded-2xl bg-[var(--bg-input)] text-[var(--ink-tertiary)]">
              <Film className="h-7 w-7" strokeWidth={1.5} />
            </div>
            <div className="text-[14px] font-medium">还没有视频成片</div>
            <div className="text-[12.5px] text-[var(--ink-secondary)]">在「创作台」选择任意视频模板一键自动剪辑</div>
          </div>
        ) : (
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 2xl:grid-cols-7">
            {videos.map((v) => (
              <div
                key={v.id}
                onClick={() => openInspector(v)}
                role="button"
                tabIndex={0}
                onKeyDown={(e) => e.key === 'Enter' && openInspector(v)}
                className="apple-card group cursor-pointer overflow-hidden text-left transition-colors hover:border-[var(--border-strong)]"
              >
                <div className="relative flex aspect-[9/14] max-h-[240px] w-full items-center justify-center overflow-hidden bg-black/80">
                  {v.thumbURL ? (
                    <img
                      src={v.thumbURL}
                      alt={v.topic}
                      className="h-full w-full object-cover"
                    />
                  ) : (
                    <div className="flex h-full w-full items-center justify-center text-white/30">
                      <Film className="h-7 w-7" />
                    </div>
                  )}
                  <span className="tabular-nums absolute bottom-1.5 right-1.5 rounded bg-black/75 px-1.5 py-0.5 text-[10px] font-medium text-white">
                    {formatDuration(v.durationSec)}
                  </span>
                  <span className="absolute left-1.5 top-1.5 rounded bg-black/65 px-1.5 py-0.5 text-[9.5px] font-medium text-white/95">
                    {v.aspect}
                  </span>
                </div>
                <div className="p-2.5">
                  <div className="line-clamp-1 text-[12px] font-medium leading-snug text-[var(--ink-primary)]" title={v.douyinTitle || v.topic}>
                    {v.douyinTitle || v.topic}
                  </div>
                  <div className="mt-1 flex items-center justify-between gap-1.5">
                    <span className="truncate tabular-nums text-[10.5px] text-[var(--ink-tertiary)]">
                      {v.createdAt.slice(5, 16).replace('T', ' ')}
                    </span>
                    <button
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation()
                        app()?.OpenPathInExplorer(v.videoPath)
                      }}
                      title="打开所在文件夹"
                      className="flex shrink-0 items-center gap-0.5 rounded px-1 py-0.5 text-[10.5px] text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)] hover:text-[var(--ink-primary)]"
                    >
                      <FolderOpen className="h-3 w-3" />
                      打开
                    </button>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )
      ) : posts.length === 0 ? (
        <div className="apple-card flex flex-1 flex-col items-center justify-center gap-3 py-20 text-center">
          <div className="flex h-14 w-14 items-center justify-center rounded-2xl bg-[var(--bg-input)] text-[var(--ink-tertiary)]">
            <ImageIcon className="h-7 w-7" strokeWidth={1.5} />
          </div>
          <div className="text-[14px] font-medium">还没有图文帖子</div>
          <div className="text-[12.5px] text-[var(--ink-secondary)]">前往「创作台 → 爆款图文工坊」用 Skill 生成图卡与文案</div>
        </div>
      ) : (
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6">
          {posts.map((p) => (
            <div
              key={p.id}
              onClick={() => setSelectedPost(p)}
              role="button"
              tabIndex={0}
              onKeyDown={(e) => e.key === 'Enter' && setSelectedPost(p)}
              className="apple-card group cursor-pointer overflow-hidden text-left transition-colors hover:border-[var(--border-strong)]"
            >
              <div className="relative aspect-[3/4] max-h-[220px] w-full overflow-hidden bg-[var(--bg-card-subtle)]">
                {p.imageURLs?.[0] ? (
                  <img src={p.imageURLs[0]} alt={p.title} className="h-full w-full object-cover" />
                ) : (
                  <div className="flex h-full items-center justify-center text-[var(--ink-tertiary)]">
                    <ImageIcon className="h-8 w-8" />
                  </div>
                )}
                <span className="absolute right-2 top-2 rounded-md bg-black/72 px-2 py-0.5 text-[10px] font-medium text-white">
                  {p.imageURLs?.length || 0} 张图
                </span>
              </div>
              <div className="p-3">
                <div className="line-clamp-2 text-[12.5px] font-medium">{p.title || p.topic}</div>
                <div className="mt-1.5 flex items-center justify-between gap-2">
                  <span className="tabular-nums text-[11px] text-[var(--ink-tertiary)]">
                    {p.createdAt.slice(0, 16).replace('T', ' ')}
                  </span>
                  <button
                    type="button"
                    onClick={(e) => {
                      e.stopPropagation()
                      const fp = firstPostPath(p)
                      if (fp) app()?.OpenPathInExplorer(fp)
                    }}
                    title="打开所在文件夹"
                    className="flex shrink-0 items-center gap-1 rounded-md px-1.5 py-0.5 text-[10.5px] text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)] hover:text-[var(--ink-primary)]"
                  >
                    <FolderOpen className="h-3 w-3" />
                    打开
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      {/* Video Inspector Modal */}
      {selected && (
        <div className="fixed inset-0 z-40 flex items-center justify-center bg-black/55 p-6">
          <div className="apple-card flex max-h-[88vh] w-full max-w-4xl flex-col overflow-hidden" style={{ boxShadow: 'var(--shadow-float)' }}>
            <div className="flex items-center justify-between border-b border-[var(--border-hairline)] px-5 py-3.5">
              <div className="min-w-0">
                <div className="truncate text-[14px] font-semibold">{selected.topic}</div>
                <div className="tabular-nums text-[11px] text-[var(--ink-secondary)]">
                  {selected.width}×{selected.height} · {formatDuration(selected.durationSec)}
                </div>
              </div>
              <button type="button" onClick={() => setSelected(null)} className="flex h-7 w-7 items-center justify-center rounded-lg text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)]">
                <X className="h-4 w-4" />
              </button>
            </div>

            <div className="grid flex-1 grid-cols-1 gap-5 overflow-y-auto p-5 md:grid-cols-[260px_1fr]">
              <div className="flex flex-col gap-3">
                <div className="overflow-hidden rounded-2xl bg-black">
                  <video src={selected.videoURL} poster={selected.thumbURL} controls className="aspect-[9/16] max-h-[400px] w-full object-contain" />
                </div>
                {selected.thumbURL && (
                  <button
                    type="button"
                    onClick={() =>
                      setLightbox({
                        src: selected.thumbURL,
                        kind: 'image',
                        title: `${selected.topic} · 封面图`,
                        filePath: selected.thumbPath || selected.videoPath,
                      })
                    }
                    className="flex items-center gap-2.5 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-2 text-left transition-colors hover:border-[var(--border-strong)]"
                  >
                    <img
                      src={selected.thumbURL}
                      alt="视频封面缩略图"
                      className="h-12 w-9 shrink-0 cursor-zoom-in rounded-md object-cover"
                    />
                    <div className="min-w-0 flex-1">
                      <div className="text-[12px] font-medium text-[var(--ink-primary)]">视频封面</div>
                      <div className="text-[10.5px] text-[var(--ink-tertiary)]">点击全屏查看高清大图</div>
                    </div>
                    <Maximize2 className="mr-1 h-3.5 w-3.5 shrink-0 text-[var(--ink-tertiary)]" />
                  </button>
                )}
                <div className="flex items-center gap-2">
                  <button
                    type="button"
                    onClick={() =>
                      setLightbox({
                        src: selected.videoURL,
                        kind: 'video',
                        title: selected.douyinTitle || selected.topic,
                        filePath: selected.videoPath,
                      })
                    }
                    className="apple-btn-secondary flex items-center justify-center gap-1 px-2.5 py-2 text-[12px]"
                    title="全屏播放视频"
                  >
                    <Maximize2 className="h-3.5 w-3.5" />
                    全屏
                  </button>
                  <button
                    type="button"
                    disabled={qcRunning}
                    onClick={async () => {
                      setQcRunning(true)
                      setQcReport(null)
                      try {
                        const rep = await app()?.RunVideoQualityCheck(selected.id, 0.72, true)
                        if (rep) setQcReport(rep)
                      } catch (e) {
                        setNotice('质检失败：' + String(e))
                      } finally {
                        setQcRunning(false)
                      }
                    }}
                    className="apple-btn-secondary flex items-center justify-center gap-1 px-2.5 py-2 text-[12px]"
                    title="成片自动质检（时长差 + ASR 文案相似度）"
                  >
                    {qcRunning ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <ShieldCheck className="h-3.5 w-3.5 text-[var(--accent)]" />}
                    质检
                  </button>
                  <button
                    type="button"
                    onClick={() => app()?.OpenPathInExplorer(selected.videoPath)}
                    className="apple-btn-secondary flex flex-1 items-center justify-center gap-1.5 py-2 text-[12px]"
                  >
                    <FolderOpen className="h-3.5 w-3.5" />
                    打开文件夹
                  </button>
                  <button
                    type="button"
                    onClick={() => handleDeleteVideo(selected.id)}
                    className="flex h-8.5 w-9 items-center justify-center rounded-[10px] bg-red-500/10 text-red-500 hover:bg-red-500/20"
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </button>
                </div>
                {qcReport && (
                  <div className={`rounded-xl border p-3 text-[11.5px] ${
                    qcReport.status === 'PASS'
                      ? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
                      : qcReport.status === 'WARN'
                        ? 'border-amber-500/40 bg-amber-500/10 text-amber-600 dark:text-amber-400'
                        : 'border-red-500/40 bg-red-500/10 text-red-500'
                  }`}>
                    <div className="flex items-center justify-between font-semibold">
                      <span>质检结果：{qcReport.status === 'PASS' ? '通过' : qcReport.status === 'WARN' ? '警告（未回读ASR）' : '不通过'}</span>
                      <span className="tabular-nums">
                        {qcReport.actualChars > 0 ? `相似度 ${(qcReport.similarity * 100).toFixed(1)}%` : '仅物理探测'}
                      </span>
                    </div>
                    <div className="mt-1 flex flex-wrap gap-3 text-[11px] opacity-85">
                      <span>实测 {qcReport.durationSec.toFixed(1)}s</span>
                      <span>预期 {qcReport.expectedDurSec.toFixed(1)}s</span>
                      <span>差值 {qcReport.durationDeltaSec.toFixed(2)}s</span>
                      <span>音轨 {qcReport.hasAudio ? '正常' : '缺失'}</span>
                    </div>
                    {qcReport.reasons.length > 0 && (
                      <div className="mt-1 text-[11px]">说明：{qcReport.reasons.join('；')}</div>
                    )}
                    {qcReport.asrTranscript && (
                      <div className="mt-1.5 line-clamp-3 rounded bg-black/10 p-1.5 text-[10.5px] opacity-85">
                        ASR 回读：{qcReport.asrTranscript}
                      </div>
                    )}
                  </div>
                )}
              </div>

              <div className="flex flex-col gap-4">
                <div>
                  <div className="mb-1 flex items-center justify-between text-[12px] text-[var(--ink-secondary)]">
                    <span>抖音标题与标签</span>
                    <button
                      type="button"
                      onClick={() => copyText('dy', `${dyTitle} ${dyTags.split(/[,，]/).filter(Boolean).map((t) => '#' + t.trim()).join(' ')}`)}
                      className="flex items-center gap-1 text-[11px] text-[var(--accent)]"
                    >
                      {copiedKey === 'dy' ? <Check className="h-3 w-3" /> : <Copy className="h-3 w-3" />}
                      复制
                    </button>
                  </div>
                  <input value={dyTitle} onChange={(e) => setDyTitle(e.target.value)} className="apple-input w-full px-3 py-2 text-[13px]" />
                  <input value={dyTags} onChange={(e) => setDyTags(e.target.value)} placeholder="标签（逗号分隔）" className="apple-input mt-2 w-full px-3 py-1.5 text-[12px]" />
                </div>

                <div>
                  <div className="mb-1 flex items-center justify-between text-[12px] text-[var(--ink-secondary)]">
                    <span>小红书标题与正文</span>
                    <button
                      type="button"
                      onClick={() => copyText('xhs', `${xhsTitle}\n\n${xhsBody}\n${xhsTags.split(/[,，]/).filter(Boolean).map((t) => '#' + t.trim()).join(' ')}`)}
                      className="flex items-center gap-1 text-[11px] text-[var(--accent)]"
                    >
                      {copiedKey === 'xhs' ? <Check className="h-3 w-3" /> : <Copy className="h-3 w-3" />}
                      复制
                    </button>
                  </div>
                  <input value={xhsTitle} onChange={(e) => setXhsTitle(e.target.value)} className="apple-input w-full px-3 py-2 text-[13px]" />
                  <textarea rows={4} value={xhsBody} onChange={(e) => setXhsBody(e.target.value)} className="apple-input mt-2 w-full resize-none px-3 py-2 text-[12.5px] leading-relaxed" />
                  <input value={xhsTags} onChange={(e) => setXhsTags(e.target.value)} placeholder="话题标签（逗号分隔）" className="apple-input mt-2 w-full px-3 py-1.5 text-[12px]" />
                </div>

                {notice && <div className="text-[12px] text-[var(--status-green)]">{notice}</div>}

                <div className="mt-auto flex items-center justify-end gap-2.5 pt-2">
                  <button type="button" onClick={saveCopy} className="apple-btn-secondary px-4 py-2 text-[12.5px]">
                    保存文案
                  </button>
                  <button
                    type="button"
                    onClick={() => {
                      setPublishMode('video')
                      setShowPublishModal(true)
                    }}
                    className="apple-btn-primary flex items-center gap-1.5 px-4 py-2 text-[12.5px]"
                  >
                    <Send className="h-3.5 w-3.5" />
                    推送到发布中心
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Post Inspector Modal */}
      {selectedPost && (
        <div className="fixed inset-0 z-40 flex items-center justify-center bg-black/55 p-6">
          <div className="apple-card flex max-h-[88vh] w-full max-w-4xl flex-col overflow-hidden" style={{ boxShadow: 'var(--shadow-float)' }}>
            <div className="flex items-center justify-between border-b border-[var(--border-hairline)] px-5 py-3.5">
              <div className="truncate text-[14px] font-semibold">{selectedPost.title || selectedPost.topic}</div>
              <button type="button" onClick={() => setSelectedPost(null)} className="flex h-7 w-7 items-center justify-center rounded-lg text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)]">
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="grid flex-1 grid-cols-1 gap-5 overflow-y-auto p-5 md:grid-cols-2">
              <div className="grid grid-cols-2 gap-2.5">
                {(selectedPost.imageURLs || []).map((u, idx) => {
                  const paths = parseTags(selectedPost.imagePathsJSON)
                  return (
                    <button
                      key={idx}
                      type="button"
                      onClick={() =>
                        setLightbox({
                          src: u,
                          kind: 'image',
                          title: `${selectedPost.title || selectedPost.topic} · 第 ${idx + 1} 张`,
                          filePath: paths[idx],
                        })
                      }
                      title="点击全屏查看"
                      className="cursor-zoom-in overflow-hidden rounded-xl border border-[var(--border-hairline)] transition-opacity hover:opacity-90"
                    >
                      <img src={u} alt={`slide-${idx}`} className="aspect-[3/4] w-full object-cover" />
                    </button>
                  )
                })}
              </div>
              <div className="flex flex-col gap-3">
                <div className="text-[14px] font-semibold">{selectedPost.title}</div>
                <pre className="flex-1 whitespace-pre-wrap rounded-xl bg-[var(--bg-card-subtle)] p-3 font-sans text-[12.5px] leading-relaxed text-[var(--ink-primary)]">
                  {selectedPost.body}
                </pre>
                <div className="flex flex-wrap gap-1.5">
                  {parseTags(selectedPost.tagsJSON).map((t, i) => (
                    <span key={i} className="rounded-full bg-[var(--accent-soft)] px-2.5 py-0.5 text-[11px] text-[var(--accent)]">
                      #{t.replace(/^#/, '')}
                    </span>
                  ))}
                </div>
                <div className="flex justify-end gap-2 pt-2">
                  <button
                    type="button"
                    onClick={() => {
                      const fp = firstPostPath(selectedPost)
                      if (fp) app()?.OpenPathInExplorer(fp)
                    }}
                    className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                  >
                    <FolderOpen className="h-3.5 w-3.5" />
                    打开所在文件夹
                  </button>
                  <button
                    type="button"
                    onClick={() => copyText('post', `${selectedPost.title}\n\n${selectedPost.body}\n\n${parseTags(selectedPost.tagsJSON).map((t) => '#' + t.replace(/^#/, '')).join(' ')}`)}
                    className="apple-btn-secondary flex items-center gap-1.5 px-3.5 py-1.5 text-[12px]"
                  >
                    {copiedKey === 'post' ? <Check className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
                    复制图文文案
                  </button>
                  <button
                    type="button"
                    onClick={() => handleDeletePost(selectedPost.id)}
                    className="rounded-lg bg-red-500/10 px-3 py-1.5 text-[12px] text-red-500 hover:bg-red-500/20"
                  >
                    删除
                  </button>
                  <button
                    type="button"
                    onClick={() => {
                      setPublishMode('images')
                      setShowPublishModal(true)
                    }}
                    className="apple-btn-primary flex items-center gap-1.5 px-3.5 py-1.5 text-[12px]"
                  >
                    <Send className="h-3.5 w-3.5" />
                    推送图文发布
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Push to publish modal */}
      {showPublishModal && (publishMode === 'images' ? selectedPost : selected) && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/55 p-6">
          <div className="apple-card w-full max-w-md p-5" style={{ boxShadow: 'var(--shadow-float)' }}>
            <h3 className="text-[15px] font-semibold">加入发布队列</h3>
            <p className="mt-1 text-[12px] text-[var(--ink-secondary)]">选择目标账号与发布时间（留空则进入待发队列）</p>

            {accounts.length === 0 ? (
              <div className="mt-4 rounded-xl bg-amber-500/10 p-3 text-[12px] text-amber-600 dark:text-amber-400">
                暂无账号，请先前往「发布中心」添加平台账号。
              </div>
            ) : (
              <div className="mt-4 flex flex-col gap-3">
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">发布账号</label>
                  <AppleSelect
                    value={pubAccountID}
                    onChange={setPubAccountID}
                    options={accounts.map((a) => ({
                      value: a.id,
                      label: `[${platformLabel(platforms, a.platform)}] ${a.name}`,
                    }))}
                  />
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">定时发布（可选）</label>
                  <input
                    type="datetime-local"
                    value={pubScheduledAt}
                    onChange={(e) => setPubScheduledAt(e.target.value)}
                    className="apple-input w-full px-3 py-2 text-[13px]"
                  />
                </div>
              </div>
            )}

            <div className="mt-5 flex justify-end gap-2">
              <button type="button" onClick={() => setShowPublishModal(false)} className="apple-btn-secondary px-4 py-1.5 text-[12.5px]">
                取消
              </button>
              <button type="button" disabled={accounts.length === 0} onClick={handleCreatePublishJob} className="apple-btn-primary px-4 py-1.5 text-[12.5px]">
                确认加入
              </button>
            </div>
          </div>
        </div>
      )}

      <Lightbox
        open={Boolean(lightbox)}
        src={lightbox?.src || ''}
        kind={lightbox?.kind || 'image'}
        title={lightbox?.title}
        filePath={lightbox?.filePath}
        onClose={() => setLightbox(null)}
      />
    </div>
  )
}
