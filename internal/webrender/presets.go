package webrender

import (
	"encoding/json"
	"fmt"
	"strings"
)

type AnimPreset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	SkillID     string `json:"skillID"`
	Description string `json:"description"`
}

func Presets() []AnimPreset {
	return []AnimPreset{
		{ID: "pixel_city", Name: "像素霓虹城市", Category: "像素", SkillID: "pixel-arcade-story", Description: "复古 8-bit 像素星空、闪烁大楼与流动像素云，适合故事/科普/Lo-Fi"},
		{ID: "minimal_line", Name: "极简矢量线条", Category: "极简", SkillID: "motion-graphics-pro", Description: "暖白画布极简几何波形线条与轨道点，适合干货/思维模型"},
		{ID: "kinetic_type", Name: "编辑风动态大字", Category: "排版", SkillID: "kinetic-editorial-type", Description: "高对比杂志风动态大字节奏切换，适合金句/观点口播"},
		{ID: "manim_board", Name: "3B1B 科普白板绘线", Category: "科普", SkillID: "manim-explainer-board", Description: "深蓝数学黑板风、坐标网格、逐笔渐显流程节点，适合技术/知识讲解"},
		{ID: "orbital_flow", Name: "算法星轨粒子流", Category: "艺术", SkillID: "algorithmic-flow-art", Description: "确定性流场粒子尾迹与柔和光晕轨道，适合情感/哲思/语录"},
		{ID: "cyber_terminal", Name: "极客终端代码雨", Category: "科技", SkillID: "motion-graphics-pro", Description: "现代深色 IDE 终端窗口与打字机逐句输出，适合 AI/编程/效率工具"},
		{ID: "retro_vapor", Name: "复古蒸汽波落日网格", Category: "复古", SkillID: "pixel-arcade-story", Description: "透视无限推进网格与分层落日扫描线，适合音乐/情绪/怀旧故事"},
		{ID: "data_cards", Name: "动态数据指标卡", Category: "图表", SkillID: "data-motion-story", Description: "弹性进度条、对比柱与章节卡片，适合测评/复盘/商业洞察"},
		{ID: "llm_custom", Name: "LLM + Skill 原创动画", Category: "AI", SkillID: "motion-graphics-pro", Description: "结合所选 GitHub 动画 Skill 由大模型现场编写专属 Canvas 动画"},
	}
}

// BuildPresetHTML produces a deterministic self-contained HTML animation implementing window.__setTime(t, dur).
func BuildPresetHTML(style, title string, lines []string, width, height int) string {
	if width <= 0 {
		width = 720
	}
	if height <= 0 {
		height = 1280
	}
	if strings.TrimSpace(title) == "" {
		title = "MochiClip Studio"
	}
	if len(lines) == 0 {
		lines = []string{title}
	}
	linesJSON, _ := json.Marshal(lines)
	titleJSON, _ := json.Marshal(title)

	switch strings.ToLower(strings.TrimSpace(style)) {
	case "minimal_line":
		return buildMinimalLineHTML(string(titleJSON), string(linesJSON), width, height)
	case "kinetic_type":
		return buildKineticTypeHTML(string(titleJSON), string(linesJSON), width, height)
	case "manim_board":
		return buildManimBoardHTML(string(titleJSON), string(linesJSON), width, height)
	case "orbital_flow":
		return buildOrbitalFlowHTML(string(titleJSON), string(linesJSON), width, height)
	case "cyber_terminal":
		return buildCyberTerminalHTML(string(titleJSON), string(linesJSON), width, height)
	case "retro_vapor":
		return buildRetroVaporHTML(string(titleJSON), string(linesJSON), width, height)
	case "data_cards":
		return buildDataCardsHTML(string(titleJSON), string(linesJSON), width, height)
	default:
		return buildPixelCityHTML(string(titleJSON), string(linesJSON), width, height)
	}
}

