import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import {
  BookmarkPlus,
  CheckCircle2,
  Download,
  FolderOpen,
  Image as ImageIcon,
  Loader2,
  Palette,
  Sparkles,
  Trash2,
  Upload,
  Wand2,
} from 'lucide-react'
import { app } from '../api'
import type {
  AnimSkill,
  CopySkill,
  CoverDesignSpec,
  CoverMotifID,
  CoverPresetID,
  CoverSkillEnvStatus,
  CoverTemplate,
} from '../types'

interface CoverStudioProps {
  onNotify?: (t: { kind: 'success' | 'error' | 'info'; title: string; message: string }) => void
}

interface PresetSpec {
  id: CoverPresetID
  label: string
  shortLabel: string
  aspect: '16:9' | '3:4'
  size: string
  w: number
  h: number
  defaults: Partial<CoverDesignSpec>
}

const PRESETS: PresetSpec[] = [
  {
    id: 'h_16x9_safe',
    label: '横版 16:9 · 4:3 安全区红标',
    shortLabel: '安全区红标',
    aspect: '16:9',
    size: '1920×1080',
    w: 1920,
    h: 1080,
    defaults: {
      bg1: '#090b10', bg2: '#230d12', bg3: '#090b10',
      accentColor: '#B41515', titleColor: '#B41515', strokeColor: '#FFFFFF', subColor: '#FFDE00',
      motif: 'glow', titleAlign: 'left', strokeWidth: 18, watermarkText: '',
    },
  },
  {
    id: 'h_16x9_cinema',
    label: '横版 16:9 · 电影宽屏居中',
    shortLabel: '电影宽屏',
    aspect: '16:9',
    size: '1920×1080',
    w: 1920,
    h: 1080,
    defaults: {
      bg1: '#0b0e14', bg2: '#1b2434', bg3: '#06080c',
      accentColor: '#EAB308', titleColor: '#FFFFFF', strokeColor: '#000000', subColor: '#FDE047',
      motif: 'filmbars', titleAlign: 'center', strokeWidth: 8, watermarkText: 'FILM',
    },
  },
  {
    id: 'h_16x9_vs_split',
    label: '横版 16:9 · 斜切对比对撞',
    shortLabel: '斜切对比',
    aspect: '16:9',
    size: '1920×1080',
    w: 1920,
    h: 1080,
    defaults: {
      bg1: '#0d111a', bg2: '#1e1b4b', bg3: '#4c0519',
      accentColor: '#F43F5E', titleColor: '#FFFFFF', strokeColor: '#000000', subColor: '#38BDF8',
      motif: 'diagonal', titleAlign: 'left', strokeWidth: 10, watermarkText: 'VS',
    },
  },
  {
    id: 'h_16x9_tech_grid',
    label: '横版 16:9 · 科技网格 HUD',
    shortLabel: '科技 HUD',
    aspect: '16:9',
    size: '1920×1080',
    w: 1920,
    h: 1080,
    defaults: {
      bg1: '#040914', bg2: '#0c2340', bg3: '#05101e',
      accentColor: '#06B6D4', titleColor: '#FFFFFF', strokeColor: '#040914', subColor: '#22D3EE',
      motif: 'grid', titleAlign: 'left', strokeWidth: 6, watermarkText: 'AI',
    },
  },
  {
    id: 'v_3x4_red',
    label: '竖版 3:4 · 冲击红标',
    shortLabel: '冲击红标',
    aspect: '3:4',
    size: '1242×1660',
    w: 1242,
    h: 1660,
    defaults: {
      bg1: '#160507', bg2: '#3b0b11', bg3: '#0b090c',
      accentColor: '#B41515', titleColor: '#DC2626', strokeColor: '#FFFFFF', subColor: '#FFDE00',
      motif: 'frame', titleAlign: 'left', strokeWidth: 18, watermarkText: '',
    },
  },
  {
    id: 'v_3x4_magazine',
    label: '竖版 3:4 · 杂志刊号水印',
    shortLabel: '杂志刊号',
    aspect: '3:4',
    size: '1242×1660',
    w: 1242,
    h: 1660,
    defaults: {
      bg1: '#1b1815', bg2: '#2d261f', bg3: '#141210',
      accentColor: '#D97706', titleColor: '#FAF5EB', strokeColor: '#141210', subColor: '#FBBF24',
      motif: 'dots', titleAlign: 'left', strokeWidth: 4, watermarkText: '01',
    },
  },
  {
    id: 'v_3x4_yellow_bold',
    label: '竖版 3:4 · 黄黑大字报',
    shortLabel: '黄黑大字报',
    aspect: '3:4',
    size: '1242×1660',
    w: 1242,
    h: 1660,
    defaults: {
      bg1: '#0a0a0b', bg2: '#1a1812', bg3: '#050506',
      accentColor: '#FACC15', titleColor: '#FACC15', strokeColor: '#000000', subColor: '#FFFFFF',
      motif: 'stripes', titleAlign: 'left', strokeWidth: 14, watermarkText: 'TOP',
    },
  },
  {
    id: 'v_minimal_card',
    label: '竖版 3:4 · 极简干货卡',
    shortLabel: '极简干货卡',
    aspect: '3:4',
    size: '1080×1440',
    w: 1080,
    h: 1440,
    defaults: {
      bg1: '#0b1020', bg2: '#162447', bg3: '#090d16',
      accentColor: '#3B82F6', titleColor: '#FFFFFF', strokeColor: '#000000', subColor: '#93C5FD',
      motif: 'frame', titleAlign: 'left', strokeWidth: 0, watermarkText: 'NOTE',
    },
  },
]

const COLOR_PALETTES = [
  { id: 'crimson', label: '黑红爆款', bg1: '#090b10', bg2: '#2d0a10', bg3: '#0a0a0d', accentColor: '#DC2626', titleColor: '#DC2626', strokeColor: '#FFFFFF', subColor: '#FFDE00' },
  { id: 'ocean', label: '深海青蓝', bg1: '#040914', bg2: '#0f2c4c', bg3: '#07111e', accentColor: '#06B6D4', titleColor: '#FFFFFF', strokeColor: '#040914', subColor: '#38BDF8' },
  { id: 'gold', label: '黑金奢华', bg1: '#0c0a08', bg2: '#2b2011', bg3: '#090806', accentColor: '#D97706', titleColor: '#FDE68A', strokeColor: '#0c0a08', subColor: '#F59E0B' },
  { id: 'alert', label: '黄黑警示', bg1: '#0a0a0a', bg2: '#1f1d14', bg3: '#050505', accentColor: '#FACC15', titleColor: '#FACC15', strokeColor: '#000000', subColor: '#FFFFFF' },
  { id: 'paper', label: '暖纸治愈', bg1: '#231f1a', bg2: '#3f3529', bg3: '#1c1814', accentColor: '#E07A5F', titleColor: '#FAF3E7', strokeColor: '#1c1814', subColor: '#F2CC8F' },
  { id: 'cyber', label: '赛博紫青', bg1: '#090517', bg2: '#25104b', bg3: '#061523', accentColor: '#A855F7', titleColor: '#FFFFFF', strokeColor: '#090517', subColor: '#22D3EE' },
]

