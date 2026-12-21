---
id: stickman-b2-colorful
name: Stickman B2 · 彩色手绘风
source: doorlessai/stickman-video-director
scope: web_anim
family: Stickman 火柴人代码引擎
category: 彩色插画
preview: /style-previews/stickman-b2.webp
description: 柔和彩色日常场景、细墨线轮廓与轻盈动作，适合睡眠、习惯养成与日常心理学
---
【B2 彩色手绘风（Colorful Hand-Drawn）】
- 色板：柔和马卡龙/莫兰迪日常室内外色（暖米墙 #F4ECE1、鼠尾草绿 #90A895、雾蓝 #7FA0B8、陶土橘 #D97E58），搭配细腻深褐墨线 #2E2724。
- 场景：按每句口播绘制具体生活空间（卧室床灯、书桌咖啡、公交站、钟表、手机屏幕），角色做连贯小动作（伸懒腰、刷屏、叹气、翻书）。
- 动效轻柔自然，有呼吸感与场景切换。
代码引擎分镜约束：
- 严格依据用户提供的音频时间戳在 window.__setTime(t, dur) 内切镜，每一句口播对应一个清晰的视觉状态变化、角色姿态或道具交互，禁止静止画布干等。
- 使用固定种子伪随机维持手绘抖动/纹理稳定，避免帧间闪烁。
- 底部 22% 保持干净留空给烧录字幕，核心表演落在 12%–72% 高度区域。