func buildPixelCityHTML(titleJSON, linesJSON string, w, h int) string {
	return fmt.Sprintf(`<!doctype html>
<html><head><meta charset="utf-8"><style>
html,body{margin:0;padding:0;width:100%%;height:100%%;overflow:hidden;background:#0d1021;}
canvas{display:block;width:100%%;height:100%%;image-rendering:pixelated;}
</style></head><body>
<canvas id="c" width="%d" height="%d"></canvas>
<script>
const canvas = document.getElementById('c');
const ctx = canvas.getContext('2d');
const W = canvas.width, H = canvas.height;
const TITLE = %s;
const LINES = %s;
const PX = Math.max(4, Math.round(Math.min(W, H) / 120));
const stars = Array.from({length: 70}, (_, i) => ({ x: ((i * 97) %% 100) / 100 * W, y: ((i * 53) %% 58) / 100 * H, phase: i * 0.7, sz: (i %% 3 === 0) ? PX * 2 : PX }));
const buildings = Array.from({length: 14}, (_, i) => ({ x: i * Math.round(W / 11) - PX * 4, w: Math.round((W / 9) * (0.7 + (i %% 3) * 0.25)), h: Math.round(H * (0.18 + ((i * 37) %% 26) / 100)), hue: i %% 2 === 0 ? '#1b2142' : '#141936' }));
function snap(v){ return Math.floor(v / PX) * PX; }
window.__setTime = function(t, dur) {
  dur = Math.max(1, dur || 10);
  const bands = ['#0b0f26','#11173a','#1a1f4b','#26255c','#392b66','#4f336d'];
  const bh = Math.ceil(H * 0.78 / bands.length);
  bands.forEach((col, i) => { ctx.fillStyle = col; ctx.fillRect(0, i * bh, W, bh + 2); });
  const mx = snap(W * 0.74), my = snap(H * 0.16), mr = PX * 9;
  ctx.fillStyle = '#fff3c4';
  for (let dy = -mr; dy <= mr; dy += PX) for (let dx = -mr; dx <= mr; dx += PX) if (dx*dx + dy*dy <= mr*mr) ctx.fillRect(mx + dx, my + dy, PX, PX);
  stars.forEach(s => { ctx.fillStyle = 'rgba(255,250,220,' + (0.35 + 0.65 * Math.abs(Math.sin(t * 2.2 + s.phase))).toFixed(2) + ')'; ctx.fillRect(snap(s.x), snap(s.y), s.sz, s.sz); });
  ctx.fillStyle = 'rgba(130,145,220,0.22)';
  for (let i = 0; i < 4; i++) { const cx = snap(((t * (18 + i * 7) + i * W * 0.31) %% (W + 240)) - 120), cy = snap(H * (0.14 + i * 0.08)); ctx.fillRect(cx, cy, PX * 16, PX * 3); ctx.fillRect(cx + PX * 3, cy - PX * 2, PX * 10, PX * 2); }
  const baseY = snap(H * 0.86);
  buildings.forEach((b, idx) => {
    const bx = snap(((b.x - t * 14) %% (W + 220) + (W + 220)) %% (W + 220) - 120);
    ctx.fillStyle = b.hue; ctx.fillRect(bx, baseY - b.h, b.w, b.h + H * 0.2);
    for (let wy = baseY - b.h + PX * 3; wy < baseY - PX * 4; wy += PX * 4) for (let wx = bx + PX * 2; wx < bx + b.w - PX * 3; wx += PX * 3) {
      if (((wx + wy + idx * 13 + Math.floor(t * 0.6)) %% 5) !== 0) { ctx.fillStyle = ((wx + idx) %% 3 === 0) ? '#63d2ff' : '#ffd166'; ctx.fillRect(wx, wy, PX * 1.5, PX * 2); }
    }
  });
  ctx.fillStyle = '#090c1c'; ctx.fillRect(0, baseY, W, H - baseY);
  const padX = W * 0.08;
  ctx.fillStyle = 'rgba(13,16,33,0.62)'; ctx.fillRect(padX, H * 0.08, W - padX * 2, 70);
  ctx.strokeStyle = 'rgba(255,255,255,0.22)'; ctx.lineWidth = 2; ctx.strokeRect(padX, H * 0.08, W - padX * 2, 70);
  ctx.fillStyle = '#F5F5F7'; ctx.font = 'bold ' + Math.round(W * 0.042) + 'px "Microsoft YaHei","PingFang SC",sans-serif'; ctx.textAlign = 'center'; ctx.textBaseline = 'middle';
  ctx.fillText(TITLE.slice(0, 18), W / 2, H * 0.08 + 35);
  ctx.fillStyle = '#63d2ff'; ctx.fillRect(padX, H * 0.08 + 67, (W - padX * 2) * Math.min(1, t / dur), 3);
};
if (typeof window.__MANUAL_RENDER__ === 'undefined') { const t0 = performance.now(); (function loop(now){ window.__setTime(((now - t0)/1000) %% 12, 12); requestAnimationFrame(loop); })(t0); }
</script></body></html>`, w, h, titleJSON, linesJSON)
}

