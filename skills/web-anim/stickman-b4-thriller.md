---
id: stickman-b4-thriller
name: Stickman B4 · 求生短剧风
source: doorlessai/stickman-video-director
scope: web_anim
family: Stickman 火柴人代码引擎
category: 悬疑惊悚
preview: /style-previews/stickman-b4.webp
description: 强明暗高反差剪影、手电光束/冷蓝夜色、节奏紧凑每镜不超过3秒，适合求生规则与都市怪谈
---
【B4 求生短剧风（Survival Thriller）】
- 视觉：强明暗对比冷灰蓝夜色（#0D131C、#1C2636）搭配冷白手电筒光束与警示红点 #DC2626，白手套/清晰剪影主体突出。
- 节奏：紧张克制，前 3 秒必须出现明显视觉变化（门缝微开、灯光闪烁、警戒线/钟表指针推进），每段不超过 3 秒切景别或做局部画面推进变化。
代码引擎分镜约束：
- 严格依据用户提供的音频时间戳在 window.__setTime(t, dur) 内切镜，每一句口播对应一个清晰的视觉状态变化、角色姿态或道具交互，禁止静止画布干等。
- 使用固定种子伪随机维持手绘抖动/纹理稳定，避免帧间闪烁。
- 底部 22% 保持干净留空给烧录字幕，核心表演落在 12%–72% 高度区域。
