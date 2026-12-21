import { useCallback, useEffect, useRef, useState } from 'react'
import {
  CheckCircle2,
  Download,
  FolderOpen,
  Image as ImageIcon,
  Loader2,
  Sparkles,
  Upload,
} from 'lucide-react'
import { app } from '../api'
import type { CoverSkillEnvStatus } from '../types'

type CoverPreset = 'h_16x9_safe' | 'v_3x4_red' | 'v_minimal_card'

interface CoverStudioProps {
  onNotify?: (t: { kind: 'success' | 'error' | 'info'; title: string; message: string }) => void
}

const PRESETS: { id: CoverPreset; label: string; size: string; w: number; h: number }[] = [
  { id: 'h_16x9_safe', label: '横版 16:9 · 4:3 安全区', size: '1920×1080', w: 1920, h: 1080 },
  { id: 'v_3x4_red', label: '竖版 3:4 · 冲击红标', size: '1242×1660', w: 1242, h: 1660 },
  { id: 'v_minimal_card', label: '竖版 3:4 · 极简干货卡', size: '1080×1440', w: 1080, h: 1440 },
]

const BG_THEMES = [
  { id: 'obsidian', label: '玄黑微光', c1: '#090b10', c2: '#1f1116', c3: '#0c1220' },
  { id: 'crimson', label: '深绯电影', c1: '#1a0608', c2: '#420a10', c3: '#10080c' },
  { id: 'navy', label: '深海青蓝', c1: '#07111e', c2: '#0f2744', c3: '#091521' },
  { id: 'amber', label: '暖金胶片', c1: '#171108', c2: '#3a2410', c3: '#120d0a' },
]

function drawCoverImage(ctx: CanvasRenderingContext2D, img: HTMLImageElement, w: number, h: number) {
  const ir = img.width / Math.max(1, img.height)
  const cr = w / h
  let dw = w
  let dh = h
  let dx = 0
  let dy = 0
  if (ir > cr) {
    dh = h
    dw = h * ir
    dx = (w - dw) / 2
  } else {
    dw = w
    dh = w / ir
    dy = (h - dh) / 2
  }
  ctx.drawImage(img, dx, dy, dw, dh)
}

function fitFontSize(ctx: CanvasRenderingContext2D, text: string, family: string, weight: string, start: number, min: number, maxW: number): number {
  let fs = start
  while (fs > min) {
    ctx.font = `${weight} ${fs}px ${family}`
    if (ctx.measureText(text).width <= maxW) break
    fs -= 6
  }
  return fs
}