const MOTIFS: { id: CoverMotifID; label: string }[] = [
  { id: 'none', label: '纯净' },
  { id: 'glow', label: '光晕' },
  { id: 'grid', label: '网格' },
  { id: 'dots', label: '波点' },
  { id: 'stripes', label: '斜纹' },
  { id: 'diagonal', label: '对撞斜切' },
  { id: 'filmbars', label: '电影黑边' },
  { id: 'frame', label: '极简细框' },
]

const BUILTIN_COVER_SKILLS: { id: string; name: string; rules: string }[] = [
  {
    id: 'ctr-bold',
    name: '爆款点击率大字报',
    rules: '标题4-6字直击痛点或反常识，高对比撞色（红白/黄黑），粗描边确保手机小屏一眼看清，弱化复杂背景纹样。',
  },
  {
    id: 'xhs-editorial',
    name: '小红书高级杂志风',
    rules: '克制低饱和配色（最多3色），大量留白，左上/右下配刊号或大号水印数字，标题清爽干练不压迫，副标精致点睛。',
  },
  {
    id: 'tech-hud',
    name: '科技赛博信息卡',
    rules: '深蓝/玄黑底搭配青蓝或荧光紫点缀，使用 grid 网格纹样，标题锐利无多余描边，适合 AI/效率/数码科普。',
  },
  {
    id: 'cinema-contrast',
    name: '电影反差叙事感',
    rules: '深沉电影感色调（黑金/青橙/深绯），配合 filmbars 上下黑边或 diagonal 对撞构图，居中大标题制造大片悬念。',
  },
  {
    id: 'apple-minimal',
    name: '极简留白高级感',
    rules: '极致干净渐变与细边框，零夸张粗描边，字重层级分明，适合个人IP、观点口播与高客单商业内容。',
  },
]

const DEFAULT_SPEC: CoverDesignSpec = {
  preset: 'h_16x9_safe',
  bg1: '#090b10',
  bg2: '#230d12',
  bg3: '#090b10',
  accentColor: '#B41515',
  titleColor: '#B41515',
  strokeColor: '#FFFFFF',
  subColor: '#FFDE00',
  motif: 'glow',
  titleAlign: 'left',
  titleScale: 100,
  strokeWidth: 18,
  watermarkText: '',
  title: '别再盲目努力',
  subtitle: '普通人破局的3个反常识习惯',
  enTagline: 'STOP WORKING BLINDLY',
  tag: '认知觉醒',
  brand: 'MochiClip 干货',
}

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

function fitFontSize(
  ctx: CanvasRenderingContext2D,
  text: string,
  family: string,
  weight: string,
  start: number,
  min: number,
  maxW: number,
): number {
  let fs = start
  while (fs > min) {
    ctx.font = `${weight} ${fs}px ${family}`
    if (ctx.measureText(text).width <= maxW) break
    fs -= 5
  }
  return fs
}

function drawMotif(ctx: CanvasRenderingContext2D, motif: string, w: number, h: number, accent: string) {
  ctx.save()
  switch (motif) {
    case 'glow': {
      const rg = ctx.createRadialGradient(w * 0.72, h * 0.34, 20, w * 0.72, h * 0.34, Math.max(w, h) * 0.45)
      rg.addColorStop(0, `${accent}55`)
      rg.addColorStop(1, 'rgba(0,0,0,0)')
      ctx.fillStyle = rg
      ctx.fillRect(0, 0, w, h)
      break
    }
    case 'grid': {
      const step = Math.round(Math.min(w, h) / 14)
      ctx.strokeStyle = 'rgba(255,255,255,0.07)'
      ctx.lineWidth = 2
      for (let x = 0; x <= w; x += step) {
        ctx.beginPath()
        ctx.moveTo(x, 0)
        ctx.lineTo(x, h)
        ctx.stroke()
      }
      for (let y = 0; y <= h; y += step) {
        ctx.beginPath()
        ctx.moveTo(0, y)
        ctx.lineTo(w, y)
        ctx.stroke()
      }
      const rg = ctx.createRadialGradient(w * 0.8, h * 0.25, 10, w * 0.8, h * 0.25, w * 0.5)
      rg.addColorStop(0, `${accent}38`)
      rg.addColorStop(1, 'rgba(0,0,0,0)')
      ctx.fillStyle = rg
      ctx.fillRect(0, 0, w, h)
      break
    }
    case 'dots': {
      const step = Math.round(Math.min(w, h) / 18)
      ctx.fillStyle = 'rgba(255,255,255,0.09)'
      for (let x = step / 2; x < w; x += step) {
        for (let y = step / 2; y < h; y += step) {
          ctx.beginPath()
          ctx.arc(x, y, 3, 0, Math.PI * 2)
          ctx.fill()
        }
      }
      break
    }
    case 'stripes': {
      ctx.strokeStyle = `${accent}24`
      ctx.lineWidth = 18
      for (let i = -h; i < w + h; i += 64) {
        ctx.beginPath()
        ctx.moveTo(i, 0)
        ctx.lineTo(i - h * 0.6, h)
        ctx.stroke()
      }
      break
    }
    case 'diagonal': {
      ctx.fillStyle = `${accent}32`
      ctx.beginPath()
      ctx.moveTo(w * 0.6, 0)
      ctx.lineTo(w, 0)
      ctx.lineTo(w, h)
      ctx.lineTo(w * 0.44, h)
      ctx.closePath()
      ctx.fill()
      ctx.strokeStyle = accent
      ctx.lineWidth = 8
      ctx.beginPath()
      ctx.moveTo(w * 0.6, 0)
      ctx.lineTo(w * 0.44, h)
      ctx.stroke()
      break
    }
    case 'filmbars': {
      const barH = Math.round(h * 0.1)
      ctx.fillStyle = 'rgba(0,0,0,0.88)'
      ctx.fillRect(0, 0, w, barH)
      ctx.fillRect(0, h - barH, w, barH)
      ctx.fillStyle = `${accent}99`
      ctx.fillRect(0, barH, w, 3)
      ctx.fillRect(0, h - barH - 3, w, 3)
      break
    }
    case 'frame': {
      ctx.strokeStyle = 'rgba(255,255,255,0.22)'
      ctx.lineWidth = 6
      ctx.strokeRect(42, 42, w - 84, h - 84)
      break
    }
    default:
      break
  }
  ctx.restore()
}