func buildMinimalLineHTML(titleJSON, linesJSON string, w, h int) string {
	return fmt.Sprintf(`<!doctype html>
<html><head><meta charset="utf-8"><style>
html,body{margin:0;padding:0;width:100%%;height:100%%;overflow:hidden;background:#F6F5F2;}
canvas{display:block;width:100%%;height:100%%;}
</style></head><body>
<canvas id="c" width="%d" height="%d"></canvas>
<script>
const canvas = document.getElementById('c');
const ctx = canvas.getContext('2d');
const W = canvas.width, H = canvas.height;
const TITLE = %s;
const LINES = %s;
window.__setTime = function(t, dur) {
  dur = Math.max(1, dur || 10);
  ctx.fillStyle = '#F6F5F2'; ctx.fillRect(0, 0, W, H);
  ctx.fillStyle = 'rgba(24,24,27,0.08)';
  const step = Math.round(Math.min(W, H) / 18);
  for (let y = step; y < H; y += step) for (let x = step; x < W; x += step) { ctx.beginPath(); ctx.arc(x, y, 1.5, 0, Math.PI * 2); ctx.fill(); }
  const cy = H * 0.48;
  for (let layer = 0; layer < 5; layer++) {
    ctx.beginPath();
    const amp = (H * 0.06) * (1 - layer * 0.14), freq = 0.008 + layer * 0.0025, speed = 1.6 + layer * 0.35;
    for (let x = 0; x <= W; x += 6) {
      const y = cy + Math.sin(x * freq + t * speed + layer) * amp + Math.cos(x * freq * 0.5 - t) * (amp * 0.45);
      if (x === 0) ctx.moveTo(x, y); else ctx.lineTo(x, y);
    }
    ctx.strokeStyle = layer === 0 ? '#2563EB' : 'rgba(24,24,27,' + (0.28 - layer * 0.045).toFixed(2) + ')';
    ctx.lineWidth = layer === 0 ? 3.5 : 1.8; ctx.stroke();
  }
  const R = Math.min(W, H) * 0.24;
  ctx.save(); ctx.translate(W / 2, cy); ctx.rotate(t * 0.35); ctx.strokeStyle = 'rgba(24,24,27,0.18)'; ctx.lineWidth = 1.5; ctx.setLineDash([8, 8]);
  ctx.beginPath(); ctx.arc(0, 0, R, 0, Math.PI * 2); ctx.stroke(); ctx.setLineDash([]);
  ctx.fillStyle = '#2563EB'; ctx.beginPath(); ctx.arc(R, 0, 7, 0, Math.PI * 2); ctx.fill(); ctx.restore();
  ctx.fillStyle = '#18181B'; ctx.font = '700 ' + Math.round(W * 0.056) + 'px -apple-system,"PingFang SC","Microsoft YaHei",sans-serif'; ctx.textAlign = 'center';
  ctx.fillText(TITLE.slice(0, 16), W / 2, H * 0.17);
  const idx = Math.min(LINES.length - 1, Math.floor((t / dur) * LINES.length));
  ctx.fillStyle = '#5B5B63'; ctx.font = '400 ' + Math.round(W * 0.032) + 'px -apple-system,"PingFang SC","Microsoft YaHei",sans-serif';
  ctx.fillText((LINES[idx] || '').slice(0, 22), W / 2, H * 0.23);
  const barW = W * 0.52;
  ctx.fillStyle = 'rgba(24,24,27,0.08)'; ctx.fillRect((W - barW)/2, H * 0.72, barW, 4);
  ctx.fillStyle = '#2563EB'; ctx.fillRect((W - barW)/2, H * 0.72, barW * Math.min(1, t / dur), 4);
};
if (typeof window.__MANUAL_RENDER__ === 'undefined') { const t0 = performance.now(); (function loop(now){ window.__setTime(((now - t0)/1000) %% 12, 12); requestAnimationFrame(loop); })(t0); }
</script></body></html>`, w, h, titleJSON, linesJSON)
}