export function CoverStudio({ onNotify }: CoverStudioProps) {
  const canvasRef = useRef<HTMLCanvasElement | null>(null)
  const fileInputRef = useRef<HTMLInputElement | null>(null)

  const [preset, setPreset] = useState<CoverPreset>('h_16x9_safe')
  const [topic, setTopic] = useState('')
  const [script, setScript] = useState('')
  const [title, setTitle] = useState('别再盲目努力')
  const [subtitle, setSubtitle] = useState('普通人破局的3个反常识习惯')
  const [enTagline, setEnTagline] = useState('STOP WORKING BLINDLY')
  const [tag, setTag] = useState('认知觉醒')
  const [brand, setBrand] = useState('MochiClip 干货')
  const [accentColor, setAccentColor] = useState('#B41515')
  const [subColor, setSubColor] = useState('#FFDE00')
  const [bgTheme, setBgTheme] = useState(BG_THEMES[0].id)
  const [bgImg, setBgImg] = useState<HTMLImageElement | null>(null)
  const [bgFileName, setBgFileName] = useState('')
  const [showSafeZone, setShowSafeZone] = useState(true)
  const [generatingCopy, setGeneratingCopy] = useState(false)
  const [saving, setSaving] = useState(false)
  const [savedPath, setSavedPath] = useState('')
  const [envStatus, setEnvStatus] = useState<CoverSkillEnvStatus | null>(null)

  const activeSpec = PRESETS.find((p) => p.id === preset) || PRESETS[0]

  useEffect(() => {
    app()?.DetectCoverSkillEnv('').then(setEnvStatus).catch(() => {})
  }, [])

  const renderCanvas = useCallback((forExport: boolean) => {
    const canvas = canvasRef.current
    if (!canvas) return
    const { w, h } = activeSpec
    canvas.width = w
    canvas.height = h
    const ctx = canvas.getContext('2d')
    if (!ctx) return

    ctx.clearRect(0, 0, w, h)

    // 1. Background image or procedural gradient
    if (bgImg) {
      drawCoverImage(ctx, bgImg, w, h)
    } else {
      const th = BG_THEMES.find((t) => t.id === bgTheme) || BG_THEMES[0]
      const g = ctx.createLinearGradient(0, 0, w, h)
      g.addColorStop(0, th.c1)
      g.addColorStop(0.55, th.c2)
      g.addColorStop(1, th.c3)
      ctx.fillStyle = g
      ctx.fillRect(0, 0, w, h)
    }

    // Subtle vignette
    const vg = ctx.createRadialGradient(w * 0.45, h * 0.48, w * 0.1, w * 0.5, h * 0.5, Math.max(w, h) * 0.72)
    vg.addColorStop(0, 'rgba(0,0,0,0.08)')
    vg.addColorStop(1, 'rgba(0,0,0,0.58)')
    ctx.fillStyle = vg
    ctx.fillRect(0, 0, w, h)

    const zhFont = '"Microsoft YaHei", "PingFang SC", "Noto Sans SC", sans-serif'

    if (preset === 'h_16x9_safe') {
      // Exact safe-zone layout modeled after roy16x9/template.html (4:3 centered crop x: 240..1680)
      const barGrad = ctx.createLinearGradient(0, 232, 0, 836)
      barGrad.addColorStop(0, '#FF1E1E')
      barGrad.addColorStop(1, accentColor)
      ctx.fillStyle = barGrad
      ctx.beginPath()
      ctx.roundRect(270, 232, 18, 604, 4)
      ctx.fill()

      // White horizontal line
      ctx.fillStyle = '#FFFFFF'
      ctx.fillRect(310, 336, 1000, 5)

      // Brand badge
      ctx.fillStyle = 'rgba(186, 26, 26, 0.88)'
      ctx.beginPath()
      ctx.roundRect(330, 236, 490, 146, 18)
      ctx.fill()
      ctx.fillStyle = '#FFFFFF'
      ctx.font = `700 54px ${zhFont}`
      ctx.textBaseline = 'middle'
      ctx.fillText(brand || 'MochiClip', 368, 310)

      // Corner Tag inside safe zone
      if (tag.trim()) {
        ctx.font = `700 40px ${zhFont}`
        const tw = ctx.measureText(tag).width + 48
        ctx.fillStyle = 'rgba(0,0,0,0.62)'
        ctx.beginPath()
        ctx.roundRect(1640 - tw, 52, tw, 68, 14)
        ctx.fill()
        ctx.fillStyle = '#FFFFFF'
        ctx.fillText(tag, 1640 - tw + 24, 86)
      }

      // Main title (white stroke + bold crimson fill)
      const titleText = title.trim() || '请输入主标题'
      const tFs = fitFontSize(ctx, titleText, zhFont, '900', 210, 84, 1300)
      ctx.font = `900 ${tFs}px ${zhFont}`
      ctx.textBaseline = 'top'
      ctx.lineJoin = 'round'
      ctx.lineWidth = Math.max(12, Math.round(tFs * 0.11))
      ctx.strokeStyle = '#FFFFFF'
      ctx.strokeText(titleText, 314, 438)
      ctx.fillStyle = accentColor
      ctx.fillText(titleText, 314, 438)

      // Subtitle (black stroke + bright yellow fill)
      if (subtitle.trim()) {
        const sFs = fitFontSize(ctx, subtitle.trim(), zhFont, '800', 88, 42, 1310)
        ctx.font = `800 ${sFs}px ${zhFont}`
        ctx.lineWidth = Math.max(10, Math.round(sFs * 0.17))
        ctx.strokeStyle = '#000000'
        ctx.strokeText(subtitle.trim(), 314, 692)
        ctx.fillStyle = subColor
        ctx.fillText(subtitle.trim(), 314, 692)
      }

      // Preview-only 4:3 safe zone guide
      if (!forExport && showSafeZone) {
        ctx.save()
        ctx.strokeStyle = 'rgba(59, 130, 246, 0.85)'
        ctx.lineWidth = 4
        ctx.setLineDash([14, 10])
        ctx.strokeRect(240, 2, 1440, 1076)
        ctx.restore()
      }
    } else if (preset === 'v_3x4_red') {
      // Vertical 1242x1660 dark frame + crimson badge + white-stroked red title + yellow English tagline
      ctx.strokeStyle = 'rgba(255,255,255,0.2)'
      ctx.lineWidth = 10
      ctx.strokeRect(36, 36, w - 72, h - 72)

      // Bottom dark gradient for strong readability
      const btm = ctx.createLinearGradient(0, h * 0.48, 0, h)
      btm.addColorStop(0, 'rgba(0,0,0,0)')
      btm.addColorStop(0.55, 'rgba(0,0,0,0.68)')
      btm.addColorStop(1, 'rgba(0,0,0,0.92)')
      ctx.fillStyle = btm
      ctx.fillRect(0, h * 0.48, w, h * 0.52)

      // Top crimson badge
      if (tag.trim()) {
        ctx.font = `800 44px ${zhFont}`
        const bw = ctx.measureText(tag).width + 64
        ctx.fillStyle = accentColor
        ctx.beginPath()
        ctx.roundRect(78, 86, bw, 84, 14)
        ctx.fill()
        ctx.fillStyle = '#FFFFFF'
        ctx.textBaseline = 'middle'
        ctx.fillText(tag, 110, 128)
      }

      // Main big title
      const titleText = title.trim() || '主标题'
      const tFs = fitFontSize(ctx, titleText, zhFont, '900', 180, 72, w - 160)
      ctx.font = `900 ${tFs}px ${zhFont}`
      ctx.textBaseline = 'bottom'
      ctx.lineJoin = 'round'
      ctx.lineWidth = Math.max(12, Math.round(tFs * 0.12))
      ctx.strokeStyle = '#FFFFFF'
      ctx.strokeText(titleText, 80, h - 300)
      ctx.fillStyle = accentColor
      ctx.fillText(titleText, 80, h - 300)

      // Subtitle
      if (subtitle.trim()) {
        const sFs = fitFontSize(ctx, subtitle.trim(), zhFont, '800', 62, 34, w - 160)
        ctx.font = `800 ${sFs}px ${zhFont}`
        ctx.lineWidth = 10
        ctx.strokeStyle = '#000000'
        ctx.strokeText(subtitle.trim(), 82, h - 196)
        ctx.fillStyle = '#FFFFFF'
        ctx.fillText(subtitle.trim(), 82, h - 196)
      }

      // Yellow English tagline
      if (enTagline.trim()) {
        ctx.font = `700 40px Georgia, serif`
        ctx.fillStyle = subColor
        ctx.fillText(enTagline.trim().toUpperCase(), 82, h - 116)
      }
    } else {
      // Minimal Editorial Card 1080x1440
      const pad = 88
      ctx.fillStyle = 'rgba(255,255,255,0.06)'
      ctx.strokeStyle = 'rgba(255,255,255,0.16)'
      ctx.lineWidth = 3
      ctx.beginPath()
      ctx.roundRect(pad, pad, w - pad * 2, h - pad * 2, 36)
      ctx.fill()
      ctx.stroke()

      if (tag.trim()) {
        ctx.fillStyle = subColor
        ctx.font = `800 38px ${zhFont}`
        ctx.textBaseline = 'top'
        ctx.fillText(`# ${tag.trim()}`, pad + 56, pad + 64)
      }

      // Divider
      ctx.fillStyle = accentColor
      ctx.fillRect(pad + 56, pad + 148, 130, 10)

      // Main Title wrapped cleanly
      const titleText = title.trim() || '爆款标题'
      const tFs = fitFontSize(ctx, titleText, zhFont, '900', 132, 62, w - pad * 2 - 112)
      ctx.font = `900 ${tFs}px ${zhFont}`
      ctx.fillStyle = '#FFFFFF'
      ctx.textBaseline = 'top'
      ctx.fillText(titleText, pad + 56, h * 0.36)

      if (subtitle.trim()) {
        const sFs = fitFontSize(ctx, subtitle.trim(), zhFont, '700', 54, 30, w - pad * 2 - 112)
        ctx.font = `700 ${sFs}px ${zhFont}`
        ctx.fillStyle = subColor
        ctx.fillText(subtitle.trim(), pad + 56, h * 0.56)
      }

      if (brand.trim()) {
        ctx.font = `600 34px ${zhFont}`
        ctx.fillStyle = 'rgba(255,255,255,0.65)'
        ctx.textBaseline = 'bottom'
        ctx.fillText(brand.trim(), pad + 56, h - pad - 56)
      }
      if (enTagline.trim()) {
        ctx.font = `600 28px Georgia, serif`
        ctx.fillStyle = 'rgba(255,255,255,0.4)'
        ctx.textAlign = 'right'
        ctx.fillText(enTagline.trim().toUpperCase(), w - pad - 56, h - pad - 56)
        ctx.textAlign = 'left'
      }
    }
  }, [activeSpec, accentColor, bgImg, bgTheme, brand, enTagline, preset, showSafeZone, subColor, subtitle, tag, title])

  useEffect(() => {
    renderCanvas(false)
  }, [renderCanvas])

  function handlePickPhoto(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0]
    if (!file) return
    const reader = new FileReader()
    reader.onload = () => {
      const img = new Image()
      img.onload = () => {
        setBgImg(img)
        setBgFileName(file.name)
      }
      img.src = String(reader.result || '')
    }
    reader.readAsDataURL(file)
  }

  async function handleAICopy() {
    if (!topic.trim() && !script.trim()) {
      onNotify?.({ kind: 'error', title: '提示', message: '请先输入主题或文案摘要' })
      return
    }
    setGeneratingCopy(true)
    try {
      const res = await app()?.GenerateCoverCopy(topic, script, activeSpec.label)
      if (res) {
        if (res.title) setTitle(res.title)
        if (res.subtitle) setSubtitle(res.subtitle)
        if (res.enTagline) setEnTagline(res.enTagline)
        if (res.tag) setTag(res.tag)
        if (res.brand) setBrand(res.brand)
        onNotify?.({ kind: 'success', title: '封面文案已生成', message: '仅调用文本 LLM，零生图 API 消耗' })
      }
    } catch (e) {
      onNotify?.({ kind: 'error', title: '生成失败', message: String(e) })
    } finally {
      setGeneratingCopy(false)
    }
  }

  async function handleSavePNG() {
    const canvas = canvasRef.current
    if (!canvas) return
    setSaving(true)
    try {
      renderCanvas(true)
      const dataURL = canvas.toDataURL('image/png')
      renderCanvas(false)
      const fileName = `${(title || 'cover').slice(0, 16)}_${preset}.png`
      const res = await app()?.SaveCoverPNG(dataURL, fileName, '')
      if (res?.filePath) {
        setSavedPath(res.filePath)
        onNotify?.({ kind: 'success', title: '封面 PNG 已导出', message: res.fileName })
      }
    } catch (e) {
      renderCanvas(false)
      onNotify?.({ kind: 'error', title: '导出失败', message: String(e) })
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="flex h-full flex-col overflow-hidden bg-[var(--bg-canvas)]">
      {/* Header */}
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[var(--border-hairline)] px-6 py-4">
        <div className="flex items-center gap-2.5">
          <ImageIcon className="h-5 w-5 text-[var(--accent)]" strokeWidth={1.8} />
          <div>
            <h1 className="text-[16px] font-semibold text-[var(--ink-primary)]">封面制作（HTML5 Canvas · 零生图消耗）</h1>
            <p className="text-[11.5px] text-[var(--ink-tertiary)]">
              本地 Canvas 2D 实时排版渲染，复用外部 roy_cover 4:3 安全区版式；可选纯 LLM 生成标题钩子
            </p>
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {envStatus && (
            <span className={`flex items-center gap-1.5 rounded-lg border px-2.5 py-1 text-[11px] ${
              envStatus.found
                ? 'border-[var(--status-green)]/40 bg-[var(--status-green)]/10 text-[var(--status-green)]'
                : 'border-[var(--border-hairline)] bg-[var(--bg-card)] text-[var(--ink-secondary)]'
            }`}>
              <CheckCircle2 className="h-3.5 w-3.5" />
              {envStatus.found ? '已检测到外部 Canvas 封面 Skill' : '内置 Canvas 引擎就绪'}
            </span>
          )}
          <button
            type="button"
            onClick={() => app()?.OpenCoversDir()}
            className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
          >
            <FolderOpen className="h-3.5 w-3.5" />
            打开封面目录
          </button>
          <button
            type="button"
            onClick={handleSavePNG}
            disabled={saving}
            className="apple-btn-primary flex items-center gap-1.5 px-3.5 py-1.5 text-[12px]"
          >
            {saving ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Download className="h-3.5 w-3.5" />}
            导出高清 PNG
          </button>
        </div>
      </div>

      {/* Main split */}
      <div className="grid min-h-0 flex-1 grid-cols-1 gap-5 overflow-y-auto p-6 xl:grid-cols-[380px_minmax(0,1fr)]">
        {/* Left Controls */}
        <div className="space-y-4">
          <div className="apple-card space-y-3 p-4">
            <div className="text-[12.5px] font-semibold text-[var(--ink-primary)]">版式预设</div>
            <div className="space-y-1.5">
              {PRESETS.map((p) => (
                <button
                  key={p.id}
                  type="button"
                  onClick={() => setPreset(p.id)}
                  className={`flex w-full items-center justify-between rounded-lg border px-3 py-2 text-left text-[12px] ${
                    preset === p.id
                      ? 'border-[var(--accent)] bg-[var(--accent-soft)] text-[var(--ink-primary)]'
                      : 'border-[var(--border-hairline)] bg-[var(--bg-canvas)] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                  }`}
                >
                  <span className="font-medium">{p.label}</span>
                  <span className="tabular-nums text-[10.5px] text-[var(--ink-tertiary)]">{p.size}</span>
                </button>
              ))}
            </div>
            {preset === 'h_16x9_safe' && (
              <label className="flex items-center gap-2 pt-1 text-[11.5px] text-[var(--ink-secondary)]">
                <input
                  type="checkbox"
                  checked={showSafeZone}
                  onChange={(e) => setShowSafeZone(e.target.checked)}
                />
                预览 4:3 居中裁切安全框（导出不含参考线）
              </label>
            )}
          </div>

          <div className="apple-card space-y-3 p-4">
            <div className="flex items-center justify-between">
              <div className="text-[12.5px] font-semibold text-[var(--ink-primary)]">AI 生成封面文案（仅消耗 LLM）</div>
              <button
                type="button"
                onClick={handleAICopy}
                disabled={generatingCopy}
                className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11px]"
              >
                {generatingCopy ? <Loader2 className="h-3 w-3 animate-spin" /> : <Sparkles className="h-3 w-3" />}
                生成文案
              </button>
            </div>
            <input
              value={topic}
              onChange={(e) => setTopic(e.target.value)}
              placeholder="输入视频主题（如：早起提升专注力）"
              className="apple-input w-full px-3 py-1.5 text-[12px]"
            />
            <textarea
              value={script}
              onChange={(e) => setScript(e.target.value)}
              rows={2}
              placeholder="可选：粘贴文案摘要，让 LLM 提炼高点击率标题"
              className="apple-input w-full px-3 py-1.5 text-[12px]"
            />
          </div>

          <div className="apple-card space-y-2.5 p-4">
            <div className="text-[12.5px] font-semibold text-[var(--ink-primary)]">文字与配色</div>
            <div>
              <label className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">主大标题（建议 4-7 字）</label>
              <input value={title} onChange={(e) => setTitle(e.target.value)} className="apple-input w-full px-3 py-1.5 text-[12.5px]" />
            </div>
            <div>
              <label className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">副标题钩子</label>
              <input value={subtitle} onChange={(e) => setSubtitle(e.target.value)} className="apple-input w-full px-3 py-1.5 text-[12px]" />
            </div>
            <div className="grid grid-cols-2 gap-2">
              <div>
                <label className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">分类标签</label>
                <input value={tag} onChange={(e) => setTag(e.target.value)} className="apple-input w-full px-3 py-1.5 text-[12px]" />
              </div>
              <div>
                <label className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">品牌角标</label>
                <input value={brand} onChange={(e) => setBrand(e.target.value)} className="apple-input w-full px-3 py-1.5 text-[12px]" />
              </div>
            </div>
            <div>
              <label className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">英文装饰词（竖版/极简卡）</label>
              <input value={enTagline} onChange={(e) => setEnTagline(e.target.value)} className="apple-input w-full px-3 py-1.5 text-[12px]" />
            </div>
            <div className="grid grid-cols-2 gap-2 pt-1">
              <label className="flex items-center justify-between rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-[11.5px]">
                <span>主色</span>
                <input type="color" value={accentColor} onChange={(e) => setAccentColor(e.target.value)} className="h-5 w-7 cursor-pointer bg-transparent" />
              </label>
              <label className="flex items-center justify-between rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-[11.5px]">
                <span>辅色</span>
                <input type="color" value={subColor} onChange={(e) => setSubColor(e.target.value)} className="h-5 w-7 cursor-pointer bg-transparent" />
              </label>
            </div>
          </div>

          <div className="apple-card space-y-2.5 p-4">
            <div className="flex items-center justify-between">
              <span className="text-[12.5px] font-semibold text-[var(--ink-primary)]">背景底图</span>
              {bgImg && (
                <button
                  type="button"
                  onClick={() => {
                    setBgImg(null)
                    setBgFileName('')
                  }}
                  className="text-[11px] text-[var(--ink-tertiary)] hover:text-[var(--ink-primary)]"
                >
                  清除底图
                </button>
              )}
            </div>
            <input ref={fileInputRef} type="file" accept="image/*" onChange={handlePickPhoto} className="hidden" />
            <button
              type="button"
              onClick={() => fileInputRef.current?.click()}
              className="apple-btn-secondary flex w-full items-center justify-center gap-2 py-2 text-[12px]"
            >
              <Upload className="h-3.5 w-3.5" />
              {bgFileName ? `已选：${bgFileName}` : '上传本地底图（可选，不传用渐变）'}
            </button>
            <div className="grid grid-cols-2 gap-1.5">
              {BG_THEMES.map((th) => (
                <button
                  key={th.id}
                  type="button"
                  onClick={() => {
                    setBgImg(null)
                    setBgFileName('')
                    setBgTheme(th.id)
                  }}
                  className={`flex items-center gap-2 rounded-lg border px-2.5 py-1.5 text-[11.5px] ${
                    !bgImg && bgTheme === th.id
                      ? 'border-[var(--accent)] bg-[var(--accent-soft)] text-[var(--ink-primary)]'
                      : 'border-[var(--border-hairline)] bg-[var(--bg-canvas)] text-[var(--ink-secondary)]'
                  }`}
                >
                  <span className="h-3 w-3 rounded-full border border-white/20" style={{ background: th.c2 }} />
                  {th.label}
                </button>
              ))}
            </div>
          </div>
        </div>

        {/* Right Live Preview */}
        <div className="flex flex-col items-center justify-center rounded-2xl border border-[var(--border-hairline)] bg-[var(--bg-card)] p-5">
          <div className="mb-3 flex w-full items-center justify-between text-[11.5px] text-[var(--ink-tertiary)]">
            <span>实时 Canvas 预览 · {activeSpec.label}</span>
            <span className="tabular-nums">{activeSpec.size} PNG</span>
          </div>
          <div className="flex min-h-[360px] w-full flex-1 items-center justify-center overflow-hidden rounded-xl border border-[var(--border-hairline)] bg-black/50 p-3">
            <canvas
              ref={canvasRef}
              className="max-h-[68vh] max-w-full rounded border border-white/10"
            />
          </div>
          {savedPath && (
            <div className="mt-3 w-full truncate rounded-lg border border-[var(--status-green)]/30 bg-[var(--status-green)]/10 px-3 py-1.5 text-[11.5px] text-[var(--status-green)]">
              已保存：{savedPath}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
