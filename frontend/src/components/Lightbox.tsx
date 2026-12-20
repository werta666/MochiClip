import { useEffect } from 'react'
import { FolderOpen, X } from 'lucide-react'
import { app } from '../api'

export interface LightboxProps {
  open: boolean
  src: string
  kind?: 'image' | 'video'
  title?: string
  filePath?: string
  onClose: () => void
}

export function Lightbox({
  open,
  src,
  kind = 'image',
  title,
  filePath,
  onClose,
}: LightboxProps) {
  useEffect(() => {
    if (!open) return
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') {
        e.stopPropagation()
        onClose()
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [open, onClose])

  if (!open || !src) return null

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={title || '媒体预览'}
      onClick={onClose}
      className="fixed inset-0 z-[100] flex flex-col items-center justify-center bg-black/88 p-5"
    >
      <div
        onClick={(e) => e.stopPropagation()}
        className="mb-3 flex w-full max-w-[92vw] items-center justify-between gap-3"
      >
        <div className="min-w-0 truncate text-[13px] font-medium text-white/90">
          {title || (kind === 'video' ? '视频预览' : '图片预览')}
        </div>
        <div className="flex shrink-0 items-center gap-2">
          {filePath && (
            <button
              type="button"
              onClick={() => app()?.OpenPathInExplorer(filePath)}
              className="flex items-center gap-1.5 rounded-lg bg-white/12 px-3 py-1.5 text-[12px] font-medium text-white transition-colors hover:bg-white/20"
            >
              <FolderOpen className="h-3.5 w-3.5" />
              打开所在文件夹
            </button>
          )}
          <button
            type="button"
            onClick={onClose}
            aria-label="关闭预览"
            className="flex h-8 w-8 items-center justify-center rounded-lg bg-white/12 text-white transition-colors hover:bg-white/22"
          >
            <X className="h-4 w-4" />
          </button>
        </div>
      </div>

      {kind === 'video' ? (
        <video
          src={src}
          controls
          autoPlay
          onClick={(e) => e.stopPropagation()}
          className="max-h-[88vh] max-w-[92vw] rounded-lg bg-black object-contain"
        />
      ) : (
        <img
          src={src}
          alt={title || '预览图片'}
          onClick={(e) => e.stopPropagation()}
          className="max-h-[88vh] max-w-[92vw] rounded-lg object-contain"
        />
      )}
    </div>
  )
}
