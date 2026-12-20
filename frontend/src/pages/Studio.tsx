import { useEffect, useRef, useState } from 'react'
import {
  AlertCircle,
  AudioLines,
  BookmarkPlus,
  Code2,
  Film,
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
import { AppleSelect } from '../components/AppleSelect'
import { PhonePreview } from '../components/PhonePreview'
import { PostStudioPanel } from '../components/PostStudioPanel'
import type {
  AnimPreset,
  AnimSkill,
  AppSettings,
  CopySkill,
  MediaEnv,
  MediaModel,
  PostDTO,
  ProgressEvent,
  SafeZone,
  ScenePlan,
  StudioTemplateMode,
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
  onGoTemplates: () => void
  onGoSettings: () => void
  onVideoCreated: (videoID: string) => void
  onPostCreated: (post: PostDTO) => void
}

const STYLES = ['口播干货', '种草安利', '故事叙事', '热门科普']

const TEMPLATE_MODES: { id: StudioTemplateMode; label: string; icon: typeof Film; hint: string }[] = [
  { id: 'template_run', label: '按模板生成', icon: LayoutTemplate, hint: '选配方模板 + 输入单条或批量多行主题，一键流水线出片' },
  { id: 'stock_mix', label: '语义素材混剪', icon: Film, hint: 'Pexels/Pixabay 按分镜匹配 + 自动剪辑' },
  { id: 'web_anim', label: '网页动画成片', icon: Code2, hint: '8 大预设 + GitHub Skill 驱动 LLM HTML 转 MP4' },
  { id: 'static_audio', label: '极简音频配图', icon: AudioLines, hint: '静态/随机图 + 声波频谱 + 音频融合' },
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
  onGoTemplates,
  onGoSettings,
  onVideoCreated,
  onPostCreated,
}: StudioProps) {
  const [templateMode, setTemplateMode] = useState<StudioTemplateMode>('stock_mix')
  const [templates, setTemplates] = useState<VideoTemplate[]>([])
  const [selectedTplID, setSelectedTplID] = useState('')
  const [batchTopicsText, setBatchTopicsText] = useState('')
  const [animSkills, setAnimSkills] = useState<AnimSkill[]>([])
  const [animSkillID, setAnimSkillID] = useState('motion-graphics-pro')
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
  const [bgmVolume, setBgmVolume] = useState(0.14)

  // Mode 1: Stock & Transitions + AI Video multi-model
  const [materialSource, setMaterialSource] = useState<'auto' | 'stock' | 'local' | 'ai_video'>('auto')
  const [transition, setTransition] = useState('fade')
  const [imageModels, setImageModels] = useState<MediaModel[]>([])
  const [videoModels, setVideoModels] = useState<MediaModel[]>([])
  const [selectedImgModelID, setSelectedImgModelID] = useState('')
  const [selectedVidModelID, setSelectedVidModelID] = useState('')
  const [videoClipDur, setVideoClipDur] = useState('5')
  const [mediaSize, setMediaSize] = useState('720x1280')

  // Mode 2: Web Animation
  const [animPresets, setAnimPresets] = useState<AnimPreset[]>([])
  const [animStyle, setAnimStyle] = useState('pixel_city')
  const [customHTML, setCustomHTML] = useState('')
  const [previewHTML, setPreviewHTML] = useState('')
  const [generatingHTML, setGeneratingHTML] = useState(false)

  // Mode 4: Static Audio Video
  const [staticStyle, setStaticStyle] = useState('vinyl_wave')
  const [staticImagePath, setStaticImagePath] = useState('')

  // Aspect & Subtitles
  const [aspect, setAspect] = useState(settings.defaultAspect || '9:16')
  const [subtitleEnabled, setSubtitleEnabled] = useState(true)
  const [subtitleSize, setSubtitleSize] = useState(64)
  const [subtitleColor, setSubtitleColor] = useState('#FFFFFF')
  const [safeZone, setSafeZone] = useState<SafeZone>('douyin')

  const [generatingScript, setGeneratingScript] = useState(false)
  const [previewingVoice, setPreviewingVoice] = useState(false)
  const [infoBanner, setInfoBanner] = useState('')
  const [errorMsg, setErrorMsg] = useState('')
  const [progress, setProgress] = useState<ProgressEvent | null>(null)
  const [activeTaskID, setActiveTaskID] = useState<string | null>(null)
  const audioRef = useRef<HTMLAudioElement | null>(null)

  useEffect(() => {
    app()?.ListVoices().then((v) => v && setVoices(v)).catch(() => {})
    app()?.GetAnimPresets().then((p) => p && setAnimPresets(p)).catch(() => {})
    app()?.ListAnimSkills().then((s) => s && setAnimSkills(s)).catch(() => {})
    app()?.ListCopySkills().then((s) => s && setCopySkills(s)).catch(() => {})
    app()?.ListTemplates().then((t) => {
      if (t && t.length > 0) {
        setTemplates(t)
        setSelectedTplID((prev) => prev || t[0].id)
      }
    }).catch(() => {})
    app()?.ListMediaModels('image').then((ms) => {
      if (ms && ms.length > 0) {
        setImageModels(ms)
        const def = ms.find((m) => m.isDefault) || ms[0]
        setSelectedImgModelID(def.id)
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

  // Receive free Edge-TTS MP3 exported from Voice Studio into "丢音频自动融合" mode
  useEffect(() => {
    if (injectedAudioPath) {
      setAudioMode('file')
      setExternalAudioPath(injectedAudioPath)
      setInfoBanner('已导入配音工坊生成的 MP3 音频，直接选择画面模板即可融合出片')
      onConsumeInjectedAudio?.()
    }
  }, [injectedAudioPath, onConsumeInjectedAudio])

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

  // Refresh live Web Animation HTML preview for both web_anim and template_run (when template is web_anim)
  useEffect(() => {
    const isTplWebAnim = templateMode === 'template_run' && activeTemplate?.config.templateMode === 'web_anim'
    if (templateMode !== 'web_anim' && !isTplWebAnim) return
    if (templateMode === 'web_anim' && customHTML.trim()) {
      setPreviewHTML(customHTML)
      return
    }
    const styleKey = isTplWebAnim ? activeTemplate!.config.animStyle || 'manim_board' : animStyle === 'llm_custom' ? 'pixel_city' : animStyle
    const titlePreview = isTplWebAnim ? batchTopicList[0] || activeTemplate!.name : douyinTitle || topic || 'MochiClip 动画预览'
    const aspectPreview = isTplWebAnim ? activeTemplate!.config.aspect || '9:16' : aspect
    app()
      ?.GetAnimationPreviewHTML(styleKey, titlePreview, script || topic || activeTemplate?.description || '', aspectPreview)
      .then((html) => html && setPreviewHTML(html))
      .catch(() => {})
  }, [templateMode, animStyle, customHTML, douyinTitle, topic, script, aspect, activeTemplate, batchTopicList.length])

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
    setGeneratingScript(true)
    try {
      const plan = await app()?.GenerateScript({
        topic: topic.trim(),
        style,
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

  function updateScene(idx: number, patch: Partial<ScenePlan>) {
    setScenes((prev) => prev.map((s, i) => (i === idx ? { ...s, ...patch } : s)))
  }

  function addScene() {
    setScenes((prev) => [...prev, { text: '', visual_keywords: ['minimalist aesthetic'], duration_hint_sec: 4 }])
  }

  async function handleSaveCurrentAsTemplate() {
    const mode = templateMode === 'web_anim' || templateMode === 'static_audio' ? templateMode : 'stock_mix'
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
        animStyle,
        animSkillID,
        customHTML,
        staticStyle,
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
    if (templateMode === 'post_studio') return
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
        const taskID = await app()?.StartBatchTemplateGenerate(
          activeTemplate.id,
          batchTopicList,
          externalAudioPath,
          copySkillID,
          safeZone,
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
      const taskID = await app()?.StartGenerate({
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
        materialSource,
        localMaterialDir: settings.localMaterialDir,
        transition,
        imageModelID: templateMode === 'static_audio' ? selectedImgModelID : undefined,
        imageSize: templateMode === 'static_audio' || materialSource === 'ai_video' ? mediaSize : undefined,
        videoModelID: materialSource === 'ai_video' ? selectedVidModelID : undefined,
        videoClipDurationSec: materialSource === 'ai_video' ? clampVidDur(Number(videoClipDur) || activeVideoModel?.defaultDurationSec || 5) : undefined,
        animStyle,
        customHTML,
        animFPS: 24,
        staticStyle,
        staticImagePath,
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
      <audio ref={audioRef} className="hidden" />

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
        ) : templateMode === 'template_run' ? (
          <div className="grid grid-cols-1 gap-6 xl:grid-cols-[minmax(0,1fr)_348px]">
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
          <div className="grid grid-cols-1 gap-6 xl:grid-cols-[minmax(0,1fr)_348px]">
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

              {/* Mode-Specific Visual Card */}
              {templateMode === 'web_anim' && (
                <section className="apple-card p-5">
                  <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
                    <div className="flex items-center gap-2">
                      <Code2 className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
                      <h2 className="text-[14px] font-semibold">网页动画预设 & GitHub 动画 Skill</h2>
                    </div>
                    <div className="flex items-center gap-2">
                      <AppleSelect
                        value={animSkillID}
                        onChange={setAnimSkillID}
                        className="w-52"
                        options={animSkills.map((s) => ({ value: s.id, label: s.name }))}
                      />
                      <button
                        type="button"
                        onClick={handleGenerateAnimHTML}
                        disabled={generatingHTML}
                        className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                      >
                        {generatingHTML ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Sparkles className="h-3.5 w-3.5" />}
                        {generatingHTML ? 'LLM 编写动画中…' : '按 Skill 生成新 HTML'}
                      </button>
                    </div>
                  </div>
                  <div className="grid grid-cols-2 gap-2 md:grid-cols-4">
                    {animPresets.map((p) => {
                      const active = animStyle === p.id
                      return (
                        <button
                          key={p.id}
                          type="button"
                          onClick={() => {
                            setAnimStyle(p.id)
                            if (p.id !== 'llm_custom') setCustomHTML('')
                          }}
                          className={`rounded-xl border p-3 text-left transition-all ${
                            active
                              ? 'border-[var(--accent)] bg-[var(--accent-soft)]'
                              : 'border-[var(--border-hairline)] bg-[var(--bg-card-subtle)]'
                          }`}
                        >
                          <div className="text-[12.5px] font-semibold">{p.name}</div>
                          <div className="mt-1 line-clamp-2 text-[10.5px] text-[var(--ink-secondary)]">{p.description}</div>
                        </button>
                      )
                    })}
                  </div>
                </section>
              )}

              {templateMode === 'static_audio' && (
                <section className="apple-card p-5">
                  <div className="mb-3 flex items-center gap-2">
                    <AudioLines className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
                    <h2 className="text-[14px] font-semibold">静态 / 随机选图视觉包装</h2>
                  </div>
                  <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                    <div>
                      <label className="mb-1.5 block text-[12px] text-[var(--ink-secondary)]">背景图（留空自动随机选图 / AI 生图）</label>
                      <div className="flex items-center gap-2">
                        <button
                          type="button"
                          onClick={async () => {
                            const p = await app()?.SelectImageFile()
                            if (p) setStaticImagePath(p)
                          }}
                          className="apple-btn-secondary flex flex-1 items-center gap-1.5 truncate px-3 py-1.5 text-[12px]"
                        >
                          <ImageIcon className="h-3.5 w-3.5 shrink-0" />
                          <span className="truncate">{staticImagePath ? staticImagePath.split(/[\\/]/).pop() : '自动随机选图（或点此指定）'}</span>
                        </button>
                        {staticImagePath && (
                          <button type="button" onClick={() => setStaticImagePath('')} className="text-[11px] text-[var(--ink-tertiary)]">
                            改随机
                          </button>
                        )}
                      </div>
                    </div>
                    <div>
                      <label className="mb-1.5 block text-[12px] text-[var(--ink-secondary)]">画面样式</label>
                      <AppleSelect
                        value={staticStyle}
                        onChange={setStaticStyle}
                        options={[
                          { value: 'vinyl_wave', label: '毛玻璃唱片 + 实时音频声波' },
                          { value: 'ken_burns', label: '柔和推拉微动效 (Ken Burns)' },
                          { value: 'clean_static', label: '极简纯净定格图' },
                        ]}
                      />
                    </div>
                    {!staticImagePath && imageModels.length > 0 && (
                      <>
                        <div>
                          <label className="mb-1.5 block text-[12px] text-[var(--ink-secondary)]">AI 生图模型（可选兜底/直出）</label>
                          <AppleSelect
                            value={selectedImgModelID}
                            onChange={(v) => setSelectedImgModelID(v)}
                            options={[
                              { value: '', label: '优先本地随机图库' },
                              ...imageModels.map((m) => ({ value: m.id, label: m.name, hint: m.defaultSize })),
                            ]}
                          />
                        </div>
                        <div>
                          <label className="mb-1.5 block text-[12px] text-[var(--ink-secondary)]">手机端生图尺寸</label>
                          <AppleSelect
                            value={mediaSize}
                            onChange={setMediaSize}
                            options={[
                              { value: '1080x1920', label: '1080×1920 (9:16 竖屏高清)' },
                              { value: '768x1344', label: '768×1344 (9:16 FLUX)' },
                              { value: '1080x1440', label: '1080×1440 (3:4 小红书)' },
                              { value: '768x1024', label: '768×1024 (3:4 标准)' },
                              { value: '1024x1536', label: '1024×1536 (2:3 竖图)' },
                              { value: '1280x720', label: '1280×720 (16:9 横屏)' },
                            ]}
                          />
                        </div>
                      </>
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

                  <div>
                    <div className="mb-1.5 flex items-center justify-between text-[12px] text-[var(--ink-secondary)]">
                      <span className="flex items-center gap-1">
                        <Music2 className="h-3 w-3" /> 背景音乐（自动人声闪避）
                      </span>
                      <span className="tabular-nums">{Math.round(bgmVolume * 100)}%</span>
                    </div>
                    <div className="flex items-center gap-2">
                      <button
                        type="button"
                        onClick={async () => {
                          const p = await app()?.SelectAudioFile()
                          if (p) setBgmPath(p)
                        }}
                        className="apple-btn-secondary flex flex-1 items-center gap-1.5 truncate px-3 py-1.5 text-[12px]"
                      >
                        <FolderOpen className="h-3.5 w-3.5 shrink-0" />
                        <span className="truncate">{bgmPath ? bgmPath.split(/[\\/]/).pop() : '选择 BGM（可选）…'}</span>
                      </button>
                      {bgmPath && (
                        <button type="button" onClick={() => setBgmPath('')} className="text-[11px] text-[var(--ink-tertiary)]">
                          清除
                        </button>
                      )}
                    </div>
                    {bgmPath && (
                      <input
                        type="range"
                        min={0.04}
                        max={0.45}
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
                  staticStyle={staticStyle}
                />
              </div>
            </div>
          </div>
        )}
      </div>

      {/* Bottom Frosted Render Bar (Video modes) */}
      {templateMode !== 'post_studio' && (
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
              </>
            ) : (
              <span className="text-[12px] text-[var(--ink-secondary)]">
                {mediaEnv?.ffmpegFound
                  ? `渲染引擎就绪 · 编码器 ${mediaEnv.recommendedEncoder} · 自动响度均衡与人声闪避`
                  : '提示：请前往偏好设置一键下载便携 FFmpeg'}
              </span>
            )}
          </div>

          <div className="flex items-center gap-2.5">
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
                    : '一键按模板生成'
                  : '开始自动剪辑成片'}
              </button>
            )}
          </div>
        </div>
      )}
    </div>
  )
}