func buildKineticTypeHTML(titleJSON, linesJSON string, w, h int) string {
	return fmt.Sprintf(`<!doctype html>
<html><head><meta charset="utf-8"><style>
html,body{margin:0;padding:0;width:100%%;height:100%%;overflow:hidden;background:#0B0C10;}
canvas{display:block;width:100%%;height:100%%;}
</style></head><body>
<canvas id="c" width="%d" height="%d"></canvas>
<script>
const canvas = document.getElementById('c');
const ctx = canvas.getContext('2d');
const W = canvas.width, H = canvas.height;
const TITLE = %s;
const LINES = %s;
window.__setTime = function(t, dur) {
  dur = Math.max(1, dur || 10);
  const g = ctx.createRadialGradient(W*0.5, H*0.42, 20, W*0.5, H*0.45, Math.max(W,H)*0.7);
  g.addColorStop(0, '#1B2235'); g.addColorStop(1, '#0B0C10');
  ctx.fillStyle = g; ctx.fillRect(0, 0, W, H);
  const count = Math.max(1, LINES.length), seg = dur / count, idx = Math.min(count - 1, Math.floor(t / seg));
  const localT = (t - idx * seg) / seg, ease = 1 - Math.pow(1 - Math.min(1, localT * 4.5), 3);
  ctx.fillStyle = 'rgba(255,255,255,0.45)'; ctx.font = '600 ' + Math.round(W * 0.028) + 'px -apple-system,sans-serif'; ctx.textAlign = 'center';
  ctx.fillText(String(idx + 1).padStart(2, '0') + ' / ' + String(count).padStart(2, '0') + '  ·  ' + TITLE.slice(0, 14), W / 2, H * 0.14);
  const text = (LINES[idx] || TITLE).trim(), maxC = W > H ? 18 : 10, rows = [];
  for (let i = 0; i < text.length; i += maxC) rows.push(text.slice(i, i + maxC));
  ctx.save(); ctx.globalAlpha = ease; ctx.fillStyle = '#F4F4F6';
  const fs = Math.round(W * (W > H ? 0.055 : 0.088)), lh = fs * 1.32, startY = H * 0.44 - ((rows.length - 1) * lh) / 2 + (1 - ease) * 34;
  ctx.font = '700 ' + fs + 'px -apple-system,"PingFang SC","Microsoft YaHei",sans-serif';
  rows.slice(0, 4).forEach((r, ri) => ctx.fillText(r, W / 2, startY + ri * lh));
  ctx.restore();
  ctx.fillStyle = '#2563EB';
  ctx.fillRect(W * 0.36, H * 0.67, W * 0.28 * ease, 4);
  const dotGap = 16, totalW = (count - 1) * dotGap;
  for (let i = 0; i < count; i++) {
    ctx.fillStyle = i === idx ? '#4F8BFF' : 'rgba(255,255,255,0.22)';
    ctx.beginPath(); ctx.arc(W/2 - totalW/2 + i*dotGap, H*0.72, i === idx ? 5 : 3, 0, Math.PI*2); ctx.fill();
  }
};
if (typeof window.__MANUAL_RENDER__ === 'undefined') { const t0 = performance.now(); (function loop(now){ window.__setTime(((now - t0)/1000) %% 12, 12); requestAnimationFrame(loop); })(t0); }
</script></body></html>`, w, h, titleJSON, linesJSON)
}

