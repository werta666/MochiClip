---
id: stickman-b10-slice-of-life
name: Stickman B10 · 生活哲思风
source: doorlessai/stickman-video-director
scope: web_anim
family: Stickman 火柴人代码引擎
category: 情绪哲思
preview: /style-previews/stickman-b10.webp
description: 冷蓝夜窗或暖灯房间里极简白色人物演绎日常选择与后果，适合熬夜刷手机、错过与成长感悟
---
【B10 生活哲思风（Slice of Life）】
- 氛围：二选一克制配色——冷色深夜蓝（#0F172A、#1E293B 配微蓝手机荧光）或暖灯室内（#2A211B 配琥珀台灯 #F4BA6E）。
- 主体：极简发光感纯白人物剪影（#F5F7FA），配合雨窗、时钟、桌面台灯、长椅、走廊等日常意象，动作舒缓细腻、留白充足。
代码引擎分镜约束：
- 严格依据用户提供的音频时间戳在 window.__setTime(t, dur) 内切镜，每一句口播对应一个清晰的视觉状态变化、角色姿态或道具交互，禁止静止画布干等。
- 使用固定种子伪随机维持手绘抖动/纹理稳定，避免帧间闪烁。
- 底部 22% 保持干净留空给烧录字幕，核心表演落在 12%–72% 高度区域。
