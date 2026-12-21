---
id: stickman-b3-retro-tv
name: Stickman B3 · 复古电视 CRT 风
source: doorlessai/stickman-video-director
scope: web_anim
family: Stickman 火柴人代码引擎
category: 复古悬疑
preview: /style-previews/stickman-b3.webp
description: 暗屏荧光绿/琥珀人物、细腻 CRT 扫描线与暗角晕光，适合冷知识、动物行为与短篇悬疑
---
【B3 复古电视风（Retro CRT TV）】
- 视觉：深炭绿/纯黑显像管底色（#0B100E），高辨识荧光轮廓人物与物件（磷绿 #7CFFA8 或复古琥珀 #FFB347），叠加极克制水平扫描线与屏幕边缘微暗角（切勿过重遮挡可读性）。
- 动作：每段用清晰图形隐喻与道具运动解释冷知识或制造悬疑反转，带轻微信号微抖动。
代码引擎分镜约束：
- 严格依据用户提供的音频时间戳在 window.__setTime(t, dur) 内切镜，每一句口播对应一个清晰的视觉状态变化、角色姿态或道具交互，禁止静止画布干等。
- 使用固定种子伪随机维持手绘抖动/纹理稳定，避免帧间闪烁。
- 底部 22% 保持干净留空给烧录字幕，核心表演落在 12%–72% 高度区域。
