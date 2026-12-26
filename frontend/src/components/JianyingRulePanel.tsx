import { useCallback, useEffect, useState } from 'react'
import {
  FileOutput,
  FolderOpen,
  Loader2,
  Music2,
  Save,
  Search,
  Sparkles,
  Trash2,
} from 'lucide-react'
import { app } from '../api'
import type {
  AppToast,
  BatchCloneJianyingResult,
  BGMTrack,
  CloudLibrarySnapshot,
  EditRule,
  SpeakerOption,
  VoiceOption,
} from '../types'

interface JianyingRulePanelProps {
  defaultDraftDir?: string
  onNotify?: (t: Omit<AppToast, 'id'>) => void
  onDraftsChanged?: () => void
}

export function JianyingRulePanel({
  defaultDraftDir,
  onNotify,
  onDraftsChanged,
}: JianyingRulePanelProps) {
  const [rules, setRules] = useState<EditRule[]>([])
  const [activeRule, setActiveRule] = useState<EditRule | null>(null)
  const [cloud, setCloud] = useState<CloudLibrarySnapshot | null>(null)
  const [cloudTab, setCloudTab] = useState<'music' | 'sfx' | 'textStyles'>('music')
  const [cloudSearch, setCloudSearch] = useState('')

  const [voices, setVoices] = useState<VoiceOption[]>([])
  const [jySpeakers, setJySpeakers] = useState<SpeakerOption[]>([])
  const [bgmList, setBgmList] = useState<BGMTrack[]>([])
  const [mediaPaths, setMediaPaths] = useState<string[]>([])
  const [namePrefix, setNamePrefix] = useState('规则成片')
  const [enableTTS, setEnableTTS] = useState(true)
  const [voice, setVoice] = useState('sami:zh_male_vopyounan')
  const [bgmPath, setBgmPath] = useState('')
  const [scriptsText, setScriptsText] = useState(
    '为什么越努力越迷茫？\n先改掉这三个消耗精力的动作\n每天省下两小时去做真正重要的事\n---\n九成人都踩过的沟通陷阱\n不要一上来就讲大道理\n先接住情绪再给方案效果翻倍',
  )
  const [running, setRunning] = useState(false)
  const [savingRule, setSavingRule] = useState(false)
  const [result, setResult] = useState<BatchCloneJianyingResult | null>(null)
  const [errorMsg, setErrorMsg] = useState('')

  const loadAll = useCallback(async () => {
    try {
      const [rl, cl, vs, jys, bl] = await Promise.all([
        app()?.ListJianyingEditRules().catch(() => []) ?? [],
        app()?.LoadJianyingCloudLibraries('').catch(() => null) ?? null,
        app()?.ListVoices().catch(() => []) ?? [],
        app()?.ListJianyingSpeakers().catch(() => []) ?? [],
        app()?.ListBGMTracks().catch(() => []) ?? [],
      ])
      if (rl && rl.length > 0) {
        setRules(rl)
        setActiveRule((prev) => prev || rl[0])
      }
      if (cl) setCloud(cl)
      if (vs) setVoices(vs)
      if (jys && jys.length > 0) setJySpeakers(jys)
      if (bl) setBgmList(bl)
    } catch {}
  }, [])

  useEffect(() => {
    loadAll()
  }, [loadAll])

  function patchRule<K extends keyof EditRule>(key: K, val: EditRule[K]) {
    setActiveRule((prev) => (prev ? { ...prev, [key]: val } : prev))
  }

  async function handleSaveRule() {
    if (!activeRule) return
    setSavingRule(true)
    try {
      const nextList = await app()?.SaveJianyingEditRule({
        ...activeRule,
        name: activeRule.isBuiltin ? `${activeRule.name}-自定义` : activeRule.name,
      })
      if (nextList) {
        setRules(nextList)
        onNotify?.({ kind: 'success', title: '已保存剪辑规则', message: activeRule.name })
      }
    } catch (e) {
      setErrorMsg('保存规则失败：' + String(e))
    } finally {
      setSavingRule(false)
    }
  }

  async function handleBuild() {
    if (!activeRule) return
    const scripts = scriptsText.split(/^---$/m).map((s) => s.trim()).filter(Boolean)
    if (scripts.length === 0) {
      setErrorMsg('请至少输入一条文案')
      return
    }
    setRunning(true)
    setErrorMsg('')
    setResult(null)
    try {
      const res = await app()?.BatchBuildJianyingByRule({
        rule: activeRule,
        rootDir: defaultDraftDir || '',
        namePrefix: namePrefix.trim() || activeRule.name,
        scripts,
        mediaPaths,
        voice,
        bgmPath: bgmPath || activeRule.bgmPath,
        enableTTS,
        overwrite: true,
      })
      if (res) {
        setResult(res)
        onNotify?.({
          kind: res.created.length > 0 ? 'success' : 'error',
          title: `规则自动剪辑完成：${res.created.length} 个草稿`,
          message: res.errors.length > 0 ? `${res.errors.length} 条存在异常` : '打开剪映即可预览与导出',
        })
        onDraftsChanged?.()
      }
    } catch (e) {
      setErrorMsg(String(e))
    } finally {
      setRunning(false)
    }
  }

  const cloudItems = (cloud ? cloud[cloudTab] : []) || []
  const filteredCloud = cloudItems.filter((it) => {
    const q = cloudSearch.trim().toLowerCase()
    if (!q) return true
    return it.title.toLowerCase().includes(q) || it.id.toLowerCase().includes(q) || it.categories.toLowerCase().includes(q)
  })

  return (
    <div className="flex flex-col gap-5">
      {errorMsg && (
        <div className="rounded-xl border border-red-500/35 bg-red-500/10 px-4 py-2.5 text-[12px] text-red-500">
          {errorMsg}
        </div>
      )}

      {/* Rule selector + Editor */}
      <section className="apple-card flex flex-col gap-4 p-5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 className="text-[15px] font-semibold text-[var(--ink-primary)]">
              剪映全自动规则引擎（类似 params.json 驱动，一键批量出草稿）
            </h2>
            <p className="mt-0.5 text-[12px] text-[var(--ink-secondary)]">
              定义画幅、切镜节奏、自动断句字数、字幕字体配色描边、标题与免责声明；可引用下方云端音乐与花字 ID
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            {activeRule && !activeRule.isBuiltin && (
              <button
                type="button"
                onClick={async () => {
                  const next = await app()?.DeleteJianyingEditRule(activeRule.id)
                  if (next && next.length > 0) {
                    setRules(next)
                    setActiveRule(next[0])
                  }
                }}
                className="apple-btn-secondary flex items-center gap-1 px-2.5 py-1.5 text-[12px] text-red-500"
              >
                <Trash2 className="h-3.5 w-3.5" />
                删除
              </button>
            )}
            <button
              type="button"
              onClick={handleSaveRule}
              disabled={savingRule || !activeRule}
              className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5 text-[12px]"
            >
              {savingRule ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Save className="h-3.5 w-3.5" />}
              存为自定义规则
            </button>
          </div>
        </div>

        {/* Rule pills */}
        <div className="flex flex-wrap gap-2">
          {rules.map((r) => (
            <button
              key={r.id}
              type="button"
              onClick={() => setActiveRule(r)}
              className={`rounded-lg border px-3 py-1.5 text-[12px] font-medium ${
                activeRule?.id === r.id
                  ? 'border-[var(--accent)] bg-[var(--accent-soft)] text-[var(--accent)]'
                  : 'border-[var(--border-hairline)] bg-[var(--bg-canvas)] text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
              }`}
            >
              {r.name}
              {r.isBuiltin && <span className="ml-1 text-[10px] opacity-60">内置</span>}
            </button>
          ))}
        </div>

        {activeRule && (
          <div className="grid grid-cols-2 gap-3 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-4 text-[12px] md:grid-cols-4">
            <label className="col-span-2">
              <span className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">规则名称</span>
              <input value={activeRule.name} onChange={(e) => patchRule('name', e.target.value)} className="apple-input w-full px-2.5 py-1.5" />
            </label>
            <label>
              <span className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">画幅宽 (px)</span>
              <input type="number" value={activeRule.width} onChange={(e) => patchRule('width', Number(e.target.value))} className="apple-input w-full px-2.5 py-1.5 tabular-nums" />
            </label>
            <label>
              <span className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">画幅高 (px)</span>
              <input type="number" value={activeRule.height} onChange={(e) => patchRule('height', Number(e.target.value))} className="apple-input w-full px-2.5 py-1.5 tabular-nums" />
            </label>
            <label>
              <span className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">最短镜长 (s)</span>
              <input type="number" step={0.5} value={activeRule.minClipSec} onChange={(e) => patchRule('minClipSec', Number(e.target.value))} className="apple-input w-full px-2.5 py-1.5 tabular-nums" />
            </label>
            <label>
              <span className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">最长镜长 (s)</span>
              <input type="number" step={0.5} value={activeRule.maxClipSec} onChange={(e) => patchRule('maxClipSec', Number(e.target.value))} className="apple-input w-full px-2.5 py-1.5 tabular-nums" />
            </label>
            <label>
              <span className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">每行字幕最大字数</span>
              <input type="number" min={6} max={36} value={activeRule.maxCharsPerLine} onChange={(e) => patchRule('maxCharsPerLine', Number(e.target.value))} className="apple-input w-full px-2.5 py-1.5 tabular-nums" />
            </label>
            <label>
              <span className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">配音语速</span>
              <select value={activeRule.voiceRate} onChange={(e) => patchRule('voiceRate', e.target.value)} className="apple-input w-full px-2 py-1.5">
                {['-15%', '-5%', '+0%', '+10%', '+20%', '+30%'].map((v) => <option key={v} value={v}>{v}</option>)}
              </select>
            </label>
            <label>
              <span className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">字幕颜色</span>
              <input type="color" value={activeRule.subtitleColor} onChange={(e) => patchRule('subtitleColor', e.target.value)} className="h-8 w-full cursor-pointer rounded border border-[var(--border-hairline)] bg-transparent p-0.5" />
            </label>
            <label>
              <span className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">描边颜色</span>
              <input type="color" value={activeRule.borderColor} onChange={(e) => patchRule('borderColor', e.target.value)} className="h-8 w-full cursor-pointer rounded border border-[var(--border-hairline)] bg-transparent p-0.5" />
            </label>
            <label>
              <span className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">字幕 Y 位置 (-1..1)</span>
              <input type="number" step={0.04} min={-0.95} max={0.95} value={activeRule.subtitlePosY} onChange={(e) => patchRule('subtitlePosY', Number(e.target.value))} className="apple-input w-full px-2.5 py-1.5 tabular-nums" />
            </label>
            <label>
              <span className="mb-1 block text-[11px] text-[var(--ink-tertiary)]">云端花字 style_id</span>
              <input value={activeRule.cloudTextStyleID} onChange={(e) => patchRule('cloudTextStyleID', e.target.value)} placeholder="从下方库点击引用" className="apple-input w-full px-2.5 py-1.5 font-mono text-[11px]" />
            </label>
            <label className="col-span-2 flex items-center gap-2 pt-1">
              <input type="checkbox" checked={activeRule.titleEnabled} onChange={(e) => patchRule('titleEnabled', e.target.checked)} className="h-3.5 w-3.5 accent-[var(--accent)]" />
              <span>启用顶部标题轨</span>
            </label>
            <label className="col-span-2 flex items-center gap-2 pt-1">
              <input type="checkbox" checked={activeRule.disclaimerEnabled} onChange={(e) => patchRule('disclaimerEnabled', e.target.checked)} className="h-3.5 w-3.5 accent-[var(--accent)]" />
              <span>启用免责声明：</span>
              <input value={activeRule.disclaimerText} onChange={(e) => patchRule('disclaimerText', e.target.value)} className="apple-input flex-1 px-2 py-1 text-[11.5px]" />
            </label>
          </div>
        )}

        {/* Batch inputs */}
        <div className="flex flex-wrap items-center gap-2.5 text-[12px]">
          <input value={namePrefix} onChange={(e) => setNamePrefix(e.target.value)} placeholder="输出草稿前缀" className="apple-input w-40 px-2.5 py-1.5" />
          <button
            type="button"
            onClick={async () => {
              const files = await app()?.SelectMediaFiles('image')
              const vids = await app()?.SelectMediaFiles('video')
              const merged = [...(files || []), ...(vids || [])]
              if (merged.length > 0) setMediaPaths(merged)
            }}
            className="apple-btn-secondary flex items-center gap-1.5 px-3 py-1.5"
          >
            <FolderOpen className="h-3.5 w-3.5" />
            {mediaPaths.length > 0 ? `已选 ${mediaPaths.length} 个素材` : '选画面素材（可选）'}
          </button>
          <label className="flex items-center gap-1.5">
            <input type="checkbox" checked={enableTTS} onChange={(e) => setEnableTTS(e.target.checked)} className="h-3.5 w-3.5 accent-[var(--accent)]" />
            自动配音
          </label>
          <select value={voice} disabled={!enableTTS} onChange={(e) => setVoice(e.target.value)} className="apple-input max-w-[230px] px-2.5 py-1.5">
            {jySpeakers.length > 0 && (
              <optgroup label="剪映云端音色 (SAMI)">
                {jySpeakers.map((s) => <option key={s.id} value={`sami:${s.id}`}>[剪映] {s.name}</option>)}
              </optgroup>
            )}
            <optgroup label="免费 Edge / 本地音色">
              {voices.map((v) => <option key={v.id} value={v.id}>{v.name}</option>)}
            </optgroup>
          </select>
          <select value={bgmList.some((b) => b.filePath === bgmPath) ? bgmPath : ''} onChange={(e) => setBgmPath(e.target.value)} className="apple-input max-w-[180px] px-2.5 py-1.5">
            <option value="">BGM 库（可选）…</option>
            {bgmList.map((b) => <option key={b.id} value={b.filePath}>[{b.category}] {b.name}</option>)}
          </select>
        </div>

        <textarea
          rows={6}
          value={scriptsText}
          onChange={(e) => setScriptsText(e.target.value)}
          placeholder="每条文案之间用单独一行 --- 分隔"
          className="apple-input w-full resize-y px-3 py-2 font-mono text-[12px]"
        />

        <div className="flex justify-end">
          <button
            type="button"
            disabled={running || !activeRule}
            onClick={handleBuild}
            className="apple-btn-primary flex items-center gap-2 px-5 py-2 text-[13px]"
          >
            {running ? <Loader2 className="h-4 w-4 animate-spin" /> : <Sparkles className="h-4 w-4" />}
            {running ? '按规则批量生成中…' : '按规则全自动生成剪映草稿'}
          </button>
        </div>

        {result && (
          <div className="space-y-2 rounded-xl border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-3.5 text-[12px]">
            <div className="font-semibold text-[var(--status-green)]">
              已按规则生成 {result.created.length} 个草稿{result.errors.length > 0 ? `，失败 ${result.errors.length} 条` : ''}
            </div>
            {result.created.map((c) => (
              <div key={c.draftPath} className="flex items-center justify-between gap-2 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-card)] px-3 py-1.5">
                <span className="truncate font-medium">
                  <FileOutput className="mr-1.5 inline h-3.5 w-3.5 text-[var(--accent)]" />
                  {c.draftName}（{c.durationSec.toFixed(1)}s · {c.trackCount} 轨 · {c.subtitleCount} 条字幕）
                </span>
                <button type="button" onClick={() => app()?.OpenPathInExplorer(c.draftPath)} className="shrink-0 text-[11px] text-[var(--accent)] hover:underline">
                  打开目录
                </button>
              </div>
            ))}
          </div>
        )}
      </section>

      {/* Jianying Cloud Music / SFX / Flower Text CSV Catalogs */}
      <section className="apple-card flex flex-col gap-3 p-5">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <Music2 className="h-4 w-4 text-[var(--accent)]" />
            <h3 className="text-[14px] font-semibold">剪映云端音乐 / 音效 / 花字库（CSV 导入）</h3>
          </div>
          <div className="inline-flex rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-input)] p-0.5 text-[11.5px]">
            <button type="button" onClick={() => setCloudTab('music')} className={`rounded-md px-2.5 py-1 ${cloudTab === 'music' ? 'bg-[var(--bg-card)] font-medium text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'}`}>
              音乐 ({cloud?.music.length ?? 0})
            </button>
            <button type="button" onClick={() => setCloudTab('sfx')} className={`rounded-md px-2.5 py-1 ${cloudTab === 'sfx' ? 'bg-[var(--bg-card)] font-medium text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'}`}>
              音效 ({cloud?.sfx.length ?? 0})
            </button>
            <button type="button" onClick={() => setCloudTab('textStyles')} className={`rounded-md px-2.5 py-1 ${cloudTab === 'textStyles' ? 'bg-[var(--bg-card)] font-medium text-[var(--ink-primary)]' : 'text-[var(--ink-secondary)]'}`}>
              花字 ({cloud?.textStyles.length ?? 0})
            </button>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div className="relative flex-1">
            <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-[var(--ink-tertiary)]" />
            <input value={cloudSearch} onChange={(e) => setCloudSearch(e.target.value)} placeholder="搜索名称、分类或 ID…" className="apple-input w-full py-1.5 pl-8 pr-3 text-[12px]" />
          </div>
          <span className="truncate font-mono text-[10.5px] text-[var(--ink-tertiary)]">
            {cloud?.found ? `已加载：${cloud.sourceDir}` : '未检测到外部 cloud_*.csv'}
          </span>
        </div>

        <div className="max-h-60 space-y-1 overflow-y-auto pr-1">
          {filteredCloud.slice(0, 60).map((it) => (
            <div key={`${it.kind}-${it.id}`} className="flex items-center justify-between gap-2 rounded-lg border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-3 py-1.5 text-[12px]">
              <div className="min-w-0 flex-1">
                <span className="font-medium text-[var(--ink-primary)]">{it.title}</span>
                <span className="ml-2 font-mono text-[10.5px] text-[var(--ink-tertiary)]">{it.id}</span>
                {it.categories && <span className="ml-2 rounded bg-[var(--accent-soft)] px-1.5 py-0.5 text-[10px] text-[var(--accent)]">{it.categories}</span>}
              </div>
              {it.durationSec > 0 && <span className="tabular-nums text-[11px] text-[var(--ink-tertiary)]">{it.durationSec.toFixed(1)}s</span>}
              <button
                type="button"
                onClick={() => {
                  if (it.kind === 'text_style') {
                    patchRule('cloudTextStyleID', it.id)
                    onNotify?.({ kind: 'success', title: '已引用花字样式', message: `${it.title} (${it.id})` })
                  } else if (it.kind === 'music') {
                    patchRule('cloudMusicID', it.id)
                    onNotify?.({ kind: 'success', title: '已引用云端音乐 ID', message: `${it.title} (${it.id})` })
                  } else {
                    navigator.clipboard?.writeText(it.id).catch(() => {})
                    onNotify?.({ kind: 'info', title: '已复制音效 ID', message: it.id })
                  }
                }}
                className="shrink-0 rounded bg-[var(--accent-soft)] px-2 py-0.5 text-[11px] text-[var(--accent)] hover:opacity-90"
              >
                {it.kind === 'sfx' ? '复制ID' : '引用到规则'}
              </button>
            </div>
          ))}
        </div>
      </section>
    </div>
  )
}
