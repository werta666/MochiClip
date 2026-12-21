import { useEffect, useRef, useState } from 'react'
import {
  AlertCircle,
  ArrowDown,
  ArrowUp,
  ChevronDown,
  ChevronUp,
  Clapperboard,
  Clock,
  Film,
  FolderOpen,
  Flame,
  Image as ImageIcon,
  Link2,
  Loader2,
  Music2,
  Play,
  Plus,
  RefreshCw,
  Sparkles,
  Square,
  Trash2,
  Volume2,
  Wand2,
  X,
} from 'lucide-react'
import { app, onEvent } from '../api'
import { AppleSelect } from './AppleSelect'
import { ViralScoreModal } from './ViralScoreModal'
import { VisualSkillPicker } from './VisualSkillPicker'
import type {
  AIVideoAssetDTO,
  AIVideoProgressEvent,
  AIVideoProjectStateDTO,
  AIVideoShotDTO,
  AnimSkill,
  AppSettings,
  BGMTrack,
  AppToast,
  CopySkill,
  MediaModel,
  SafeZone,
  VideoCloneBlueprint,
  VoiceOption,
} from '../types'

interface AIVideoStudioPanelProps {
  settings: AppSettings
  animSkills: AnimSkill[]
  copySkills: CopySkill[]
  imageModels: MediaModel[]
  videoModels: MediaModel[]
  voices: VoiceOption[]
  injectedProjectID?: string
  injectedClone?: VideoCloneBlueprint | null
  onConsumeInjected?: () => void
  onNotify?: (t: Omit<AppToast, 'id'>) => void
  onGoTemplates: () => void
  onGoSettings: () => void
  onVideoCreated: (videoID: string) => void
}