function drawTextStyled(
  ctx: CanvasRenderingContext2D,
  text: string,
  x: number,
  y: number,
  fill: string,
  stroke: string,
  strokeW: number,
) {
  ctx.lineJoin = 'round'
  ctx.miterLimit = 2
  if (strokeW > 0 && stroke) {
    ctx.lineWidth = strokeW
    ctx.strokeStyle = stroke
    ctx.strokeText(text, x, y)
  }
  ctx.fillStyle = fill
  ctx.fillText(text, x, y)
}

export function CoverStudio({ onNotify }: CoverStudioProps) {
  const canvasRef = useRef<HTMLCanvasElement | null>(null)
  const fileInputRef = useRef<HTMLInputElement | null>(null)

  const [spec, setSpec] = useState<CoverDesignSpec>(DEFAULT_SPEC)
  const [aspectFilter, setAspectFilter] = useState<'all' | '16:9' | '3:4'>('all')
  const [bgImg, setBgImg] = useState<HTMLImageElement | null>(null)
  const [bgFileName, setBgFileName] = useState('')
  const [showSafeZone, setShowSafeZone] = useState(true)

  // AI Skill-driven design controls
  const [topic, setTopic] = useState('')
  const [script, setScript] = useState('')
  const [videoStyle, setVideoStyle] = useState('')
  const [colorHint, setColorHint] = useState('')
  const [selectedSkillKey, setSelectedSkillKey] = useState(BUILTIN_COVER_SKILLS[0].id)
  const [keepCopy, setKeepCopy] = useState(false)
  const [generatingDesign, setGeneratingDesign] = useState(false)
  const [designNote, setDesignNote] = useState('')

  // External & user skills + saved cover templates
  const [animSkills, setAnimSkills] = useState<AnimSkill[]>([])
  const [copySkills, setCopySkills] = useState<CopySkill[]>([])
  const [savedTemplates, setSavedTemplates] = useState<CoverTemplate[]>([])
  const [saveOpen, setSaveOpen] = useState(false)
  const [tplName, setTplName] = useState('')
  const [tplCategory, setTplCategory] = useState('自定义')

  const [savingPNG, setSavingPNG] = useState(false)
  const [savedPath, setSavedPath] = useState('')
  const [envStatus, setEnvStatus] = useState<CoverSkillEnvStatus | null>(null)

  const activePreset = useMemo(
    () => PRESETS.find((p) => p.id === spec.preset) || PRESETS[0],
    [spec.preset],
  )

  const filteredPresets = useMemo(
    () => (aspectFilter === 'all' ? PRESETS : PRESETS.filter((p) => p.aspect === aspectFilter)),
    [aspectFilter],
  )

  const reloadTemplates = useCallback(() => {
    app()?.ListCoverTemplates().then((list) => list && setSavedTemplates(list)).catch(() => {})
  }, [])

  useEffect(() => {
    app()?.DetectCoverSkillEnv('').then(setEnvStatus).catch(() => {})
    app()?.ListAnimSkills().then((s) => s && setAnimSkills(s)).catch(() => {})
    app()?.ListCopySkills().then((s) => s && setCopySkills(s)).catch(() => {})
    reloadTemplates()
  }, [reloadTemplates])

  const patch = <K extends keyof CoverDesignSpec>(key: K, val: CoverDesignSpec[K]) => {
    setSpec((prev) => ({ ...prev, [key]: val }))
  }

  const renderCanvas = useCallback((forExport: boolean) => {
    const canvas = canvasRef.current
    if (!canvas) return
    const { w, h } = activePreset
    canvas.width = w
    canvas.height = h
    const ctx = canvas.getContext('2d')
    if (!ctx) return

    ctx.clearRect(0, 0, w, h)

    // 1. Background (uploaded photo or 3-stop procedural gradient)
    if (bgImg) {
      drawCoverImage(ctx, bgImg, w, h)
    } else {
      const g = ctx.createLinearGradient(0, 0, w, h)
      g.addColorStop(0, spec.bg1 || '#090b10')
      g.addColorStop(0.55, spec.bg2 || '#230d12')
      g.addColorStop(1, spec.bg3 || '#090b10')
      ctx.fillStyle = g
      ctx.fillRect(0, 0, w, h)
    }

    // Vignette
    const vg = ctx.createRadialGradient(w * 0.48, h * 0.46, w * 0.1, w * 0.5, h * 0.5, Math.max(w, h) * 0.72)
    vg.addColorStop(0, bgImg ? 'rgba(0,0,0,0.12)' : 'rgba(0,0,0,0.04)')
    vg.addColorStop(1, 'rgba(0,0,0,0.62)')
    ctx.fillStyle = vg
    ctx.fillRect(0, 0, w, h)

    // 2. Motif layer
    drawMotif(ctx, spec.motif, w, h, spec.accentColor)

    const zhFont = '"Microsoft YaHei", "PingFang SC", "Noto Sans SC", sans-serif'
    const scaleFactor = Math.max(0.75, Math.min(1.25, (spec.titleScale || 100) / 100))

    // Watermark layer
    if (spec.watermarkText.trim()) {
      ctx.save()
      ctx.font = `900 ${Math.round(Math.min(w, h) * 0.46)}px Georgia, serif`
      ctx.fillStyle = 'rgba(255,255,255,0.06)'
      ctx.textAlign = 'right'
      ctx.textBaseline = 'top'
      ctx.fillText(spec.watermarkText.trim().slice(0, 6).toUpperCase(), w - 60, h * 0.04)
      ctx.restore()
    }

    const titleText = spec.title.trim() || '请输入主标题'
    const subText = spec.subtitle.trim()

    // 3. Layout archetypes
    if (spec.preset === 'h_16x9_safe') {
      const barGrad = ctx.createLinearGradient(0, 232, 0, 836)
      barGrad.addColorStop(0, spec.accentColor)
      barGrad.addColorStop(1, spec.accentColor)
      ctx.fillStyle = barGrad
      ctx.beginPath()
      ctx.roundRect(270, 232, 18, 604, 4)
      ctx.fill()

      ctx.fillStyle = '#FFFFFF'
      ctx.fillRect(310, 336, 1000, 5)

      if (spec.brand.trim()) {
        ctx.font = `700 52px ${zhFont}`
        const bw = Math.max(320, Math.min(680, ctx.measureText(spec.brand).width + 80))
        ctx.fillStyle = spec.accentColor
        ctx.beginPath()
        ctx.roundRect(330, 238, bw, 142, 18)
        ctx.fill()
        ctx.fillStyle = '#FFFFFF'
        ctx.textBaseline = 'middle'
        ctx.fillText(spec.brand, 370, 310)
      }

      if (spec.tag.trim()) {
        ctx.font = `700 40px ${zhFont}`
        const tw = ctx.measureText(spec.tag).width + 48
        ctx.fillStyle = 'rgba(0,0,0,0.62)'
        ctx.beginPath()
        ctx.roundRect(1640 - tw, 56, tw, 68, 14)
        ctx.fill()
        ctx.fillStyle = '#FFFFFF'
        ctx.textBaseline = 'middle'
        ctx.fillText(spec.tag, 1640 - tw + 24, 90)
      }

      const tFs = fitFontSize(ctx, titleText, zhFont, '900', Math.round(210 * scaleFactor), 84, 1300)
      ctx.font = `900 ${tFs}px ${zhFont}`
      ctx.textBaseline = 'top'
      drawTextStyled(ctx, titleText, 314, 434, spec.titleColor, spec.strokeColor, spec.strokeWidth)

      if (subText) {
        const sFs = fitFontSize(ctx, subText, zhFont, '800', 86, 40, 1310)
        ctx.font = `800 ${sFs}px ${zhFont}`
        drawTextStyled(ctx, subText, 314, 694, spec.subColor, '#000000', Math.max(6, Math.round(sFs * 0.16)))
      }
    } else if (spec.preset === 'h_16x9_cinema' || spec.preset === 'h_16x9_vs_split' || spec.preset === 'h_16x9_tech_grid') {
      const isCenter = spec.titleAlign === 'center' || spec.preset === 'h_16x9_cinema'
      const xAnchor = isCenter ? w / 2 : 290
      const maxW = isCenter ? 1360 : 1280
      ctx.textAlign = isCenter ? 'center' : 'left'

      // Top tag pill
      if (spec.tag.trim()) {
        ctx.font = `800 38px ${zhFont}`
        const tw = ctx.measureText(spec.tag).width + 52
        const px = isCenter ? w / 2 - tw / 2 : 290
        ctx.fillStyle = spec.accentColor
        ctx.beginPath()
        ctx.roundRect(px, 210, tw, 68, 12)
        ctx.fill()
        ctx.fillStyle = '#0a0a0b'
        ctx.textAlign = 'center'
        ctx.textBaseline = 'middle'
        ctx.fillText(spec.tag, px + tw / 2, 244)
        ctx.textAlign = isCenter ? 'center' : 'left'
      }

      // Main HUD corners for tech preset
      if (spec.preset === 'h_16x9_tech_grid') {
        ctx.strokeStyle = spec.accentColor
        ctx.lineWidth = 6
        const m = 96
        const l = 64
        ctx.beginPath()
        ctx.moveTo(m, m + l); ctx.lineTo(m, m); ctx.lineTo(m + l, m)
        ctx.moveTo(w - m - l, m); ctx.lineTo(w - m, m); ctx.lineTo(w - m, m + l)
        ctx.moveTo(m, h - m - l); ctx.lineTo(m, h - m); ctx.lineTo(m + l, h - m)
        ctx.moveTo(w - m - l, h - m); ctx.lineTo(w - m, h - m); ctx.lineTo(w - m, h - m - l)
        ctx.stroke()
      }

      const tFs = fitFontSize(ctx, titleText, zhFont, '900', Math.round(196 * scaleFactor), 86, maxW)
      ctx.font = `900 ${tFs}px ${zhFont}`
      ctx.textBaseline = 'middle'
      drawTextStyled(ctx, titleText, xAnchor, h * 0.48, spec.titleColor, spec.strokeColor, spec.strokeWidth)

      if (subText) {
        const sFs = fitFontSize(ctx, subText, zhFont, '800', 76, 38, maxW)
        ctx.font = `800 ${sFs}px ${zhFont}`
        drawTextStyled(ctx, subText, xAnchor, h * 0.67, spec.subColor, '#000000', spec.strokeWidth > 0 ? 8 : 0)
      }

      if (spec.enTagline.trim()) {
        ctx.font = `700 34px Georgia, serif`
        ctx.fillStyle = 'rgba(255,255,255,0.52)'
        ctx.fillText(spec.enTagline.trim().toUpperCase(), xAnchor, h * 0.78)
      }
      ctx.textAlign = 'left'
    } else if (spec.preset === 'v_3x4_red' || spec.preset === 'v_3x4_yellow_bold') {
      const btm = ctx.createLinearGradient(0, h * 0.42, 0, h)
      btm.addColorStop(0, 'rgba(0,0,0,0)')
      btm.addColorStop(0.6, 'rgba(0,0,0,0.68)')
      btm.addColorStop(1, 'rgba(0,0,0,0.92)')
      ctx.fillStyle = btm
      ctx.fillRect(0, h * 0.42, w, h * 0.58)

      if (spec.preset === 'v_3x4_yellow_bold') {
        // Bold top caution strip
        ctx.fillStyle = spec.accentColor
        ctx.fillRect(0, 0, w, 128)
        ctx.fillStyle = '#09090b'
        ctx.font = `900 50px ${zhFont}`
        ctx.textBaseline = 'middle'
        ctx.fillText(spec.brand || '必看干货 · 建议收藏', 72, 64)
      }

      if (spec.tag.trim()) {
        ctx.font = `800 44px ${zhFont}`
        const bw = ctx.measureText(spec.tag).width + 64
        ctx.fillStyle = spec.accentColor
        ctx.beginPath()
        ctx.roundRect(78, spec.preset === 'v_3x4_yellow_bold' ? 186 : 92, bw, 84, 14)
        ctx.fill()
        ctx.fillStyle = spec.preset === 'v_3x4_yellow_bold' ? '#09090b' : '#FFFFFF'
        ctx.textBaseline = 'middle'
        ctx.fillText(spec.tag, 110, (spec.preset === 'v_3x4_yellow_bold' ? 186 : 92) + 42)
      }

      const tFs = fitFontSize(ctx, titleText, zhFont, '900', Math.round(182 * scaleFactor), 76, w - 160)
      ctx.font = `900 ${tFs}px ${zhFont}`
      ctx.textBaseline = 'bottom'
      drawTextStyled(ctx, titleText, 80, h - 320, spec.titleColor, spec.strokeColor, spec.strokeWidth)

      if (subText) {
        const sFs = fitFontSize(ctx, subText, zhFont, '800', 62, 34, w - 160)
        ctx.font = `800 ${sFs}px ${zhFont}`
        drawTextStyled(ctx, subText, 82, h - 208, spec.subColor, '#000000', Math.max(6, Math.round(spec.strokeWidth * 0.5)))
      }

      if (spec.enTagline.trim()) {
        ctx.font = `700 38px Georgia, serif`
        ctx.fillStyle = 'rgba(255,255,255,0.62)'
        ctx.fillText(spec.enTagline.trim().toUpperCase(), 82, h - 118)
      }
    } else if (spec.preset === 'v_3x4_magazine') {
      // Editorial Magazine Cover
      ctx.strokeStyle = 'rgba(255,255,255,0.28)'
      ctx.lineWidth = 4
      ctx.strokeRect(56, 56, w - 112, h - 112)

      ctx.font = `700 42px Georgia, serif`
      ctx.fillStyle = spec.subColor
      ctx.textBaseline = 'top'
      ctx.fillText((spec.brand || 'ISSUE / NO.01').toUpperCase(), 108, 112)

      ctx.fillStyle = spec.accentColor
      ctx.fillRect(108, 184, 150, 10)

      if (spec.tag.trim()) {
        ctx.font = `800 38px ${zhFont}`
        ctx.fillStyle = 'rgba(255,255,255,0.82)'
        ctx.fillText(`· ${spec.tag}`, 108, 224)
      }

      const tFs = fitFontSize(ctx, titleText, zhFont, '900', Math.round(160 * scaleFactor), 68, w - 216)
      ctx.font = `900 ${tFs}px ${zhFont}`
      ctx.textBaseline = 'top'
      drawTextStyled(ctx, titleText, 108, h * 0.56, spec.titleColor, spec.strokeColor, spec.strokeWidth)

      if (subText) {
        const sFs = fitFontSize(ctx, subText, zhFont, '700', 54, 30, w - 216)
        ctx.font = `700 ${sFs}px ${zhFont}`
        ctx.fillStyle = spec.subColor
        ctx.fillText(subText, 108, h * 0.72)
      }

      if (spec.enTagline.trim()) {
        ctx.font = `600 32px Georgia, serif`
        ctx.fillStyle = 'rgba(255,255,255,0.45)'
        ctx.textBaseline = 'bottom'
        ctx.fillText(spec.enTagline.trim().toUpperCase(), 108, h - 108)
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

      if (spec.tag.trim()) {
        ctx.fillStyle = spec.subColor
        ctx.font = `800 38px ${zhFont}`
        ctx.textBaseline = 'top'
        ctx.fillText(`# ${spec.tag.trim()}`, pad + 56, pad + 64)
      }

      ctx.fillStyle = spec.accentColor
      ctx.fillRect(pad + 56, pad + 148, 130, 10)

      const tFs = fitFontSize(ctx, titleText, zhFont, '900', Math.round(134 * scaleFactor), 62, w - pad * 2 - 112)
      ctx.font = `900 ${tFs}px ${zhFont}`
      ctx.textBaseline = 'top'
      drawTextStyled(ctx, titleText, pad + 56, h * 0.36, spec.titleColor, spec.strokeColor, spec.strokeWidth)

      if (subText) {
        const sFs = fitFontSize(ctx, subText, zhFont, '700', 54, 30, w - pad * 2 - 112)
        ctx.font = `700 ${sFs}px ${zhFont}`
        ctx.fillStyle = spec.subColor
        ctx.fillText(subText, pad + 56, h * 0.56)
      }

      if (spec.brand.trim()) {
        ctx.font = `600 34px ${zhFont}`
        ctx.fillStyle = 'rgba(255,255,255,0.65)'
        ctx.textBaseline = 'bottom'
        ctx.fillText(spec.brand.trim(), pad + 56, h - pad - 56)
      }
      if (spec.enTagline.trim()) {
        ctx.font = `600 28px Georgia, serif`
        ctx.fillStyle = 'rgba(255,255,255,0.42)'
        ctx.textAlign = 'right'
        ctx.textBaseline = 'bottom'
        ctx.fillText(spec.enTagline.trim().toUpperCase(), w - pad - 56, h - pad - 56)
        ctx.textAlign = 'left'
      }
    }

    // Preview-only 4:3 crop safe zone guide for 16:9
    if (!forExport && showSafeZone && activePreset.aspect === '16:9') {
      ctx.save()
      ctx.strokeStyle = 'rgba(59, 130, 246, 0.85)'
      ctx.lineWidth = 4
      ctx.setLineDash([14, 10])
      ctx.strokeRect(240, 2, 1440, 1076)
      ctx.restore()
    }
  }, [activePreset, bgImg, showSafeZone, spec])

  useEffect(() => {
    renderCanvas(false)
  }, [renderCanvas])

  function applyPreset(p: PresetSpec) {
    setSpec((prev) => ({
      ...prev,
      preset: p.id,
      ...(p.defaults as Partial<CoverDesignSpec>),
    }))
  }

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

  function resolveSelectedSkill(): { name: string; rules: string } {
    const bi = BUILTIN_COVER_SKILLS.find((s) => s.id === selectedSkillKey)
    if (bi) return { name: bi.name, rules: bi.rules }
    if (selectedSkillKey.startsWith('anim:')) {
      const sk = animSkills.find((s) => s.id === selectedSkillKey.slice(5))
      if (sk) return { name: sk.name, rules: sk.description + '\n' + (sk.instructions || '') }
    }
    if (selectedSkillKey.startsWith('copy:')) {
      const sk = copySkills.find((s) => s.id === selectedSkillKey.slice(5))
      if (sk) return { name: sk.name, rules: sk.description + '\n' + (sk.systemRule || '') }
    }
    return { name: '默认高点击封面规范', rules: '' }
  }

  async function handleAIDesign() {
    setGeneratingDesign(true)
    setDesignNote('')
    try {
      const sk = resolveSelectedSkill()
      const res = await app()?.GenerateCoverDesign({
        topic: topic.trim() || spec.title,
        script: script.trim(),
        videoStyle: videoStyle.trim(),
        colorHint: colorHint.trim(),
        aspect: activePreset.aspect,
        skillName: sk.name,
        skillRules: sk.rules,
        keepCopy,
      })
      if (res) {
        setSpec((prev) => ({
          ...prev,
          preset: PRESETS.some((p) => p.id === res.preset) ? res.preset : prev.preset,
          bg1: res.bg1 || prev.bg1,
          bg2: res.bg2 || prev.bg2,
          bg3: res.bg3 || prev.bg3,
          accentColor: res.accentColor || prev.accentColor,
          titleColor: res.titleColor || prev.titleColor,
          strokeColor: res.strokeColor || prev.strokeColor,
          subColor: res.subColor || prev.subColor,
          motif: MOTIFS.some((m) => m.id === res.motif) ? res.motif : prev.motif,
          titleAlign: res.titleAlign === 'center' ? 'center' : 'left',
          titleScale: res.titleScale || prev.titleScale,
          strokeWidth: typeof res.strokeWidth === 'number' ? res.strokeWidth : prev.strokeWidth,
          watermarkText: res.watermarkText ?? prev.watermarkText,
          title: keepCopy ? prev.title : res.title || prev.title,
          subtitle: keepCopy ? prev.subtitle : res.subtitle || prev.subtitle,
          enTagline: keepCopy ? prev.enTagline : res.enTagline || prev.enTagline,
          tag: keepCopy ? prev.tag : res.tag || prev.tag,
          brand: keepCopy ? prev.brand : res.brand || prev.brand,
        }))
        if (res.designNote) setDesignNote(res.designNote)
        onNotify?.({ kind: 'success', title: 'AI 封面方案已应用', message: '纯 LLM 生成 Canvas 配色与版式，零生图消耗' })
      }
    } catch (e) {
      onNotify?.({ kind: 'error', title: 'AI 生成失败', message: String(e) })
    } finally {
      setGeneratingDesign(false)
    }
  }

  async function handleSaveTemplate() {
    if (!tplName.trim()) {
      onNotify?.({ kind: 'error', title: '请输入模板名称', message: '保存前需要填写模板名称' })
      return
    }
    try {
      await app()?.SaveCoverTemplate({
        id: '',
        name: tplName.trim(),
        category: tplCategory.trim() || '自定义',
        aspect: activePreset.aspect,
        configJSON: JSON.stringify(spec),
        createdAt: '',
        updatedAt: '',
      })
      setSaveOpen(false)
      setTplName('')
      reloadTemplates()
      onNotify?.({ kind: 'success', title: '已保存为封面模板', message: '随时可在「我的模板」一键套用' })
    } catch (e) {
      onNotify?.({ kind: 'error', title: '保存模板失败', message: String(e) })
    }
  }

  async function handleSavePNG() {
    const canvas = canvasRef.current
    if (!canvas) return
    setSavingPNG(true)
    try {
      renderCanvas(true)
      const dataURL = canvas.toDataURL('image/png')
      renderCanvas(false)
      const fileName = `${(spec.title || 'cover').slice(0, 16)}_${spec.preset}.png`
      const res = await app()?.SaveCoverPNG(dataURL, fileName, '')
      if (res?.filePath) {
        setSavedPath(res.filePath)
        onNotify?.({ kind: 'success', title: '封面 PNG 已导出', message: res.fileName })
      }
    } catch (e) {
      renderCanvas(false)
      onNotify?.({ kind: 'error', title: '导出失败', message: String(e) })
    } finally {
      setSavingPNG(false)
    }
  }

  return (
    <div className="flex h-full flex-col overflow-hidden bg-[var(--bg-canvas)]">
      {/* Header */}
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[var(--border-hairline)] px-6 py-3.5">
        <div className="flex items-center gap-2.5">
          <ImageIcon className="h-5 w-5 text-[var(--accent)]" strokeWidth={1.8} />
          <div>
            <h1 className="text-[15.5px] font-semibold text-[var(--ink-primary)]">封面制作（HTML5 Canvas · 零生图消耗）</h1>
            <p className="text-[11px] text-[var(--ink-tertiary)]">
              8 套内置版式 · AI 遵循设计 Skill 自动配色构图 · 自定义方案可保存为模板复用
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
              {envStatus.found ? '已检测到外部 Canvas Skill' : '内置引擎就绪'}
            </span>
          )}
          <button
            type="button"
            onClick={() => setSaveOpen((v) => !v)}
            className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
          >
            <BookmarkPlus className="h-3.5 w-3.5" />
            存为模板
          </button>
          <button
            type="button"
            onClick={() => app()?.OpenCoversDir()}
            className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
          >
            <FolderOpen className="h-3.5 w-3.5" />
            封面目录
          </button>
          <button
            type="button"
            onClick={handleSavePNG}
            disabled={savingPNG}
            className="apple-btn-primary flex items-center gap-1.5 px-3.5 py-1.5 text-[12px]"
          >
            {savingPNG ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Download className="h-3.5 w-3.5" />}
            导出 PNG
          </button>
        </div>
      </div>

      {/* Inline Save Template Bar */}
      {saveOpen && (
        <div className="flex flex-wrap items-center gap-2 border-b border-[var(--border-hairline)] bg-[var(--bg-card)] px-6 py-2.5">
          <input
            value={tplName}
            onChange={(e) => setTplName(e.target.value)}
            placeholder="输入模板名称（如：科技蓝HUD干货封面）"
            className="apple-input w-72 px-3 py-1.5 text-[12px]"
          />
          <input
            value={tplCategory}
            onChange={(e) => setTplCategory(e.target.value)}
            placeholder="分类（如：科技 / 情感）"
            className="apple-input w-36 px-3 py-1.5 text-[12px]"
          />
          <button type="button" onClick={handleSaveTemplate} className="apple-btn-primary px-3.5 py-1.5 text-[12px]">
            确认保存
          </button>
          <button type="button" onClick={() => setSaveOpen(false)} className="apple-btn-secondary px-3 py-1.5 text-[12px]">
            取消
          </button>
        </div>
      )}

      {/* Main split: left scrollable controls, right pinned viewport-height preview */}
      <div className="grid min-h-0 flex-1 grid-cols-1 gap-5 overflow-hidden p-5 xl:grid-cols-[430px_minmax(0,1fr)]">
        {/* Left Scrollable Controls */}
        <div className="min-h-0 space-y-4 overflow-y-auto pr-1">
          {/* AI Skill-driven Custom Designer */}
          <div className="apple-card space-y-2.5 p-4">
            <div className="flex items-center justify-between gap-2">
              <div className="flex items-center gap-1.5 text-[12.5px] font-semibold text-[var(--ink-primary)]">
                <Wand2 className="h-3.5 w-3.5 text-[var(--accent)]" />
                AI 按 Skill + 配色自定义（零生图）
              </div>
              <label className="flex items-center gap-1 text-[11px] text-[var(--ink-tertiary)]">
                <input type="checkbox" checked={keepCopy} onChange={(e) => setKeepCopy(e.target.checked)} />
                保留现有文案
              </label>
            </div>
            <div>
              <label className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">设计 Skill / 视觉规范</label>
              <select
                value={selectedSkillKey}
                onChange={(e) => setSelectedSkillKey(e.target.value)}
                className="apple-input w-full px-2.5 py-1.5 text-[12px]"
              >
                <optgroup label="内置封面设计 Skill">
                  {BUILTIN_COVER_SKILLS.map((s) => (
                    <option key={s.id} value={s.id}>{s.name}</option>
                  ))}
                </optgroup>
                {animSkills.length > 0 && (
                  <optgroup label="模板库 · 视觉画风 Skill">
                    {animSkills.slice(0, 40).map((s) => (
                      <option key={s.id} value={`anim:${s.id}`}>{s.name}</option>
                    ))}
                  </optgroup>
                )}
                {copySkills.length > 0 && (
                  <optgroup label="模板库 · 文案 Skill">
                    {copySkills.map((s) => (
                      <option key={s.id} value={`copy:${s.id}`}>{s.name}</option>
                    ))}
                  </optgroup>
                )}
              </select>
            </div>
            <div className="grid grid-cols-2 gap-2">
              <input
                value={videoStyle}
                onChange={(e) => setVideoStyle(e.target.value)}
                placeholder="视频风格（如：科技科普/电影感）"
                className="apple-input px-2.5 py-1.5 text-[12px]"
              />
              <input
                value={colorHint}
                onChange={(e) => setColorHint(e.target.value)}
                placeholder="配色（如：深蓝+荧光青）"
                className="apple-input px-2.5 py-1.5 text-[12px]"
              />
            </div>
            <input
              value={topic}
              onChange={(e) => setTopic(e.target.value)}
              placeholder="视频主题（如：早起提升专注力）"
              className="apple-input w-full px-2.5 py-1.5 text-[12px]"
            />
            <textarea
              value={script}
              onChange={(e) => setScript(e.target.value)}
              rows={2}
              placeholder="可选：粘贴文案摘要"
              className="apple-input w-full px-2.5 py-1.5 text-[12px]"
            />
            <button
              type="button"
              onClick={handleAIDesign}
              disabled={generatingDesign}
              className="apple-btn-primary flex w-full items-center justify-center gap-1.5 py-2 text-[12px]"
            >
              {generatingDesign ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Sparkles className="h-3.5 w-3.5" />}
              {generatingDesign ? 'AI 设计配色与排版中…' : 'AI 生成完整封面方案'}
            </button>
            {designNote && (
              <div className="rounded-lg border border-[var(--accent)]/25 bg-[var(--accent-soft)] px-2.5 py-1.5 text-[11px] text-[var(--accent)]">
                设计思路：{designNote}
              </div>
            )}
          </div>

          {/* Built-in Templates (8 presets) */}
          <div className="apple-card space-y-2.5 p-4">
            <div className="flex items-center justify-between">
              <span className="text-[12.5px] font-semibold text-[var(--ink-primary)]">内置版式模板 ({filteredPresets.length})</span>
              <div className="flex gap-1 text-[11px]">
                {(['all', '16:9', '3:4'] as const).map((af) => (
                  <button
                    key={af}
                    type="button"
                    onClick={() => setAspectFilter(af)}
                    className={`rounded-md px-2 py-0.5 ${
                      aspectFilter === af
                        ? 'bg-[var(--accent-soft)] text-[var(--accent)]'
                        : 'text-[var(--ink-tertiary)] hover:text-[var(--ink-primary)]'
                    }`}
                  >
                    {af === 'all' ? '全部' : af}
                  </button>
                ))}
              </div>
            </div>
            <div className="grid grid-cols-2 gap-2">
              {filteredPresets.map((p) => (
                <button
                  key={p.id}
                  type="button"
                  onClick={() => applyPreset(p)}
                  className={`flex flex-col gap-1 rounded-xl border p-2 text-left ${
                    spec.preset === p.id
                      ? 'border-[var(--accent)] bg-[var(--accent-soft)]'
                      : 'border-[var(--border-hairline)] bg-[var(--bg-canvas)] hover:border-[var(--border-strong)]'
                  }`}
                >
                  <div
                    className="flex h-10 w-full items-center justify-center rounded-md border border-white/10 text-[10px] font-bold tracking-wider"
                    style={{
                      background: `linear-gradient(135deg, ${p.defaults.bg1}, ${p.defaults.bg2})`,
                      color: p.defaults.titleColor,
                    }}
                  >
                    <span className="rounded bg-black/35 px-1.5 py-0.5">{p.shortLabel}</span>
                  </div>
                  <div className="flex items-center justify-between text-[11px]">
                    <span className="truncate font-medium text-[var(--ink-primary)]">{p.shortLabel}</span>
                    <span className="tabular-nums text-[10px] text-[var(--ink-tertiary)]">{p.aspect}</span>
                  </div>
                </button>
              ))}
            </div>
            {activePreset.aspect === '16:9' && (
              <label className="flex items-center gap-2 pt-0.5 text-[11px] text-[var(--ink-secondary)]">
                <input type="checkbox" checked={showSafeZone} onChange={(e) => setShowSafeZone(e.target.checked)} />
                显示 4:3 居中裁切安全框（导出不含参考线）
              </label>
            )}
          </div>

          {/* Saved Custom Templates */}
          {savedTemplates.length > 0 && (
            <div className="apple-card space-y-2.5 p-4">
              <div className="text-[12.5px] font-semibold text-[var(--ink-primary)]">我的自定义模板 ({savedTemplates.length})</div>
              <div className="grid grid-cols-2 gap-2">
                {savedTemplates.map((t) => {
                  let parsed: Partial<CoverDesignSpec> = {}
                  try {
                    parsed = JSON.parse(t.configJSON) as Partial<CoverDesignSpec>
                  } catch {}
                  return (
                    <div
                      key={t.id}
                      className="group relative flex flex-col gap-1 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-2 hover:border-[var(--accent)]"
                    >
                      <button
                        type="button"
                        onClick={() => {
                          setSpec((prev) => ({ ...prev, ...parsed }))
                          onNotify?.({ kind: 'info', title: '已套用模板', message: t.name })
                        }}
                        className="text-left"
                      >
                        <div
                          className="flex h-9 w-full items-center justify-center rounded-md border border-white/10 text-[10px] font-bold"
                          style={{
                            background: `linear-gradient(135deg, ${parsed.bg1 || '#111'}, ${parsed.bg2 || '#222'})`,
                            color: parsed.titleColor || '#fff',
                          }}
                        >
                          {parsed.title?.slice(0, 5) || t.aspect}
                        </div>
                        <div className="mt-1 truncate text-[11px] font-medium text-[var(--ink-primary)]">{t.name}</div>
                        <div className="text-[10px] text-[var(--ink-tertiary)]">{t.category} · {t.aspect}</div>
                      </button>
                      <button
                        type="button"
                        onClick={async () => {
                          await app()?.DeleteCoverTemplate(t.id)
                          reloadTemplates()
                        }}
                        className="absolute right-1.5 top-1.5 rounded bg-black/60 p-1 text-white/80 opacity-0 hover:text-red-400 group-hover:opacity-100"
                        title="删除模板"
                      >
                        <Trash2 className="h-3 w-3" />
                      </button>
                    </div>
                  )
                })}
              </div>
            </div>
          )}

          {/* Colors & Motif */}
          <div className="apple-card space-y-2.5 p-4">
            <div className="flex items-center gap-1.5 text-[12.5px] font-semibold text-[var(--ink-primary)]">
              <Palette className="h-3.5 w-3.5 text-[var(--accent)]" />
              配色方案与纹样
            </div>
            <div className="grid grid-cols-3 gap-1.5">
              {COLOR_PALETTES.map((cp) => (
                <button
                  key={cp.id}
                  type="button"
                  onClick={() =>
                    setSpec((prev) => ({
                      ...prev,
                      bg1: cp.bg1,
                      bg2: cp.bg2,
                      bg3: cp.bg3,
                      accentColor: cp.accentColor,
                      titleColor: cp.titleColor,
                      strokeColor: cp.strokeColor,
                      subColor: cp.subColor,
                    }))
                  }
                  className="flex items-center gap-1.5 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2 py-1.5 text-[11px] hover:border-[var(--accent)]"
                >
                  <span className="h-3 w-3 shrink-0 rounded-full border border-white/20" style={{ background: cp.accentColor }} />
                  <span className="truncate">{cp.label}</span>
                </button>
              ))}
            </div>
            <div className="grid grid-cols-4 gap-1.5 pt-1 text-[10.5px]">
              <label className="flex flex-col items-center gap-1 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-1.5">
                <span>背景1</span>
                <input type="color" value={spec.bg1} onChange={(e) => patch('bg1', e.target.value)} className="h-4 w-full cursor-pointer bg-transparent" />
              </label>
              <label className="flex flex-col items-center gap-1 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-1.5">
                <span>背景2</span>
                <input type="color" value={spec.bg2} onChange={(e) => patch('bg2', e.target.value)} className="h-4 w-full cursor-pointer bg-transparent" />
              </label>
              <label className="flex flex-col items-center gap-1 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-1.5">
                <span>标题色</span>
                <input type="color" value={spec.titleColor} onChange={(e) => patch('titleColor', e.target.value)} className="h-4 w-full cursor-pointer bg-transparent" />
              </label>
              <label className="flex flex-col items-center gap-1 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-1.5">
                <span>强调/副</span>
                <input type="color" value={spec.accentColor} onChange={(e) => patch('accentColor', e.target.value)} className="h-4 w-full cursor-pointer bg-transparent" />
              </label>
            </div>
            <div className="flex flex-wrap gap-1.5 pt-1">
              {MOTIFS.map((m) => (
                <button
                  key={m.id}
                  type="button"
                  onClick={() => patch('motif', m.id)}
                  className={`rounded-md border px-2 py-1 text-[11px] ${
                    spec.motif === m.id
                      ? 'border-[var(--accent)] bg-[var(--accent-soft)] text-[var(--accent)]'
                      : 'border-[var(--border-hairline)] bg-[var(--bg-canvas)] text-[var(--ink-secondary)]'
                  }`}
                >
                  {m.label}
                </button>
              ))}
            </div>
          </div>

          {/* Copy & Fine-tune */}
          <div className="apple-card space-y-2.5 p-4">
            <div className="text-[12.5px] font-semibold text-[var(--ink-primary)]">文字与微调</div>
            <input value={spec.title} onChange={(e) => patch('title', e.target.value)} placeholder="主标题" className="apple-input w-full px-3 py-1.5 text-[12.5px]" />
            <input value={spec.subtitle} onChange={(e) => patch('subtitle', e.target.value)} placeholder="副标题钩子" className="apple-input w-full px-3 py-1.5 text-[12px]" />
            <div className="grid grid-cols-2 gap-2">
              <input value={spec.tag} onChange={(e) => patch('tag', e.target.value)} placeholder="分类标签" className="apple-input px-2.5 py-1.5 text-[12px]" />
              <input value={spec.brand} onChange={(e) => patch('brand', e.target.value)} placeholder="品牌角标" className="apple-input px-2.5 py-1.5 text-[12px]" />
            </div>
            <div className="grid grid-cols-2 gap-2">
              <input value={spec.enTagline} onChange={(e) => patch('enTagline', e.target.value)} placeholder="英文装饰词" className="apple-input px-2.5 py-1.5 text-[12px]" />
              <input value={spec.watermarkText} onChange={(e) => patch('watermarkText', e.target.value)} placeholder="背景大水印（如 01/AI）" className="apple-input px-2.5 py-1.5 text-[12px]" />
            </div>
            <div className="grid grid-cols-2 gap-3 pt-1 text-[11px] text-[var(--ink-secondary)]">
              <label className="space-y-1">
                <div className="flex justify-between"><span>字号缩放</span><span className="tabular-nums">{spec.titleScale}%</span></div>
                <input type="range" min={75} max={125} value={spec.titleScale} onChange={(e) => patch('titleScale', Number(e.target.value))} className="apple-slider w-full" />
              </label>
              <label className="space-y-1">
                <div className="flex justify-between"><span>描边粗细</span><span className="tabular-nums">{spec.strokeWidth}px</span></div>
                <input type="range" min={0} max={24} value={spec.strokeWidth} onChange={(e) => patch('strokeWidth', Number(e.target.value))} className="apple-slider w-full" />
              </label>
            </div>
            <div className="flex items-center gap-2 pt-1">
              <input ref={fileInputRef} type="file" accept="image/*" onChange={handlePickPhoto} className="hidden" />
              <button
                type="button"
                onClick={() => fileInputRef.current?.click()}
                className="apple-btn-secondary flex flex-1 items-center justify-center gap-1.5 py-1.5 text-[11.5px]"
              >
                <Upload className="h-3.5 w-3.5" />
                <span className="truncate">{bgFileName ? `底图：${bgFileName}` : '上传本地底图（可选）'}</span>
              </button>
              {bgImg && (
                <button
                  type="button"
                  onClick={() => {
                    setBgImg(null)
                    setBgFileName('')
                  }}
                  className="text-[11px] text-[var(--ink-tertiary)] hover:text-[var(--ink-primary)]"
                >
                  清除
                </button>
              )}
            </div>
          </div>
        </div>

        {/* Right Pinned Preview — vertically centered without excess black void */}
        <div className="flex min-h-0 flex-col rounded-2xl border border-[var(--border-hairline)] bg-[var(--bg-card)] p-4">
          <div className="mb-2.5 flex items-center justify-between text-[11.5px] text-[var(--ink-tertiary)]">
            <span>实时 Canvas 预览 · {activePreset.label}</span>
            <span className="tabular-nums">{activePreset.size} PNG</span>
          </div>
          <div className="flex min-h-0 flex-1 items-center justify-center overflow-hidden rounded-xl border border-[var(--border-hairline)] bg-black/50 p-4">
            <canvas
              ref={canvasRef}
              className="max-h-full max-w-full rounded border border-white/10"
            />
          </div>
          {savedPath && (
            <div className="mt-2.5 truncate rounded-lg border border-[var(--status-green)]/30 bg-[var(--status-green)]/10 px-3 py-1.5 text-[11.5px] text-[var(--status-green)]">
              已导出：{savedPath}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