func buildManimBoardHTML(titleJSON, linesJSON string, w, h int) string {
	return fmt.Sprintf(`<!doctype html>
<html><head><meta charset="utf-8"><style>
html,body{margin:0;padding:0;width:100%%;height:100%%;overflow:hidden;background:#0E1525;}
canvas{display:block;width:100%%;height:100%%;}
</style></head><body>
<canvas id="c" width="%d" height="%d"></canvas>
<script>
const canvas = document.getElementById('c');
const ctx = canvas.getContext('2d');
const W = canvas.width, H = canvas.height;
const TITLE = %s;
const LINES = %s;
window.__setTime = function(t, dur) {
  dur = Math.max(1, dur || 10);
  ctx.fillStyle = '#0E1525'; ctx.fillRect(0, 0, W, H);
  // Subtle blueprint grid
  ctx.strokeStyle = 'rgba(88,196,221,0.09)'; ctx.lineWidth = 1;
  const g = Math.round(Math.min(W, H) / 14);
  for (let x = 0; x < W; x += g) { ctx.beginPath(); ctx.moveTo(x,0); ctx.lineTo(x,H); ctx.stroke(); }
  for (let y = 0; y < H; y += g) { ctx.beginPath(); ctx.moveTo(0,y); ctx.lineTo(W,y); ctx.stroke(); }

  const p = Math.min(1, t / dur);
  // Top chalk title underline progressive draw
  ctx.fillStyle = '#F1F5F9'; ctx.textAlign = 'center';
  ctx.font = '700 ' + Math.round(W * 0.052) + 'px -apple-system,"Microsoft YaHei",sans-serif';
  ctx.fillText(TITLE.slice(0, 16), W / 2, H * 0.14);
  ctx.strokeStyle = '#58C4DD'; ctx.lineWidth = 3;
  const lw = W * 0.62 * Math.min(1, t * 1.4);
  ctx.beginPath(); ctx.moveTo(W/2 - lw/2, H*0.18); ctx.lineTo(W/2 + lw/2, H*0.18); ctx.stroke();

  // Animated math axes + curve drawing
  const ox = W * 0.16, oy = H * 0.50, axW = W * 0.68, axH = H * 0.22;
  ctx.strokeStyle = 'rgba(241,245,249,0.55)'; ctx.lineWidth = 2;
  ctx.beginPath(); ctx.moveTo(ox, oy); ctx.lineTo(ox + axW, oy); ctx.stroke();
  ctx.beginPath(); ctx.moveTo(ox, oy + axH*0.5); ctx.lineTo(ox, oy - axH*0.85); ctx.stroke();

  const drawProg = Math.min(1, (t * 0.45) %% 1.25);
  ctx.strokeStyle = '#F4D35E'; ctx.lineWidth = 3.5; ctx.beginPath();
  for (let i = 0; i <= 100 * drawProg; i++) {
    const u = i / 100, x = ox + u * axW;
    const y = oy - Math.pow(u, 1.8) * axH * 0.72 + Math.sin(u * 10 + t * 1.8) * 14;
    if (i === 0) ctx.moveTo(x, y); else ctx.lineTo(x, y);
  }
  ctx.stroke();

  // Highlight nodes below diagram
  const count = Math.max(1, Math.min(3, LINES.length));
  const active = Math.min(count - 1, Math.floor(p * count));
  const bw = (W * 0.78) / count - 10;
  for (let i = 0; i < count; i++) {
    const x = W * 0.11 + i * (bw + 15), y = H * 0.60, isAct = i === active;
    ctx.fillStyle = isAct ? 'rgba(88,196,221,0.18)' : 'rgba(255,255,255,0.04)';
    ctx.strokeStyle = isAct ? '#58C4DD' : 'rgba(255,255,255,0.18)'; ctx.lineWidth = isAct ? 2.5 : 1;
    ctx.beginPath(); ctx.roundRect(x, y, bw, 78, 12); ctx.fill(); ctx.stroke();
    ctx.fillStyle = isAct ? '#F4D35E' : 'rgba(241,245,249,0.55)';
    ctx.font = '700 ' + Math.round(W * 0.028) + 'px monospace';
    ctx.fillText('STEP 0' + (i + 1), x + bw/2, y + 26);
    ctx.fillStyle = isAct ? '#F1F5F9' : 'rgba(241,245,249,0.45)';
    ctx.font = '500 ' + Math.round(W * 0.025) + 'px "Microsoft YaHei",sans-serif';
    ctx.fillText((LINES[i] || '').slice(0, 7), x + bw/2, y + 54);
  }
};
if (typeof window.__MANUAL_RENDER__ === 'undefined') { const t0 = performance.now(); (function loop(now){ window.__setTime(((now - t0)/1000) %% 12, 12); requestAnimationFrame(loop); })(t0); }
</script></body></html>`, w, h, titleJSON, linesJSON)
}

