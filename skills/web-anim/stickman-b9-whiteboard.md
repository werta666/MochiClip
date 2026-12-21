---
id: stickman-b9-whiteboard
name: Stickman B9 · 白板图解风
source: doorlessai/stickman-video-director
scope: web_anim
family: Stickman 火柴人代码引擎
category: 白板科普
preview: /style-previews/stickman-b9.webp
description: 纯白 #FEFEFC 画布、细黑钢笔逐笔画出人物箭头与关系图，支持拖动改字效果，适合心理知识与流程对比
---
【B9 白板图解风（Whiteboard Live-Sketch）】
- 画布：纯白干净白板 #FEFEFC，无多余背景装饰。
- 笔触：圆头细黑钢笔线条（#1B1C1F）+ 单一强调色（#2563EB 或 #E11D48），模拟单支画笔随口播时间逐笔画出火柴人、方框、连线箭头与关键词。
- 动效：严格使用 stroke-dash 渐进描绘与节点位置平滑拖拽重组，讲清对比、因果与步骤。
代码引擎分镜约束：
- 严格依据用户提供的音频时间戳在 window.__setTime(t, dur) 内切镜，每一句口播对应一个清晰的视觉状态变化、角色姿态或道具交互，禁止静止画布干等。
- 使用固定种子伪随机维持手绘抖动/纹理稳定，避免帧间闪烁。
- 底部 22% 保持干净留空给烧录字幕，核心表演落在 12%–72% 高度区域。
