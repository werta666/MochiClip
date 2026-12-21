import { useEffect, useState } from 'react'
import {
  AudioLines,
  BookOpen,
  Code2,
  Copy,
  FileText,
  FileUp,
  Film,
  FolderInput,
  FolderOpen,
  LayoutTemplate,
  Music2,
  Pencil,
  Play,
  Plus,
  Save,
  Search,
  Sparkles,
  Square,
  Trash2,
  X,
} from 'lucide-react'
import { app } from '../api'
import { AppleSelect } from '../components/AppleSelect'
import type {
  AnimPreset,
  AnimSkill,
  BGMTrack,
  CopySkill,
  SkillImportReport,
  TemplateConfig,
  VideoTemplate,
  VoiceOption,
} from '../types'

interface TemplatesProps {
  onUseTemplate: (templateID: string) => void
}

const MODE_LABELS: Record<string, string> = {
  stock_mix: '语义混剪',
  web_anim: '网页动画',
  static_audio: '音频配图',
}

const SAFE_ZONE_LABELS: Record<string, string> = {
  none: '纯净画面',
  douyin: '抖音安全区',
  xiaohongshu: '小红书安全区',
}

const COPY_CATEGORY_COLORS: Record<string, string> = {
  短视频口播: '#3B82F6',
  图文种草: '#EC4899',
  提示词润色: '#8B5CF6',
  通用: '#10B981',
}

const ACCENTS = ['#2563EB', '#0EA5E9', '#8B5CF6', '#F59E0B', '#EF4444', '#16A34A', '#18181B']
const COPY_CATEGORIES = ['短视频口播', '图文种草', '提示词润色', '通用']

function safeAccent(color?: string): string {
  const c = (color || '').trim()
  if (!c || c.toLowerCase() === '#18181b') return '#64748B'
  return c
}

function ModeIcon({ mode, color }: { mode: string; color: string }) {
  const props = { className: 'h-4.5 w-4.5', strokeWidth: 1.85, style: { color } }
  if (mode === 'web_anim') return <Code2 {...props} />
  if (mode === 'static_audio') return <AudioLines {...props} />
  return <Film {...props} />
}

function emptyConfig(): TemplateConfig {
  return {
    templateMode: 'web_anim',
    animStyle: 'manim_board',
    animSkillID: 'manim-explainer-board',
    aiPageGenerate: false,
    customHTML: '',
    staticStyle: 'vinyl_wave',
    transition: 'fade',
    aspect: '9:16',
    voice: 'zh-CN-XiaoxiaoNeural',
    rate: '+0%',
    autoTrimSilence: true,
    bgmVolume: 0.14,
    subtitleEnabled: true,
    subtitleSize: 62,
    subtitleColor: '#FFFFFF',
    subtitleSafeZone: 'douyin',
    scriptStyle: '口播干货',
    targetDuration: 45,
  }
}

