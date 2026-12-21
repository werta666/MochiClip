import { useEffect, useRef, useState } from 'react'
import {
  AlertCircle,
  BookmarkPlus,
  Clapperboard,
  Code2,
  Film,
  Flame,
  FolderOpen,
  Image as ImageIcon,
  LayoutTemplate,
  Loader2,
  Music2,
  Play,
  Plus,
  Scissors,
  Sparkles,
  Square,
  Trash2,
  Volume2,
  Wand2,
} from 'lucide-react'
import { app, onEvent } from '../api'
import { AIVideoStudioPanel } from '../components/AIVideoStudioPanel'
import { AppleSelect } from '../components/AppleSelect'
import { PhonePreview } from '../components/PhonePreview'
import { PostStudioPanel } from '../components/PostStudioPanel'
import { ViralScoreModal } from '../components/ViralScoreModal'
import { VisualSkillPicker } from '../components/VisualSkillPicker'
import type {
  AnimPreset,
  AnimSkill,
  AppSettings,
  AppToast,
  BGMTrack,
  CopySkill,
  CreationHistoryDTO,
  MediaEnv,
  MediaModel,
  PostDTO,
  ProgressEvent,
  SafeZone,
  ScenePlan,
  StudioTemplateMode,
  VideoCloneBlueprint,
  VideoTemplate,
  VoiceOption,
} from '../types'

interface StudioProps {
  settings: AppSettings
  mediaEnv: MediaEnv | null
  injectedAudioPath?: string
  onConsumeInjectedAudio?: () => void
  injectedTemplateID?: string
  onConsumeInjectedTemplate?: () => void
  injectedTopic?: string
  onConsumeInjectedTopic?: () => void
  injectedScript?: string
  onConsumeInjectedScript?: () => void
  injectedHistory?: CreationHistoryDTO | null
  onConsumeInjectedHistory?: () => void
  injectedClone?: { target: 'ai_video' | 'studio'; blueprint: VideoCloneBlueprint } | null
  onConsumeInjectedClone?: () => void
  onGoTemplates: () => void
  onGoSettings: () => void
  onGoLibrary?: () => void
  onNotify?: (t: Omit<AppToast, 'id'>) => void
  onVideoCreated: (videoID: string) => void
  onPostCreated: (post: PostDTO) => void
}

const STYLES = ['口播干货', '种草安利', '故事叙事', '热门科普']

const TEMPLATE_MODES: { id: StudioTemplateMode; label: string; icon: typeof Film; hint: string }[] = [
  { id: 'template_run', label: '按模板生成', icon: LayoutTemplate, hint: '纯模板套用 + 配音/音频融合（含极简音频配图与声波模板）' },
  { id: 'stock_mix', label: '语义素材混剪', icon: Film, hint: 'Pexels/Pixabay 按分镜匹配 + 自动剪辑' },
  { id: 'web_anim', label: '网页动画成片', icon: Code2, hint: '按所选视觉/动画 Skill 与真实音频时间轴由 AI 定制每段画面' },
  { id: 'ai_video', label: 'AI 视频成片', icon: Clapperboard, hint: '主题到分镜、资产图、连贯衔接批量生视频与自动拼接' },
  { id: 'post_studio', label: '爆款图文工坊', icon: ImageIcon, hint: 'GitHub 顶级 Skill 润色 + 生图 Prompt' },
]

