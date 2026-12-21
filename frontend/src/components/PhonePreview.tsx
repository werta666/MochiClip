import { Bookmark, Heart, MessageCircle, Music2, Share2, AudioLines } from 'lucide-react'
import type { SafeZone, ScenePlan, StudioTemplateMode } from '../types'

interface PhonePreviewProps {
  mode: StudioTemplateMode
  aspect: string
  safeZone: SafeZone
  onSafeZoneChange: (z: SafeZone) => void
  title: string
  subtitleSample: string
  subtitleEnabled: boolean
  subtitleSize: number
  subtitleColor: string
  scenes: ScenePlan[]
  animHTML?: string
  staticStyle?: string
}

export function PhonePreview({
  mode,
  aspect,
  safeZone,
  onSafeZoneChange,
  title,
  subtitleSample,
  subtitleEnabled,
  subtitleSize,
  subtitleColor,
  scenes,
  animHTML,
  staticStyle,
}: PhonePreviewProps) {
  const isPortrait = aspect !== '16:9'
  const sampleText = subtitleSample.trim().split(/[。！？\n]/)[0]?.slice(0, 24) || '早起一小时，开启专注的一天'
  const scaledFont = isPortrait
    ? Math.max(12, Math.min(22, Math.round(subtitleSize * 0.27)))
    : Math.max(10, Math.min(15, Math.round(subtitleSize * 0.18)))

  const bottomOffsetClass = !isPortrait
    ? 'bottom-4 left-4 right-4'
    : safeZone === 'douyin'
      ? 'bottom-[22%] left-3 right-[16%]'
      : safeZone === 'xiaohongshu'
        ? 'bottom-[19%] left-3 right-[14%]'
        : 'bottom-5 left-3.5 right-3.5'

  return (
    <div className="flex w-full flex-col items-center gap-3.5">
      {/* Safe-zone segmented control: only active for portrait 9:16 */}
      {isPortrait ? (
        <div className="inline-flex w-full rounded-[10px] bg-[var(--bg-input)] p-1">
          {(
            [
              { id: 'none', label: '纯净' },
              { id: 'douyin', label: '抖音安全区' },
              { id: 'xiaohongshu', label: '小红书安全区' },
            ] as const
          ).map((item) => (
            <button
              key={item.id}
              type="button"
              onClick={() => onSafeZoneChange(item.id)}
              className={`flex-1 rounded-[7px] py-1 text-[11.5px] font-medium transition-colors ${
                safeZone === item.id
                  ? 'bg-[var(--bg-card)] text-[var(--ink-primary)] shadow-xs'
                  : 'text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
              }`}
            >
              {item.label}
            </button>
          ))}
        </div>
      ) : (
        <div className="flex w-full items-center justify-between rounded-[10px] bg-[var(--bg-input)] px-3 py-1.5 text-[11.5px] text-[var(--ink-secondary)]">
          <span>横屏 16:9 画幅</span>
          <span className="font-medium text-[var(--ink-primary)]">标准字幕边距</span>
        </div>
      )}

      {/* Fluid Responsive Canvas (NEVER overflows parent column in either 9:16 or 16:9!) */}
      <div className="flex w-full items-center justify-center">
        <div
          className={`relative w-full overflow-hidden bg-gradient-to-br from-[#1C1F2B] via-[#172030] to-[#0D1017] ${
            isPortrait ? 'aspect-[9/16] max-w-[336px] rounded-[32px] border border-white/12' : 'aspect-[16/9] max-w-full rounded-[16px]'
          }`}
          style={{ boxShadow: 'var(--shadow-phone)' }}
        >
          {isPortrait && (
            <div className="pointer-events-none absolute left-1/2 top-2 z-20 h-[14px] w-[72px] -translate-x-1/2 rounded-full bg-black/75" />
          )}
          {/* Live interactive preview for Mode 2 Web Animation */}
          {(mode === 'web_anim' || (mode === 'template_run' && animHTML)) && animHTML ? (
            <iframe
              title="Web Animation Preview"
              srcDoc={animHTML}
              sandbox="allow-scripts"
              className="pointer-events-none h-full w-full border-0"
            />
          ) : mode === 'template_run' && staticStyle ? (
            <div className="relative flex h-full w-full flex-col items-center justify-center gap-3 p-5 text-center">
              <div className="pointer-events-none absolute inset-0 bg-gradient-to-b from-[#0A84FF]/20 via-transparent to-black/50" />
              <div className="relative z-10 flex h-28 w-28 items-center justify-center rounded-2xl border border-white/15 bg-white/12">
                <AudioLines className="h-10 w-10 text-white/80" strokeWidth={1.5} />
              </div>
              {staticStyle === 'vinyl_wave' && (
                <div className="relative z-10 flex items-end gap-1 pt-1">
                  {[12, 22, 16, 28, 18, 24, 14, 20, 12].map((h, idx) => (
                    <span
                      key={idx}
                      style={{ height: `${h}px` }}
                      className="w-1 rounded-full bg-white/75"
                    />
                  ))}
                </div>
              )}
              <div className="relative z-10 text-[11px] text-white/60">
                {staticStyle === 'vinyl_wave'
                  ? '毛玻璃唱片 + 实时声波频谱'
                  : staticStyle === 'ken_burns'
                    ? '静态配图 · 柔和缓推镜头'
                    : '静态配图 · 纯净定格'}
              </div>
            </div>
          ) : (
            <>
              <div
                className="pointer-events-none absolute -top-10 left-1/2 h-48 w-48 -translate-x-1/2 rounded-full"
                style={{ background: 'radial-gradient(circle, rgba(0,122,255,0.22) 0%, transparent 70%)' }}
              />
              <div
                className="pointer-events-none absolute bottom-6 right-0 h-40 w-40 rounded-full"
                style={{ background: 'radial-gradient(circle, rgba(99,102,241,0.18) 0%, transparent 70%)' }}
              />
              <div className="absolute inset-x-5 top-[34%] text-center">
                <div className="text-[10px] font-medium tracking-widest text-white/30 uppercase">MochiClip Canvas</div>
                <div className="mt-1.5 line-clamp-2 text-[12.5px] font-medium text-white/70">
                  {title || '输入主题自动规划分镜与语义素材'}
                </div>
              </div>
            </>
          )}

          {/* Top aspect badge */}
          <div className={`pointer-events-none absolute left-3.5 right-3.5 ${isPortrait ? 'top-3.5' : 'top-2.5'} flex items-center justify-between text-[10px] font-medium text-white/60 tabular-nums`}>
            <span>{mode === 'web_anim' ? 'HTML Canvas' : mode === 'template_run' && staticStyle ? 'Audio Visual' : 'Auto Edit'}</span>
            <span className="rounded-full bg-black/65 px-2 py-0.5 text-[9.5px] text-white/90">
              {aspect}
            </span>
          </div>

          {/* Live Subtitle Preview */}
          {subtitleEnabled && (
            <div className={`pointer-events-none absolute z-10 text-center ${bottomOffsetClass}`}>
              <span
                className="inline-block max-w-full font-bold leading-snug tracking-wide"
                style={{
                  color: subtitleColor || '#FFFFFF',
                  fontSize: `${scaledFont}px`,
                  textShadow:
                    '0 2px 6px rgba(0,0,0,0.85), -1px -1px 0 #000, 1px -1px 0 #000, -1px 1px 0 #000, 1px 1px 0 #000',
                }}
              >
                {sampleText}
              </span>
            </div>
          )}

          {/* Portrait-only Safe-Zone Overlays */}
          {isPortrait && safeZone === 'douyin' && (
            <>
              <div className="pointer-events-none absolute bottom-[22%] right-2 flex flex-col items-center gap-2.5 text-white/45">
                <div className="h-6 w-6 rounded-full border border-white/35 bg-white/15" />
                <div className="flex flex-col items-center gap-0.5">
                  <Heart className="h-4 w-4" strokeWidth={1.6} />
                  <span className="text-[8px]">1.2w</span>
                </div>
                <div className="flex flex-col items-center gap-0.5">
                  <MessageCircle className="h-4 w-4" strokeWidth={1.6} />
                  <span className="text-[8px]">386</span>
                </div>
                <div className="flex flex-col items-center gap-0.5">
                  <Bookmark className="h-4 w-4" strokeWidth={1.6} />
                  <span className="text-[8px]">920</span>
                </div>
                <Share2 className="h-4 w-4" strokeWidth={1.6} />
              </div>
              <div className="pointer-events-none absolute inset-x-0 bottom-0 h-[21%] border-t border-dashed border-amber-300/40 bg-black/35 px-3 pt-2">
                <div className="text-[9.5px] font-medium text-white/60">@抖音安全区</div>
                <div className="mt-0.5 line-clamp-2 text-[8.5px] leading-relaxed text-white/45">
                  {title || '底部标题与话题避让区域'}
                </div>
                <div className="mt-1.5 flex items-center gap-1 text-[8px] text-white/40">
                  <Music2 className="h-2.5 w-2.5" />
                  <span>原声音乐栏</span>
                </div>
              </div>
            </>
          )}

          {isPortrait && safeZone === 'xiaohongshu' && (
            <>
              <div className="pointer-events-none absolute bottom-[18%] right-2 flex flex-col items-center gap-2.5 text-white/45">
                <Heart className="h-4 w-4" strokeWidth={1.6} />
                <Bookmark className="h-4 w-4" strokeWidth={1.6} />
                <MessageCircle className="h-4 w-4" strokeWidth={1.6} />
                <Share2 className="h-4 w-4" strokeWidth={1.6} />
              </div>
              <div className="pointer-events-none absolute inset-x-0 bottom-0 h-[18%] border-t border-dashed border-rose-300/40 bg-black/35 px-3 pt-2">
                <div className="flex items-center gap-1.5">
                  <div className="h-3.5 w-3.5 rounded-full bg-white/25" />
                  <span className="text-[9px] font-medium text-white/60">小红书作者</span>
                  <span className="rounded-full bg-[#FF2442]/75 px-1.5 py-0.5 text-[7px] text-white">关注</span>
                </div>
                <div className="mt-1 line-clamp-2 text-[8.5px] text-white/45">
                  {title || '底部文案与互动遮挡避让区'}
                </div>
              </div>
            </>
          )}
        </div>
      </div>

      {/* Mini timeline bar showing planned scenes */}
      {mode === 'stock_mix' && scenes.length > 0 && (
        <div className="w-full rounded-xl bg-[var(--bg-card-subtle)] p-2.5">
          <div className="mb-1.5 flex items-center justify-between text-[10.5px] text-[var(--ink-secondary)]">
            <span>分镜时间轴预览</span>
            <span className="tabular-nums">{scenes.length} 镜</span>
          </div>
          <div className="flex h-2 w-full overflow-hidden rounded-full bg-[var(--bg-input)]">
            {scenes.map((sc, idx) => (
              <div
                key={idx}
                title={sc.text}
                style={{
                  flex: Math.max(1, sc.duration_hint_sec || 4),
                  opacity: 0.45 + ((idx % 3) * 0.2),
                }}
                className="border-r border-white/40 bg-[var(--accent)] last:border-r-0"
              />
            ))}
          </div>
        </div>
      )}

      <p className="text-center text-[11px] leading-relaxed text-[var(--ink-tertiary)]">
        {!isPortrait
          ? '16:9 横屏画幅 · 自动采用底部居中标准安全距'
          : safeZone === 'none'
            ? '纯净竖屏模式 · 标准底部边距'
            : safeZone === 'douyin'
              ? '抖音安全区：字幕自动避让右侧按钮与底栏'
              : '小红书安全区：字幕自动避让底部关注栏'}
      </p>
    </div>
  )
}
