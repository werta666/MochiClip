import type { PlatformSpec } from '../types'

export const FALLBACK_PLATFORMS: PlatformSpec[] = [
  { id: 'douyin', name: '抖音', group: 'short_video', supportsVideo: true, supportsImages: true, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
  { id: 'xiaohongshu', name: '小红书', group: 'short_video', supportsVideo: true, supportsImages: true, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
  { id: 'tencent', name: '微信视频号', group: 'short_video', supportsVideo: true, supportsImages: false, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
  { id: 'kuaishou', name: '快手', group: 'short_video', supportsVideo: true, supportsImages: true, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
  { id: 'bilibili', name: 'B站', group: 'short_video', supportsVideo: true, supportsImages: false, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
  { id: 'baijiahao', name: '百家号', group: 'content', supportsVideo: true, supportsImages: false, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
  { id: 'zhihu', name: '知乎', group: 'content', supportsVideo: true, supportsImages: true, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
  { id: 'weibo', name: '微博', group: 'content', supportsVideo: true, supportsImages: true, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
  { id: 'dayu', name: '大鱼号', group: 'content', supportsVideo: true, supportsImages: false, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
  { id: 'alipay', name: '支付宝生活号', group: 'content', supportsVideo: true, supportsImages: false, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
  { id: 'hupu', name: '虎扑', group: 'content', supportsVideo: true, supportsImages: false, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
  { id: 'wechat', name: '微信公众号', group: 'content', supportsVideo: false, supportsImages: true, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
  { id: 'xueqiu', name: '雪球', group: 'content', supportsVideo: false, supportsImages: true, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
  { id: 'tiktok', name: 'TikTok', group: 'global', supportsVideo: true, supportsImages: false, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
  { id: 'youtube', name: 'YouTube', group: 'global', supportsVideo: true, supportsImages: false, loginURL: '', checkURL: '', uploadURL: '', imageUploadURL: '' },
]

export function platformLabel(platforms: PlatformSpec[], id: string): string {
  const found = platforms.find((p) => p.id === id) || FALLBACK_PLATFORMS.find((p) => p.id === id)
  return found ? found.name : id
}