func buildOrbitalFlowHTML(titleJSON, linesJSON string, w, h int) string {
	return fmt.Sprintf(`<!doctype html>
<html><head><meta charset="utf-8"><style>
html,body{margin:0;padding:0;width:100%%;height:100%%;overflow:hidden;background:#070B18;}
canvas{display:block;width:100%%;height:100%%;}
</style></head><body>
<canvas id="c" width="%d" height="%d"></canvas>
<script>
const canvas = document.getElementById('c');
const ctx = canvas.getContext('2d');
const W = canvas.width, H = canvas.height;
const TITLE = %s;
const LINES = %s;
const parts = Array.from({length: 64}, (_, i) => ({ r: 50 + (i * 19) %% Math.round(Math.min(W,H)*0.42), sp: 0.25 + (i %% 7) * 0.12, ph: i * 0.85, col: i %% 3 === 0 ? '#38BDF8' : (i %% 3 === 1 ? '#818CF8' : '#FBBF24'), sz: 2 + (i %% 3) * 1.4 }));
window.__setTime = function(t, dur) {
  dur = Math.max(1, dur || 10);
  const g = ctx.createRadialGradient(W/2, H*0.44, 10, W/2, H*0.44, Math.max(W,H)*0.65);
  g.addColorStop(0, '#131C3A'); g.addColorStop(1, '#070B18');
  ctx.fillStyle = g; ctx.fillRect(0, 0, W, H);
  const cx = W/2, cy = H*0.45;
  ctx.save();
  parts.forEach(p => {
    for (let k = 0; k < 7; k++) {
      const a = p.ph + (t - k*0.045) * p.sp;
      const x = cx + Math.cos(a) * p.r, y = cy + Math.sin(a * 1.15) * p.r * 0.72;
      ctx.globalAlpha = (1 - k / 7) * 0.78;
      ctx.fillStyle = p.col;
      ctx.beginPath(); ctx.arc(x, y, p.sz * (1 - k * 0.1), 0, Math.PI * 2); ctx.fill();
    }
  });
  ctx.restore();
  ctx.fillStyle = '#F4F4F6'; ctx.textAlign = 'center';
  ctx.font = '600 ' + Math.round(W * 0.056) + 'px -apple-system,"PingFang SC","Microsoft YaHei",sans-serif';
  ctx.fillText(TITLE.slice(0, 14), W/2, H*0.18);
  const idx = Math.min(LINES.length - 1, Math.floor((t / dur) * LINES.length));
  ctx.fillStyle = 'rgba(244,244,246,0.75)';
  ctx.font = '400 ' + Math.round(W * 0.034) + 'px -apple-system,"PingFang SC","Microsoft YaHei",sans-serif';
  ctx.fillText((LINES[idx] || '').slice(0, 18), W/2, H*0.46);
};
if (typeof window.__MANUAL_RENDER__ === 'undefined') { const t0 = performance.now(); (function loop(now){ window.__setTime(((now - t0)/1000) %% 12, 12); requestAnimationFrame(loop); })(t0); }
</script></body></html>`, w, h, titleJSON, linesJSON)
}

