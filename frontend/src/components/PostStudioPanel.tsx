import { useEffect, useState } from 'react'
import { Check, Copy, Image as ImageIcon, Layers, Loader2, Sparkles, Wand2 } from 'lucide-react'
import { app, parseTags } from '../api'
import { AppleSelect } from './AppleSelect'
import { Lightbox } from './Lightbox'
import type { MediaModel, PostDTO, SizePreset, SlideCard } from '../types'

interface SkillOption {
  id: string
  name: string
  description: string
  badge: string
}

interface PostStudioPanelProps {
  onPostSaved: (post: PostDTO) => void
}

export function PostStudioPanel({ onPostSaved }: PostStudioPanelProps) {
  const [skills, setSkills] = useState<SkillOption[]>([])
  const [skillID, setSkillID] = useState('xhs_koc')
  const [platform, setPlatform] = useState('xiaohongshu')
  const [slideCount, setSlideCount] = useState('4')
  const [imageStyle, setImageStyle] = useState('苹果极简高级感')
  const [imageModels, setImageModels] = useState<MediaModel[]>([])
  const [imageModelID, setImageModelID] = useState('')
  const [mobileSizes, setMobileSizes] = useState<SizePreset[]>([])
  const [imageSize, setImageSize] = useState('1080x1440')
  const [topic, setTopic] = useState('')
  const [draft, setDraft] = useState('')

  const [candidates, setCandidates] = useState<string[]>([])
  const [title, setTitle] = useState('')
  const [body, setBody] = useState('')
  const [tags, setTags] = useState<string[]>([])
  const [complianceNotes, setComplianceNotes] = useState<string[]>([])
  const [slides, setSlides] = useState<SlideCard[]>([])

  const [generating, setGenerating] = useState(false)
  const [rendering, setRendering] = useState<'local_card' | 'ai_image' | null>(null)
  const [renderedPost, setRenderedPost] = useState<PostDTO | null>(null)
  const [errorMsg, setErrorMsg] = useState('')
  const [copiedIdx, setCopiedIdx] = useState('')
  const [lightbox, setLightbox] = useState<{ src: string; title: string; filePath?: string } | null>(null)

  useEffect(() => {
    const loadSkills = async () => {
      try {
        const custom = await app()?.ListCopySkills()
        if (custom && custom.length > 0) {
          const mapped: SkillOption[] = custom.map((sk) => ({
            id: sk.id,
            name: sk.name,
            description: sk.description,
            badge: sk.category,
          }))
          setSkills(mapped)
          setSkillID((mapped.find((s) => s.id === 'xhs_koc') || mapped[0]).id)
          return
        }
      } catch {}
      try {
        const list = await app()?.ListPostingSkills()
        if (list && list.length > 0) {
          const mapped: SkillOption[] = list.map((sk) => ({
            id: sk.id,
            name: sk.name,
            description: sk.description,
            badge: sk.sourceRef,
          }))
          setSkills(mapped)
          setSkillID(mapped[0].id)
        }
      } catch {}
    }
    loadSkills()
    app()?.ListMediaModels('image').then((ms) => {
      if (ms && ms.length > 0) {
        setImageModels(ms)
        const def = ms.find((m) => m.isDefault) || ms[0]
        setImageModelID(def.id)
        if (def.defaultSize) setImageSize(def.defaultSize)
      }
    }).catch(() => {})
    app()?.GetMobileSizes().then((sz) => {
      if (sz && sz.length > 0) setMobileSizes(sz)
    }).catch(() => {})
  }, [])

  const currentSkill = skills.find((s) => s.id === skillID)

  async function handleGeneratePost() {
    if (!topic.trim() && !draft.trim()) {
      setErrorMsg('请输入主题或原始草稿内容')
      return
    }
    setErrorMsg('')
    setGenerating(true)
    try {
      const plan = await app()?.GeneratePostContent({
        topic: topic.trim(),
        draft: draft.trim(),
        skillID,
        platform,
        slideCount: Number(slideCount) || 4,
        imageStyle,
      })
      if (plan) {
        setCandidates(plan.title_candidates || [])
        setTitle(plan.polished_title || '')
        setBody(plan.body || '')
        setTags(plan.tags || [])
        setComplianceNotes(plan.compliance_notes || [])
        setSlides(plan.slides || [])
        setRenderedPost(null)
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setGenerating(false)
    }
  }

  async function handleRender(mode: 'local_card' | 'ai_image') {
    if (slides.length === 0) {
      setErrorMsg('请先点击「Skill 润色并生成生图提示词」')
      return
    }
    setErrorMsg('')
    setRendering(mode)
    try {
      const post = await app()?.SaveAndRenderPost({
        topic: topic.trim() || title.trim(),
        skillID,
        platform,
        title,
        candidates,
        body,
        tags,
        slides,
        renderMode: mode,
        imageModelID: mode === 'ai_image' ? imageModelID : undefined,
        imageSize: mode === 'ai_image' ? imageSize : undefined,
      })
      if (post) {
        setRenderedPost(post)
        onPostSaved(post)
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setRendering(null)
    }
  }

  function updateSlide(idx: number, patch: Partial<SlideCard>) {
    setSlides((prev) => prev.map((s, i) => (i === idx ? { ...s, ...patch } : s)))
  }

  async function copy(key: string, text: string) {
    await navigator.clipboard.writeText(text)
    setCopiedIdx(key)
    setTimeout(() => setCopiedIdx(''), 1400)
  }

  return (
    <div className="flex flex-col gap-5">
      {errorMsg && (
        <div className="rounded-xl bg-red-500/10 px-4 py-2.5 text-[12.5px] text-red-600 dark:text-red-400">
          {errorMsg}
        </div>
      )}

      {/* Skill selector card */}
      <section className="apple-card p-5">
        <div className="mb-3 flex items-center justify-between">
          <div className="flex items-center gap-2">
            <Sparkles className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
            <h2 className="text-[14px] font-semibold">文案 Skill 选择</h2>
          </div>
          <span className="text-[11px] text-[var(--ink-tertiary)]">{currentSkill?.badge}</span>
        </div>

        <div className="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-3">
          {skills.map((sk) => {
            const active = sk.id === skillID
            return (
              <button
                key={sk.id}
                type="button"
                onClick={() => setSkillID(sk.id)}
                className={`rounded-xl border p-3 text-left transition-colors ${
                  active
                    ? 'border-[var(--accent)] bg-[var(--accent-soft)]'
                    : 'border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] hover:border-[var(--border-strong)]'
                }`}
              >
                <div className="text-[12.5px] font-semibold text-[var(--ink-primary)]">{sk.name}</div>
                <div className="mt-1 line-clamp-2 text-[11px] leading-relaxed text-[var(--ink-secondary)]">
                  {sk.description}
                </div>
              </button>
            )
          })}
        </div>

        <div className="mt-4 grid grid-cols-1 gap-3 md:grid-cols-3">
          <div>
            <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">目标平台</label>
            <AppleSelect
              value={platform}
              onChange={setPlatform}
              options={[
                { value: 'xiaohongshu', label: '小红书 3:4 图文' },
                { value: 'douyin', label: '抖音图文卡片' },
                { value: 'multi', label: '多平台同步适配' },
              ]}
            />
          </div>
          <div>
            <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">配图张数</label>
            <AppleSelect
              value={slideCount}
              onChange={setSlideCount}
              options={[
                { value: '3', label: '3 张（精炼）' },
                { value: '4', label: '4 张（推荐）' },
                { value: '6', label: '6 张（深度干货）' },
              ]}
            />
          </div>
          <div>
            <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">视觉风格</label>
            <AppleSelect
              value={imageStyle}
              onChange={setImageStyle}
              options={[
                { value: '苹果极简高级感', label: '苹果极简高级感' },
                { value: '胶片素人自然光', label: '胶片素人自然光' },
                { value: 'ins低饱和杂志风', label: 'ins 低饱和杂志风' },
                { value: '清新扁平插画风', label: '清新扁平插画风' },
              ]}
            />
          </div>
        </div>

        <input
          value={topic}
          onChange={(e) => setTopic(e.target.value)}
          placeholder="输入图文主题，例如：桌面极简改造前后对比，百元提升幸福感"
          className="apple-input mt-3.5 w-full px-3.5 py-2.5 text-[13.5px]"
        />
        <textarea
          rows={3}
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          placeholder="可选：粘贴你的原始笔记草稿 / 产品卖点，Skill 将帮你去 AI 味润色并拆解配套生图提示词…"
          className="apple-input mt-2.5 w-full resize-none px-3.5 py-2.5 text-[13px] leading-relaxed"
        />

        <div className="mt-3.5 flex justify-end">
          <button
            type="button"
            onClick={handleGeneratePost}
            disabled={generating}
            className="apple-btn-primary flex items-center gap-1.5 px-4 py-2 text-[13px]"
          >
            {generating ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Wand2 className="h-3.5 w-3.5" />}
            {generating ? 'Skill 润色与拆解提示词中…' : 'Skill 润色文案 + 生成生图提示词'}
          </button>
        </div>
      </section>

      {/* Output: Polished Copy + Slides & Prompts */}
      {(title || slides.length > 0) && (
        <div className="grid grid-cols-1 gap-5 xl:grid-cols-2">
          <section className="apple-card flex flex-col gap-3 p-5">
            <div className="flex items-center justify-between">
              <h3 className="text-[14px] font-semibold">润色后的爆款文案</h3>
              <button
                type="button"
                onClick={() => copy('full', `${title}\n\n${body}\n\n${tags.map((t) => '#' + t.replace(/^#/, '')).join(' ')}`)}
                className="flex items-center gap-1 text-[12px] text-[var(--accent)]"
              >
                {copiedIdx === 'full' ? <Check className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
                一键复制全文
              </button>
            </div>

            {candidates.length > 0 && (
              <div className="flex flex-wrap gap-1.5">
                {candidates.map((c, i) => (
                  <button
                    key={i}
                    type="button"
                    onClick={() => setTitle(c)}
                    className={`rounded-lg px-2.5 py-1 text-left text-[11.5px] transition-colors ${
                      title === c
                        ? 'bg-[var(--accent)] text-white'
                        : 'bg-[var(--bg-input)] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                    }`}
                  >
                    {c}
                  </button>
                ))}
              </div>
            )}

            <input value={title} onChange={(e) => setTitle(e.target.value)} className="apple-input w-full px-3 py-2 text-[13.5px] font-medium" />
            <textarea
              rows={8}
              value={body}
              onChange={(e) => setBody(e.target.value)}
              className="apple-input w-full resize-none px-3 py-2.5 text-[12.5px] leading-relaxed"
            />

            <div className="flex flex-wrap gap-1.5">
              {tags.map((t, i) => (
                <span key={i} className="rounded-full bg-[var(--accent-soft)] px-2.5 py-0.5 text-[11.5px] text-[var(--accent)]">
                  #{t.replace(/^#/, '')}
                </span>
              ))}
            </div>

            {complianceNotes.length > 0 && (
              <div className="rounded-xl bg-emerald-500/8 px-3 py-2 text-[11.5px] text-emerald-700 dark:text-emerald-400">
                违禁词自检：{complianceNotes.join(' · ')}
              </div>
            )}
          </section>

          <section className="apple-card flex flex-col gap-3 p-5">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2">
                <Layers className="h-4 w-4 text-[var(--accent)]" />
                <h3 className="text-[14px] font-semibold">配图分镜与生图 Prompt（{slides.length} 张）</h3>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                {imageModels.length > 0 && (
                  <AppleSelect
                    value={imageModelID}
                    onChange={setImageModelID}
                    className="w-44"
                    options={imageModels.map((m) => ({ value: m.id, label: m.name }))}
                  />
                )}
                <AppleSelect
                  value={imageSize}
                  onChange={setImageSize}
                  className="w-44"
                  options={(mobileSizes.length > 0 ? mobileSizes : [
                    { value: '1080x1440', label: '1080×1440 (3:4 小红书)' },
                    { value: '768x1024', label: '768×1024 (3:4 标准)' },
                    { value: '1080x1920', label: '1080×1920 (9:16 竖屏)' },
                    { value: '1080x1350', label: '1080×1350 (4:5 竖卡)' },
                    { value: '1024x1536', label: '1024×1536 (2:3 海报)' },
                    { value: '1024x1024', label: '1024×1024 (1:1 方图)' },
                  ]).map((s) => ({ value: s.value, label: s.label }))}
                />
                <button
                  type="button"
                  disabled={rendering !== null}
                  onClick={() => handleRender('local_card')}
                  className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                >
                  {rendering === 'local_card' && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
                  本地导出 3:4 苹果图卡
                </button>
                <button
                  type="button"
                  disabled={rendering !== null}
                  onClick={() => handleRender('ai_image')}
                  className="apple-btn-primary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                >
                  {rendering === 'ai_image' ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <ImageIcon className="h-3.5 w-3.5" />}
                  调用生图 API 出图
                </button>
              </div>
            </div>

            <div className="flex max-h-[380px] flex-col gap-3 overflow-y-auto pr-1">
              {slides.map((s, idx) => (
                <div key={idx} className="rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3">
                  <div className="mb-1.5 flex items-center justify-between">
                    <span className="text-[11px] font-semibold text-[var(--accent)]">
                      第 {idx + 1} 张 · {s.role === 'cover' ? '封面' : '内容卡'}
                    </span>
                    <button
                      type="button"
                      onClick={() => copy(`p-${idx}`, s.image_prompt_en)}
                      className="flex items-center gap-1 text-[11px] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]"
                    >
                      {copiedIdx === `p-${idx}` ? <Check className="h-3 w-3" /> : <Copy className="h-3 w-3" />}
                      复制 Prompt
                    </button>
                  </div>
                  <input
                    value={s.headline}
                    onChange={(e) => updateSlide(idx, { headline: e.target.value })}
                    className="apple-input w-full px-2.5 py-1.5 text-[12.5px] font-medium"
                  />
                  <textarea
                    rows={2}
                    value={s.image_prompt_en}
                    onChange={(e) => updateSlide(idx, { image_prompt_en: e.target.value })}
                    className="apple-input mt-2 w-full resize-none px-2.5 py-1.5 font-mono text-[11px] text-[var(--ink-secondary)]"
                  />
                  {s.image_prompt_zh && (
                    <div className="mt-1 text-[11px] text-[var(--ink-tertiary)]">{s.image_prompt_zh}</div>
                  )}
                </div>
              ))}
            </div>

            {renderedPost && renderedPost.imageURLs.length > 0 && (
              <div className="mt-2">
                <div className="mb-2 text-[12px] font-medium text-[var(--status-green)]">
                  已生成 {renderedPost.imageURLs.length} 张 3:4 配图并存入成片库
                </div>
                <div className="grid grid-cols-4 gap-2">
                  {renderedPost.imageURLs.map((u, i) => {
                    const paths = parseTags(renderedPost.imagePathsJSON)
                    return (
                      <button
                        key={i}
                        type="button"
                        onClick={() =>
                          setLightbox({
                            src: u,
                            title: `${renderedPost.title || '配图'} · 第 ${i + 1} 张`,
                            filePath: paths[i],
                          })
                        }
                        title="点击全屏查看"
                        className="cursor-zoom-in overflow-hidden rounded-lg border border-[var(--border-hairline)] transition-opacity hover:opacity-90"
                      >
                        <img src={u} alt={`slide-${i}`} className="aspect-[3/4] w-full object-cover" />
                      </button>
                    )
                  })}
                </div>
              </div>
            )}
          </section>
        </div>
      )}

      <Lightbox
        open={Boolean(lightbox)}
        src={lightbox?.src || ''}
        kind="image"
        title={lightbox?.title}
        filePath={lightbox?.filePath}
        onClose={() => setLightbox(null)}
      />
    </div>
  )
}
