---
id: stickman-b1-minimal
name: Stickman B1 · 极简线稿风
source: doorlessai/stickman-video-director
scope: web_anim
family: Stickman 火柴人代码引擎
category: 极简手绘
preview: /style-previews/stickman-b1.webp
description: 近白纸底、圆头手绘黑线火柴人、单一荧光/蜡笔高亮色，逐项演示关系，适合科普、成长与效率讲解
---
【B1 极简线稿风（Minimal Line Art）】
- 底色：柔和近白纸面 #FCFAF5，可带极弱纸纹。
- 角色与笔触：圆头简洁火柴人，手绘感深炭黑线 #1E1F22（圆端线帽 lineCap/lineJoin="round"），配 1–2 个克制蜡笔/荧光强调色（钴蓝 #2563EB、珊瑚红 #E11D48、暖黄 #F59E0B）。
- 叙事方式：每句口播只引入一个可见新变化（写词、画箭头、人物举牌/推块/抬头反应），留短暂停顿让观众看懂。
- 禁止复杂花哨渐变和赛博发光。
代码引擎分镜约束：
- 严格依据用户提供的音频时间戳在 window.__setTime(t, dur) 内切镜，每一句口播对应一个清晰的视觉状态变化、角色姿态或道具交互，禁止静止画布干等。
- 使用固定种子伪随机维持手绘抖动/纹理稳定，避免帧间闪烁。
- 底部 22% 保持干净留空给烧录字幕，核心表演落在 12%–72% 高度区域。
