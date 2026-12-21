---
id: stickman-b5-avatar
name: Stickman B5 · 角色解说风
source: doorlessai/stickman-video-director
scope: web_anim
family: Stickman 火柴人代码引擎
category: IP 解说
preview: /style-previews/stickman-b5.webp
description: 固定解说主持人形象搭配醒目大字与视觉隐喻接力，适合个人 IP 科普、流行文化与幽默评论
---
【B5 角色解说风（Avatar Explainer）】
- 构图：温暖纸张底纹，固定一个有辨识度的手绘解说角色（位于左侧或底部安全区上方），随口播做张嘴节奏、挥手指向与表情切换。
- 主舞台：右侧/中上方持续接力出现醒目大字关键词、简单漫画图示与道具隐喻，用干净的接力过渡承接每一句观点。
代码引擎分镜约束：
- 严格依据用户提供的音频时间戳在 window.__setTime(t, dur) 内切镜，每一句口播对应一个清晰的视觉状态变化、角色姿态或道具交互，禁止静止画布干等。
- 使用固定种子伪随机维持手绘抖动/纹理稳定，避免帧间闪烁。
- 底部 22% 保持干净留空给烧录字幕，核心表演落在 12%–72% 高度区域。
