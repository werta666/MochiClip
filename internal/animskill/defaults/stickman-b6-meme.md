---
id: stickman-b6-meme
name: Stickman B6 · 动感 Meme 风
source: doorlessai/stickman-video-director
scope: web_anim
family: Stickman 火柴人代码引擎
category: 幽默反转
preview: /style-previews/stickman-b6.webp
description: 夸张表情大头、粗黑火柴四肢、2.5D 手风琴推拉镜头与快切卡点，适合历史奇闻、骗局与反转喜剧
---
【B6 动感 Meme 风（Dynamic Meme Story）】
- 视觉：醒目暖纸/街道舞台背景，夸张漫画感大头表情搭配简洁深褐火柴四肢（#2B1D19），前景可带简明柜台/遮挡增加 2.5D 纵深感。
- 节奏：快切、弹性推拉镜头（accordion push/pull）、夸张汗滴/感叹号/震动强调笑点与反转包袱。
代码引擎分镜约束：
- 严格依据用户提供的音频时间戳在 window.__setTime(t, dur) 内切镜，每一句口播对应一个清晰的视觉状态变化、角色姿态或道具交互，禁止静止画布干等。
- 使用固定种子伪随机维持手绘抖动/纹理稳定，避免帧间闪烁。
- 底部 22% 保持干净留空给烧录字幕，核心表演落在 12%–72% 高度区域。