func buildCyberTerminalHTML(titleJSON, linesJSON string, w, h int) string {
	return fmt.Sprintf(`<!doctype html>
<html><head><meta charset="utf-8"><style>
html,body{margin:0;padding:0;width:100%%;height:100%%;overflow:hidden;background:#0C1017;}
canvas{display:block;width:100%%;height:100%%;}
</style></head><body>
<canvas id="c" width="%d" height="%d"></canvas>
<script>
const canvas = document.getElementById('c');
const ctx = canvas.getContext('2d');
const W = canvas.width, H = canvas.height;
const TITLE = %s;
const LINES = %s;
window.__setTime = function(t, dur) {
  dur = Math.max(1, dur || 10);
  ctx.fillStyle = '#0C1017'; ctx.fillRect(0, 0, W, H);
  // Subtle matrix columns
  ctx.font = '14px monospace'; ctx.fillStyle = 'rgba(34,197,94,0.12)';
  for (let i = 0; i < 18; i++) {
    const x = (i + 0.5) * (W / 18), y = ((t * (45 + (i %% 5) * 18) + i * 90) %% (H + 120)) - 60;
    ctx.fillText('01', x, y); ctx.fillText('10', x, y + 24);
  }
  const px = W*0.07, py = H*0.18, pw = W*0.86, ph = H*0.50;
  ctx.fillStyle = 'rgba(20,24,33,0.95)'; ctx.strokeStyle = 'rgba(255,255,255,0.14)'; ctx.lineWidth = 1.5;
  ctx.beginPath(); ctx.roundRect(px, py, pw, ph, 16); ctx.fill(); ctx.stroke();
  // Window topbar
  ctx.fillStyle = '#EF4444'; ctx.beginPath(); ctx.arc(px+22, py+22, 5, 0, Math.PI*2); ctx.fill();
  ctx.fillStyle = '#F59E0B'; ctx.beginPath(); ctx.arc(px+40, py+22, 5, 0, Math.PI*2); ctx.fill();
  ctx.fillStyle = '#22C55E'; ctx.beginPath(); ctx.arc(px+58, py+22, 5, 0, Math.PI*2); ctx.fill();
  ctx.fillStyle = 'rgba(255,255,255,0.55)'; ctx.font = '500 13px monospace'; ctx.textAlign = 'center';
  ctx.fillText('mochiclip-engine ~ ' + TITLE.slice(0, 14), W/2, py+26);

  ctx.textAlign = 'left'; const fs = Math.round(W * 0.032); ctx.font = '500 ' + fs + 'px monospace,"Microsoft YaHei"';
  const showLines = Math.min(LINES.length, Math.max(1, Math.ceil((t / dur) * LINES.length)));
  let cy = py + 76;
  ctx.fillStyle = '#22C55E'; ctx.fillText('$ run --topic "' + TITLE.slice(0, 12) + '"', px + 24, cy); cy += fs * 1.9;
  for (let i = 0; i < showLines && cy < py + ph - 28; i++) {
    ctx.fillStyle = i === showLines - 1 ? '#F4F4F6' : 'rgba(244,244,246,0.55)';
    ctx.fillText('> ' + (LINES[i] || '').slice(0, 18), px + 24, cy);
    cy += fs * 1.85;
  }
  if (Math.floor(t * 2) %% 2 === 0) { ctx.fillStyle = '#4F8BFF'; ctx.fillRect(px + 24, cy - fs + 6, 10, fs); }
};
if (typeof window.__MANUAL_RENDER__ === 'undefined') { const t0 = performance.now(); (function loop(now){ window.__setTime(((now - t0)/1000) %% 12, 12); requestAnimationFrame(loop); })(t0); }
</script></body></html>`, w, h, titleJSON, linesJSON)
}

func buildRetroVaporHTML(titleJSON, linesJSON string, w, h int) string {
	return fmt.Sprintf(`<!doctype html>
<html><head><meta charset="utf-8"><style>
html,body{margin:0;padding:0;width:100%%;height:100%%;overflow:hidden;background:#160928;}
canvas{display:block;width:100%%;height:100%%;}
</style></head><body>
<canvas id="c" width="%d" height="%d"></canvas>
<script>
const canvas = document.getElementById('c');
const ctx = canvas.getContext('2d');
const W = canvas.width, H = canvas.height;
const TITLE = %s;
const LINES = %s;
window.__setTime = function(t, dur) {
  dur = Math.max(1, dur || 10);
  const sky = ctx.createLinearGradient(0, 0, 0, H*0.58);
  sky.addColorStop(0, '#0F0621'); sky.addColorStop(0.6, '#4C1D95'); sky.addColorStop(1, '#EC4899');
  ctx.fillStyle = sky; ctx.fillRect(0, 0, W, H*0.58);
  // Layered retro sun
  const sr = Math.min(W, H) * 0.20, cx = W/2, cy = H*0.42;
  const sg = ctx.createLinearGradient(0, cy-sr, 0, cy+sr); sg.addColorStop(0, '#FDE047'); sg.addColorStop(1, '#F43F5E');
  ctx.fillStyle = sg; ctx.beginPath(); ctx.arc(cx, cy, sr, 0, Math.PI*2); ctx.fill();
  ctx.fillStyle = '#4C1D95';
  for (let i = 0; i < 6; i++) { const ry = cy + sr*0.1 + i*sr*0.14; ctx.fillRect(cx - sr, ry, sr*2, 4 + i*1.8); }
  // Ground perspective grid
  const hz = H*0.58;
  ctx.fillStyle = '#0D051A'; ctx.fillRect(0, hz, W, H - hz);
  ctx.strokeStyle = 'rgba(236,72,153,0.65)'; ctx.lineWidth = 1.5;
  for (let i = -8; i <= 8; i++) { ctx.beginPath(); ctx.moveTo(cx + i*20, hz); ctx.lineTo(cx + i*W*0.19, H); ctx.stroke(); }
  for (let j = 0; j < 14; j++) {
    const u = ((j / 14) + (t * 0.25)) %% 1;
    const y = hz + Math.pow(u, 2.2) * (H - hz);
    ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(W, y); ctx.stroke();
  }
  ctx.fillStyle = '#FFFFFF'; ctx.textAlign = 'center';
  ctx.font = '800 ' + Math.round(W * 0.060) + 'px -apple-system,"Microsoft YaHei",sans-serif';
  ctx.fillText(TITLE.slice(0, 14), W/2, H*0.16);
};
if (typeof window.__MANUAL_RENDER__ === 'undefined') { const t0 = performance.now(); (function loop(now){ window.__setTime(((now - t0)/1000) %% 12, 12); requestAnimationFrame(loop); })(t0); }
</script></body></html>`, w, h, titleJSON, linesJSON)
}

