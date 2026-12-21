---
id: stickman-b7-pixel-theater
name: Stickman B7 · 像素剧场风
source: doorlessai/stickman-video-director
scope: web_anim
family: Stickman 火柴人代码引擎
category: 像素叙事
preview: /style-previews/stickman-b7.webp
description: 对齐整数像素网格的复古 RPG 场景、像素角色互动与剧情推进，适合人生选择、游戏化寓言与黑色幽默
---
【B7 像素剧场风（Pixel Theater）】
- 绘制：使用低分辨率逻辑像素网格（如 ctx.imageSmoothingEnabled = false 放大绘制整数方块），严禁抗锯齿模糊圆滑混搭。
- 构图：俯视或横版复古剧场场景（街道、办公室、岔路口、灯光房间），像素小人随文案走动、停顿、对话气泡与物品互动推进剧情。
代码引擎分镜约束：
- 严格依据用户提供的音频时间戳在 window.__setTime(t, dur) 内切镜，每一句口播对应一个清晰的视觉状态变化、角色姿态或道具交互，禁止静止画布干等。
- 使用固定种子伪随机维持手绘抖动/纹理稳定，避免帧间闪烁。
- 底部 22% 保持干净留空给烧录字幕，核心表演落在 12%–72% 高度区域。