export function AIVideoStudioPanel({
  settings,
  animSkills,
  copySkills,
  imageModels,
  videoModels,
  voices,
  injectedProjectID,
  injectedClone,
  onConsumeInjected,
  onNotify,
  onGoTemplates,
  onGoSettings,
  onVideoCreated,
}: AIVideoStudioPanelProps) {
  const [topic, setTopic] = useState('')
  const [customPrompt, setCustomPrompt] = useState('')
  const [copySkillID, setCopySkillID] = useState('')
  const [styleSkillID, setStyleSkillID] = useState('')
  const [targetDuration, setTargetDuration] = useState('20')
  const [aspect, setAspect] = useState(settings.defaultAspect || '9:16')
  const [audioFusionEnabled, setAudioFusionEnabled] = useState(true)

  const [imageModelID, setImageModelID] = useState('')
  const [videoModelID, setVideoModelID] = useState('')
  const [clipDur, setClipDur] = useState('5')
  const [mediaSize, setMediaSize] = useState('720x1280')

  const [projectID, setProjectID] = useState('')
  const [styleBible, setStyleBible] = useState('')
  const [script, setScript] = useState('')
  const [douyinTitle, setDouyinTitle] = useState('')
  const [douyinTags, setDouyinTags] = useState<string[]>([])
  const [xhsTitle, setXhsTitle] = useState('')
  const [xhsTags, setXHSTags] = useState<string[]>([])
  const [assets, setAssets] = useState<AIVideoAssetDTO[]>([])
  const [shots, setShots] = useState<AIVideoShotDTO[]>([])
  const [openAudioShot, setOpenAudioShot] = useState<Record<string, boolean>>({})

  // Optional audio fusion settings
  const [audioMode, setAudioMode] = useState<'tts' | 'file'>('tts')
  const [externalAudioPath, setExternalAudioPath] = useState('')
  const [voice, setVoice] = useState(settings.ttsVoice || 'zh-CN-XiaoxiaoNeural')
  const [rateNum, setRateNum] = useState(0)
  const [bgmPath, setBgmPath] = useState('')
  const [bgmVolume, setBgmVolume] = useState(0.28)
  const [bgmLibrary, setBgmLibrary] = useState<BGMTrack[]>([])
  const [editEngine, setEditEngine] = useState<'ffmpeg' | 'jianying'>('ffmpeg')
  const [autoTrimSilence, setAutoTrimSilence] = useState(true)
  const [subtitleEnabled, setSubtitleEnabled] = useState(true)
  const [subtitleSize, setSubtitleSize] = useState(60)
  const [subtitleColor, setSubtitleColor] = useState('#FFFFFF')
  const [safeZone, setSafeZone] = useState<SafeZone>('douyin')
  const [transition, setTransition] = useState('fade')

  const [planning, setPlanning] = useState(false)
  const [genAssets, setGenAssets] = useState(false)
  const [genKeyframes, setGenKeyframes] = useState(false)
  const [measuringDurs, setMeasuringDurs] = useState(false)
  const [batchTaskID, setBatchTaskID] = useState<string | null>(null)
  const [composing, setComposing] = useState(false)
  const [composePct, setComposePct] = useState(0)
  const [composeNote, setComposeNote] = useState('')
  const [errorMsg, setErrorMsg] = useState('')
  const [infoMsg, setInfoMsg] = useState('')
  const [lightboxURL, setLightboxURL] = useState('')
  const [savedProjects, setSavedProjects] = useState<AIVideoProjectStateDTO[]>([])
  const [hydrated, setHydrated] = useState(false)
  const saveTimerRef = useRef<number | null>(null)

  const [mixingPreview, setMixingPreview] = useState(false)
  const [previewingVoice, setPreviewingVoice] = useState(false)
  const [previewingShotID, setPreviewingShotID] = useState('')
  const [viralOpen, setViralOpen] = useState(false)
  const bgmAudioRef = useRef<HTMLAudioElement | null>(null)
  const voiceAudioRef = useRef<HTMLAudioElement | null>(null)
  const synthSampleCacheRef = useRef<{ key: string; url: string }>({ key: '', url: '' })

  const aiVideoSkills = animSkills.filter((s) => !s.scope || s.scope === 'ai_video' || s.scope === 'both')

  useEffect(() => {
    app()?.ListBGMTracks().then((b) => b && setBgmLibrary(b)).catch(() => {})
  }, [])

  useEffect(() => {
    if (!styleSkillID && aiVideoSkills.length > 0) {
      const preferred =
        aiVideoSkills.find((s) => s.id === 'frame-atlas-102') ||
        aiVideoSkills.find((s) => s.id === 'stopmotion-felt-clay') ||
        aiVideoSkills[0]
      setStyleSkillID(preferred.id)
    }
  }, [aiVideoSkills.length, styleSkillID])

  useEffect(() => {
    if (!imageModelID && imageModels.length > 0) {
      setImageModelID((imageModels.find((m) => m.isDefault) || imageModels[0]).id)
    }
  }, [imageModels, imageModelID])

  useEffect(() => {
    if (!videoModelID && videoModels.length > 0) {
      const def = videoModels.find((m) => m.isDefault) || videoModels[0]
      setVideoModelID(def.id)
      if (def.defaultDurationSec > 0) setClipDur(String(def.defaultDurationSec))
      if (def.defaultSize) setMediaSize(def.defaultSize)
    }
  }, [videoModels, videoModelID])

  function applyProjectState(p: AIVideoProjectStateDTO) {
    setProjectID(p.projectID || '')
    setTopic(p.topic || '')
    setCustomPrompt(p.customPrompt || '')
    setCopySkillID(p.copySkillID || '')
    if (p.styleSkillID) setStyleSkillID(p.styleSkillID)
    setTargetDuration(p.targetDuration || '20')
    setClipDur(p.clipDuration || '5')
    setAspect(p.aspect || settings.defaultAspect || '9:16')
    setMediaSize(p.mediaSize || (p.aspect === '16:9' ? '1280x720' : '720x1280'))
    if (p.imageModelID) setImageModelID(p.imageModelID)
    if (p.videoModelID) setVideoModelID(p.videoModelID)
    setAudioFusionEnabled(p.audioFusionEnabled ?? true)
    setAudioMode(p.audioMode === 'file' ? 'file' : 'tts')
    setExternalAudioPath(p.externalAudioPath || '')
    if (p.voice) setVoice(p.voice)
    setRateNum(typeof p.rateNum === 'number' ? p.rateNum : 0)
    setBgmPath(p.bgmPath || '')
    setBgmVolume(typeof p.bgmVolume === 'number' ? p.bgmVolume : 0.28)
    setAutoTrimSilence(p.autoTrimSilence ?? true)
    setSubtitleEnabled(p.subtitleEnabled ?? true)
    setSubtitleSize(p.subtitleSize || 60)
    setSubtitleColor(p.subtitleColor || '#FFFFFF')
    setSafeZone((p.safeZone as SafeZone) || 'douyin')
    setTransition(p.transition || 'fade')
    setStyleBible(p.styleBible || '')
    setScript(p.script || '')
    setDouyinTitle(p.douyinTitle || '')
    setDouyinTags(p.douyinTags || [])
    setXhsTitle(p.xhsTitle || '')
    setXHSTags(p.xhsTags || [])
    setAssets(p.assets || [])
    setShots(p.shots || [])
    setErrorMsg('')
  }

  function resetNewProject() {
    setProjectID('')
    setTopic('')
    setCustomPrompt('')
    setStyleBible('')
    setScript('')
    setDouyinTitle('')
    setDouyinTags([])
    setXhsTitle('')
    setXHSTags([])
    setAssets([])
    setShots([])
    setOpenAudioShot({})
    setErrorMsg('')
    setInfoMsg('已新建空白工程')
  }

  // Load saved AI video projects from SQLite on mount so progress survives restarts/tab switches.
  useEffect(() => {
    app()
      ?.ListAIVideoProjects()
      .then((list) => {
        if (list && list.length > 0) {
          setSavedProjects(list)
          if (injectedProjectID) {
            const match = list.find((p) => p.projectID === injectedProjectID)
            applyProjectState(match || list[0])
            onConsumeInjected?.()
          } else {
            applyProjectState(list[0])
          }
        }
      })
      .catch(() => {})
      .finally(() => setHydrated(true))
  }, [])

  // Handle restore triggered from History page when already mounted
  useEffect(() => {
    if (!hydrated || !injectedProjectID) return
    const existing = savedProjects.find((p) => p.projectID === injectedProjectID)
    if (existing) {
      applyProjectState(existing)
      setInfoMsg(`已恢复历史工程：${existing.topic || existing.projectID}`)
      onConsumeInjected?.()
    } else {
      app()
        ?.ListAIVideoProjects()
        .then((list) => {
          if (list) setSavedProjects(list)
          const match = list?.find((p) => p.projectID === injectedProjectID)
          if (match) {
            applyProjectState(match)
            setInfoMsg(`已恢复历史工程：${match.topic || match.projectID}`)
          }
        })
        .finally(() => onConsumeInjected?.())
    }
  }, [injectedProjectID, hydrated])

  // Handle AI Clone Blueprint import from Video Analyzer page
  useEffect(() => {
    if (!hydrated || !injectedClone) return
    const rm = injectedClone.remake
    const newID = `aiv-${Date.now().toString(36)}`
    setProjectID(newID)
    setTopic(rm.topic || rm.douyinTitle || 'AI 爆款复刻工程')
    setAspect(rm.aspect === '16:9' ? '16:9' : '9:16')
    setMediaSize(rm.aspect === '16:9' ? '1280x720' : '720x1280')
    setTargetDuration(String(rm.targetDurationSec || 20))
    setStyleBible(rm.styleBible || '')
    setScript(rm.fullScript || '')
    setDouyinTitle(rm.douyinTitle || '')
    setDouyinTags(rm.douyinTags || [])
    setXHSTags(rm.xhsTags || [])
    setXhsTitle(rm.xhsTitle || '')
    if (injectedClone.sourceDNA?.recommendedSkillID) {
      const hit = aiVideoSkills.find((s) => s.id === injectedClone.sourceDNA.recommendedSkillID)
      if (hit) setStyleSkillID(hit.id)
    }
    setAssets(
      (rm.assets || []).map((a, i) => ({
        id: a.id || `asset-${i + 1}`,
        name: a.name || `资产 ${i + 1}`,
        kind: a.kind || 'character',
        prompt: a.prompt || '',
        needed: true,
        imagePath: '',
        imageURL: '',
        status: 'idle',
        errorMsg: '',
      })),
    )
    setShots(
      (rm.shots || []).map((s, i) => ({
        id: `shot-${i + 1}`,
        index: s.index || i + 1,
        narration: s.narration || '',
        keyframePrompt: s.keyframePrompt || '',
        keyframePath: '',
        keyframeURL: '',
        keyframeStatus: 'idle',
        keyframeError: '',
        videoPrompt: s.videoPrompt || '',
        durationSec: clampDur(s.durationSec || 5),
        spokenDurationSec: 0,
        refAssetIDs: [],
        audioPrompt: s.audioCue || '',
        audioRefPath: '',
        audioRefURL: '',
        continuityFromPrev: i > 0 ? Boolean(s.continuityFromPrev) : false,
        continuityReason: s.continuityFromPrev ? '复刻原片连贯镜位' : '',
        enabled: true,
        videoPath: '',
        videoURL: '',
        thumbPath: '',
        thumbURL: '',
        status: 'idle',
        progressNote: '',
        errorMsg: '',
      })),
    )
    setInfoMsg(`已导入 AI 复刻蓝图（${(rm.shots || []).length} 个分镜），可直接生成资产图或批量生视频`)
    onNotify?.({
      kind: 'success',
      title: '已导入爆款复刻蓝图',
      message: `共载入 ${(rm.shots || []).length} 个结构化分镜`,
    })
    onConsumeInjected?.()
  }, [injectedClone, hydrated])

  // Debounced auto-save current project to SQLite whenever anything changes.
  useEffect(() => {
    if (!hydrated || !projectID) return
    if (saveTimerRef.current) window.clearTimeout(saveTimerRef.current)
    saveTimerRef.current = window.setTimeout(() => {
      const state: AIVideoProjectStateDTO = {
        projectID,
        topic,
        customPrompt,
        copySkillID,
        styleSkillID,
        targetDuration,
        clipDuration: clipDur,
        aspect,
        mediaSize,
        imageModelID,
        videoModelID,
        audioFusionEnabled,
        audioMode,
        externalAudioPath,
        voice,
        rateNum,
        bgmPath,
        bgmVolume,
        autoTrimSilence,
        subtitleEnabled,
        subtitleSize,
        subtitleColor,
        safeZone,
        transition,
        styleBible,
        script,
        douyinTitle,
        douyinTags,
        xhsTitle,
        xhsTags,
        assets,
        shots,
        updatedAt: new Date().toISOString(),
      }
      app()
        ?.SaveAIVideoProject(state)
        .then(() => {
          setSavedProjects((prev) => {
            const rest = prev.filter((x) => x.projectID !== projectID)
            return [state, ...rest].slice(0, 30)
          })
        })
        .catch(() => {})
    }, 600)
    return () => {
      if (saveTimerRef.current) window.clearTimeout(saveTimerRef.current)
    }
  }, [
    hydrated,
    projectID,
    topic,
    customPrompt,
    copySkillID,
    styleSkillID,
    targetDuration,
    clipDur,
    aspect,
    mediaSize,
    imageModelID,
    videoModelID,
    audioFusionEnabled,
    audioMode,
    externalAudioPath,
    voice,
    rateNum,
    bgmPath,
    bgmVolume,
    autoTrimSilence,
    subtitleEnabled,
    subtitleSize,
    subtitleColor,
    safeZone,
    transition,
    styleBible,
    script,
    douyinTitle,
    douyinTags,
    xhsTitle,
    xhsTags,
    assets,
    shots,
  ])

  useEffect(() => {
    return onEvent<AIVideoProgressEvent>('aivideo:progress', (evt) => {
      if (projectID && evt.projectID && evt.projectID !== projectID) return
      if (evt.kind === 'asset') {
        setAssets((prev) =>
          prev.map((a) =>
            a.id === evt.itemID
              ? {
                  ...a,
                  status: evt.status === 'cancelled' ? 'idle' : (evt.status as AIVideoAssetDTO['status']),
                  imagePath: evt.mediaPath || a.imagePath,
                  imageURL: evt.mediaURL || a.imageURL,
                  errorMsg: evt.error || '',
                }
              : a,
          ),
        )
      } else if (evt.kind === 'keyframe') {
        setShots((prev) =>
          prev.map((s) =>
            s.id === evt.itemID
              ? {
                  ...s,
                  keyframeStatus: evt.status === 'cancelled' ? 'idle' : (evt.status as AIVideoShotDTO['keyframeStatus']),
                  keyframePath: evt.mediaPath || s.keyframePath,
                  keyframeURL: evt.mediaURL || s.keyframeURL,
                  keyframeError: evt.error || '',
                }
              : s,
          ),
        )
      } else if (evt.kind === 'shot') {
        setShots((prev) => {
          const next = prev.map((s) =>
            s.id === evt.itemID
              ? {
                  ...s,
                  status: evt.status === 'cancelled' ? 'idle' : (evt.status as AIVideoShotDTO['status']),
                  progressNote: evt.note || s.progressNote,
                  videoPath: evt.mediaPath || s.videoPath,
                  videoURL: evt.mediaURL || s.videoURL,
                  thumbPath: evt.thumbPath || s.thumbPath,
                  thumbURL: evt.thumbURL || s.thumbURL,
                  errorMsg: evt.error || '',
                }
              : s,
          )
          const busy = next.some((s) => s.enabled && (s.status === 'waiting_prev' || s.status === 'running'))
          if (!busy) setBatchTaskID(null)
          return next
        })
      } else if (evt.kind === 'compose') {
        setComposePct(evt.percent || 0)
        setComposeNote(evt.note || evt.error || '')
      }
    })
  }, [projectID])

  useEffect(() => {
    if (bgmAudioRef.current) {
      bgmAudioRef.current.volume = Math.max(0, Math.min(1, bgmVolume))
    }
  }, [bgmVolume])

  useEffect(() => {
    return () => {
      bgmAudioRef.current?.pause()
      voiceAudioRef.current?.pause()
    }
  }, [])

  const activeVideoModel = videoModels.find((m) => m.id === videoModelID) || videoModels[0]
  const vidMin = activeVideoModel?.minDurationSec && activeVideoModel.minDurationSec > 0 ? activeVideoModel.minDurationSec : 1
  const vidMax = activeVideoModel?.maxDurationSec && activeVideoModel.maxDurationSec > 0 ? Math.max(vidMin, activeVideoModel.maxDurationSec) : 30
  const clampDur = (v: number) => Math.max(vidMin, Math.min(vidMax, Math.round(v || vidMin)))
  const rateStr = `${rateNum >= 0 ? '+' : ''}${rateNum}%`

  async function handlePlan() {
    if (!topic.trim()) {
      setErrorMsg('请先输入短片主题')
      return
    }
    setErrorMsg('')
    setInfoMsg('')
    setPlanning(true)
    const t0 = performance.now()
    try {
      const plan = await app()?.PlanAIVideoStoryboard({
        topic: topic.trim(),
        language: 'zh-CN',
        targetDurationSec: Number(targetDuration) || 20,
        clipDurationSec: clampDur(Number(clipDur) || 5),
        videoModelID,
        copySkillID,
        styleSkillID,
        audioFusionEnabled,
        customPrompt,
      })
      if (plan) {
        setProjectID(plan.projectID)
        setStyleBible(plan.styleBible)
        setScript(plan.script)
        setDouyinTitle(plan.douyinTitle)
        setDouyinTags(plan.douyinTags || [])
        setXhsTitle(plan.xhsTitle)
        setXHSTags(plan.xhsTags || [])
        setAssets(plan.assets || [])
        setShots(plan.shots || [])
        const elapsed = ((performance.now() - t0) / 1000).toFixed(1)
        setInfoMsg(`分镜规划完成（耗时 ${elapsed}s）：${plan.assets?.length || 0} 个资产图 · ${plan.shots?.length || 0} 个分镜`)
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setPlanning(false)
    }
  }

  async function handleGenAllAssets() {
    if (!projectID) return
    if (imageModels.length === 0) {
      setErrorMsg('请先在设置配置生图模型')
      return
    }
    setErrorMsg('')
    setGenAssets(true)
    try {
      const updated = await app()?.GenerateAIVideoAssets(projectID, imageModelID, aspect === '16:9' ? '1280x720' : '768x1344', assets)
      if (updated) setAssets(updated)
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setGenAssets(false)
    }
  }

  async function handleGenSingleAsset(asset: AIVideoAssetDTO) {
    if (!projectID) return
    setErrorMsg('')
    setAssets((prev) => prev.map((a) => (a.id === asset.id ? { ...a, status: 'running', errorMsg: '' } : a)))
    try {
      const updated = await app()?.GenerateSingleAIVideoAsset(projectID, imageModelID, aspect === '16:9' ? '1280x720' : '768x1344', asset)
      if (updated) setAssets((prev) => prev.map((a) => (a.id === updated.id ? updated : a)))
    } catch (e) {
      setErrorMsg(String(e))
    }
  }

  async function handlePickLocalAsset(assetID: string) {
    const p = await app()?.SelectImageFile()
    if (!p) return
    const refs = await app()?.ImportMediaRefs([p], 'image')
    if (refs && refs[0]) {
      setAssets((prev) =>
        prev.map((a) => (a.id === assetID ? { ...a, imagePath: refs[0].path, imageURL: refs[0].previewURL, status: 'success', errorMsg: '' } : a)),
      )
    }
  }

  async function handleDeleteCurrentProject() {
    if (!projectID) return
    await app()?.DeleteAIVideoProject(projectID).catch(() => {})
    setSavedProjects((prev) => {
      const next = prev.filter((p) => p.projectID !== projectID)
      if (next.length > 0) {
        applyProjectState(next[0])
      } else {
        resetNewProject()
      }
      return next
    })
  }

  async function handleGenAllKeyframes(force = false) {
    if (!projectID || shots.length === 0) return
    if (imageModels.length === 0) {
      setErrorMsg('请先在设置配置生图模型')
      return
    }
    setErrorMsg('')
    setGenKeyframes(true)
    try {
      const updated = await app()?.GenerateAIVideoKeyframes(
        projectID,
        imageModelID,
        aspect === '16:9' ? '1280x720' : '768x1344',
        styleBible,
        assets,
        shots,
        force,
      )
      if (updated) {
        setShots(updated)
        setInfoMsg('分镜首帧图已更新，可点缩略图放大审核后再生成视频')
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setGenKeyframes(false)
    }
  }

  async function handleGenSingleKeyframe(shot: AIVideoShotDTO) {
    if (!projectID) return
    if (imageModels.length === 0) {
      setErrorMsg('请先在设置配置生图模型')
      return
    }
    setErrorMsg('')
    setShots((prev) => prev.map((s) => (s.id === shot.id ? { ...s, keyframeStatus: 'running', keyframeError: '' } : s)))
    try {
      const updated = await app()?.GenerateSingleAIVideoKeyframe(
        projectID,
        imageModelID,
        aspect === '16:9' ? '1280x720' : '768x1344',
        styleBible,
        assets,
        shot,
      )
      if (updated) setShots((prev) => prev.map((s) => (s.id === updated.id ? updated : s)))
    } catch (e) {
      setErrorMsg(String(e))
    }
  }

  async function handlePickLocalKeyframe(shotID: string) {
    const p = await app()?.SelectImageFile()
    if (!p) return
    const refs = await app()?.ImportMediaRefs([p], 'image')
    if (refs && refs[0]) {
      setShots((prev) =>
        prev.map((s) =>
          s.id === shotID
            ? { ...s, keyframePath: refs[0].path, keyframeURL: refs[0].previewURL, keyframeStatus: 'success', keyframeError: '' }
            : s,
        ),
      )
    }
  }

  async function handleMeasureDurations() {
    if (!projectID || shots.length === 0) return
    setErrorMsg('')
    setMeasuringDurs(true)
    try {
      const updated = await app()?.MeasureAIVideoShotDurations(projectID, shots, voice, rateStr, vidMin, vidMax)
      if (updated) {
        setShots(updated)
        setInfoMsg('已按每镜旁白真实语速对齐分镜秒数，拼接时将柔和变速贴合')
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setMeasuringDurs(false)
    }
  }

  async function handleBatchGenerateShots(forceRegenerate = false) {
    if (!projectID || shots.length === 0) return
    if (videoModels.length === 0) {
      setErrorMsg('请先在设置配置 AI 视频模型')
      return
    }
    const targetCount = shots.filter((s) => s.enabled && (forceRegenerate || !(s.status === 'success' && s.videoPath))).length
    if (targetCount === 0) {
      setInfoMsg('所有启用分镜均已完成；如需重新生成请点「全部重生成」')
      return
    }
    setErrorMsg('')
    setInfoMsg('')
    setShots((prev) =>
      prev.map((s) => {
        if (!s.enabled) return s
        if (!forceRegenerate && s.status === 'success' && s.videoPath) return s
        return { ...s, status: s.continuityFromPrev ? 'waiting_prev' : 'running', progressNote: '准备队列…', errorMsg: '' }
      }),
    )
    try {
      const taskID = await app()?.BatchGenerateAIVideoShots({
        projectID,
        videoModelID,
        size: mediaSize,
        styleBible,
        assets,
        shots,
        forceRegenerate,
      })
      if (taskID) setBatchTaskID(taskID)
    } catch (e) {
      setErrorMsg(String(e))
      setBatchTaskID(null)
    }
  }

  async function handleRegenShot(idx: number) {
    if (!projectID) return
    const shot = shots[idx]
    const prevShot = shots.slice(0, idx).reverse().find((s) => s.enabled && s.videoPath)
    setErrorMsg('')
    setShots((prev) => prev.map((s) => (s.id === shot.id ? { ...s, status: 'running', errorMsg: '', progressNote: '单镜重生成…' } : s)))
    try {
      const updated = await app()?.GenerateSingleAIVideoShot({
        projectID,
        videoModelID,
        size: mediaSize,
        styleBible,
        assets,
        shot,
        prevVideoPath: shot.continuityFromPrev ? prevShot?.videoPath || '' : '',
      })
      if (updated) setShots((prev) => prev.map((s) => (s.id === updated.id ? updated : s)))
    } catch (e) {
      setErrorMsg(String(e))
    }
  }

  function moveShot(idx: number, delta: -1 | 1) {
    const target = idx + delta
    if (target < 0 || target >= shots.length) return
    setShots((prev) => {
      const copy = [...prev]
      const [item] = copy.splice(idx, 1)
      copy.splice(target, 0, item)
      return copy.map((s, i) => ({ ...s, index: i + 1, continuityFromPrev: i === 0 ? false : s.continuityFromPrev }))
    })
  }

  async function handleSynthShotAudio(shot: AIVideoShotDTO) {
    const txt = (shot.narration || shot.audioPrompt || '').trim()
    if (!txt) {
      setErrorMsg('请先填写该镜台词或口播文字再生成参考音轨')
      return
    }
    setErrorMsg('')
    try {
      const res = await app()?.SynthesizeAIVideoShotAudio(projectID, shot.id, txt, voice, rateStr)
      if (res) {
        setShots((prev) => prev.map((s) => (s.id === shot.id ? { ...s, audioRefPath: res.path, audioRefURL: res.audioURL } : s)))
      }
    } catch (e) {
      setErrorMsg(String(e))
    }
  }

  async function handlePickShotAudio(shotID: string) {
    const p = await app()?.SelectAudioFile()
    if (!p) return
    const refs = await app()?.ImportMediaRefs([p], 'audio')
    if (refs && refs[0]) {
      setShots((prev) => prev.map((s) => (s.id === shotID ? { ...s, audioRefPath: refs[0].path, audioRefURL: refs[0].previewURL } : s)))
    }
  }

  async function handlePreviewVoice(sampleOverride?: string, shotID?: string) {
    if (previewingVoice || (shotID && previewingShotID === shotID)) {
      voiceAudioRef.current?.pause()
      setPreviewingVoice(false)
      setPreviewingShotID('')
      return
    }
    const sample = (sampleOverride || script || topic || '这是一段 AI 视频配音音色与语速试听效果。').trim().slice(0, 60)
    setErrorMsg('')
    if (shotID) setPreviewingShotID(shotID)
    else setPreviewingVoice(true)
    try {
      const key = `${voice}|${rateStr}|${sample}`
      let url = ''
      if (synthSampleCacheRef.current.key === key && synthSampleCacheRef.current.url) {
        url = synthSampleCacheRef.current.url
      } else {
        const res = await app()?.PreviewVoice(sample, settings.ttsProvider, voice, rateStr)
        url = res?.audioURL || ''
        synthSampleCacheRef.current = { key, url }
      }
      if (url && voiceAudioRef.current) {
        bgmAudioRef.current?.pause()
        setMixingPreview(false)
        voiceAudioRef.current.src = url
        voiceAudioRef.current.volume = 1
        await voiceAudioRef.current.play()
      }
    } catch (e) {
      setErrorMsg(String(e))
      setPreviewingVoice(false)
      setPreviewingShotID('')
    }
  }

  async function handleToggleMixPreview() {
    if (mixingPreview) {
      bgmAudioRef.current?.pause()
      voiceAudioRef.current?.pause()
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
        const sample = (script || topic || '这是一段人声与背景音乐混音试听效果。').slice(0, 40)
        const key = `${voice}|${rateStr}|${sample}`
        if (synthSampleCacheRef.current.key === key && synthSampleCacheRef.current.url) {
          vURL = synthSampleCacheRef.current.url
        } else {
          const res = await app()?.PreviewVoice(sample, settings.ttsProvider, voice, rateStr)
          vURL = res?.audioURL || ''
          synthSampleCacheRef.current = { key, url: vURL }
        }
      }
      if (bgmURL && bgmAudioRef.current) {
        bgmAudioRef.current.src = bgmURL
        bgmAudioRef.current.loop = true
        bgmAudioRef.current.volume = Math.max(0, Math.min(1, bgmVolume))
        await bgmAudioRef.current.play()
      }
      if (vURL && voiceAudioRef.current) {
        voiceAudioRef.current.src = vURL
        voiceAudioRef.current.volume = 1
        await voiceAudioRef.current.play()
      }
      setMixingPreview(true)
    } catch (e) {
      setErrorMsg(String(e))
      setMixingPreview(false)
    }
  }

  async function handleCompose() {
    const readyCount = shots.filter((s) => s.enabled && s.videoPath).length
    if (readyCount === 0) {
      setErrorMsg('请先生成至少一个启用的分镜视频')
      return
    }
    setErrorMsg('')
    setComposing(true)
    setComposePct(10)
    setComposeNote('正在初始化拼接任务…')
    try {
      const rec = await app()?.ComposeAIVideoProject({
        projectID,
        topic: topic.trim() || 'AI视频成片',
        script,
        douyinTitle,
        douyinTags,
        xhsTitle,
        xhsTags,
        aspect,
        editEngine,
        transition,
        audioFusionEnabled,
        audioMode,
        externalAudioPath,
        autoTrimSilence,
        voice,
        rate: rateStr,
        bgmPath,
        bgmVolume,
        subtitleEnabled,
        subtitleSize,
        subtitleColor,
        subtitleSafeZone: aspect === '16:9' ? 'none' : safeZone,
        shots,
      })
      if (rec?.id) {
        setInfoMsg(editEngine === 'jianying' ? '已导出剪映草稿，打开剪映即可继续精剪' : '已拼接并导出到成片库')
        onVideoCreated(rec.id)
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setComposing(false)
    }
  }

  const readyShotCount = shots.filter((s) => s.enabled && s.videoPath).length
  const enabledShotCount = shots.filter((s) => s.enabled).length
  const pendingShotCount = shots.filter((s) => s.enabled && !(s.status === 'success' && s.videoPath)).length

  return (
    <div className="flex flex-col gap-5 pb-8">
      <audio ref={bgmAudioRef} className="hidden" />
      <audio ref={voiceAudioRef} onEnded={() => { bgmAudioRef.current?.pause(); setMixingPreview(false); setPreviewingVoice(false); setPreviewingShotID('') }} className="hidden" />

      {/* Project Archive Bar */}
      <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card)] px-4 py-2">
        <div className="flex flex-wrap items-center gap-2 text-[12px]">
          <span className="text-[var(--ink-tertiary)]">工程存档</span>
          {savedProjects.length > 0 ? (
            <AppleSelect
              value={projectID}
              onChange={(pid) => {
                const found = savedProjects.find((p) => p.projectID === pid)
                if (found) applyProjectState(found)
              }}
              className="w-64"
              options={savedProjects.map((p) => ({
                value: p.projectID,
                label: p.topic || p.projectID,
                hint: `${p.shots?.length || 0} 镜`,
              }))}
            />
          ) : (
            <span className="text-[var(--ink-secondary)]">暂无历史工程（规划后自动保存至 SQLite）</span>
          )}
          {projectID && (
            <span className="text-[11px] text-[var(--ink-tertiary)]">已自动保存，切页/重启不丢进度</span>
          )}
        </div>
        <div className="flex items-center gap-1.5">
          <button type="button" onClick={resetNewProject} className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11.5px]">
            <Plus className="h-3.5 w-3.5" /> 新建工程
          </button>
          {projectID && (
            <button
              type="button"
              onClick={handleDeleteCurrentProject}
              title="删除当前工程存档"
              className="apple-btn-secondary flex items-center gap-1 px-2 py-1 text-[11.5px] text-[var(--ink-secondary)] hover:text-red-500"
            >
              <Trash2 className="h-3.5 w-3.5" />
            </button>
          )}
        </div>
      </div>

      {errorMsg && (
        <div className="flex items-center gap-2 rounded-xl border border-red-500/25 bg-red-500/10 px-4 py-2.5 text-[12.5px] text-red-500">
          <AlertCircle className="h-4 w-4 shrink-0" />
          <span className="flex-1">{errorMsg}</span>
          <button type="button" onClick={() => setErrorMsg('')}><X className="h-3.5 w-3.5" /></button>
        </div>
      )}
      {infoMsg && (
        <div className="flex items-center justify-between rounded-xl border border-[var(--accent)]/25 bg-[var(--accent-soft)] px-4 py-2 text-[12.5px] text-[var(--ink-primary)]">
          <span>{infoMsg}</span>
          <button type="button" onClick={() => setInfoMsg('')} className="text-[11px] text-[var(--ink-secondary)]">关闭</button>
        </div>
      )}

      {/* Card 1: Storyboard Planner */}
      <section className="apple-card p-5">
        <div className="mb-3.5 flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2">
            <Clapperboard className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
            <h2 className="text-[14px] font-semibold">AI 视频全自动策划</h2>
          </div>
          <button
            type="button"
            role="switch"
            aria-checked={audioFusionEnabled}
            onClick={() => setAudioFusionEnabled((v) => !v)}
            className="flex cursor-pointer items-center gap-2 text-[12px]"
          >
            <span className={audioFusionEnabled ? 'font-medium text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'}>
              全局音频融合
            </span>
            <span className={`relative inline-flex h-5 w-9 shrink-0 items-center rounded-full ${audioFusionEnabled ? 'bg-[var(--accent)]' : 'border border-[var(--border-hairline)] bg-[var(--bg-input)]'}`}>
              <span className={`inline-block h-3.5 w-3.5 rounded-full bg-white ${audioFusionEnabled ? 'translate-x-[18px]' : 'translate-x-[3px]'}`} />
            </span>
          </button>
        </div>

        <input
          type="text"
          value={topic}
          onChange={(e) => setTopic(e.target.value)}
          placeholder="输入短片主题，例如：一只迷路的毛毡小猫在雨夜找到回家的路"
          className="apple-input w-full px-3.5 py-2.5 text-[13.5px]"
        />

        <div className="mt-3">
          <div className="mb-1 flex items-center justify-between text-[11.5px] text-[var(--ink-secondary)]">
            <span>全片艺术风格锁（Frame Atlas 32 画风 + 高 Star 电影/动画 Skill）</span>
          </div>
          <VisualSkillPicker
            skills={aiVideoSkills}
            value={styleSkillID}
            onChange={setStyleSkillID}
            label="选择 AI 视频全片画风（含 Frame Atlas 32 画风与特效电影）"
            onManage={onGoTemplates}
          />
        </div>

        <div className="mt-3 grid grid-cols-1 gap-3 md:grid-cols-3">
          <div>
            <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">主题内容 Skill</label>
            <AppleSelect
              value={copySkillID}
              onChange={setCopySkillID}
              options={[
                { value: '', label: '默认（自由编导）' },
                ...copySkills.map((sk) => ({ value: sk.id, label: sk.name })),
              ]}
            />
          </div>
          <div>
            <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">生图资产模型（可选）</label>
            {imageModels.length > 0 ? (
              <AppleSelect
                value={imageModelID}
                onChange={setImageModelID}
                options={imageModels.map((m) => ({ value: m.id, label: m.name }))}
              />
            ) : (
              <button type="button" onClick={onGoSettings} className="apple-btn-secondary w-full px-3 py-2 text-left text-[12px] text-[var(--ink-secondary)]">
                未配置生图模型 · 去设置
              </button>
            )}
          </div>
          <div>
            <label className="mb-1 block text-[11.5px] text-[var(--ink-secondary)]">AI 视频生成模型</label>
            {videoModels.length > 0 ? (
              <AppleSelect
                value={videoModelID}
                onChange={(id) => {
                  setVideoModelID(id)
                  const m = videoModels.find((x) => x.id === id)
                  if (m) {
                    if (m.defaultDurationSec > 0) setClipDur(String(m.defaultDurationSec))
                    if (m.defaultSize) setMediaSize(m.defaultSize)
                  }
                }}
                options={videoModels.map((m) => {
                  const lo = m.minDurationSec > 0 ? m.minDurationSec : 1
                  const hi = m.maxDurationSec > 0 ? Math.max(lo, m.maxDurationSec) : 30
                  return { value: m.id, label: m.name, hint: `${lo}–${hi}s` }
                })}
              />
            ) : (
              <button type="button" onClick={onGoSettings} className="apple-btn-secondary w-full px-3 py-2 text-left text-[12px] text-[var(--ink-secondary)]">
                未配置视频模型 · 去设置
              </button>
            )}
          </div>
        </div>

        <div className="mt-3 flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-3 text-[12px] text-[var(--ink-secondary)]">
            <div className="inline-flex rounded-lg bg-[var(--bg-input)] p-0.5">
              {['9:16', '16:9'].map((a) => (
                <button
                  key={a}
                  type="button"
                  onClick={() => {
                    setAspect(a)
                    setMediaSize(a === '16:9' ? '1280x720' : '720x1280')
                  }}
                  className={`rounded-md px-2.5 py-1 font-medium ${aspect === a ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'}`}
                >
                  {a}
                </button>
              ))}
            </div>
            <label className="flex items-center gap-1.5">
              目标总时长
              <input type="number" min={5} max={180} value={targetDuration} onChange={(e) => setTargetDuration(e.target.value)} className="apple-input w-16 px-2 py-1 text-center tabular-nums text-[12px]" />
              秒
            </label>
            <label className="flex items-center gap-1.5">
              默认单镜
              <input type="number" min={vidMin} max={vidMax} value={clipDur} onChange={(e) => setClipDur(e.target.value)} onBlur={() => setClipDur(String(clampDur(Number(clipDur))))} className="apple-input w-14 px-2 py-1 text-center tabular-nums text-[12px]" />
              秒 <span className="text-[11px] text-[var(--ink-tertiary)]">({vidMin}–{vidMax}s)</span>
            </label>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            {(topic.trim() || script.trim() || shots.length > 0) && (
              <button
                type="button"
                onClick={() => setViralOpen(true)}
                className="apple-btn-secondary flex items-center gap-1.5 px-3 py-2 text-[12px]"
              >
                <Flame className="h-3.5 w-3.5 text-[var(--accent)]" />
                热度推测 &amp; 自动迭代
              </button>
            )}
            <button
              type="button"
              onClick={handlePlan}
              disabled={planning}
              className="apple-btn-primary flex items-center gap-1.5 px-4 py-2 text-[12.5px]"
            >
              {planning ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Wand2 className="h-3.5 w-3.5" />}
              {planning ? 'AI 规划分镜中…' : 'AI 规划分镜与资产'}
            </button>
          </div>
        </div>

        <input
          type="text"
          value={customPrompt}
          onChange={(e) => setCustomPrompt(e.target.value)}
          placeholder="可选补充要求（人物外貌、情绪氛围、镜头运动等）"
          className="apple-input mt-2.5 w-full px-3 py-1.5 text-[12px]"
        />

        {/* Always-accessible Voice & Rate Controls (supports AI TTS / Local Audio / None) */}
        <div className="mt-3 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3">
          <div className="mb-2 flex flex-wrap items-center justify-between gap-2 text-[12px]">
            <span className="flex items-center gap-1.5 font-medium text-[var(--ink-primary)]">
              <Volume2 className="h-3.5 w-3.5 text-[var(--accent)]" />
              全局配音与语速设定
            </span>
            <div className="inline-flex rounded-lg bg-[var(--bg-input)] p-0.5 text-[11px]">
              <button type="button" onClick={() => { setAudioFusionEnabled(true); setAudioMode('tts') }} className={`rounded-md px-2 py-0.5 ${audioFusionEnabled && audioMode === 'tts' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'}`}>AI 配音</button>
              <button type="button" onClick={() => { setAudioFusionEnabled(true); setAudioMode('file') }} className={`rounded-md px-2 py-0.5 ${audioFusionEnabled && audioMode === 'file' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'}`}>本地音频</button>
              <button type="button" onClick={() => setAudioFusionEnabled(false)} className={`rounded-md px-2 py-0.5 ${!audioFusionEnabled ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'}`}>不加配音</button>
            </div>
          </div>
          {!audioFusionEnabled ? (
            <div className="text-[11.5px] text-[var(--ink-tertiary)]">
              已关闭 AI 配音：拼接成片将保留视频原声（可在下方可选叠加 BGM）。
            </div>
          ) : audioMode === 'tts' ? (
            <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
              <div className="flex items-center gap-2">
                <AppleSelect
                  value={voice}
                  onChange={setVoice}
                  className="flex-1"
                  options={voices.map((v) => ({
                    value: v.id,
                    label: v.name,
                    hint: v.provider === 'jianying_sami' ? '剪映 SAMI' : v.provider === 'local_sapi' ? '本地离线' : 'Edge 神经语音',
                  }))}
                />
                <button
                  type="button"
                  onClick={() => handlePreviewVoice()}
                  title="试听当前音色与语速"
                  className="apple-btn-secondary flex h-8 shrink-0 items-center gap-1 px-2.5 text-[11.5px]"
                >
                  {previewingVoice ? <Square className="h-3 w-3" /> : <Play className="h-3 w-3" />}
                  {previewingVoice ? '停止' : '试听'}
                </button>
              </div>
              <div>
                <div className="mb-1 flex items-center justify-between text-[11.5px] text-[var(--ink-secondary)]">
                  <span>语速调节</span>
                  <span className="tabular-nums font-semibold text-[var(--ink-primary)]">{rateStr}</span>
                </div>
                <input
                  type="range"
                  min={-25}
                  max={40}
                  step={5}
                  value={rateNum}
                  onChange={(e) => setRateNum(Number(e.target.value))}
                  className="apple-slider w-full"
                />
              </div>
            </div>
          ) : (
            <button
              type="button"
              onClick={async () => { const p = await app()?.SelectAudioFile(); if (p) setExternalAudioPath(p) }}
              className="apple-btn-secondary flex w-full items-center gap-2 px-3 py-1.5 text-[12px]"
            >
              <FolderOpen className="h-3.5 w-3.5 text-[var(--accent)]" />
              <span className="truncate">{externalAudioPath || '点击选择本地 .mp3 / .wav / .m4a 音频文件…'}</span>
            </button>
          )}
        </div>
      </section>

      {/* Card 2: Style Bible & Reference Assets */}
      {projectID && (
        <section className="apple-card p-5">
          <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <ImageIcon className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
              <h2 className="text-[14px] font-semibold">全片风格锚点与参考资产图</h2>
              <span className="text-[11.5px] text-[var(--ink-tertiary)]">固定角色与场景画风，按需生成</span>
            </div>
            {assets.length > 0 && (
              <button type="button" onClick={handleGenAllAssets} disabled={genAssets} className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]">
                {genAssets ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Sparkles className="h-3.5 w-3.5" />}
                {genAssets ? '生成资产图中…' : '一键生成所需资产图'}
              </button>
            )}
          </div>
          <textarea
            rows={2}
            value={styleBible}
            onChange={(e) => setStyleBible(e.target.value)}
            placeholder="Style Bible（全局艺术风格锁定描述）"
            className="apple-input mb-3 w-full resize-none px-3 py-2 text-[12px] text-[var(--ink-secondary)]"
          />
          {assets.length === 0 ? (
            <div className="text-[12px] text-[var(--ink-tertiary)]">AI 判断本次主题无需提前生图，可直接批量生成分镜视频。</div>
          ) : (
            <div className="grid grid-cols-1 gap-3 md:grid-cols-2 lg:grid-cols-3">
              {assets.map((as) => (
                <div key={as.id} className="flex flex-col gap-2 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3">
                  <div className="flex items-center justify-between gap-2">
                    <label className="flex items-center gap-1.5 text-[12.5px] font-medium">
                      <input
                        type="checkbox"
                        checked={as.needed}
                        onChange={(e) => setAssets((prev) => prev.map((x) => (x.id === as.id ? { ...x, needed: e.target.checked } : x)))}
                        className="h-3.5 w-3.5 accent-[var(--accent)]"
                      />
                      <span>{as.name}</span>
                    </label>
                    <span className="rounded bg-[var(--bg-input)] px-1.5 py-0.5 text-[10px] text-[var(--ink-tertiary)]">
                      {as.kind === 'character' ? '角色' : as.kind === 'prop' ? '道具' : '场景'}
                    </span>
                  </div>
                  {as.imageURL ? (
                    <button type="button" onClick={() => setLightboxURL(as.imageURL)} className="overflow-hidden rounded-lg border border-[var(--border-hairline)]">
                      <img src={as.imageURL} alt={as.name} className="h-36 w-full object-cover" />
                    </button>
                  ) : (
                    <div className="flex h-24 items-center justify-center rounded-lg border border-dashed border-[var(--border-hairline)] text-[11px] text-[var(--ink-tertiary)]">
                      {as.status === 'running' ? '正在生图…' : as.status === 'failed' ? as.errorMsg || '生成失败' : '待生成 / 可选本地图'}
                    </div>
                  )}
                  <textarea
                    rows={2}
                    value={as.prompt}
                    onChange={(e) => setAssets((prev) => prev.map((x) => (x.id === as.id ? { ...x, prompt: e.target.value } : x)))}
                    className="apple-input w-full resize-none px-2.5 py-1 text-[11px]"
                  />
                  <div className="flex items-center gap-1.5">
                    <button type="button" onClick={() => handleGenSingleAsset(as)} disabled={as.status === 'running'} className="apple-btn-secondary flex-1 py-1 text-[11px]">
                      {as.status === 'running' ? '生成中…' : as.imageURL ? '重生成' : '生成此图'}
                    </button>
                    <button type="button" onClick={() => handlePickLocalAsset(as.id)} className="apple-btn-secondary px-2.5 py-1 text-[11px]">
                      本地图
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </section>
      )}

      {/* Card 3: Shot Deck (Batch Generate + Continuity + Preview + Reorder/Prune) */}
      {shots.length > 0 && (
        <section className="apple-card p-5">
          <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <Film className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.7} />
              <h2 className="text-[14px] font-semibold">分镜批量生成与剪辑台</h2>
              <span className="tabular-nums text-[11.5px] text-[var(--ink-tertiary)]">
                已完成 {readyShotCount} / 启用 {enabledShotCount} 镜
              </span>
            </div>
            <div className="flex flex-wrap items-center gap-2">
              {audioFusionEnabled && (
                <button
                  type="button"
                  onClick={handleMeasureDurations}
                  disabled={measuringDurs}
                  className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                  title="逐镜试合成旁白并读取真实秒数，减少拼接定格"
                >
                  {measuringDurs ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Clock className="h-3.5 w-3.5" />}
                  {measuringDurs ? '测算中…' : '按旁白测算时长'}
                </button>
              )}
              {imageModels.length > 0 && (
                <button
                  type="button"
                  onClick={() => handleGenAllKeyframes(false)}
                  disabled={genKeyframes}
                  className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
                  title="先生成每镜开场首帧图审核构图与人物一致性，再低成本图生视频"
                >
                  {genKeyframes ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <ImageIcon className="h-3.5 w-3.5" />}
                  {genKeyframes ? '生成首帧中…' : '批量生成首帧图'}
                </button>
              )}
              {batchTaskID ? (
                <button type="button" onClick={() => { app()?.CancelGenerate(batchTaskID); setBatchTaskID(null) }} className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]">
                  <Square className="h-3.5 w-3.5" /> 取消批量生成
                </button>
              ) : (
                <>
                  <button
                    type="button"
                    onClick={() => handleBatchGenerateShots(false)}
                    disabled={pendingShotCount === 0}
                    className="apple-btn-primary flex items-center gap-1.5 px-3.5 py-1.5 text-[12px]"
                  >
                    <Sparkles className="h-3.5 w-3.5" />
                    {pendingShotCount > 0 ? `生成待完成分镜 (${pendingShotCount} 镜)` : '全部已完成'}
                  </button>
                  {readyShotCount > 0 && (
                    <button
                      type="button"
                      onClick={() => handleBatchGenerateShots(true)}
                      className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1.5 text-[11.5px]"
                      title="强制重跑所有启用分镜"
                    >
                      <RefreshCw className="h-3 w-3" /> 全部重生成
                    </button>
                  )}
                </>
              )}
            </div>
          </div>

          <div className="flex flex-col gap-3">
            {shots.map((sh, idx) => {
              const audioOpen = !!openAudioShot[sh.id]
              return (
                <div
                  key={sh.id}
                  className={`grid grid-cols-1 gap-4 rounded-xl border border-[var(--border-hairline)] p-3.5 lg:grid-cols-[minmax(0,1fr)_236px] ${
                    sh.enabled ? 'bg-[var(--bg-card-subtle)]' : 'bg-[var(--bg-input)] opacity-60'
                  }`}
                >
                  <div className="flex flex-col gap-2">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="flex flex-wrap items-center gap-2">
                        <input
                          type="checkbox"
                          checked={sh.enabled}
                          onChange={(e) => setShots((prev) => prev.map((x) => (x.id === sh.id ? { ...x, enabled: e.target.checked } : x)))}
                          className="h-4 w-4 accent-[var(--accent)]"
                        />
                        <span className="text-[12.5px] font-semibold">分镜 #{idx + 1}</span>
                        <label className="flex cursor-pointer items-center gap-1 rounded-full border border-[var(--border-hairline)] bg-[var(--bg-card)] px-2 py-0.5 text-[11px]">
                          <input
                            type="checkbox"
                            disabled={idx === 0}
                            checked={idx > 0 && sh.continuityFromPrev}
                            onChange={(e) => setShots((prev) => prev.map((x) => (x.id === sh.id ? { ...x, continuityFromPrev: e.target.checked } : x)))}
                            className="h-3 w-3 accent-[var(--accent)]"
                          />
                          <Link2 className="h-3 w-3 text-[var(--accent)]" />
                          <span>连贯衔接上一镜</span>
                        </label>
                        {sh.continuityFromPrev && idx > 0 && (
                          <span className="text-[10.5px] text-[var(--accent)]" title={sh.continuityReason}>
                            自动等待上一镜尾帧
                          </span>
                        )}
                      </div>
                      <div className="flex items-center gap-1">
                        <input
                          type="number"
                          min={vidMin}
                          max={vidMax}
                          value={sh.durationSec}
                          onChange={(e) => setShots((prev) => prev.map((x) => (x.id === sh.id ? { ...x, durationSec: clampDur(Number(e.target.value)) } : x)))}
                          className="apple-input w-12 px-1.5 py-0.5 text-center tabular-nums text-[11.5px]"
                        />
                        <span className="mr-1 text-[11px] text-[var(--ink-tertiary)]">s</span>
                        {sh.spokenDurationSec > 0 && (
                          <span className="mr-1 rounded bg-[var(--accent-soft)] px-1.5 py-0.5 tabular-nums text-[10px] text-[var(--accent)]">
                            口播 {sh.spokenDurationSec.toFixed(1)}s
                          </span>
                        )}
                        <button type="button" onClick={() => moveShot(idx, -1)} disabled={idx === 0} className="rounded p-1 hover:bg-[var(--bg-input)] disabled:opacity-30"><ArrowUp className="h-3.5 w-3.5" /></button>
                        <button type="button" onClick={() => moveShot(idx, 1)} disabled={idx === shots.length - 1} className="rounded p-1 hover:bg-[var(--bg-input)] disabled:opacity-30"><ArrowDown className="h-3.5 w-3.5" /></button>
                      </div>
                    </div>

                    <input
                      type="text"
                      value={sh.narration}
                      onChange={(e) => setShots((prev) => prev.map((x) => (x.id === sh.id ? { ...x, narration: e.target.value } : x)))}
                      placeholder="旁白 / 字幕句子"
                      className="apple-input px-2.5 py-1.5 text-[12px]"
                    />
                    <textarea
                      rows={2}
                      value={sh.videoPrompt}
                      onChange={(e) => setShots((prev) => prev.map((x) => (x.id === sh.id ? { ...x, videoPrompt: e.target.value } : x)))}
                      placeholder="画面生成提示词（已融入全局风格）"
                      className="apple-input resize-none px-2.5 py-1.5 text-[11.5px] text-[var(--ink-secondary)]"
                    />

                    {/* Optional Keyframe Row */}
                    <div className="flex flex-wrap items-center gap-2.5 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card)] p-2">
                      {idx > 0 && sh.continuityFromPrev ? (
                        <span className="text-[11px] text-[var(--accent)]">首帧：自动等待并截取上一镜尾帧衔接（跳过独立首帧图）</span>
                      ) : (
                        <>
                          {sh.keyframeURL ? (
                            <button
                              type="button"
                              onClick={() => setLightboxURL(sh.keyframeURL)}
                              className="h-14 w-10 shrink-0 overflow-hidden rounded border border-[var(--border-hairline)]"
                              title="点击放大查看首帧图"
                            >
                              <img src={sh.keyframeURL} alt="首帧" className="h-full w-full object-cover" />
                            </button>
                          ) : (
                            <div className="flex h-14 w-10 shrink-0 items-center justify-center rounded border border-dashed border-[var(--border-hairline)] text-[9.5px] text-[var(--ink-tertiary)]">
                              {sh.keyframeStatus === 'running' ? '生图中' : '无首帧'}
                            </div>
                          )}
                          <input
                            type="text"
                            value={sh.keyframePrompt || ''}
                            onChange={(e) => setShots((prev) => prev.map((x) => (x.id === sh.id ? { ...x, keyframePrompt: e.target.value } : x)))}
                            placeholder="可选：开场第 1 帧静态构图提示词（先出图审脸再图生视频）"
                            className="apple-input min-w-[160px] flex-1 px-2 py-1 text-[11px]"
                          />
                          <button
                            type="button"
                            onClick={() => handleGenSingleKeyframe(sh)}
                            disabled={sh.keyframeStatus === 'running'}
                            className="apple-btn-secondary shrink-0 px-2 py-1 text-[11px]"
                          >
                            {sh.keyframeStatus === 'running' ? '生成中…' : sh.keyframeURL ? '重出首帧' : '生成首帧'}
                          </button>
                          <button
                            type="button"
                            onClick={() => handlePickLocalKeyframe(sh.id)}
                            className="apple-btn-secondary shrink-0 px-2 py-1 text-[11px]"
                          >
                            本地图
                          </button>
                        </>
                      )}
                    </div>

                    {assets.length > 0 && (
                      <div className="flex flex-wrap items-center gap-1.5 text-[11px]">
                        <span className="text-[var(--ink-tertiary)]">引用资产：</span>
                        {assets.map((as) => {
                          const checked = sh.refAssetIDs?.includes(as.id)
                          return (
                            <button
                              key={as.id}
                              type="button"
                              onClick={() =>
                                setShots((prev) =>
                                  prev.map((x) => {
                                    if (x.id !== sh.id) return x
                                    const cur = x.refAssetIDs || []
                                    return { ...x, refAssetIDs: checked ? cur.filter((id) => id !== as.id) : [...cur, as.id] }
                                  }),
                                )
                              }
                              className={`rounded-full border px-2 py-0.5 ${
                                checked ? 'border-[var(--accent)] bg-[var(--accent-soft)] text-[var(--accent)]' : 'border-[var(--border-hairline)] text-[var(--ink-secondary)]'
                              }`}
                            >
                              {as.name}
                            </button>
                          )
                        })}
                      </div>
                    )}

                    <div>
                      <button
                        type="button"
                        onClick={() => setOpenAudioShot((prev) => ({ ...prev, [sh.id]: !audioOpen }))}
                        className="flex items-center gap-1 text-[11px] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]"
                      >
                        {audioOpen ? <ChevronUp className="h-3 w-3" /> : <ChevronDown className="h-3 w-3" />}
                        <Volume2 className="h-3 w-3" />
                        <span>单镜音频设定（非必选：台词提示词 / 参考音轨）</span>
                        {sh.audioRefPath && <span className="text-[var(--accent)]">· 已绑定音频</span>}
                      </button>
                      {audioOpen && (
                        <div className="mt-2 flex flex-wrap items-center gap-2 rounded-lg bg-[var(--bg-card)] p-2.5">
                          <input
                            type="text"
                            value={sh.audioPrompt}
                            onChange={(e) => setShots((prev) => prev.map((x) => (x.id === sh.id ? { ...x, audioPrompt: e.target.value } : x)))}
                            placeholder="人物台词或环境音效提示词（如：雨滴声、轻声叹气）"
                            className="apple-input flex-1 min-w-[200px] px-2.5 py-1 text-[11.5px]"
                          />
                          <button type="button" onClick={() => handlePickShotAudio(sh.id)} className="apple-btn-secondary px-2.5 py-1 text-[11px]">
                            选音频
                          </button>
                          <button
                            type="button"
                            onClick={() => handlePreviewVoice(sh.narration || sh.audioPrompt, sh.id)}
                            className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11px]"
                          >
                            {previewingShotID === sh.id ? <Square className="h-3 w-3" /> : <Play className="h-3 w-3" />}
                            {previewingShotID === sh.id ? '停止' : '试听本镜'}
                          </button>
                          <button type="button" onClick={() => handleSynthShotAudio(sh)} className="apple-btn-secondary px-2.5 py-1 text-[11px]">
                            TTS 生成音轨
                          </button>
                          {sh.audioRefURL && <audio controls src={sh.audioRefURL} className="h-7 w-full" />}
                        </div>
                      )}
                    </div>
                  </div>

                  {/* Shot Preview */}
                  <div className="flex min-w-0 flex-col gap-2">
                    <div className="flex h-[150px] items-center justify-center overflow-hidden rounded-lg border border-[var(--border-hairline)] bg-black/40">
                      {sh.videoURL ? (
                        <video controls src={sh.videoURL} poster={sh.thumbURL || undefined} className="h-full w-full object-contain" />
                      ) : (
                        <div className="px-3 text-center text-[11px] text-white/60">
                          {sh.status === 'waiting_prev'
                            ? '等待上一镜尾帧…'
                            : sh.status === 'running'
                              ? sh.progressNote || '生成中…'
                              : sh.status === 'failed'
                                ? sh.errorMsg || '生成失败'
                                : '待生成'}
                        </div>
                      )}
                    </div>
                    <div className="flex items-center justify-between gap-2 text-[11px]">
                      <span className={`shrink-0 whitespace-nowrap ${
                        sh.status === 'success' ? 'text-[var(--status-green)]'
                          : sh.status === 'failed' ? 'text-red-500'
                            : sh.status === 'running' || sh.status === 'waiting_prev' ? 'text-[var(--accent)]'
                              : 'text-[var(--ink-tertiary)]'
                      }`}>
                        {sh.status === 'success' ? '已就绪' : sh.status === 'failed' ? '失败' : sh.status === 'waiting_prev' ? '等待衔接' : sh.status === 'running' ? '生成中' : '未生成'}
                      </span>
                      <button
                        type="button"
                        onClick={() => handleRegenShot(idx)}
                        disabled={sh.status === 'running'}
                        className="apple-btn-secondary flex shrink-0 items-center gap-1 whitespace-nowrap px-2.5 py-1 text-[11px]"
                      >
                        <RefreshCw className="h-3 w-3" /> {sh.videoURL ? '重生成' : '单独生成'}
                      </button>
                    </div>
                  </div>
                </div>
              )
            })}
          </div>
        </section>
      )}

      {/* Card 4: Optional Audio Fusion & Final Concat Export */}
      {shots.length > 0 && (
        <section className="apple-card p-5">
          <div className="mb-4 grid grid-cols-1 gap-3 border-b border-[var(--border-hairline)] pb-4 md:grid-cols-2">
            <div className="flex flex-wrap items-center justify-between gap-2 md:col-span-2">
              <span className="text-[12px] font-medium text-[var(--ink-secondary)]">成片配音模式与字幕设置</span>
              <div className="inline-flex rounded-lg bg-[var(--bg-input)] p-0.5 text-[11.5px]">
                <button type="button" onClick={() => { setAudioFusionEnabled(true); setAudioMode('tts') }} className={`rounded-md px-2.5 py-1 ${audioFusionEnabled && audioMode === 'tts' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'}`}>AI 配音</button>
                <button type="button" onClick={() => { setAudioFusionEnabled(true); setAudioMode('file') }} className={`rounded-md px-2.5 py-1 ${audioFusionEnabled && audioMode === 'file' ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'}`}>本地音频</button>
                <button type="button" onClick={() => setAudioFusionEnabled(false)} className={`rounded-md px-2.5 py-1 ${!audioFusionEnabled ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'}`}>不加 AI 配音</button>
              </div>
            </div>

            {audioFusionEnabled ? (
              <>
                <div className="md:col-span-2">
                  <textarea rows={2} value={script} onChange={(e) => setScript(e.target.value)} placeholder="全局旁白文案（用于生成 AI 配音与同步字幕）" className="apple-input w-full resize-none px-3 py-2 text-[12.5px]" />
                </div>
                {audioMode === 'tts' ? (
                  <>
                    <div className="flex items-center gap-2">
                      <AppleSelect
                        value={voice}
                        onChange={setVoice}
                        className="flex-1"
                        options={voices.map((v) => ({
                          value: v.id,
                          label: v.name,
                          hint: v.provider === 'jianying_sami' ? '剪映 SAMI' : v.provider === 'local_sapi' ? '本地离线' : 'Edge 神经语音',
                        }))}
                      />
                      <button
                        type="button"
                        onClick={() => handlePreviewVoice()}
                        className="apple-btn-secondary flex h-8 shrink-0 items-center gap-1 px-2.5 text-[11.5px]"
                      >
                        {previewingVoice ? <Square className="h-3 w-3" /> : <Play className="h-3 w-3" />}
                        {previewingVoice ? '停止' : '试听'}
                      </button>
                    </div>
                    <div className="flex items-center gap-2.5">
                      <span className="shrink-0 text-[11.5px] text-[var(--ink-secondary)]">语速</span>
                      <input type="range" min={-25} max={40} step={5} value={rateNum} onChange={(e) => setRateNum(Number(e.target.value))} className="apple-slider flex-1" />
                      <span className="w-11 shrink-0 text-right tabular-nums text-[12px] font-semibold text-[var(--ink-primary)]">{rateStr}</span>
                    </div>
                  </>
                ) : (
                  <button
                    type="button"
                    onClick={async () => { const p = await app()?.SelectAudioFile(); if (p) setExternalAudioPath(p) }}
                    className="apple-btn-secondary flex items-center gap-2 px-3 py-1.5 text-[12px] md:col-span-2"
                  >
                    <FolderOpen className="h-3.5 w-3.5 text-[var(--accent)]" />
                    <span className="truncate">{externalAudioPath || '点击选择本地配音音频'}</span>
                  </button>
                )}
                <div className="flex flex-wrap items-center gap-3 text-[12px] md:col-span-2">
                  <label className="flex items-center gap-1.5"><input type="checkbox" checked={autoTrimSilence} onChange={(e) => setAutoTrimSilence(e.target.checked)} className="h-3.5 w-3.5 accent-[var(--accent)]" /> 裁剪静音</label>
                  <label className="flex items-center gap-1.5"><input type="checkbox" checked={subtitleEnabled} onChange={(e) => setSubtitleEnabled(e.target.checked)} className="h-3.5 w-3.5 accent-[var(--accent)]" /> 烧录字幕</label>
                  <AppleSelect value={safeZone} onChange={(v) => setSafeZone(v as SafeZone)} className="w-32" options={[{ value: 'douyin', label: '抖音安全区' }, { value: 'xiaohongshu', label: '小红书安全区' }, { value: 'none', label: '纯净' }]} />
                  <input type="number" min={36} max={90} value={subtitleSize} onChange={(e) => setSubtitleSize(Number(e.target.value))} className="apple-input w-14 px-2 py-1 text-center text-[11.5px]" title="字幕字号" />
                  <input type="color" value={subtitleColor} onChange={(e) => setSubtitleColor(e.target.value)} className="h-7 w-7 cursor-pointer rounded border border-[var(--border-hairline)] bg-transparent p-0.5" title="字幕颜色" />
                </div>
              </>
            ) : (
              <div className="text-[12px] text-[var(--ink-tertiary)] md:col-span-2">
                当前为「不加 AI 配音」模式：仅拼接各分镜画面并保留原声（可选下方叠加 BGM）。
              </div>
            )}
          </div>

          <div className="flex flex-wrap items-center justify-between gap-4">
            <div className="flex flex-wrap items-center gap-3">
              <div className="flex items-center gap-2">
                <span className="text-[12px] text-[var(--ink-secondary)]">转场</span>
                <AppleSelect
                  value={transition}
                  onChange={setTransition}
                  className="w-36"
                  options={[
                    { value: 'fade', label: '淡入淡出' },
                    { value: 'dissolve', label: '电影叠化' },
                    { value: 'slideleft', label: '平滑左推' },
                    { value: 'none', label: '利落硬切' },
                  ]}
                />
              </div>
              <select
                value={bgmLibrary.some((b) => b.filePath === bgmPath) ? bgmPath : ''}
                onFocus={() => app()?.ListBGMTracks().then((b) => b && setBgmLibrary(b)).catch(() => {})}
                onChange={(e) => {
                  if (e.target.value) setBgmPath(e.target.value)
                }}
                className="apple-input min-w-[155px] max-w-[220px] px-2.5 py-1.5 text-[12px]"
                title="从模板库 BGM 音乐库选择"
              >
                <option value="">
                  {bgmLibrary.length > 0 ? `从 BGM 库选 (${bgmLibrary.length})…` : 'BGM 库暂无曲目'}
                </option>
                {bgmLibrary.map((b) => (
                  <option key={b.id} value={b.filePath}>
                    [{b.category}] {b.name}
                  </option>
                ))}
              </select>
              <button
                type="button"
                onClick={async () => { const p = await app()?.SelectAudioFile(); if (p) setBgmPath(p) }}
                className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
              >
                <Music2 className="h-3.5 w-3.5" />
                <span className="max-w-[140px] truncate">{bgmPath ? bgmPath.split(/[\\/]/).pop() : '本地导入'}</span>
              </button>
              {bgmPath && (
                <>
                  <input type="range" min={0} max={1} step={0.02} value={bgmVolume} onChange={(e) => setBgmVolume(Number(e.target.value))} className="apple-slider w-24" />
                  <span className="tabular-nums text-[11.5px] text-[var(--ink-secondary)]">{Math.round(bgmVolume * 100)}%</span>
                  <button type="button" onClick={handleToggleMixPreview} className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11.5px]">
                    {mixingPreview ? <Square className="h-3 w-3" /> : <Play className="h-3 w-3" />}
                    {mixingPreview ? '停止' : '试听混音'}
                  </button>
                  <button type="button" onClick={() => { setBgmPath(''); bgmAudioRef.current?.pause(); setMixingPreview(false) }} className="text-[11px] text-[var(--ink-tertiary)]">清除</button>
                </>
              )}
            </div>

            <div className="flex flex-wrap items-center gap-2.5">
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
              <button
                type="button"
                onClick={handleCompose}
                disabled={composing || readyShotCount === 0}
                className="apple-btn-primary flex items-center gap-2 px-5 py-2 text-[13px]"
              >
                {composing ? <Loader2 className="h-4 w-4 animate-spin" /> : <Sparkles className="h-4 w-4" />}
                {composing
                  ? `拼接中 ${composePct}% · ${composeNote}`
                  : editEngine === 'jianying'
                    ? `生成剪映草稿 (${readyShotCount} 镜)`
                    : `自动拼接并导出 (${readyShotCount} 镜)`}
              </button>
            </div>
          </div>
        </section>
      )}

      {lightboxURL && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/85 p-6" onClick={() => setLightboxURL('')}>
          <img src={lightboxURL} alt="资产大图" className="max-h-full max-w-full rounded-xl object-contain" />
        </div>
      )}

      <ViralScoreModal
        open={viralOpen}
        onClose={() => setViralOpen(false)}
        initialRequest={{
          mode: 'ai_video',
          topic,
          title: douyinTitle || topic,
          tags: douyinTags,
          script,
          targetDurationSec: Number(targetDuration) || 20,
          styleName: aiVideoSkills.find((s) => s.id === styleSkillID)?.name || styleSkillID,
          shots: shots.map((s) => ({
            index: s.index,
            narration: s.narration,
            visualPrompt: s.videoPrompt,
            durationSec: s.durationSec,
          })),
        }}
        onApplyOptimized={(patch) => {
          if (patch.title) setDouyinTitle(patch.title)
          if (patch.tags && patch.tags.length > 0) setDouyinTags(patch.tags)
          if (patch.script) setScript(patch.script)
          if (patch.shots && patch.shots.length > 0) {
            setShots((prev) =>
              prev.map((s, i) => {
                const up = patch.shots?.[i]
                if (!up) return s
                return {
                  ...s,
                  narration: up.narration || s.narration,
                  videoPrompt: up.visualPrompt || s.videoPrompt,
                }
              }),
            )
          }
          setInfoMsg('已应用热度迭代优化后的标题、文案与分镜脚本')
        }}
      />
    </div>
  )
}
