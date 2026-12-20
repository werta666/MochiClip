import { useEffect, useState } from 'react'
import {
  AudioLines,
  Code2,
  Copy,
  FileText,
  Film,
  FolderOpen,
  LayoutTemplate,
  Pencil,
  Play,
  Plus,
  Save,
  Sparkles,
  Trash2,
  X,
} from 'lucide-react'
import { app } from '../api'
import { AppleSelect } from '../components/AppleSelect'
import type { AnimPreset, AnimSkill, CopySkill, TemplateConfig, VideoTemplate, VoiceOption } from '../types'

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
  const [tab, setTab] = useState<'templates' | 'skills' | 'copy'>('templates')
  const [templates, setTemplates] = useState<VideoTemplate[]>([])
  const [skills, setSkills] = useState<AnimSkill[]>([])
  const [copySkills, setCopySkills] = useState<CopySkill[]>([])
  const [skillsDir, setSkillsDir] = useState('')
  const [voices, setVoices] = useState<VoiceOption[]>([])
  const [animPresets, setAnimPresets] = useState<AnimPreset[]>([])

  const [editingTpl, setEditingTpl] = useState<VideoTemplate | null>(null)
  const [editingSkill, setEditingSkill] = useState<AnimSkill | null>(null)
  const [editingCopySkill, setEditingCopySkill] = useState<CopySkill | null>(null)
  const [notice, setNotice] = useState('')

  async function reload() {
    const [tpls, sks, csks, dir, vs, ap] = await Promise.all([
      app()?.ListTemplates().catch(() => []) ?? [],
      app()?.ListAnimSkills().catch(() => []) ?? [],
      app()?.ListCopySkills().catch(() => []) ?? [],
      app()?.GetAnimSkillsDir().catch(() => '') ?? '',
      app()?.ListVoices().catch(() => []) ?? [],
      app()?.GetAnimPresets().catch(() => []) ?? [],
    ])
    setTemplates(tpls || [])
    setSkills(sks || [])
    setCopySkills(csks || [])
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

  return (
    <div className="h-full overflow-y-auto px-7 py-7">
      <div className="mx-auto flex w-full max-w-[1440px] flex-col">
        <div className="mb-6 flex flex-wrap items-center justify-between gap-4 border-b border-[var(--border-hairline)] pb-5">
          <div>
            <h1 className="text-[22px] font-semibold tracking-tight text-[var(--ink-primary)]">模板库 & Skill</h1>
            <p className="mt-1 text-[13px] text-[var(--ink-secondary)]">
              管理一键成片配方模板、网页动画 SKILL.md 与全模式通用的文案 Skill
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
                动画 Skill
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
          ) : tab === 'copy' ? (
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
          ) : (
            <div className="flex items-center gap-2">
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
                    name: '新建动画 Skill',
                    source: '自定义',
                    category: '动态图形',
                    description: '用于指导 LLM 生成确定性 HTML5 Canvas 动画',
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
      ) : (
        /* GitHub Web-Anim Skills Grid */
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
          {skills.map((sk) => (
            <div
              key={sk.id}
              className="apple-card flex flex-col p-5 transition-colors hover:border-[var(--border-strong)]"
            >
              <div className="flex items-start gap-3">
                <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-[var(--accent)]/25 bg-[var(--accent-soft)]">
                  <Sparkles className="h-4 w-4 text-[var(--accent)]" strokeWidth={1.85} />
                </div>
                <div className="min-w-0 flex-1">
                  <div className="flex items-center justify-between gap-2">
                    <h3 className="truncate text-[14.5px] font-semibold text-[var(--ink-primary)]">{sk.name}</h3>
                    <span className="shrink-0 rounded-full border border-[var(--border-hairline)] bg-[var(--bg-card-subtle)] px-2 py-0.5 text-[10.5px] font-medium text-[var(--ink-secondary)]">
                      {sk.category}
                    </span>
                  </div>
                  {sk.source && (
                    <div className="mt-1 truncate font-mono text-[10.5px] text-[var(--accent)]">
                      {sk.source}
                    </div>
                  )}
                </div>
              </div>
              <p className="mt-3 flex-1 text-[12.5px] leading-relaxed text-[var(--ink-secondary)]">
                {sk.description}
              </p>
              <div className="mt-4 flex items-center justify-between border-t border-[var(--border-hairline)] pt-3">
                <span className="font-mono text-[10.5px] text-[var(--ink-tertiary)]">{sk.id}.md</span>
                <div className="flex items-center gap-1.5">
                  {!sk.isBuiltin && (
                    <button
                      type="button"
                      onClick={() => app()?.DeleteAnimSkill(sk.id).then(reload)}
                      className="flex h-8 w-8 items-center justify-center rounded-lg text-[var(--ink-secondary)] transition-colors hover:bg-red-500/10 hover:text-red-500"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  )}
                  <button
                    type="button"
                    onClick={() => setEditingSkill(sk)}
                    className="apple-btn-secondary flex items-center gap-1 px-3 py-1.5 text-[12px]"
                  >
                    <Pencil className="h-3 w-3" />
                    查看 / 编辑
                  </button>
                </div>
              </div>
            </div>
          ))}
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
                <>
                  <div>
                    <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">动画预设风格</label>
                    <AppleSelect
                      value={editingTpl.config.animStyle}
                      onChange={(v) => setEditingTpl({ ...editingTpl, config: { ...editingTpl.config, animStyle: v } })}
                      options={animPresets.map((p) => ({ value: p.id, label: p.name }))}
                    />
                  </div>
                  <div>
                    <label className="mb-1 block text-[12px] text-[var(--ink-secondary)]">绑定动画 Skill</label>
                    <AppleSelect
                      value={editingTpl.config.animSkillID}
                      onChange={(v) => setEditingTpl({ ...editingTpl, config: { ...editingTpl.config, animSkillID: v } })}
                      options={skills.map((s) => ({ value: s.id, label: s.name }))}
                    />
                  </div>
                </>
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