func buildDataCardsHTML(titleJSON, linesJSON string, w, h int) string {
	return fmt.Sprintf(`<!doctype html>
<html><head><meta charset="utf-8"><style>
html,body{margin:0;padding:0;width:100%%;height:100%%;overflow:hidden;background:#F6F5F2;}
canvas{display:block;width:100%%;height:100%%;}
</style></head><body>
<canvas id="c" width="%d" height="%d"></canvas>
<script>
const canvas = document.getElementById('c');
const ctx = canvas.getContext('2d');
const W = canvas.width, H = canvas.height;
const TITLE = %s;
const LINES = %s;
window.__setTime = function(t, dur) {
  dur = Math.max(1, dur || 10);
  ctx.fillStyle = '#F6F5F2'; ctx.fillRect(0, 0, W, H);
  ctx.fillStyle = '#18181B'; ctx.textAlign = 'left';
  const px = W * 0.08;
  ctx.font = '700 ' + Math.round(W * 0.056) + 'px -apple-system,"PingFang SC","Microsoft YaHei",sans-serif';
  ctx.fillText(TITLE.slice(0, 14), px, H * 0.14);
  ctx.fillStyle = '#5B5B63'; ctx.font = '500 ' + Math.round(W * 0.028) + 'px monospace';
  ctx.fillText('INSIGHT BREAKDOWN · ' + Math.round((t/dur)*100) + '%%', px, H * 0.185);
  const bars = [
    { label: (LINES[0] || '效率提升').slice(0, 10), val: 0.92, col: '#2563EB' },
    { label: (LINES[1] || '时间节省').slice(0, 10), val: 0.78, col: '#18181B' },
    { label: (LINES[2] || '稳定输出').slice(0, 10), val: 0.86, col: '#16A34A' },
  ];
  bars.forEach((b, i) => {
    const cy = H * 0.25 + i * (H * 0.15), cw = W - px * 2, ch = H * 0.125;
    const ease = 1 - Math.pow(1 - Math.min(1, Math.max(0, t * 0.9 - i * 0.25)), 3);
    ctx.fillStyle = '#FFFFFF'; ctx.strokeStyle = '#E6E4DF'; ctx.lineWidth = 1.5;
    ctx.beginPath(); ctx.roundRect(px, cy, cw, ch, 16); ctx.fill(); ctx.stroke();
    ctx.fillStyle = '#18181B'; ctx.font = '600 ' + Math.round(W * 0.032) + 'px "Microsoft YaHei",sans-serif';
    ctx.fillText('0' + (i+1) + '  ' + b.label, px + 24, cy + ch * 0.36);
    ctx.fillStyle = '#EFEDE8'; ctx.beginPath(); ctx.roundRect(px + 24, cy + ch * 0.62, cw - 48, 16, 8); ctx.fill();
    ctx.fillStyle = b.col; ctx.beginPath(); ctx.roundRect(px + 24, cy + ch * 0.62, (cw - 48) * b.val * ease, 16, 8); ctx.fill();
  });
};
if (typeof window.__MANUAL_RENDER__ === 'undefined') { const t0 = performance.now(); (function loop(now){ window.__setTime(((now - t0)/1000) %% 12, 12); requestAnimationFrame(loop); })(t0); }
</script></body></html>`, w, h, titleJSON, linesJSON)
}
