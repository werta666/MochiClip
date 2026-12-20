import { Minus, Moon, Square, Sun, X } from 'lucide-react'
import { app } from '../api'

interface TitleBarProps {
  sectionLabel: string
  isDark: boolean
  onToggleTheme: () => void
}

export function TitleBar({ sectionLabel, isDark, onToggleTheme }: TitleBarProps) {
  return (
    <header className="glass-bar wails-drag flex h-12 shrink-0 select-none items-center justify-between border-b border-[var(--border-hairline)] bg-[var(--bg-titlebar)] pl-4 pr-1">
      {/* Single unified brand mark + active view breadcrumb */}
      <div className="pointer-events-none flex items-center gap-2.5">
        <div className="flex h-6.5 w-6.5 items-center justify-center rounded-lg bg-gradient-to-br from-[#2563EB] via-[#4F46E5] to-[#EC4899] text-[12px] font-bold text-white">
          M
        </div>
        <span className="text-[13.5px] font-semibold tracking-tight text-[var(--ink-primary)]">
          MochiClip
        </span>
        <span className="text-[12px] text-[var(--border-strong)]">/</span>
        <span className="text-[12.5px] font-medium text-[var(--ink-secondary)]">
          {sectionLabel}
        </span>
      </div>

      {/* Clean modern minimalist window controls */}
      <div className="wails-no-drag flex h-full items-center">
        <button
          type="button"
          onClick={onToggleTheme}
          title={isDark ? '切换到浅色主题' : '切换到深色主题'}
          className="mr-1.5 flex h-7 w-7 items-center justify-center rounded-lg text-[var(--ink-secondary)] transition-colors hover:bg-[var(--bg-hover)] hover:text-[var(--ink-primary)]"
        >
          {isDark ? <Sun className="h-3.5 w-3.5" strokeWidth={1.8} /> : <Moon className="h-3.5 w-3.5" strokeWidth={1.8} />}
        </button>

        <button
          type="button"
          onClick={() => app()?.WindowMinimise()}
          title="最小化"
          className="flex h-full w-11 items-center justify-center text-[var(--ink-secondary)] transition-colors hover:bg-[var(--bg-hover)] hover:text-[var(--ink-primary)]"
        >
          <Minus className="h-3.5 w-3.5" strokeWidth={1.7} />
        </button>
        <button
          type="button"
          onClick={() => app()?.WindowToggleMaximise()}
          title="最大化"
          className="flex h-full w-11 items-center justify-center text-[var(--ink-secondary)] transition-colors hover:bg-[var(--bg-hover)] hover:text-[var(--ink-primary)]"
        >
          <Square className="h-3 w-3" strokeWidth={1.7} />
        </button>
        <button
          type="button"
          onClick={() => app()?.WindowClose()}
          title="关闭"
          className="flex h-full w-11 items-center justify-center text-[var(--ink-secondary)] transition-colors hover:bg-[#EF4444] hover:text-white"
        >
          <X className="h-3.5 w-3.5" strokeWidth={1.8} />
        </button>
      </div>
    </header>
  )
}