export function Studio({
  settings,
  mediaEnv,
  injectedAudioPath,
  onConsumeInjectedAudio,
  injectedTemplateID,
  onConsumeInjectedTemplate,
  injectedTopic,
  onConsumeInjectedTopic,
  injectedScript,
  onConsumeInjectedScript,
  injectedHistory,
  onConsumeInjectedHistory,
  injectedClone,
  onConsumeInjectedClone,
  onGoTemplates,
  onGoSettings,
  onGoLibrary,
  onNotify,
  onVideoCreated,
  onPostCreated,
}: StudioProps) {
  const [templateMode, setTemplateMode] = useState<StudioTemplateMode>('stock_mix')
  const [templates, setTemplates] = useState<VideoTemplate[]>([])
  const [selectedTplID, setSelectedTplID] = useState('')
  const [batchTopicsText, setBatchTopicsText] = useState('')
  const [animSkills, setAnimSkills] = useState<AnimSkill[]>([])
  const [animSkillID, setAnimSkillID] = useState('papercraft-diorama')
  const [copySkills, setCopySkills] = useState<CopySkill[]>([])
  const [copySkillID, setCopySkillID] = useState('')
  const [topic, setTopic] = useState('')
  const [style, setStyle] = useState('口播干货')
  const [targetDuration, setTargetDuration] = useState('45')
  const [language, setLanguage] = useState('zh-CN')

  const [script, setScript] = useState('')
  const [scenes, setScenes] = useState<ScenePlan[]>([])
  const [douyinTitle, setDouyinTitle] = useState('')
  const [douyinTags, setDouyinTags] = useState<string[]>([])
  const [xhsTitle, setXhsTitle] = useState('')
  const [xhsBody, setXhsBody] = useState('')
  const [xhsTags, setXhsTags] = useState<string[]>([])

  // Audio (AI TTS vs Dropped External Audio + Auto Silence Trim)
  const [audioMode, setAudioMode] = useState<'tts' | 'file'>('tts')
  const [externalAudioPath, setExternalAudioPath] = useState('')
  const [autoTrimSilence, setAutoTrimSilence] = useState(true)
  const [voices, setVoices] = useState<VoiceOption[]>([])
  const [voice, setVoice] = useState(settings.ttsVoice || 'zh-CN-XiaoxiaoNeural')
  const [rateNum, setRateNum] = useState(0)
  const [bgmPath, setBgmPath] = useState('')
  const [bgmVolume, setBgmVolume] = useState(0.28)
  const [bgmLibrary, setBgmLibrary] = useState<BGMTrack[]>([])
  const [editEngine, setEditEngine] = useState<'ffmpeg' | 'jianying'>('ffmpeg')
  const [mixingPreview, setMixingPreview] = useState(false)

  // Mode 1: Stock & Transitions + AI Video multi-model
  const [materialSource, setMaterialSource] = useState<'auto' | 'stock' | 'local' | 'ai_video'>('auto')
  const [transition, setTransition] = useState('fade')
  const [imageModels, setImageModels] = useState<MediaModel[]>([])
  const [videoModels, setVideoModels] = useState<MediaModel[]>([])
  const [selectedVidModelID, setSelectedVidModelID] = useState('')
  const [videoClipDur, setVideoClipDur] = useState('5')
  const [mediaSize, setMediaSize] = useState('720x1280')

  // Mode 2: Web Animation (pure Skill + AI timed generation)
  const [animPresets, setAnimPresets] = useState<AnimPreset[]>([])
  const animStyle = 'llm_custom'
  const [customHTML, setCustomHTML] = useState('')
  const [previewHTML, setPreviewHTML] = useState('')
  const [generatingHTML, setGeneratingHTML] = useState(false)

  // Aspect & Subtitles
  const [aspect, setAspect] = useState(settings.defaultAspect || '9:16')
  const [subtitleEnabled, setSubtitleEnabled] = useState(true)
  const [subtitleSize, setSubtitleSize] = useState(64)
  const [subtitleColor, setSubtitleColor] = useState('#FFFFFF')
  const [safeZone, setSafeZone] = useState<SafeZone>('douyin')

  const [generatingScript, setGeneratingScript] = useState(false)
  const [previewingVoice, setPreviewingVoice] = useState(false)
  const [viralOpen, setViralOpen] = useState(false)
  const [historyID, setHistoryID] = useState('')
  const [aiInjectedProjectID, setAiInjectedProjectID] = useState('')
  const [aiInjectedClone, setAiInjectedClone] = useState<VideoCloneBlueprint | null>(null)
  const [infoBanner, setInfoBanner] = useState('')
  const [errorMsg, setErrorMsg] = useState('')
  const [progress, setProgress] = useState<ProgressEvent | null>(null)
  const [activeTaskID, setActiveTaskID] = useState<string | null>(null)
  const audioRef = useRef<HTMLAudioElement | null>(null)
  const bgmAudioRef = useRef<HTMLAudioElement | null>(null)
  const voiceSampleCacheRef = useRef<{ key: string; url: string }>({ key: '', url: '' })

  useEffect(() => {
    app()?.ListVoices().then((v) => v && setVoices(v)).catch(() => {})
    app()?.GetAnimPresets().then((p) => p && setAnimPresets(p)).catch(() => {})
    app()?.ListAnimSkills().then((s) => {
      if (s && s.length > 0) {
        setAnimSkills(s)
        const webOnly = s.filter((x) => !x.scope || x.scope === 'web_anim' || x.scope === 'both')
        setAnimSkillID((prev) =>
          webOnly.some((x) => x.id === prev)
            ? prev
            : webOnly.find((x) => x.id === 'papercraft-diorama')?.id ||
              webOnly.find((x) => x.id === 'stickman-b1-minimal')?.id ||
              webOnly[0]?.id ||
              prev,
        )
      }
    }).catch(() => {})
    app()?.ListCopySkills().then((s) => s && setCopySkills(s)).catch(() => {})
    app()?.ListBGMTracks().then((b) => b && setBgmLibrary(b)).catch(() => {})
    app()?.ListTemplates().then((t) => {
      if (t && t.length > 0) {
        setTemplates(t)
        setSelectedTplID((prev) => prev || t[0].id)
      }
    }).catch(() => {})
    app()?.ListMediaModels('image').then((ms) => {
      if (ms && ms.length > 0) {
        setImageModels(ms)
      }
    }).catch(() => {})
    app()?.ListMediaModels('video').then((ms) => {
      if (ms && ms.length > 0) {
        setVideoModels(ms)
        const def = ms.find((m) => m.isDefault) || ms[0]
        setSelectedVidModelID(def.id)
        if (def.defaultDurationSec > 0) setVideoClipDur(String(def.defaultDurationSec))
        if (def.defaultSize) setMediaSize(def.defaultSize)
      }
    }).catch(() => {})
  }, [])

  // Receive template selected from Template Library page
  useEffect(() => {
    if (injectedTemplateID) {
      setTemplateMode('template_run')
      setSelectedTplID(injectedTemplateID)
      app()?.ListTemplates().then((t) => t && setTemplates(t)).catch(() => {})
      onConsumeInjectedTemplate?.()
    }
  }, [injectedTemplateID, onConsumeInjectedTemplate])

  // Receive topic selected from Analytics AI ideas or Hot Trends board
  useEffect(() => {
    if (injectedTopic) {
      setTemplateMode((prev) => (prev === 'post_studio' || prev === 'template_run' ? 'stock_mix' : prev))
      setTopic(injectedTopic)
      setInfoBanner(`已填入选题：「${injectedTopic.slice(0, 28)}」，可直接点击「AI 生成分镜文案」`)
      onConsumeInjectedTopic?.()
    }
  }, [injectedTopic, onConsumeInjectedTopic])

  // Receive script/hook injected from Viewpoints or ASR Studio
  useEffect(() => {
    if (injectedScript) {
      setTemplateMode((prev) => (prev === 'post_studio' || prev === 'template_run' ? 'stock_mix' : prev))
      setScript(injectedScript)
      setInfoBanner('已填入文案/钩子内容，可直接调整分镜或一键出片')
      onConsumeInjectedScript?.()
    }
  }, [injectedScript, onConsumeInjectedScript])

  // Receive free Edge-TTS MP3 exported from Voice Studio into "丢音频自动融合" mode
  useEffect(() => {
    if (injectedAudioPath) {
      setAudioMode('file')
      setExternalAudioPath(injectedAudioPath)
      setInfoBanner('已导入配音工坊生成的 MP3 音频，直接选择画面模板即可融合出片')
      onConsumeInjectedAudio?.()
    }
  }, [injectedAudioPath, onConsumeInjectedAudio])

  // Receive history record restore from History page
  useEffect(() => {
    if (!injectedHistory) return
    if (injectedHistory.mode === 'ai_video') {
      setTemplateMode('ai_video')
      setAiInjectedProjectID(injectedHistory.id.replace(/^hist-/, ''))
      onConsumeInjectedHistory?.()
      return
    }
    try {
      const p = JSON.parse(injectedHistory.payloadJSON || '{}')
      const mode = (p.templateMode || injectedHistory.mode || 'stock_mix') as StudioTemplateMode
      setTemplateMode(mode === 'post_studio' ? 'post_studio' : mode)
      setHistoryID(injectedHistory.id)
      if (p.topic) setTopic(p.topic)
      if (p.style) setStyle(p.style)
      if (p.copySkillID) setCopySkillID(p.copySkillID)
      if (p.language) setLanguage(p.language)
      if (p.targetDuration) setTargetDuration(String(p.targetDuration))
      if (typeof p.script === 'string') setScript(p.script)
      if (Array.isArray(p.scenes)) setScenes(p.scenes)
      if (typeof p.douyinTitle === 'string') setDouyinTitle(p.douyinTitle)
      if (Array.isArray(p.douyinTags)) setDouyinTags(p.douyinTags)
      if (typeof p.xhsTitle === 'string') setXhsTitle(p.xhsTitle)
      if (typeof p.xhsBody === 'string') setXhsBody(p.xhsBody)
      if (Array.isArray(p.xhsTags)) setXhsTags(p.xhsTags)
      if (p.audioMode === 'file' || p.audioMode === 'tts') setAudioMode(p.audioMode)
      if (typeof p.externalAudioPath === 'string') setExternalAudioPath(p.externalAudioPath)
      if (typeof p.autoTrimSilence === 'boolean') setAutoTrimSilence(p.autoTrimSilence)
      if (p.voice) setVoice(p.voice)
      if (typeof p.rate === 'string') {
        const parsed = parseInt(p.rate.replace('%', ''), 10)
        if (!Number.isNaN(parsed)) setRateNum(parsed)
      }
      if (typeof p.bgmPath === 'string') setBgmPath(p.bgmPath)
      if (typeof p.bgmVolume === 'number') setBgmVolume(p.bgmVolume)
      if (p.aspect) setAspect(p.aspect)
      if (p.animSkillID) setAnimSkillID(p.animSkillID)
      if (typeof p.customHTML === 'string') {
        setCustomHTML(p.customHTML)
        setPreviewHTML(p.customHTML)
      }
      if (typeof p.subtitleEnabled === 'boolean') setSubtitleEnabled(p.subtitleEnabled)
      if (typeof p.subtitleSize === 'number') setSubtitleSize(p.subtitleSize)
      if (p.subtitleColor) setSubtitleColor(p.subtitleColor)
      if (p.subtitleSafeZone) setSafeZone(p.subtitleSafeZone as SafeZone)
      setInfoBanner(`已恢复历史记录「${injectedHistory.title}」，可修改后重新生成`)
    } catch {
      setErrorMsg('历史记录数据解析失败')
    }
    onConsumeInjectedHistory?.()
  }, [injectedHistory, onConsumeInjectedHistory])

  // Receive AI Clone blueprint from Video Analyzer page
  useEffect(() => {
    if (!injectedClone) return
    if (injectedClone.target === 'ai_video') {
      setTemplateMode('ai_video')
      setAiInjectedClone(injectedClone.blueprint)
      onConsumeInjectedClone?.()
      return
    }
    const rm = injectedClone.blueprint.remake
    const recMode = injectedClone.blueprint.sourceDNA?.recommendedMode
    setTemplateMode(recMode === 'web_anim' ? 'web_anim' : 'stock_mix')
    setHistoryID('')
    setTopic(rm.topic || rm.douyinTitle || '')
    setScript(rm.fullScript || '')
    setDouyinTitle(rm.douyinTitle || '')
    setDouyinTags(rm.douyinTags || [])
    setXhsTitle(rm.xhsTitle || '')
    setXhsTags(rm.xhsTags || [])
    setAspect(rm.aspect === '16:9' ? '16:9' : '9:16')
    setTargetDuration(String(rm.targetDurationSec || 30))
    setScenes(
      (rm.shots || []).map((s) => ({
        text: s.narration || s.onScreenText || '',
        visual_keywords: s.visualKeywords && s.visualKeywords.length > 0 ? s.visualKeywords : [s.videoPrompt.slice(0, 28)],
        duration_hint_sec: s.durationSec || 4,
      })),
    )
    setInfoBanner(`已导入爆款复刻蓝图（${(rm.shots || []).length} 个分镜），可直接配音渲染`)
    onConsumeInjectedClone?.()
  }, [injectedClone, onConsumeInjectedClone])

  const activeTemplate = templates.find((t) => t.id === selectedTplID) || templates[0]
  useEffect(() => {
    if (activeTemplate?.config.subtitleSafeZone) {
      setSafeZone(activeTemplate.config.subtitleSafeZone)
    }
  }, [activeTemplate?.id])
  const activeVideoModel = videoModels.find((m) => m.id === selectedVidModelID) || videoModels[0]
  const vidMinSec = activeVideoModel?.minDurationSec && activeVideoModel.minDurationSec > 0 ? activeVideoModel.minDurationSec : 1
  const vidMaxSec =
    activeVideoModel?.maxDurationSec && activeVideoModel.maxDurationSec > 0
      ? Math.max(vidMinSec, activeVideoModel.maxDurationSec)
      : Math.max(vidMinSec, 30)
  const clampVidDur = (val: number) => Math.max(vidMinSec, Math.min(vidMaxSec, Math.round(val || vidMinSec)))
  const batchTopicList = batchTopicsText
    .split(/\r?\n/)
    .map((s) => s.trim())
    .filter(Boolean)

  useEffect(() => {
    if (bgmAudioRef.current) {
      bgmAudioRef.current.volume = Math.max(0, Math.min(1, bgmVolume))
    }
  }, [bgmVolume])

  useEffect(() => {
    return () => {
      bgmAudioRef.current?.pause()
      audioRef.current?.pause()
    }
  }, [])

  // Refresh live Web Animation HTML preview for template_run (when template is web_anim) or customHTML in web_anim
  useEffect(() => {
    const isTplWebAnim = templateMode === 'template_run' && activeTemplate?.config.templateMode === 'web_anim'
    if (templateMode === 'web_anim') {
      setPreviewHTML(customHTML.trim())
      return
    }
    if (!isTplWebAnim) return
    const styleKey = activeTemplate!.config.animStyle || 'manim_board'
    const titlePreview = batchTopicList[0] || activeTemplate!.name
    const aspectPreview = activeTemplate!.config.aspect || '9:16'
    app()
      ?.GetAnimationPreviewHTML(styleKey, titlePreview, script || topic || activeTemplate?.description || '', aspectPreview)
      .then((html) => html && setPreviewHTML(html))
      .catch(() => {})
  }, [templateMode, customHTML, topic, script, activeTemplate, batchTopicList.length])

  useEffect(() => {
    return onEvent<ProgressEvent>('pipeline:progress', (evt) => {
      setProgress(evt)
      if (evt.status === 'success') {
        setActiveTaskID(null)
        if (evt.videoID) onVideoCreated(evt.videoID)
      } else if (evt.status === 'failed' || evt.status === 'cancelled') {
        setActiveTaskID(null)
        if (evt.status === 'failed') setErrorMsg(evt.error || evt.message)
      }
    })
  }, [onVideoCreated])

  const rateStr = `${rateNum >= 0 ? '+' : ''}${rateNum}%`

  async function handleGenerateScript() {
    if (!topic.trim()) {
      setErrorMsg('请先输入视频主题')
      return
    }
    setErrorMsg('')
    setInfoBanner('')
    setGeneratingScript(true)
    const t0 = performance.now()
    try {
      const plan = await app()?.GenerateScript({
        topic: topic.trim(),
        style,
        mode: templateMode,
        copySkillID: copySkillID || undefined,
        language,
        targetDurationSec: Number(targetDuration) || 45,
        customPrompt: '',
      })
      if (plan) {
        setScript(plan.script)
        setScenes(plan.scenes || [])
        setDouyinTitle(plan.douyin_title || '')
        setDouyinTags(plan.douyin_tags || [])
        setXhsTitle(plan.xhs_title || '')
        setXhsBody(plan.xhs_body || '')
        setXhsTags(plan.xhs_tags || [])
        setInfoBanner(`文案已生成（耗时 ${((performance.now() - t0) / 1000).toFixed(1)}s）`)
        const draftID = historyID || `hist-${Date.now().toString(36)}`
        setHistoryID(draftID)
        app()
          ?.SaveCreationDraft(
            draftID,
            templateMode,
            plan.douyin_title || topic.trim(),
            'draft',
            JSON.stringify({
              templateMode,
              topic: topic.trim(),
              style,
              copySkillID,
              language,
              targetDuration: Number(targetDuration) || 45,
              script: plan.script,
              scenes: plan.scenes || [],
              douyinTitle: plan.douyin_title || '',
              douyinTags: plan.douyin_tags || [],
              xhsTitle: plan.xhs_title || '',
              xhsBody: plan.xhs_body || '',
              xhsTags: plan.xhs_tags || [],
              audioMode,
              externalAudioPath,
              autoTrimSilence,
              voice,
              rate: rateStr,
              bgmPath,
              bgmVolume,
              aspect,
              animSkillID,
              customHTML,
              subtitleEnabled,
              subtitleSize,
              subtitleColor,
              subtitleSafeZone: safeZone,
            }),
          )
          .catch(() => {})
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setGeneratingScript(false)
    }
  }

  async function handleGenerateAnimHTML() {
    if (!topic.trim() && !script.trim()) {
      setErrorMsg('请先填写主题或口播文案，再由 LLM 生成动画网页')
      return
    }
    setErrorMsg('')
    setGeneratingHTML(true)
    try {
      const html = await app()?.GenerateWebAnimationHTML(
        topic.trim() || '创意视觉',
        animPresets.find((p) => p.id === animStyle)?.name || '极简线条像素风',
        script,
        animSkillID,
        aspect,
        Number(targetDuration) || 30,
      )
      if (html) {
        setCustomHTML(html)
        setPreviewHTML(html)
        setInfoBanner('已按当前文案与动画 Skill 生成时间轴预览，直接渲染将沿用该页面')
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setGeneratingHTML(false)
    }
  }

  async function handlePreviewVoice() {
    setErrorMsg('')
    setInfoBanner('')
    setPreviewingVoice(true)
    try {
      const sample = script.trim().slice(0, 48) || topic.trim() || '你好，这是 MochiClip 的配音试听效果。'
      const chosenVoice = voices.find((v) => v.id === voice)
      const provider = chosenVoice?.provider === 'local_sapi' ? 'local_sapi' : settings.ttsProvider
      const res = await app()?.PreviewVoice(sample, provider, voice, rateStr)
      if (res?.fallbackNote) {
        setInfoBanner(res.fallbackNote)
      }
      if (res?.audioURL && audioRef.current) {
        audioRef.current.src = res.audioURL
        await audioRef.current.play()
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setPreviewingVoice(false)
    }
  }

  async function handleToggleMixPreview() {
    if (mixingPreview) {
      bgmAudioRef.current?.pause()
      audioRef.current?.pause()
      setMixingPreview(false)
      return
    }
    if (!bgmPath) return
    setErrorMsg('')
    try {
      const bgmURL = await app()?.GetAudioPreviewURL(bgmPath)
      let vURL = ''
      if (audioMode === 'file' && externalAudioPath) {
        vURL = (await app()?.GetAudioPreviewURL(externalAudioPath)) || ''
      } else {
        const sample = script.trim().slice(0, 40) || topic.trim() || '这是一段人声与背景音乐的混音试听效果。'
        const key = `${voice}|${rateStr}|${sample}`
        if (voiceSampleCacheRef.current.key === key && voiceSampleCacheRef.current.url) {
          vURL = voiceSampleCacheRef.current.url
        } else {
          const res = await app()?.PreviewVoice(sample, settings.ttsProvider, voice, rateStr)
          vURL = res?.audioURL || ''
          voiceSampleCacheRef.current = { key, url: vURL }
        }
      }
      if (bgmURL && bgmAudioRef.current) {
        bgmAudioRef.current.src = bgmURL
        bgmAudioRef.current.loop = true
        bgmAudioRef.current.volume = Math.max(0, Math.min(1, bgmVolume))
        await bgmAudioRef.current.play()
      }
      if (vURL && audioRef.current) {
        audioRef.current.src = vURL
        audioRef.current.volume = 1
        await audioRef.current.play()
      }
      setMixingPreview(true)
    } catch (e) {
      setErrorMsg(String(e))
      setMixingPreview(false)
    }
  }

  function updateScene(idx: number, patch: Partial<ScenePlan>) {
    setScenes((prev) => prev.map((s, i) => (i === idx ? { ...s, ...patch } : s)))
  }

  function addScene() {
    setScenes((prev) => [...prev, { text: '', visual_keywords: ['minimalist aesthetic'], duration_hint_sec: 4 }])
  }

  async function handleSaveCurrentAsTemplate() {
    const mode = templateMode === 'web_anim' ? 'web_anim' : 'stock_mix'
    const saved = await app()?.SaveTemplate({
      id: '',
      name: `${topic.trim().slice(0, 12) || '自定义配方'}模板`,
      category: '自定义',
      description: `从创作台保存 · ${mode} · ${aspect}`,
      accentColor: '#2563EB',
      isBuiltin: false,
      createdAt: '',
      updatedAt: '',
      config: {
        templateMode: mode,
        animStyle: mode === 'web_anim' ? 'manim_board' : animStyle,
        animSkillID,
        aiPageGenerate: mode === 'web_anim',
        customHTML: mode === 'web_anim' ? customHTML : '',
        staticStyle: 'vinyl_wave',
        transition,
        aspect,
        voice,
        rate: rateStr,
        autoTrimSilence,
        bgmVolume,
        subtitleEnabled,
        subtitleSize,
        subtitleColor,
        subtitleSafeZone: safeZone,
        scriptStyle: style,
        targetDuration: Number(targetDuration) || 45,
      },
    })
    if (saved) {
      setInfoBanner(`已存入模板库：「${saved.name}」`)
      app()?.ListTemplates().then((t) => t && setTemplates(t)).catch(() => {})
    }
  }

  async function handleStartRender() {
    if (templateMode === 'post_studio' || templateMode === 'ai_video') return
    if (templateMode === 'template_run') {
      if (!activeTemplate) {
        setErrorMsg('请先在模板库选择或新建一个模板')
        return
      }
      if (batchTopicList.length === 0 && !externalAudioPath) {
        setErrorMsg('请输入至少一个主题（支持多行批量）或导入音频文件')
        return
      }
      setErrorMsg('')
      try {
        const taskID = await app()?.StartBatchTemplateGenerateWithEngine(
          activeTemplate.id,
          batchTopicList,
          externalAudioPath,
          copySkillID,
          safeZone,
          editEngine,
        )
        if (taskID) {
          setActiveTaskID(taskID)
          setProgress({ taskID, stage: 'start', percent: 2, message: `按模板「${activeTemplate.name}」启动队列…`, status: 'running', videoID: '', error: '' })
        }
      } catch (e) {
        setErrorMsg(String(e))
      }
      return
    }
    if (audioMode === 'file' && !externalAudioPath) {
      setErrorMsg('音频融合模式请先选择一个本地音频文件')
      return
    }
    if (audioMode === 'tts' && !topic.trim() && !script.trim()) {
      setErrorMsg('请输入主题或口播文案')
      return
    }
    setErrorMsg('')
    try {
      const nextHistoryID = historyID || `hist-${Date.now().toString(36)}`
      setHistoryID(nextHistoryID)
      const taskID = await app()?.StartGenerate({
        historyID: nextHistoryID,
        templateMode,
        topic: topic.trim() || script.trim().slice(0, 18) || '音频成片',
        style,
        copySkillID: copySkillID || undefined,
        language,
        targetDuration: Number(targetDuration) || 45,
        script,
        scenes,
        douyinTitle,
        douyinTags,
        xhsTitle,
        xhsBody,
        xhsTags,
        audioMode,
        externalAudioPath,
        autoTrimSilence,
        voice,
        rate: rateStr,
        bgmPath,
        bgmVolume,
        aspect,
        editEngine,
        materialSource,
        localMaterialDir: settings.localMaterialDir,
        transition,
        imageModelID: undefined,
        imageSize: materialSource === 'ai_video' ? mediaSize : undefined,
        videoModelID: materialSource === 'ai_video' ? selectedVidModelID : undefined,
        videoClipDurationSec: materialSource === 'ai_video' ? clampVidDur(Number(videoClipDur) || activeVideoModel?.defaultDurationSec || 5) : undefined,
        animStyle: templateMode === 'web_anim' ? 'llm_custom' : animStyle,
        animSkillID: templateMode === 'web_anim' ? animSkillID : undefined,
        aiPageGenerate: templateMode === 'web_anim',
        customHTML: templateMode === 'web_anim' ? customHTML : '',
        animFPS: 24,
        staticStyle: 'vinyl_wave',
        staticImagePath: '',
        subtitleEnabled,
        subtitleFont: settings.defaultFont,
        subtitleSize,
        subtitleColor,
        subtitleSafeZone: aspect === '16:9' ? 'none' : safeZone,
      })
      if (taskID) {
        setActiveTaskID(taskID)
        setProgress({ taskID, stage: 'start', percent: 2, message: '正在初始化自动剪辑引擎…', status: 'running', videoID: '', error: '' })
      }
    } catch (e) {
      setErrorMsg(String(e))
    }
  }

  return (
    <div className="flex h-full flex-col">
      <audio
        ref={audioRef}
        onEnded={() => {
          if (mixingPreview) {
            bgmAudioRef.current?.pause()
            setMixingPreview(false)
          }
        }}
        className="hidden"
      />
      <audio ref={bgmAudioRef} className="hidden" />

      <div className="flex-1 overflow-y-auto px-7 pb-24 pt-5">
        {/* Header + 4-Mode Template Switcher */}
        <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
          <div>
            <h1 className="text-[21px] font-semibold tracking-tight text-[var(--ink-primary)]">创作台</h1>
            <p className="mt-0.5 text-[12.5px] text-[var(--ink-secondary)]">
              {TEMPLATE_MODES.find((m) => m.id === templateMode)?.hint}
            </p>
          </div>
          {mediaEnv && !mediaEnv.ffmpegFound && templateMode !== 'post_studio' && (
            <button
              type="button"
              onClick={onGoSettings}
              className="flex items-center gap-1.5 rounded-full bg-amber-500/12 px-3 py-1.5 text-[12px] font-medium text-amber-600 transition-colors hover:bg-amber-500/20 dark:text-amber-400"
            >
              <AlertCircle className="h-3.5 w-3.5" strokeWidth={1.8} />
              未检测到 FFmpeg · 一键下载
            </button>
          )}
        </div>

        {/* Sleek 5-Template Segmented Bar */}
        <div className="mb-5 grid grid-cols-2 gap-1.5 rounded-2xl bg-[var(--bg-input)] p-1.5 lg:grid-cols-5">
          {TEMPLATE_MODES.map((m) => {
            const Icon = m.icon
            const active = templateMode === m.id
            return (
              <button
                key={m.id}
                type="button"
                onClick={() => {
                  setTemplateMode(m.id)
                  setErrorMsg('')
                }}
                className={`flex items-center justify-center gap-2 rounded-xl px-3 py-2 text-[12.5px] font-medium transition-all ${
                  active
                    ? 'bg-[var(--bg-card)] text-[var(--ink-primary)] shadow-sm'
                    : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                }`}
              >
                <Icon className={`h-3.5 w-3.5 ${active ? 'text-[var(--accent)]' : ''}`} strokeWidth={1.8} />
                <span>{m.label}</span>
              </button>
            )
          })}
        </div>

        {errorMsg && (
          <div className="mb-4 flex items-center gap-2 rounded-xl bg-red-500/10 px-4 py-2.5 text-[12.5px] text-red-600 dark:text-red-400">
            <AlertCircle className="h-4 w-4 shrink-0" strokeWidth={1.7} />
            <span className="flex-1 break-all">{errorMsg}</span>
            <button type="button" onClick={() => setErrorMsg('')} className="text-[11px] opacity-75 hover:opacity-100">
              关闭
            </button>
          </div>
        )}

        {infoBanner && (
          <div className="mb-4 flex items-center justify-between rounded-xl bg-[var(--accent-soft)] px-4 py-2 text-[12px] text-[var(--accent)]">
            <span>{infoBanner}</span>
            <button type="button" onClick={() => setInfoBanner('')} className="text-[11px] opacity-75 hover:opacity-100">
              知道了
            </button>
          </div>
        )}

        {/* Mode 3: Posting Skills & Image Post Studio */}
        {templateMode === 'post_studio' ? (
          <PostStudioPanel onPostSaved={onPostCreated} />
        ) : templateMode === 'ai_video' ? (
          <AIVideoStudioPanel
            settings={settings}
            animSkills={animSkills}
            copySkills={copySkills}
            imageModels={imageModels}
            videoModels={videoModels}
            voices={voices}
            injectedProjectID={aiInjectedProjectID}
            injectedClone={aiInjectedClone}
            onConsumeInjected={() => {
              setAiInjectedProjectID('')
              setAiInjectedClone(null)
            }}
            onNotify={onNotify}
            onGoTemplates={onGoTemplates}
            onGoSettings={onGoSettings}
            onVideoCreated={onVideoCreated}
          />
        ) : templateMode === 'template_run' ? (
          <div className="grid grid-cols-1 gap-6 xl:grid-cols-[minmax(0,1fr)_410px]">
            <div className="flex min-w-0 flex-col gap-5">
              <section className="apple-card p-5">
                <div className="mb-3.5 flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <LayoutTemplate className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.8} />
                    <h2 className="text-[14px] font-semibold">选择成片配方模板</h2>
                  </div>
                  <button
                    type="button"
                    onClick={onGoTemplates}
                    className="text-[12px] font-medium text-[var(--accent)] hover:underline"
                  >
                    管理模板库 / Skill →
                  </button>
                </div>

                <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-2 lg:grid-cols-3">
                  {templates.map((t) => {
                    const act = activeTemplate?.id === t.id
                    return (
                      <button
                        key={t.id}
                        type="button"
                        onClick={() => setSelectedTplID(t.id)}
                        className={`rounded-xl border p-3.5 text-left transition-all ${
                          act
                            ? 'border-[var(--accent)] bg-[var(--accent-soft)]'
                            : 'border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] hover:border-[var(--border-strong)]'
                        }`}
                      >
                        <div className="flex items-center gap-2">
                          <span className="h-2 w-2 rounded-full" style={{ background: t.accentColor || '#2563EB' }} />
                          <span className="truncate text-[13px] font-semibold">{t.name}</span>
                        </div>
                        <div className="mt-1.5 line-clamp-2 text-[11px] leading-relaxed text-[var(--ink-secondary)]">
                          {t.description}
                        </div>
                      </button>
                    )
                  })}
                </div>
              </section>

              <section className="apple-card p-5">
                <h2 className="mb-1 text-[14px] font-semibold">输入主题（支持单条或多行批量队列）</h2>
                <p className="mb-3 text-[12px] text-[var(--ink-secondary)]">
                  每行一个主题，系统将严格按「{activeTemplate?.name || '所选模板'}」的画幅、动画/混剪、配音与安全区字幕全自动排队生成。
                </p>
                <textarea
                  rows={5}
                  value={batchTopicsText}
                  onChange={(e) => setBatchTopicsText(e.target.value)}
                  placeholder={`示例：\n为什么真正自律的人从不靠意志力\n3 分钟看懂复利效应如何改变普通人\n深夜写给迷茫年轻人的 3 句话`}
                  className="apple-input w-full resize-none px-3.5 py-2.5 text-[13px] leading-relaxed"
                />

                <div className="mt-3.5 flex flex-wrap items-center justify-between gap-3">
                  <div className="flex flex-wrap items-center gap-2">
                    <AppleSelect
                      value={copySkillID}
                      onChange={setCopySkillID}
                      className="w-56"
                      options={[
                        { value: '', label: '默认文案 Skill（不注入）' },
                        ...copySkills.map((sk) => ({ value: sk.id, label: `${sk.name} · ${sk.category}` })),
                      ]}
                    />
                    <button
                      type="button"
                      onClick={async () => {
                        const p = await app()?.SelectAudioFile()
                        if (p) setExternalAudioPath(p)
                      }}
                      className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                    >
                      <FolderOpen className="h-3.5 w-3.5" />
                      <span className="max-w-[220px] truncate">
                        {externalAudioPath ? `已绑定音频：${externalAudioPath.split(/[\\/]/).pop()}` : '可选：丢入本地音频直接套模板'}
                      </span>
                    </button>
                    {externalAudioPath && (
                      <button type="button" onClick={() => setExternalAudioPath('')} className="text-[11.5px] text-[var(--ink-tertiary)]">
                        清除音频
                      </button>
                    )}
                  </div>
                  <span className="tabular-nums text-[12px] text-[var(--ink-tertiary)]">
                    待生成：{batchTopicList.length || (externalAudioPath ? 1 : 0)} 条
                  </span>
                </div>
              </section>
            </div>

            <div className="min-w-0 xl:sticky xl:top-2 xl:self-start">
              <div className="apple-card studio-dot-grid overflow-hidden p-4">
                <PhonePreview
                  mode="template_run"
                  aspect={activeTemplate?.config.aspect || '9:16'}
                  safeZone={safeZone}
                  onSafeZoneChange={setSafeZone}
                  title={batchTopicList[0] || activeTemplate?.name || '模板预览'}
                  subtitleSample={batchTopicList[0] || activeTemplate?.description || ''}
                  subtitleEnabled={activeTemplate?.config.subtitleEnabled ?? true}
                  subtitleSize={activeTemplate?.config.subtitleSize || 62}
                  subtitleColor={activeTemplate?.config.subtitleColor || '#FFFFFF'}
                  scenes={[]}
                  animHTML={activeTemplate?.config.templateMode === 'web_anim' ? previewHTML : undefined}
                  staticStyle={activeTemplate?.config.staticStyle}
                />
              </div>
            </div>
          </div>
        ) : (
          <div className="grid grid-cols-1 gap-6 xl:grid-cols-[minmax(0,1fr)_410px]">
            {/* Left Workspace */}
            <div className="flex min-w-0 flex-col gap-5">
              {/* Card 1: Topic, Script & Editable Scenes */}
              <section className="apple-card p-5">
                <div className="mb-3.5 flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <Sparkles className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
                    <h2 className="text-[14px] font-semibold">主题、文案与分镜规划</h2>
                  </div>
                  <div className="inline-flex rounded-lg bg-[var(--bg-input)] p-0.5 text-[11px]">
                    {[
                      { id: 'zh-CN', label: '中文' },
                      { id: 'en-US', label: 'English' },
                    ].map((l) => (
                      <button
                        key={l.id}
                        type="button"
                        onClick={() => setLanguage(l.id)}
                        className={`rounded-md px-2.5 py-1 font-medium transition-all ${
                          language === l.id ? 'bg-[var(--bg-card)] text-[var(--ink-primary)] shadow-xs' : 'text-[var(--ink-secondary)]'
                        }`}
                      >
                        {l.label}
                      </button>
                    ))}
                  </div>
                </div>

                <input
                  type="text"
                  value={topic}
                  onChange={(e) => setTopic(e.target.value)}
                  placeholder="例如：3 个普通人坚持早起后改变生活的极简习惯"
                  className="apple-input w-full px-3.5 py-2.5 text-[13.5px]"
                />

                <div className="mt-3 flex flex-wrap items-center justify-between gap-3">
                  <div className="flex flex-wrap items-center gap-1.5">
                    {STYLES.map((s) => (
                      <button
                        key={s}
                        type="button"
                        onClick={() => setStyle(s)}
                        className={`rounded-full px-3 py-1 text-[12px] font-medium transition-all ${
                          style === s
                            ? 'bg-[var(--accent)] text-white'
                            : 'bg-[var(--bg-input)] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                        }`}
                      >
                        {s}
                      </button>
                    ))}
                  </div>

                  <div className="flex flex-wrap items-center gap-2">
                    <span className="text-[12px] text-[var(--ink-secondary)]">目标时长</span>
                    {['15', '30', '45', '60', '90'].map((sec) => (
                      <button
                        key={sec}
                        type="button"
                        onClick={() => setTargetDuration(sec)}
                        className={`rounded-full px-2.5 py-0.5 text-[11.5px] font-medium tabular-nums transition-all ${
                          targetDuration === sec
                            ? 'bg-[var(--accent)] text-white'
                            : 'bg-[var(--bg-input)] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                        }`}
                      >
                        {sec}s
                      </button>
                    ))}
                    <div className="flex items-center gap-1 rounded-lg bg-[var(--bg-input)] px-2 py-1">
                      <input
                        type="number"
                        min={5}
                        max={600}
                        value={targetDuration}
                        onChange={(e) => setTargetDuration(e.target.value)}
                        aria-label="自定义秒数"
                        className="w-12 bg-transparent text-center text-[12px] font-medium tabular-nums outline-none"
                      />
                      <span className="text-[11px] text-[var(--ink-secondary)]">秒</span>
                    </div>
                  </div>
                </div>

                <div className="mt-3 flex flex-wrap items-center justify-between gap-2.5">
                  <div className="flex items-center gap-2">
                    <span className="text-[12px] text-[var(--ink-secondary)]">文案 Skill</span>
                    <AppleSelect
                      value={copySkillID}
                      onChange={setCopySkillID}
                      className="w-60"
                      options={[
                        { value: '', label: '默认（不使用 Skill）' },
                        ...copySkills.map((sk) => ({ value: sk.id, label: `${sk.name} · ${sk.category}` })),
                      ]}
                    />
                  </div>
                  <button
                    type="button"
                    onClick={onGoTemplates}
                    className="text-[11.5px] font-medium text-[var(--accent)] hover:underline"
                  >
                    管理文案 Skill
                  </button>
                </div>

                <div className="mt-4 flex items-center justify-between">
                  <span className="text-[12px] text-[var(--ink-secondary)]">
                    口播文案 / 字幕文本（丢音频模式也可填写用于生成同步字幕）
                  </span>
                  <div className="flex items-center gap-2">
                    {(topic.trim() || script.trim()) && (
                      <button
                        type="button"
                        onClick={() => setViralOpen(true)}
                        className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                      >
                        <Flame className="h-3.5 w-3.5 text-[var(--accent)]" />
                        热度推测 &amp; 自动迭代
                      </button>
                    )}
                    <button
                      type="button"
                      onClick={handleGenerateScript}
                      disabled={generatingScript}
                      className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                    >
                      {generatingScript ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Wand2 className="h-3.5 w-3.5" />}
                      {generatingScript ? '策划中…' : 'AI 生成分镜文案'}
                    </button>
                  </div>
                </div>

                <textarea
                  rows={3}
                  value={script}
                  onChange={(e) => setScript(e.target.value)}
                  placeholder="生成后的完整文案将显示在这里，可随时微调..."
                  className="apple-input mt-2 w-full resize-none px-3.5 py-2.5 text-[13px] leading-relaxed"
                />

                {/* Editable per-scene cards for Mode 1 */}
                {templateMode === 'stock_mix' && (
                  <div className="mt-3.5 rounded-xl bg-[var(--bg-card-subtle)] p-3">
                    <div className="mb-2 flex items-center justify-between">
                      <span className="text-[11.5px] font-medium text-[var(--ink-secondary)]">
                        语义分镜列表（每镜按专属英文关键词匹配素材，避免乱配画面）
                      </span>
                      <button
                        type="button"
                        onClick={addScene}
                        className="flex items-center gap-1 text-[11.5px] font-medium text-[var(--accent)] hover:underline"
                      >
                        <Plus className="h-3 w-3" /> 加一镜
                      </button>
                    </div>
                    {scenes.length === 0 ? (
                      <div className="py-2 text-[11.5px] text-[var(--ink-tertiary)]">
                        点击「AI 生成分镜文案」自动拆解分镜，或点击右上角手动添加分镜关键词
                      </div>
                    ) : (
                      <div className="flex flex-col gap-2">
                        {scenes.map((sc, idx) => (
                          <div key={idx} className="grid grid-cols-1 gap-2 rounded-lg bg-[var(--bg-card)] p-2.5 md:grid-cols-[1fr_1fr_auto]">
                            <input
                              value={sc.text}
                              onChange={(e) => updateScene(idx, { text: e.target.value })}
                              placeholder={`第 ${idx + 1} 镜口播`}
                              className="apple-input px-2.5 py-1 text-[12px]"
                            />
                            <input
                              value={(sc.visual_keywords || []).join(', ')}
                              onChange={(e) =>
                                updateScene(idx, {
                                  visual_keywords: e.target.value.split(/[,，]/).map((s) => s.trim()).filter(Boolean),
                                })
                              }
                              placeholder="英文素材词（逗号分隔）"
                              className="apple-input px-2.5 py-1 font-mono text-[11.5px]"
                            />
                            <button
                              type="button"
                              onClick={() => setScenes((prev) => prev.filter((_, i) => i !== idx))}
                              className="flex h-7 w-7 items-center justify-center rounded-lg text-[var(--ink-tertiary)] hover:bg-red-500/10 hover:text-red-500"
                            >
                              <Trash2 className="h-3.5 w-3.5" />
                            </button>
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                )}
              </section>

              {/* Mode-Specific Visual Card: Web Animation (Pure Skill + AI Timed Generation) */}
              {templateMode === 'web_anim' && (
                <section className="apple-card p-5">
                  <div className="mb-2.5 flex flex-wrap items-center justify-between gap-3">
                    <div className="flex items-center gap-2">
                      <Code2 className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
                      <h2 className="text-[14px] font-semibold">视觉 / 动画 Skill（纯代码分镜生成）</h2>
                    </div>
                    <button
                      type="button"
                      onClick={handleGenerateAnimHTML}
                      disabled={generatingHTML}
                      className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                    >
                      {generatingHTML ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Sparkles className="h-3.5 w-3.5" />}
                      {generatingHTML ? 'AI 编写分镜页面中…' : customHTML ? '重新生成时间轴预览' : '生成时间轴预览'}
                    </button>
                  </div>
                  <p className="mb-3 text-[11.5px] text-[var(--ink-tertiary)]">
                    纯代码驱动（含 Papercraft 立体纸艺 6 版、Stickman B1–B10 全版本、Vox 拼贴科普等）。AI 读取上方文案与真实配音时间轴逐段设计分镜并音画同步融合。
                  </p>
                  <VisualSkillPicker
                    skills={animSkills.filter((s) => !s.scope || s.scope === 'web_anim' || s.scope === 'both')}
                    value={animSkillID}
                    onChange={(nextID) => {
                      setAnimSkillID(nextID)
                      setCustomHTML('')
                    }}
                    label="选择网页动画纯代码风格 Skill"
                    onManage={onGoTemplates}
                  />
                  <div className="mt-2.5 flex flex-wrap items-center justify-between gap-2 text-[11.5px] text-[var(--ink-secondary)]">
                    <span>
                      {customHTML
                        ? '已生成当前 Skill 的专属动画预览，点击下方开始成片将直接融合音频与字幕。'
                        : '也可直接点击下方「开始自动剪辑成片」：先合成音频并提取精确气口时间戳，再按真实秒数逐段生成画面。'}
                    </span>
                    {customHTML && (
                      <button
                        type="button"
                        onClick={() => setCustomHTML('')}
                        className="shrink-0 text-[var(--ink-tertiary)] hover:text-[var(--ink-primary)]"
                      >
                        清除预览改渲染时按真实音频生成
                      </button>
                    )}
                  </div>
                </section>
              )}

              {/* Card 2: Audio Fusion (AI TTS vs Drop Audio + Auto Silence Cut) & Materials */}
              <section className="apple-card p-5">
                <div className="mb-3.5 flex flex-wrap items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <Volume2 className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
                    <h2 className="text-[14px] font-semibold">音频与自动剪辑</h2>
                  </div>

                  <div className="inline-flex rounded-lg bg-[var(--bg-input)] p-0.5 text-[11.5px]">
                    <button
                      type="button"
                      onClick={() => setAudioMode('tts')}
                      className={`rounded-md px-2.5 py-1 font-medium transition-all ${
                        audioMode === 'tts' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)] shadow-xs' : 'text-[var(--ink-secondary)]'
                      }`}
                    >
                      AI 自动配音
                    </button>
                    <button
                      type="button"
                      onClick={() => setAudioMode('file')}
                      className={`rounded-md px-2.5 py-1 font-medium transition-all ${
                        audioMode === 'file' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)] shadow-xs' : 'text-[var(--ink-secondary)]'
                      }`}
                    >
                      丢音频自动融合
                    </button>
                  </div>
                </div>

                <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                  {audioMode === 'tts' ? (
                    <>
                      <div>
                        <label className="mb-1.5 block text-[12px] text-[var(--ink-secondary)]">配音音色（支持 Edge / 本地离线 SAPI）</label>
                        <div className="flex items-center gap-2">
                          <AppleSelect
                            value={voice}
                            onChange={setVoice}
                            className="flex-1"
                            options={voices.map((v) => ({
                              value: v.id,
                              label: v.name,
                              hint: v.provider === 'local_sapi' ? 'Windows 本地离线' : 'Edge 神经语音',
                            }))}
                          />
                          <button
                            type="button"
                            onClick={handlePreviewVoice}
                            disabled={previewingVoice}
                            title="试听音色"
                            className="apple-btn-secondary flex h-8 w-8 shrink-0 items-center justify-center"
                          >
                            {previewingVoice ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Play className="h-3.5 w-3.5" />}
                          </button>
                        </div>
                      </div>

                      <div>
                        <div className="mb-1.5 flex items-center justify-between text-[12px] text-[var(--ink-secondary)]">
                          <span>语速调节</span>
                          <span className="tabular-nums font-medium text-[var(--ink-primary)]">{rateStr}</span>
                        </div>
                        <input
                          type="range"
                          min={-25}
                          max={40}
                          step={5}
                          value={rateNum}
                          onChange={(e) => setRateNum(Number(e.target.value))}
                          className="apple-slider mt-2 w-full"
                        />
                      </div>
                    </>
                  ) : (
                    <div className="md:col-span-2">
                      <label className="mb-1.5 block text-[12px] text-[var(--ink-secondary)]">
                        选择你的口播 / 播客 / 音乐音频（自动测时长并与画面精准融合）
                      </label>
                      <button
                        type="button"
                        onClick={async () => {
                          const p = await app()?.SelectAudioFile()
                          if (p) setExternalAudioPath(p)
                        }}
                        className="apple-btn-secondary flex w-full items-center gap-2 px-3.5 py-2 text-[12.5px]"
                      >
                        <FolderOpen className="h-4 w-4 shrink-0 text-[var(--accent)]" />
                        <span className="truncate">{externalAudioPath || '点击选择本地 .mp3 / .wav / .m4a 音频文件…'}</span>
                      </button>
                    </div>
                  )}

                  {templateMode === 'stock_mix' && (
                    <>
                      <div>
                        <label className="mb-1.5 block text-[12px] text-[var(--ink-secondary)]">素材来源</label>
                        <div className="inline-flex w-full rounded-lg bg-[var(--bg-input)] p-1 text-[11.5px]">
                          {(
                            [
                              { id: 'auto', label: '混合' },
                              { id: 'stock', label: '在线' },
                              { id: 'local', label: '本地' },
                              { id: 'ai_video', label: 'AI 视频' },
                            ] as const
                          ).map((m) => (
                            <button
                              key={m.id}
                              type="button"
                              onClick={() => setMaterialSource(m.id)}
                              className={`flex-1 rounded-md py-1 font-medium transition-all ${
                                materialSource === m.id ? 'bg-[var(--bg-card)] text-[var(--ink-primary)] shadow-xs' : 'text-[var(--ink-secondary)]'
                              }`}
                            >
                              {m.label}
                            </button>
                          ))}
                        </div>
                      </div>

                      {materialSource === 'ai_video' && (
                        <div className="grid grid-cols-1 gap-3 rounded-xl bg-[var(--bg-card-subtle)] p-3 md:col-span-2 md:grid-cols-3">
                          <div>
                            <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">AI 视频生成模型</label>
                            <AppleSelect
                              value={selectedVidModelID}
                              onChange={(id) => {
                                setSelectedVidModelID(id)
                                const next = videoModels.find((m) => m.id === id)
                                if (next) {
                                  const lo = next.minDurationSec > 0 ? next.minDurationSec : 1
                                  const hi = next.maxDurationSec > 0 ? Math.max(lo, next.maxDurationSec) : Math.max(lo, 30)
                                  const cur = Number(videoClipDur) || next.defaultDurationSec || lo
                                  setVideoClipDur(String(Math.max(lo, Math.min(hi, Math.round(cur)))))
                                  if (next.defaultSize) setMediaSize(next.defaultSize)
                                }
                              }}
                              options={videoModels.map((m) => {
                                const lo = m.minDurationSec > 0 ? m.minDurationSec : 1
                                const hi = m.maxDurationSec > 0 ? Math.max(lo, m.maxDurationSec) : Math.max(lo, 30)
                                return {
                                  value: m.id,
                                  label: m.name,
                                  hint: `${m.execMode === 'async_callback' ? '回调+轮询' : '轮询'} · ${lo}–${hi} 秒`,
                                }
                              })}
                            />
                          </div>
                          <div>
                            <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">手机端视频尺寸</label>
                            <AppleSelect
                              value={mediaSize}
                              onChange={setMediaSize}
                              options={[
                                { value: '720x1280', label: '720×1280 (9:16 推荐)' },
                                { value: '1080x1920', label: '1080×1920 (9:16 高清)' },
                                { value: '1080x1440', label: '1080×1440 (3:4 竖版)' },
                                { value: '1280x720', label: '1280×720 (16:9 横屏)' },
                              ]}
                            />
                          </div>
                          <div>
                            <div className="mb-1 flex items-center justify-between gap-2 text-[11.5px] text-[var(--ink-secondary)]">
                              <span>单镜自定义秒数</span>
                              <span className="tabular-nums text-[10.5px] text-[var(--ink-tertiary)]">
                                范围 {vidMinSec}–{vidMaxSec} 秒
                              </span>
                            </div>
                            <div className="flex items-center gap-2">
                              <input
                                type="number"
                                min={vidMinSec}
                                max={vidMaxSec}
                                value={videoClipDur}
                                onChange={(e) => setVideoClipDur(e.target.value)}
                                onBlur={() => setVideoClipDur(String(clampVidDur(Number(videoClipDur) || activeVideoModel?.defaultDurationSec || vidMinSec)))}
                                className="apple-input w-20 px-2.5 py-1.5 tabular-nums text-[12px]"
                              />
                              <span className="text-[11.5px] text-[var(--ink-secondary)]">秒 / 镜</span>
                            </div>
                          </div>
                        </div>
                      )}

                      <div>
                        <label className="mb-1.5 block text-[12px] text-[var(--ink-secondary)]">镜头转场特效（FFmpeg xfade）</label>
                        <AppleSelect
                          value={transition}
                          onChange={setTransition}
                          options={[
                            { value: 'fade', label: '柔和淡入淡出 (Fade)' },
                            { value: 'dissolve', label: '电影叠化 (Dissolve)' },
                            { value: 'slideleft', label: '平滑左推 (Slide Left)' },
                            { value: 'wipeleft', label: '擦除转场 (Wipe)' },
                            { value: 'zoomin', label: '推进缩放 (Zoom In)' },
                            { value: 'none', label: '利落硬切 (Jump Cut)' },
                          ]}
                        />
                      </div>
                    </>
                  )}

                  <div className="min-w-0">
                    <div className="mb-1.5 flex items-center justify-between gap-2 text-[12px] text-[var(--ink-secondary)]">
                      <span className="flex min-w-0 items-center gap-1 truncate">
                        <Music2 className="h-3 w-3 shrink-0" /> 背景音乐（自动人声闪避）
                      </span>
                      <div className="flex shrink-0 items-center gap-2">
                        <button
                          type="button"
                          onClick={onGoTemplates}
                          className="text-[11px] text-[var(--accent)] hover:underline"
                        >
                          管理 BGM 库
                        </button>
                        <span className="tabular-nums">{Math.round(bgmVolume * 100)}%</span>
                      </div>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                      <select
                        value={bgmLibrary.some((b) => b.filePath === bgmPath) ? bgmPath : ''}
                        onFocus={() => app()?.ListBGMTracks().then((b) => b && setBgmLibrary(b)).catch(() => {})}
                        onChange={(e) => {
                          if (e.target.value) setBgmPath(e.target.value)
                        }}
                        className="apple-input min-w-[160px] flex-1 px-2.5 py-1.5 text-[12px]"
                        title="从模板库 BGM 音乐库选择"
                      >
                        <option value="">
                          {bgmLibrary.length > 0 ? `从 BGM 库选择 (${bgmLibrary.length} 首)…` : 'BGM 库暂无曲目（点右上角管理导入）'}
                        </option>
                        {bgmLibrary.map((b) => (
                          <option key={b.id} value={b.filePath}>
                            [{b.category}] {b.name}
                          </option>
                        ))}
                      </select>
                      <button
                        type="button"
                        onClick={async () => {
                          const p = await app()?.SelectAudioFile()
                          if (p) setBgmPath(p)
                        }}
                        className="apple-btn-secondary flex min-w-0 shrink-0 items-center gap-1.5 px-3 py-1.5 text-[12px]"
                      >
                        <FolderOpen className="h-3.5 w-3.5 shrink-0" />
                        <span className="max-w-[140px] truncate">{bgmPath ? bgmPath.split(/[\\/]/).pop() : '本地导入'}</span>
                      </button>
                      {bgmPath && (
                        <>
                          <button
                            type="button"
                            onClick={handleToggleMixPreview}
                            className="apple-btn-secondary flex shrink-0 items-center gap-1 px-2.5 py-1.5 text-[11.5px]"
                          >
                            {mixingPreview ? <Square className="h-3 w-3" /> : <Play className="h-3 w-3" />}
                            {mixingPreview ? '停止' : '试听混音'}
                          </button>
                          <button
                            type="button"
                            onClick={() => {
                              setBgmPath('')
                              bgmAudioRef.current?.pause()
                              setMixingPreview(false)
                            }}
                            className="shrink-0 text-[11px] text-[var(--ink-tertiary)]"
                          >
                            清除
                          </button>
                        </>
                      )}
                    </div>
                    {bgmPath && (
                      <input
                        type="range"
                        min={0}
                        max={1}
                        step={0.02}
                        value={bgmVolume}
                        onChange={(e) => setBgmVolume(Number(e.target.value))}
                        className="apple-slider mt-2 w-full"
                      />
                    )}
                  </div>

                  <div className="flex items-center justify-between rounded-xl bg-[var(--bg-card-subtle)] px-3.5 py-2.5">
                    <div className="flex items-center gap-2">
                      <Scissors className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
                      <div>
                        <div className="text-[12.5px] font-medium">自动裁剪静音气口</div>
                        <div className="text-[10.5px] text-[var(--ink-tertiary)]">自动收紧超过 0.55s 的停顿，节奏更紧凑</div>
                      </div>
                    </div>
                    <input
                      type="checkbox"
                      checked={autoTrimSilence}
                      onChange={(e) => setAutoTrimSilence(e.target.checked)}
                      className="h-4 w-4 accent-[var(--accent)]"
                    />
                  </div>
                </div>
              </section>

              {/* Card 3: Subtitle & Aspect */}
              <section className="apple-card p-5">
                <div className="mb-3.5 flex items-center justify-between">
                  <h2 className="text-[14px] font-semibold">画幅与字幕样式</h2>
                  <label className="flex cursor-pointer items-center gap-2 text-[12px] text-[var(--ink-secondary)]">
                    <input
                      type="checkbox"
                      checked={subtitleEnabled}
                      onChange={(e) => setSubtitleEnabled(e.target.checked)}
                      className="h-3.5 w-3.5 accent-[var(--accent)]"
                    />
                    烧录同步字幕
                  </label>
                </div>

                <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
                  <div>
                    <label className="mb-1.5 block text-[12px] text-[var(--ink-secondary)]">画幅比例</label>
                    <div className="inline-flex w-full rounded-lg bg-[var(--bg-input)] p-1 text-[12px]">
                      {[
                        { id: '9:16', label: '9:16 竖屏' },
                        { id: '16:9', label: '16:9 横屏' },
                      ].map((a) => (
                        <button
                          key={a.id}
                          type="button"
                          onClick={() => setAspect(a.id)}
                          className={`flex-1 rounded-md py-1 font-medium transition-all ${
                            aspect === a.id ? 'bg-[var(--bg-card)] text-[var(--ink-primary)] shadow-xs' : 'text-[var(--ink-secondary)]'
                          }`}
                        >
                          {a.label}
                        </button>
                      ))}
                    </div>
                  </div>

                  <div>
                    <div className="mb-1.5 flex items-center justify-between text-[12px] text-[var(--ink-secondary)]">
                      <span>字幕字号</span>
                      <span className="tabular-nums">{subtitleSize}px</span>
                    </div>
                    <input
                      type="range"
                      min={44}
                      max={86}
                      step={2}
                      value={subtitleSize}
                      onChange={(e) => setSubtitleSize(Number(e.target.value))}
                      className="apple-slider mt-2 w-full"
                      disabled={!subtitleEnabled}
                    />
                  </div>

                  <div>
                    <label className="mb-1.5 block text-[12px] text-[var(--ink-secondary)]">字幕配色</label>
                    <div className="flex items-center gap-2 pt-0.5">
                      {['#FFFFFF', '#FFE066', '#9BF6FF', '#FFD6E0'].map((c) => (
                        <button
                          key={c}
                          type="button"
                          onClick={() => setSubtitleColor(c)}
                          style={{ background: c }}
                          className={`h-6 w-6 rounded-full border transition-transform ${
                            subtitleColor === c ? 'scale-110 border-[var(--accent)] ring-2 ring-[var(--accent-soft)]' : 'border-black/15'
                          }`}
                        />
                      ))}
                    </div>
                  </div>
                </div>
              </section>
            </div>

            {/* Right: Fluid Sticky Preview Canvas (Zero Overflow!) */}
            <div className="min-w-0 xl:sticky xl:top-2 xl:self-start">
              <div className="apple-card studio-dot-grid overflow-hidden p-4">
                <PhonePreview
                  mode={templateMode}
                  aspect={aspect}
                  safeZone={safeZone}
                  onSafeZoneChange={setSafeZone}
                  title={douyinTitle || topic}
                  subtitleSample={script}
                  subtitleEnabled={subtitleEnabled}
                  subtitleSize={subtitleSize}
                  subtitleColor={subtitleColor}
                  scenes={scenes}
                  animHTML={previewHTML}
                />
              </div>
            </div>
          </div>
        )}
      </div>

      {/* Bottom Frosted Render Bar (Video modes) */}
      {templateMode !== 'post_studio' && templateMode !== 'ai_video' && (
        <div className="glass-bar flex shrink-0 items-center justify-between gap-4 border-t border-[var(--border-hairline)] px-7 py-3.5">
          <div className="flex min-w-0 flex-1 items-center gap-3">
            {progress ? (
              <>
                <div className="h-2 w-44 overflow-hidden rounded-full bg-[var(--bg-input)]">
                  <div
                    className={`h-full rounded-full transition-all duration-300 ${
                      progress.status === 'failed'
                        ? 'bg-[var(--status-red)]'
                        : progress.status === 'success'
                          ? 'bg-[var(--status-green)]'
                          : 'bg-[var(--accent)]'
                    }`}
                    style={{ width: `${Math.max(4, Math.min(100, progress.percent))}%` }}
                  />
                </div>
                <span className="tabular-nums text-[12px] font-medium text-[var(--ink-primary)]">
                  {Math.round(progress.percent)}%
                </span>
                <span className="truncate text-[12px] text-[var(--ink-secondary)]">{progress.message}</span>
                {progress.status === 'success' && (
                  <button
                    type="button"
                    onClick={() => onGoLibrary?.()}
                    className="shrink-0 rounded-lg border border-[var(--status-green)]/40 bg-[var(--status-green)]/10 px-2.5 py-1 text-[11.5px] font-medium text-[var(--status-green)] hover:bg-[var(--status-green)]/20"
                  >
                    已生成完毕 · 查看成片
                  </button>
                )}
              </>
            ) : (
              <span className="text-[12px] text-[var(--ink-secondary)]">
                {mediaEnv?.ffmpegFound
                  ? `渲染引擎就绪 · 编码器 ${mediaEnv.recommendedEncoder} · 自动响度均衡与人声闪避`
                  : '提示：请前往设置一键下载便携 FFmpeg'}
              </span>
            )}
          </div>

          <div className="flex flex-wrap items-center gap-2.5">
            {(templateMode === 'stock_mix' || templateMode === 'template_run') && (
              <div className="inline-flex rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-input)] p-0.5 text-[11.5px]">
                <button
                  type="button"
                  onClick={() => setEditEngine('ffmpeg')}
                  className={`rounded-md px-2.5 py-1 font-medium ${
                    editEngine === 'ffmpeg' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'
                  }`}
                >
                  自动剪辑
                </button>
                <button
                  type="button"
                  onClick={() => setEditEngine('jianying')}
                  className={`rounded-md px-2.5 py-1 font-medium ${
                    editEngine === 'jianying' ? 'bg-[var(--bg-card)] text-[var(--accent)]' : 'text-[var(--ink-secondary)]'
                  }`}
                >
                  输出剪映草稿
                </button>
              </div>
            )}
            {templateMode !== 'template_run' && (
              <button
                type="button"
                onClick={handleSaveCurrentAsTemplate}
                className="apple-btn-secondary flex items-center gap-1.5 px-3.5 py-2 text-[12.5px]"
                title="将当前参数存为模板库配方"
              >
                <BookmarkPlus className="h-3.5 w-3.5" />
                存为模板
              </button>
            )}
            {activeTaskID ? (
              <button
                type="button"
                onClick={() => app()?.CancelGenerate(activeTaskID)}
                className="apple-btn-secondary flex items-center gap-1.5 px-4 py-2 text-[13px]"
              >
                <Square className="h-3.5 w-3.5" />
                取消任务
              </button>
            ) : (
              <button
                type="button"
                onClick={handleStartRender}
                className="apple-btn-primary flex items-center gap-2 px-5 py-2 text-[13px]"
              >
                <Sparkles className="h-4 w-4" strokeWidth={1.8} />
                {templateMode === 'template_run'
                  ? batchTopicList.length > 1
                    ? `批量按模板生成 (${batchTopicList.length} 条)`
                    : editEngine === 'jianying' ? '生成并导出剪映草稿' : '一键按模板生成'
                  : editEngine === 'jianying' && templateMode === 'stock_mix'
                    ? '生成并导出剪映草稿'
                    : '开始自动剪辑成片'}
              </button>
            )}
          </div>
        </div>
      )}

      <ViralScoreModal
        open={viralOpen}
        onClose={() => setViralOpen(false)}
        initialRequest={{
          mode: templateMode,
          topic,
          title: douyinTitle || topic,
          tags: douyinTags,
          script,
          targetDurationSec: Number(targetDuration) || 45,
          styleName: templateMode === 'web_anim' ? animSkills.find((s) => s.id === animSkillID)?.name : style,
          shots: scenes.map((sc, i) => ({
            index: i + 1,
            narration: sc.text,
            visualPrompt: (sc.visual_keywords || []).join(', '),
            durationSec: sc.duration_hint_sec || 5,
          })),
        }}
        onApplyOptimized={(patch) => {
          if (patch.title) setDouyinTitle(patch.title)
          if (patch.tags && patch.tags.length > 0) setDouyinTags(patch.tags)
          if (patch.script) setScript(patch.script)
          if (patch.shots && patch.shots.length > 0) {
            setScenes(
              patch.shots.map((s) => ({
                text: s.narration,
                visual_keywords: s.visualPrompt ? s.visualPrompt.split(/[,，]/).map((x) => x.trim()).filter(Boolean) : [],
                duration_hint_sec: s.durationSec || 5,
              })),
            )
          }
          setInfoBanner('已应用热度迭代优化后的标题与文案，可直接渲染成片')
        }}
      />
    </div>
  )
}