export function Templates({ onUseTemplate }: TemplatesProps) {
  const [tab, setTab] = useState<'templates' | 'skills' | 'copy' | 'bgm'>('templates')
  const [templates, setTemplates] = useState<VideoTemplate[]>([])
  const [skills, setSkills] = useState<AnimSkill[]>([])
  const [copySkills, setCopySkills] = useState<CopySkill[]>([])
  const [bgmTracks, setBgmTracks] = useState<BGMTrack[]>([])
  const [bgmCategory, setBgmCategory] = useState('全部')
  const [bgmSearch, setBgmSearch] = useState('')
  const [playingBGMID, setPlayingBGMID] = useState('')
  const [bgmAudio, setBgmAudio] = useState<HTMLAudioElement | null>(null)
  const [editingBGM, setEditingBGM] = useState<BGMTrack | null>(null)
  const [skillsDir, setSkillsDir] = useState('')
  const [voices, setVoices] = useState<VoiceOption[]>([])
  const [animPresets, setAnimPresets] = useState<AnimPreset[]>([])

  const [editingTpl, setEditingTpl] = useState<VideoTemplate | null>(null)
  const [editingSkill, setEditingSkill] = useState<AnimSkill | null>(null)
  const [editingCopySkill, setEditingCopySkill] = useState<CopySkill | null>(null)
  const [skillScope, setSkillScope] = useState<'all' | 'web_anim' | 'ai_video'>('all')
  const [skillSearch, setSkillSearch] = useState('')
  const [notice, setNotice] = useState('')
  const [importReport, setImportReport] = useState<SkillImportReport | null>(null)
  const [importingSkills, setImportingSkills] = useState(false)
  const [guideOpen, setGuideOpen] = useState(false)

  async function reload() {
    const [tpls, sks, csks, bgms, dir, vs, ap] = await Promise.all([
      app()?.ListTemplates().catch(() => []) ?? [],
      app()?.ListAnimSkills().catch(() => []) ?? [],
      app()?.ListCopySkills().catch(() => []) ?? [],
      app()?.ListBGMTracks().catch(() => []) ?? [],
      app()?.GetAnimSkillsDir().catch(() => '') ?? '',
      app()?.ListVoices().catch(() => []) ?? [],
      app()?.GetAnimPresets().catch(() => []) ?? [],
    ])
    setTemplates(tpls || [])
    setSkills(sks || [])
    setCopySkills(csks || [])
    setBgmTracks(bgms || [])
    setSkillsDir(dir || '')
    setVoices(vs || [])
    setAnimPresets(ap || [])
  }

  useEffect(() => {
    reload()
  }, [])

  function flash(msg: string) {
    setNotice(msg)
    setTimeout(() => setNotice(''), 2200)
  }

  async function saveTemplate() {
    if (!editingTpl || !editingTpl.name.trim()) return
    await app()?.SaveTemplate(editingTpl)
    setEditingTpl(null)
    flash('模板已保存')
    reload()
  }

  async function duplicateTemplate(t: VideoTemplate) {
    await app()?.SaveTemplate({
      ...t,
      id: '',
      name: t.name + ' (副本)',
      isBuiltin: false,
    })
    flash('已复制模板')
    reload()
  }

  async function saveSkill() {
    if (!editingSkill || !editingSkill.id.trim()) return
    await app()?.SaveAnimSkill(editingSkill)
    setEditingSkill(null)
    flash('动画 Skill 已写入 skills/web-anim/')
    reload()
  }

  async function saveCopySkill() {
    if (!editingCopySkill || !editingCopySkill.name.trim()) return
    await app()?.SaveCopySkill(editingCopySkill)
    setEditingCopySkill(null)
    flash('文案 Skill 已保存')
    reload()
  }

  async function handleImportFiles(target: 'anim' | 'copy') {
    const paths = (await app()?.SelectSkillFiles().catch(() => [])) || []
    if (paths.length === 0) return
    setImportingSkills(true)
    try {
      const rep = await app()?.ImportSkillsFromFiles(paths, target)
      if (rep) {
        setImportReport(rep)
        reload()
      }
    } catch (e) {
      flash('导入失败：' + String(e))
    } finally {
      setImportingSkills(false)
    }
  }

  async function handleImportDir(target: 'anim' | 'copy') {
    const dir = await app()?.SelectDirectory('选择包含 SKILL.md 或 .json 的目录', skillsDir).catch(() => '')
    if (!dir) return
    setImportingSkills(true)
    try {
      const rep = await app()?.ImportSkillsFromDir(dir, target)
      if (rep) {
        setImportReport(rep)
        reload()
      }
    } catch (e) {
      flash('目录导入失败：' + String(e))
    } finally {
      setImportingSkills(false)
    }
  }

  return (
    <div className="h-full overflow-y-auto px-7 py-7">
      <div className="mx-auto flex w-full max-w-[1440px] flex-col">
        <div className="mb-6 flex flex-wrap items-center justify-between gap-4 border-b border-[var(--border-hairline)] pb-5">
          <div>
            <h1 className="text-[22px] font-semibold tracking-tight text-[var(--ink-primary)]">模板库 & Skill</h1>
            <p className="mt-1 text-[13px] text-[var(--ink-secondary)]">
              管理纯模板配方（配音/音频融合）、视觉/动画 SKILL.md 与全模式通用的文案 Skill
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2.5">
            <div className="inline-flex rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-input)] p-1 text-[12.5px]">
              <button
                type="button"
                onClick={() => setTab('templates')}
                className={`flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 font-medium transition-colors ${
                  tab === 'templates'
                    ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]'
                    : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                }`}
              >
                <LayoutTemplate className="h-3.5 w-3.5" />
                成片模板
                <span className="tabular-nums text-[11px] text-[var(--ink-tertiary)]">{templates.length}</span>
              </button>
              <button
                type="button"
                onClick={() => setTab('skills')}
                className={`flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 font-medium transition-colors ${
                  tab === 'skills'
                    ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]'
                    : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                }`}
              >
                <Code2 className="h-3.5 w-3.5" />
                视觉/动画 Skill
                <span className="tabular-nums text-[11px] text-[var(--ink-tertiary)]">{skills.length}</span>
              </button>
              <button
                type="button"
                onClick={() => setTab('copy')}
                className={`flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 font-medium transition-colors ${
                  tab === 'copy'
                    ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]'
                    : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                }`}
              >
                <FileText className="h-3.5 w-3.5" />
                文案 Skill
                <span className="tabular-nums text-[11px] text-[var(--ink-tertiary)]">{copySkills.length}</span>
              </button>
              <button
                type="button"
                onClick={() => setTab('bgm')}
                className={`flex items-center gap-1.5 rounded-lg px-3.5 py-1.5 font-medium transition-colors ${
                  tab === 'bgm'
                    ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]'
                    : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                }`}
              >
                <Music2 className="h-3.5 w-3.5" />
                BGM 音乐库
                <span className="tabular-nums text-[11px] text-[var(--ink-tertiary)]">{bgmTracks.length}</span>
              </button>
            </div>

          {tab === 'templates' ? (
            <button
              type="button"
              onClick={() =>
                setEditingTpl({
                  id: '',
                  name: '新建自定义模板',
                  category: '自定义',
                  description: '',
                  accentColor: '#2563EB',
                  isBuiltin: false,
                  config: emptyConfig(),
                  createdAt: '',
                  updatedAt: '',
                })
              }
              className="apple-btn-primary flex items-center gap-1.5 px-4 py-2 text-[12.5px]"
            >
              <Plus className="h-3.5 w-3.5" />
              新建模板
            </button>
          ) : tab === 'bgm' ? (
            <div className="flex flex-wrap items-center gap-2">
              <button
                type="button"
                onClick={() => app()?.OpenBGMDir()}
                className="apple-btn-secondary flex items-center gap-1.5 px-3 py-2 text-[12px]"
              >
                <FolderOpen className="h-3.5 w-3.5" />
                打开目录
              </button>
              <button
                type="button"
                onClick={async () => {
                  const list = await app()?.ImportBGMTracks().catch((e) => {
                    flash('导入失败：' + String(e))
                    return []
                  })
                  if (list && list.length > 0) {
                    flash(`已导入 ${list.length} 首 BGM`)
                    reload()
                  }
                }}
                className="apple-btn-primary flex items-center gap-1.5 px-4 py-2 text-[12.5px]"
              >
                <Plus className="h-3.5 w-3.5" />
                导入本地 BGM
              </button>
            </div>
          ) : tab === 'copy' ? (
            <div className="flex flex-wrap items-center gap-2">
              <button
                type="button"
                onClick={() => setGuideOpen((v) => !v)}
                className="apple-btn-secondary flex items-center gap-1.5 px-3 py-2 text-[12px]"
              >
                <BookOpen className="h-3.5 w-3.5" />
                格式规范
              </button>
              <button
                type="button"
                disabled={importingSkills}
                onClick={() => handleImportFiles('copy')}
                className="apple-btn-secondary flex items-center gap-1.5 px-3 py-2 text-[12px]"
              >
                <FileUp className="h-3.5 w-3.5" />
                导入 Skill
              </button>
              <button
                type="button"
                disabled={importingSkills}
                onClick={() => handleImportDir('copy')}
                className="apple-btn-secondary flex items-center gap-1.5 px-3 py-2 text-[12px]"
              >
                <FolderInput className="h-3.5 w-3.5" />
                从目录导入
              </button>
              <button
                type="button"
                onClick={() =>
                  setEditingCopySkill({
                    id: '',
                    name: '',
                    category: '短视频口播',
                    description: '',
                    systemRule: '',
                    isBuiltin: false,
                    createdAt: '',
                    updatedAt: '',
                  })
                }
                className="apple-btn-primary flex items-center gap-1.5 px-4 py-2 text-[12.5px]"
              >
                <Plus className="h-3.5 w-3.5" />
                新建文案 Skill
              </button>
            </div>
          ) : (
            <div className="flex flex-wrap items-center gap-2">
              <button
                type="button"
                onClick={() => setGuideOpen((v) => !v)}
                className="apple-btn-secondary flex items-center gap-1.5 px-3 py-2 text-[12px]"
              >
                <BookOpen className="h-3.5 w-3.5" />
                格式规范
              </button>
              <button
                type="button"
                disabled={importingSkills}
                onClick={() => handleImportFiles('anim')}
                className="apple-btn-secondary flex items-center gap-1.5 px-3 py-2 text-[12px]"
              >
                <FileUp className="h-3.5 w-3.5" />
                导入 Skill
              </button>
              <button
                type="button"
                disabled={importingSkills}
                onClick={() => handleImportDir('anim')}
                className="apple-btn-secondary flex items-center gap-1.5 px-3 py-2 text-[12px]"
              >
                <FolderInput className="h-3.5 w-3.5" />
                从目录导入
              </button>
              <button
                type="button"
                onClick={() => skillsDir && app()?.OpenPathInExplorer(skillsDir)}
                className="apple-btn-secondary flex items-center gap-1.5 px-3 py-2 text-[12px]"
              >
                <FolderOpen className="h-3.5 w-3.5" />
                打开目录
              </button>
              <button
                type="button"
                onClick={() =>
                  setEditingSkill({
                    id: 'custom-motion-skill',
                    name: '新建视觉 / 动画 Skill',
                    source: '自定义',
                    scope: 'web_anim',
                    family: '自定义',
                    category: '动态图形',
                    preview: '',
                    description: '用于指导 LLM 生成确定性 HTML5 Canvas 动画或锁定 AI 视频画风',
                    instructions: '1. Keep bottom 22% clear for subtitles.\n2. Drive all motion strictly from window.__setTime(t, dur).',
                    filePath: '',
                    isBuiltin: false,
                  })
                }
                className="apple-btn-primary flex items-center gap-1.5 px-4 py-2 text-[12.5px]"
              >
                <Plus className="h-3.5 w-3.5" />
                新建 Skill
              </button>
            </div>
          )}
        </div>
      </div>

      {notice && (
        <div className="mb-4 rounded-xl bg-[var(--accent-soft)] px-4 py-2 text-[12.5px] text-[var(--accent)]">
          {notice}
        </div>
      )}

      {importReport && (
        <div className="mb-4 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card)] px-4 py-3 text-[12.5px]">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-center gap-3 tabular-nums">
              <span className="font-semibold text-[var(--ink-primary)]">Skill 导入结果：</span>
              <span className="text-[var(--status-green)]">成功 {importReport.imported}</span>
              <span className="text-[var(--status-amber)]">跳过 {importReport.skipped}</span>
              <span className={importReport.errors.length > 0 ? 'text-red-500' : 'text-[var(--ink-tertiary)]'}>
                失败 {importReport.errors.length}
              </span>
              <span className="text-[var(--ink-tertiary)]">（共 {importReport.total} 个文件）</span>
            </div>
            <button
              type="button"
              onClick={() => setImportReport(null)}
              className="rounded p-0.5 text-[var(--ink-tertiary)] hover:bg-[var(--bg-hover)] hover:text-[var(--ink-primary)]"
              title="关闭"
            >
              <X className="h-3.5 w-3.5" />
            </button>
          </div>
          {importReport.errors.length > 0 && (
            <div className="mt-2.5 flex max-h-40 flex-col gap-1 overflow-y-auto border-t border-[var(--border-hairline)] pt-2 text-[11.5px]">
              {importReport.errors.map((err, i) => (
                <div key={`${err.file}-${i}`} className="flex flex-wrap gap-2 text-red-600 dark:text-red-400">
                  <span className="font-mono font-medium">{err.file}</span>
                  <span className="text-[var(--ink-secondary)]">— {err.reason}</span>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {guideOpen && tab !== 'templates' && tab !== 'bgm' && (
        <div className="apple-card mb-4 p-5 text-[12px]">
          <div className="mb-3 flex items-center justify-between">
            <div className="font-semibold text-[var(--ink-primary)]">合规 Skill 文件格式规范（SKILL.md / .json）</div>
            <button
              type="button"
              onClick={() => setGuideOpen(false)}
              className="rounded p-0.5 text-[var(--ink-tertiary)] hover:bg-[var(--bg-hover)]"
            >
              <X className="h-3.5 w-3.5" />
            </button>
          </div>
          <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
            <div>
              <div className="mb-1.5 font-medium text-[var(--ink-secondary)]">SKILL.md Frontmatter 规范（正文需 ≥ 20 字符）</div>
              <pre className="overflow-x-auto rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3 font-mono text-[11.5px] leading-relaxed text-[var(--ink-primary)] select-text">{`---
id: my-motion-style
name: 极简白板手绘
scope: web_anim        # web_anim | ai_video | both
family: 手绘解释
category: 动态图形
description: 适合知识口播的干净白板笔触动画
---
1. Keep bottom 22% clear for subtitles.
2. Drive all motion strictly from window.__setTime(t, dur).`}</pre>
            </div>
            <div>
              <div className="mb-1.5 font-medium text-[var(--ink-secondary)]">.json 规范（支持视觉/动画 Skill 或文案 Skill）</div>
              <pre className="overflow-x-auto rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] p-3 font-mono text-[11.5px] leading-relaxed text-[var(--ink-primary)] select-text">{`{
  "id": "viral-hook-copy",
  "name": "3 秒反常识钩子",
  "scope": "both",
  "family": "口播文案",
  "category": "短视频口播",
  "description": "开篇直接抛反差结论，提升 3s 完播率",
  "instructions": "请先用 1 句反常识结论破题，再给出 3 条可执行步骤……"
}`}</pre>
            </div>
          </div>
        </div>
      )}

      {/* Templates Grid */}
      {tab === 'templates' ? (
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
          {templates.map((t) => {
            const tint = safeAccent(t.accentColor)
            const voiceName = voices.find((v) => v.id === t.config.voice)?.name?.split('·')[0]?.trim() || '默认配音'
            const styleLabel =
              t.config.templateMode === 'web_anim' && t.config.animStyle
                ? t.config.animStyle
                : t.config.templateMode === 'static_audio' && t.config.staticStyle
                  ? t.config.staticStyle
                  : t.config.transition || 'fade'
            return (
              <div
                key={t.id}
                className="apple-card flex flex-col p-5 transition-colors hover:border-[var(--border-strong)]"
              >
                <div className="flex items-start gap-3.5">
                  <div
                    className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border"
                    style={{
                      backgroundColor: `${tint}18`,
                      borderColor: `${tint}33`,
                    }}
                  >
                    <ModeIcon mode={t.config.templateMode} color={tint} />
                  </div>
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <h3 className="truncate text-[15px] font-semibold tracking-tight text-[var(--ink-primary)]">
                        {t.name}
                      </h3>
                      {t.isBuiltin && (
                        <span className="shrink-0 rounded-md border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--ink-tertiary)]">
                          内置
                        </span>
                      )}
                    </div>
                    <div className="mt-1 flex items-center gap-2 text-[11.5px] text-[var(--ink-secondary)]">
                      <span className="font-medium" style={{ color: tint }}>
                        {MODE_LABELS[t.config.templateMode] || t.config.templateMode}
                      </span>
                      <span className="text-[var(--border-strong)]">/</span>
                      <span className="tabular-nums">{t.config.aspect}</span>
                      <span className="text-[var(--border-strong)]">/</span>
                      <span className="tabular-nums">{t.config.targetDuration}s</span>
                    </div>
                  </div>
                </div>

                <p className="mt-3.5 line-clamp-2 min-h-[38px] text-[12.5px] leading-relaxed text-[var(--ink-secondary)]">
                  {t.description || '点击「按此模板生成」进入创作台一键套用配方出片。'}
                </p>

                <div className="mt-3.5 flex flex-wrap items-center gap-1.5 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-3 py-2 text-[11px] text-[var(--ink-secondary)]">
                  <span className="rounded-md bg-[var(--bg-card)] px-2 py-0.5 font-mono text-[10.5px] text-[var(--ink-primary)]">
                    {styleLabel}
                  </span>
                  <span className="rounded-md bg-[var(--bg-card)] px-2 py-0.5">
                    {voiceName}
                  </span>
                  <span className="rounded-md bg-[var(--bg-card)] px-2 py-0.5">
                    {SAFE_ZONE_LABELS[t.config.subtitleSafeZone] || '抖音安全区'}
                  </span>
                </div>

                <div className="mt-4 flex items-center justify-between gap-2 border-t border-[var(--border-hairline)] pt-3.5">
                  <div className="flex items-center gap-1.5">
                    <button
                      type="button"
                      onClick={() => setEditingTpl(t)}
                      className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1.5 text-[12px]"
                    >
                      <Pencil className="h-3 w-3" />
                      编辑
                    </button>
                    <button
                      type="button"
                      onClick={() => duplicateTemplate(t)}
                      className="flex h-8 w-8 items-center justify-center rounded-lg border border-transparent text-[var(--ink-secondary)] transition-colors hover:border-[var(--border-hairline)] hover:bg-[var(--bg-hover)] hover:text-[var(--ink-primary)]"
                      title="复制模板"
                    >
                      <Copy className="h-3.5 w-3.5" />
                    </button>
                    {!t.isBuiltin && (
                      <button
                        type="button"
                        onClick={() => app()?.DeleteTemplate(t.id).then(reload)}
                        className="flex h-8 w-8 items-center justify-center rounded-lg border border-transparent text-[var(--ink-secondary)] transition-colors hover:bg-red-500/10 hover:text-red-500"
                        title="删除模板"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    )}
                  </div>
                  <button
                    type="button"
                    onClick={() => onUseTemplate(t.id)}
                    className="flex items-center gap-1.5 rounded-lg bg-[var(--accent)] px-3.5 py-1.5 text-[12px] font-medium text-white transition-colors hover:bg-[var(--accent-hover)]"
                  >
                    <Play className="h-3 w-3 fill-current" />
                    按此模板生成
                  </button>
                </div>
              </div>
            )
          })}
        </div>
      ) : tab === 'copy' ? (
        /* Copy / Script / Prompt Skills Grid */
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
          {copySkills.map((sk) => {
            const tint = COPY_CATEGORY_COLORS[sk.category] || '#3B82F6'
            return (
              <div
                key={sk.id}
                className="apple-card flex flex-col p-5 transition-colors hover:border-[var(--border-strong)]"
              >
                <div className="flex items-start gap-3">
                  <div
                    className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border"
                    style={{
                      backgroundColor: `${tint}18`,
                      borderColor: `${tint}33`,
                    }}
                  >
                    <FileText className="h-4 w-4" strokeWidth={1.85} style={{ color: tint }} />
                  </div>
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <h3 className="truncate text-[14.5px] font-semibold text-[var(--ink-primary)]">{sk.name}</h3>
                      {sk.isBuiltin && (
                        <span className="shrink-0 rounded-md border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--ink-tertiary)]">
                          内置
                        </span>
                      )}
                    </div>
                    <div className="mt-1 text-[11.5px] font-medium" style={{ color: tint }}>
                      {sk.category}
                    </div>
                  </div>
                </div>
                <p className="mt-3 text-[12.5px] leading-relaxed text-[var(--ink-secondary)]">
                  {sk.description || '用于在创作台与 AI 生成对话框中注入文案与提示词规则。'}
                </p>
                <p className="mt-2.5 line-clamp-2 flex-1 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-3 py-2 font-mono text-[11px] leading-relaxed text-[var(--ink-tertiary)]">
                  {sk.systemRule}
                </p>
                <div className="mt-4 flex items-center justify-between border-t border-[var(--border-hairline)] pt-3">
                  <span className="truncate font-mono text-[10.5px] text-[var(--ink-tertiary)]">{sk.id}</span>
                  <div className="flex items-center gap-1.5">
                    {!sk.isBuiltin && (
                      <button
                        type="button"
                        onClick={() => app()?.DeleteCopySkill(sk.id).then(reload)}
                        className="flex h-8 w-8 items-center justify-center rounded-lg text-[var(--ink-secondary)] transition-colors hover:bg-red-500/10 hover:text-red-500"
                        title="删除"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    )}
                    <button
                      type="button"
                      onClick={() => setEditingCopySkill(sk)}
                      className="apple-btn-secondary flex items-center gap-1 px-3 py-1.5 text-[12px]"
                    >
                      <Pencil className="h-3 w-3" />
                      编辑
                    </button>
                  </div>
                </div>
              </div>
            )
          })}
        </div>
      ) : tab === 'bgm' ? (
        /* BGM Music Library */
        <div className="flex flex-col gap-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex flex-wrap items-center gap-1.5">
              {['全部', '通用', '舒缓治愈', '热血卡点', '科技干货', '情感叙事', '幽默轻快'].map((cat) => (
                <button
                  key={cat}
                  type="button"
                  onClick={() => setBgmCategory(cat)}
                  className={`rounded-lg border px-2.5 py-1 text-[12px] ${
                    bgmCategory === cat
                      ? 'border-[var(--accent)] bg-[var(--accent-soft)] text-[var(--accent)]'
                      : 'border-[var(--border-hairline)] bg-[var(--bg-card)] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
                  }`}
                >
                  {cat}
                </button>
              ))}
            </div>
            <div className="relative">
              <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[var(--ink-tertiary)]" />
              <input
                type="text"
                value={bgmSearch}
                onChange={(e) => setBgmSearch(e.target.value)}
                placeholder="搜索曲名或标签…"
                className="apple-input w-56 py-1.5 pl-8 pr-3 text-[12px]"
              />
            </div>
          </div>

          {bgmTracks.length === 0 ? (
            <div className="flex flex-col items-center justify-center rounded-2xl border border-dashed border-[var(--border-hairline)] py-16 text-center text-[13px] text-[var(--ink-tertiary)]">
              <Music2 className="mb-3 h-8 w-8 opacity-40" />
              <div>暂无 BGM 曲目，点击右上角「导入本地 BGM」可批量导入 .mp3 / .wav / .m4a</div>
            </div>
          ) : (
            <div className="grid grid-cols-1 gap-3.5 md:grid-cols-2 xl:grid-cols-3">
              {bgmTracks
                .filter((t) => {
                  if (bgmCategory !== '全部' && t.category !== bgmCategory) return false
                  const q = bgmSearch.trim().toLowerCase()
                  if (!q) return true
                  return t.name.toLowerCase().includes(q) || (t.tags || '').toLowerCase().includes(q)
                })
                .map((t) => {
                  const isPlaying = playingBGMID === t.id
                  return (
                    <div key={t.id} className="apple-card flex flex-col gap-3 p-4">
                      <div className="flex items-start gap-3">
                        <button
                          type="button"
                          onClick={async () => {
                            if (isPlaying) {
                              bgmAudio?.pause()
                              setPlayingBGMID('')
                              return
                            }
                            bgmAudio?.pause()
                            const url = await app()?.GetAudioPreviewURL(t.filePath).catch(() => '')
                            if (!url) {
                              flash('无法试听此音频文件')
                              return
                            }
                            const a = new Audio(url)
                            a.onended = () => setPlayingBGMID('')
                            a.play().catch(() => {})
                            setBgmAudio(a)
                            setPlayingBGMID(t.id)
                          }}
                          className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border ${
                            isPlaying
                              ? 'border-[var(--accent)] bg-[var(--accent)] text-white'
                              : 'border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] text-[var(--accent)]'
                          }`}
                          title={isPlaying ? '停止试听' : '试听 BGM'}
                        >
                          {isPlaying ? <Square className="h-3.5 w-3.5" /> : <Play className="h-3.5 w-3.5" />}
                        </button>
                        <div className="min-w-0 flex-1">
                          <div className="truncate text-[13.5px] font-semibold text-[var(--ink-primary)]">{t.name}</div>
                          <div className="mt-1 flex flex-wrap items-center gap-1.5 text-[11px] text-[var(--ink-tertiary)]">
                            <span className="rounded bg-[var(--accent-soft)] px-1.5 py-0.5 text-[10.5px] text-[var(--accent)]">{t.category}</span>
                            {t.durationSec > 0 && <span className="tabular-nums">{t.durationSec.toFixed(1)}s</span>}
                            <span className="tabular-nums">{(t.sizeBytes / 1024 / 1024).toFixed(2)} MB</span>
                          </div>
                        </div>
                      </div>
                      {editingBGM?.id === t.id ? (
                        <div className="space-y-2 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-2.5 text-[12px]">
                          <input
                            value={editingBGM.name}
                            onChange={(e) => setEditingBGM({ ...editingBGM, name: e.target.value })}
                            className="apple-input w-full px-2.5 py-1 text-[12px]"
                          />
                          <div className="flex gap-2">
                            <select
                              value={editingBGM.category}
                              onChange={(e) => setEditingBGM({ ...editingBGM, category: e.target.value })}
                              className="apple-input px-2 py-1 text-[11.5px]"
                            >
                              {['通用', '舒缓治愈', '热血卡点', '科技干货', '情感叙事', '幽默轻快'].map((c) => (
                                <option key={c} value={c}>{c}</option>
                              ))}
                            </select>
                            <input
                              value={editingBGM.tags}
                              onChange={(e) => setEditingBGM({ ...editingBGM, tags: e.target.value })}
                              placeholder="标签"
                              className="apple-input flex-1 px-2.5 py-1 text-[11.5px]"
                            />
                          </div>
                          <div className="flex justify-end gap-1.5">
                            <button type="button" onClick={() => setEditingBGM(null)} className="apple-btn-secondary px-2.5 py-1 text-[11px]">取消</button>
                            <button
                              type="button"
                              onClick={async () => {
                                await app()?.UpdateBGMTrack(editingBGM.id, editingBGM.name, editingBGM.category, editingBGM.tags)
                                setEditingBGM(null)
                                flash('已更新曲目')
                                reload()
                              }}
                              className="apple-btn-primary px-2.5 py-1 text-[11px]"
                            >
                              保存
                            </button>
                          </div>
                        </div>
                      ) : (
                        <div className="flex items-center justify-between border-t border-[var(--border-hairline)] pt-2.5">
                          <span className="truncate text-[11px] text-[var(--ink-tertiary)]">{t.tags || '无标签'}</span>
                          <div className="flex items-center gap-1">
                            <button
                              type="button"
                              onClick={() => setEditingBGM(t)}
                              className="rounded-lg p-1.5 text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)] hover:text-[var(--ink-primary)]"
                              title="编辑"
                            >
                              <Pencil className="h-3.5 w-3.5" />
                            </button>
                            <button
                              type="button"
                              onClick={async () => {
                                if (playingBGMID === t.id) {
                                  bgmAudio?.pause()
                                  setPlayingBGMID('')
                                }
                                await app()?.DeleteBGMTrack(t.id)
                                reload()
                              }}
                              className="rounded-lg p-1.5 text-[var(--ink-secondary)] hover:bg-red-500/10 hover:text-red-500"
                              title="删除"
                            >
                              <Trash2 className="h-3.5 w-3.5" />
                            </button>
                          </div>
                        </div>
                      )}
                    </div>
                  )
                })}
            </div>
          )}
        </div>
      ) : (
        /* Visual & Animation Skills Grid (with WebP previews + scope filter) */
        <div className="flex flex-col gap-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="inline-flex rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-input)] p-1 text-[12px]">
              {(
                [
                  { id: 'all', label: `全部 (${skills.length})` },
                  {
                    id: 'web_anim',
                    label: `网页动画 · 纯代码 (${skills.filter((s) => !s.scope || s.scope === 'web_anim' || s.scope === 'both').length})`,
                  },
                  {
                    id: 'ai_video',
                    label: `AI 视频画风 (${skills.filter((s) => !s.scope || s.scope === 'ai_video' || s.scope === 'both').length})`,
                  },
                ] as const
              ).map((item) => (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => setSkillScope(item.id)}
                  className={`rounded-lg px-3 py-1 font-medium transition-colors ${
                    skillScope === item.id ? 'bg-[var(--bg-card)] text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'
                  }`}
                >
                  {item.label}
                </button>
              ))}
            </div>
            <div className="relative">
              <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[var(--ink-tertiary)]" />
              <input
                type="text"
                value={skillSearch}
                onChange={(e) => setSkillSearch(e.target.value)}
                placeholder="搜索名称、编号、分组…"
                className="apple-input w-64 py-1.5 pl-8 pr-3 text-[12px]"
              />
            </div>
          </div>

          <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-4">
            {skills
              .filter((sk) => {
                if (skillScope === 'web_anim' && sk.scope && sk.scope !== 'web_anim' && sk.scope !== 'both') return false
                if (skillScope === 'ai_video' && sk.scope && sk.scope !== 'ai_video' && sk.scope !== 'both') return false
                const q = skillSearch.trim().toLowerCase()
                if (!q) return true
                return (
                  sk.name.toLowerCase().includes(q) ||
                  sk.id.toLowerCase().includes(q) ||
                  (sk.family || '').toLowerCase().includes(q) ||
                  (sk.category || '').toLowerCase().includes(q) ||
                  (sk.description || '').toLowerCase().includes(q)
                )
              })
              .map((sk) => (
                <div
                  key={sk.id}
                  className="apple-card flex flex-col overflow-hidden transition-colors hover:border-[var(--border-strong)]"
                >
                  {sk.preview ? (
                    <div className="relative aspect-video w-full overflow-hidden border-b border-[var(--border-hairline)] bg-black/15">
                      <img
                        src={sk.preview}
                        alt={sk.name}
                        loading="lazy"
                        decoding="async"
                        className="h-full w-full object-cover"
                      />
                      {sk.scope && (
                        <span className="absolute left-2 top-2 rounded bg-black/70 px-1.5 py-0.5 text-[10px] font-medium text-white">
                          {sk.scope === 'ai_video' ? 'AI 视频' : sk.scope === 'web_anim' ? '纯代码' : '通用'}
                        </span>
                      )}
                    </div>
                  ) : (
                    <div className="flex h-24 items-center justify-center border-b border-[var(--border-hairline)] bg-[var(--bg-card-subtle)]">
                      <Sparkles className="h-5 w-5 text-[var(--accent)]" strokeWidth={1.6} />
                    </div>
                  )}
                  <div className="flex flex-1 flex-col p-3.5">
                    <div className="flex items-start justify-between gap-2">
                      <h3 className="line-clamp-1 text-[13.5px] font-semibold text-[var(--ink-primary)]">{sk.name}</h3>
                      <span className="shrink-0 rounded bg-[var(--bg-input)] px-1.5 py-0.5 text-[10px] text-[var(--ink-secondary)]">
                        {sk.category}
                      </span>
                    </div>
                    {(sk.family || sk.source) && (
                      <div className="mt-1 truncate text-[10.5px] text-[var(--accent)]">
                        {sk.family || sk.source}
                      </div>
                    )}
                    <p className="mt-1.5 line-clamp-2 flex-1 text-[11.5px] leading-relaxed text-[var(--ink-secondary)]">
                      {sk.description}
                    </p>
                    <div className="mt-3 flex items-center justify-between border-t border-[var(--border-hairline)] pt-2.5">
                      <span className="truncate font-mono text-[10px] text-[var(--ink-tertiary)]">{sk.id}.md</span>
                      <div className="flex items-center gap-1">
                        {!sk.isBuiltin && (
                          <button
                            type="button"
                            onClick={() => app()?.DeleteAnimSkill(sk.id).then(reload)}
                            className="flex h-7 w-7 items-center justify-center rounded-lg text-[var(--ink-secondary)] hover:bg-red-500/10 hover:text-red-500"
                          >
                            <Trash2 className="h-3.5 w-3.5" />
                          </button>
                        )}
                        <button
                          type="button"
                          onClick={() => setEditingSkill(sk)}
                          className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1 text-[11.5px]"
                        >
                          <Pencil className="h-3 w-3" />
                          编辑
                        </button>
                      </div>
                    </div>
                  </div>
                </div>
              ))}
          </div>
        </div>
      )}
      </div>

      {/* Template Editor Modal */}
      {editingTpl && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/55 p-6">
          <div className="apple-card flex max-h-[88vh] w-full max-w-2xl flex-col overflow-hidden" style={{ boxShadow: 'var(--shadow-float)' }}>
            <div className="flex items-center justify-between border-b border-[var(--border-hairline)] px-5 py-3.5">
              <h3 className="text-[15px] font-semibold">{editingTpl.id ? '编辑成片模板' : '新建成片模板'}</h3>
              <button type="button" onClick={() => setEditingTpl(null)} className="rounded-lg p-1 text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)]">
                <X className="h-4 w-4" />
              </button>
            </div>

            <div className="grid flex-1 grid-cols-1 gap-3.5 overflow-y-auto p-5 md:grid-cols-2">
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">模板名称</label>
                <input
                  value={editingTpl.name}
                  onChange={(e) => setEditingTpl({ ...editingTpl, name: e.target.value })}
                  className="apple-input w-full px-3 py-2 text-[13px]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">分类标签</label>
                <input
                  value={editingTpl.category}
                  onChange={(e) => setEditingTpl({ ...editingTpl, category: e.target.value })}
                  className="apple-input w-full px-3 py-2 text-[13px]"
                />
              </div>
              <div className="md:col-span-2">
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">模板说明</label>
                <input
                  value={editingTpl.description}
                  onChange={(e) => setEditingTpl({ ...editingTpl, description: e.target.value })}
                  className="apple-input w-full px-3 py-2 text-[13px]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">渲染模式</label>
                <AppleSelect
                  value={editingTpl.config.templateMode}
                  onChange={(v) =>
                    setEditingTpl({
                      ...editingTpl,
                      config: { ...editingTpl.config, templateMode: v as TemplateConfig['templateMode'] },
                    })
                  }
                  options={[
                    { value: 'stock_mix', label: '语义素材混剪' },
                    { value: 'web_anim', label: '网页动画成片' },
                    { value: 'static_audio', label: '极简音频配图' },
                  ]}
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">默认配音角色</label>
                <AppleSelect
                  value={editingTpl.config.voice}
                  onChange={(v) => setEditingTpl({ ...editingTpl, config: { ...editingTpl.config, voice: v } })}
                  options={voices.map((v) => ({ value: v.id, label: v.name }))}
                />
              </div>

              {editingTpl.config.templateMode === 'web_anim' && (
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">内置动画模板</label>
                  <AppleSelect
                    value={editingTpl.config.animStyle}
                    onChange={(v) => setEditingTpl({ ...editingTpl, config: { ...editingTpl.config, animStyle: v } })}
                    options={animPresets
                      .filter((p) => p.id !== 'pixel_city' && p.id !== 'llm_custom')
                      .map((p) => ({ value: p.id, label: p.name }))}
                  />
                </div>
              )}

              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">画幅比例</label>
                <AppleSelect
                  value={editingTpl.config.aspect}
                  onChange={(v) => setEditingTpl({ ...editingTpl, config: { ...editingTpl.config, aspect: v } })}
                  options={[
                    { value: '9:16', label: '9:16 竖屏' },
                    { value: '16:9', label: '16:9 横屏' },
                  ]}
                />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">默认时长（秒）</label>
                <input
                  type="number"
                  value={editingTpl.config.targetDuration}
                  onChange={(e) =>
                    setEditingTpl({
                      ...editingTpl,
                      config: { ...editingTpl.config, targetDuration: Number(e.target.value) || 45 },
                    })
                  }
                  className="apple-input tabular-nums w-full px-3 py-2 text-[13px]"
                />
              </div>

              <div className="md:col-span-2">
                <label className="mb-1.5 block text-[12px] text-[var(--ink-secondary)]">卡片主题色</label>
                <div className="flex items-center gap-2">
                  {ACCENTS.map((c) => (
                    <button
                      key={c}
                      type="button"
                      onClick={() => setEditingTpl({ ...editingTpl, accentColor: c })}
                      style={{ background: c }}
                      className={`h-6 w-6 rounded-full transition-transform ${
                        editingTpl.accentColor === c ? 'scale-110 ring-2 ring-[var(--accent)] ring-offset-2' : ''
                      }`}
                    />
                  ))}
                </div>
              </div>
            </div>

            <div className="flex justify-end gap-2 border-t border-[var(--border-hairline)] px-5 py-3.5">
              <button type="button" onClick={() => setEditingTpl(null)} className="apple-btn-secondary px-4 py-1.5 text-[12.5px]">
                取消
              </button>
              <button type="button" onClick={saveTemplate} className="apple-btn-primary flex items-center gap-1.5 px-4 py-1.5 text-[12.5px]">
                <Save className="h-3.5 w-3.5" />
                保存模板
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Skill Markdown Editor Modal */}
      {editingSkill && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/55 p-6">
          <div className="apple-card flex max-h-[88vh] w-full max-w-2xl flex-col overflow-hidden" style={{ boxShadow: 'var(--shadow-float)' }}>
            <div className="flex items-center justify-between border-b border-[var(--border-hairline)] px-5 py-3.5">
              <h3 className="text-[15px] font-semibold">编辑动画 Skill ({editingSkill.id}.md)</h3>
              <button type="button" onClick={() => setEditingSkill(null)} className="rounded-lg p-1 text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)]">
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="flex flex-1 flex-col gap-3 overflow-y-auto p-5">
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">Skill ID（英文短横线）</label>
                  <input value={editingSkill.id} onChange={(e) => setEditingSkill({ ...editingSkill, id: e.target.value })} className="apple-input w-full px-3 py-1.5 font-mono text-[12.5px]" />
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">显示名称</label>
                  <input value={editingSkill.name} onChange={(e) => setEditingSkill({ ...editingSkill, name: e.target.value })} className="apple-input w-full px-3 py-1.5 text-[12.5px]" />
                </div>
              </div>
              <div className="grid grid-cols-1 gap-3 md:grid-cols-3">
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">适用模式 (scope)</label>
                  <AppleSelect
                    value={editingSkill.scope || 'both'}
                    onChange={(v) => setEditingSkill({ ...editingSkill, scope: v as AnimSkill['scope'] })}
                    options={[
                      { value: 'web_anim', label: '网页动画 (纯代码)' },
                      { value: 'ai_video', label: 'AI 视频画风' },
                      { value: 'both', label: '通用' },
                    ]}
                  />
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">分组名称 (family)</label>
                  <input value={editingSkill.family || ''} onChange={(e) => setEditingSkill({ ...editingSkill, family: e.target.value })} className="apple-input w-full px-3 py-1.5 text-[12px]" />
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">效果图路径 (preview)</label>
                  <input value={editingSkill.preview || ''} onChange={(e) => setEditingSkill({ ...editingSkill, preview: e.target.value })} className="apple-input w-full px-3 py-1.5 font-mono text-[11.5px]" placeholder="/style-previews/xxx.webp" />
                </div>
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">来源仓库</label>
                <input value={editingSkill.source} onChange={(e) => setEditingSkill({ ...editingSkill, source: e.target.value })} className="apple-input w-full px-3 py-1.5 font-mono text-[12px]" />
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">简短描述</label>
                <input value={editingSkill.description} onChange={(e) => setEditingSkill({ ...editingSkill, description: e.target.value })} className="apple-input w-full px-3 py-1.5 text-[12.5px]" />
              </div>
              <div className="flex flex-1 flex-col">
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">Skill 指令规范正文（生成网页动画时注入 LLM Prompt）</label>
                <textarea
                  rows={10}
                  value={editingSkill.instructions}
                  onChange={(e) => setEditingSkill({ ...editingSkill, instructions: e.target.value })}
                  className="apple-input flex-1 resize-none px-3 py-2 font-mono text-[12px] leading-relaxed"
                />
              </div>
            </div>
            <div className="flex justify-end gap-2 border-t border-[var(--border-hairline)] px-5 py-3.5">
              <button type="button" onClick={() => setEditingSkill(null)} className="apple-btn-secondary px-4 py-1.5 text-[12.5px]">
                取消
              </button>
              <button type="button" onClick={saveSkill} className="apple-btn-primary flex items-center gap-1.5 px-4 py-1.5 text-[12.5px]">
                <Save className="h-3.5 w-3.5" />
                保存到本地 MD
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Copy Skill Editor Modal */}
      {editingCopySkill && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/55 p-6">
          <div className="apple-card flex max-h-[88vh] w-full max-w-2xl flex-col overflow-hidden" style={{ boxShadow: 'var(--shadow-float)' }}>
            <div className="flex items-center justify-between border-b border-[var(--border-hairline)] px-5 py-3.5">
              <h3 className="text-[15px] font-semibold">{editingCopySkill.id ? '编辑文案 Skill' : '新建文案 Skill'}</h3>
              <button type="button" onClick={() => setEditingCopySkill(null)} className="rounded-lg p-1 text-[var(--ink-secondary)] hover:bg-[var(--bg-hover)]">
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="flex flex-1 flex-col gap-3 overflow-y-auto p-5">
              <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">Skill 名称</label>
                  <input
                    value={editingCopySkill.name}
                    onChange={(e) => setEditingCopySkill({ ...editingCopySkill, name: e.target.value })}
                    placeholder="例如：极简科技种草口吻"
                    className="apple-input w-full px-3 py-1.5 text-[12.5px]"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">分类</label>
                  <AppleSelect
                    value={editingCopySkill.category}
                    onChange={(v) => setEditingCopySkill({ ...editingCopySkill, category: v })}
                    options={COPY_CATEGORIES.map((c) => ({ value: c, label: c }))}
                  />
                </div>
              </div>
              <div>
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">适用场景说明</label>
                <input
                  value={editingCopySkill.description}
                  onChange={(e) => setEditingCopySkill({ ...editingCopySkill, description: e.target.value })}
                  placeholder="简要说明适用平台、风格或输出重点"
                  className="apple-input w-full px-3 py-1.5 text-[12.5px]"
                />
              </div>
              <div className="flex flex-1 flex-col">
                <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">System Rule 规则正文（生成文案或 AI 生图/视频润色提示词时注入 LLM）</label>
                <textarea
                  rows={8}
                  value={editingCopySkill.systemRule}
                  onChange={(e) => setEditingCopySkill({ ...editingCopySkill, systemRule: e.target.value })}
                  placeholder="例如：你是克制犀利的科技测评博主：前 3 秒抛反常识结论；多用短句和具体数据；禁止夸大宣传词…"
                  className="apple-input flex-1 resize-none px-3 py-2 text-[12.5px] leading-relaxed"
                />
              </div>
            </div>
            <div className="flex justify-end gap-2 border-t border-[var(--border-hairline)] px-5 py-3.5">
              <button type="button" onClick={() => setEditingCopySkill(null)} className="apple-btn-secondary px-4 py-1.5 text-[12.5px]">
                取消
              </button>
              <button
                type="button"
                onClick={saveCopySkill}
                disabled={!editingCopySkill.name.trim() || !editingCopySkill.systemRule.trim()}
                className="apple-btn-primary flex items-center gap-1.5 px-4 py-1.5 text-[12.5px] disabled:opacity-45"
              >
                <Save className="h-3.5 w-3.5" />
                保存文案 Skill
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
