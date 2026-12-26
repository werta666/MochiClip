<div align="center">

<img src="docs/assets/hero-banner.jpg" alt="MochiClip — AI Short-Video Studio" width="100%" />

# MochiClip

**轻量级桌面端 AI 短视频全流程创作与多平台自动化分发工作台**

脚本策划 · 多模态生图视频 · 64 套视觉画风 · 语音合成与识别 · 智能剪辑与质检 · 15 平台分发 · 数据诊断

<p>
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26+" />
  <img src="https://img.shields.io/badge/Wails-v2-DF0000?style=flat-square&logo=wails&logoColor=white" alt="Wails v2" />
  <img src="https://img.shields.io/badge/React-19-61DAFB?style=flat-square&logo=react&logoColor=111827" alt="React 19" />
  <img src="https://img.shields.io/badge/TypeScript-5-3178C6?style=flat-square&logo=typescript&logoColor=white" alt="TypeScript" />
  <img src="https://img.shields.io/badge/SQLite-Pure_Go-003B57?style=flat-square&logo=sqlite&logoColor=white" alt="SQLite" />
  <img src="https://img.shields.io/badge/FFmpeg-Single--Pass-007808?style=flat-square&logo=ffmpeg&logoColor=white" alt="FFmpeg" />
  <img src="https://img.shields.io/badge/Platform-Windows_10_%2F_11-0078D4?style=flat-square&logo=windows&logoColor=white" alt="Windows 10/11" />
  <img src="https://img.shields.io/badge/MCP-Supported-6366F1?style=flat-square" alt="MCP Supported" />
</p>

<p>
  <a href="#核心能力">核心能力</a> ·
  <a href="#视觉画风库">视觉画风库</a> ·
  <a href="#系统架构">系统架构</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#目录结构">目录结构</a> ·
  <a href="GUIDE.md">操作说明</a>
</p>

</div>

---

**MochiClip** 是一款基于 **Go + Wails v2 + React** 构建的原生桌面视频创作工作台，将「灵感与爆款拆解 → 分镜与资产生成 → 配音字幕与剪辑合成 → 质检与数据分析 → 多平台隔离发布」收敛在同一轻量应用中。

所有 API 密钥、模型配置、平台登录态、SQLite 数据库与成片资产均**仅保存在本地**，零云端托管、零强制订阅。

<p align="center">
  <img src="docs/assets/workflow-overview.svg" alt="MochiClip 五阶段自动化创作流水线" width="100%" />
</p>

<p align="center">
  <img src="docs/assets/app-showcase.jpg" alt="MochiClip 深色桌面工作台概念预览" width="100%" />
</p>

---

## 核心能力

<table>
  <tr>
    <td width="50%" valign="top">
      <h3>🎬 多模式全自动创作台</h3>
      <ul>
        <li><b>按模板生成</b>：单条或批量主题队列，一键复用画幅、字幕、安全区与剪辑配方</li>
        <li><b>AI 视频分镜模式</b>：主题 → 分镜 → 资产图 → 角色/参考图衔接 → 批量生成与自动拼接</li>
        <li><b>语义素材混剪</b>：按脚本语义检索在线素材或匹配本地素材池，自动对齐配音时长</li>
        <li><b>网页动画转视频</b>：纯代码 HTML/Canvas 动效录制为 MP4，支持大模型按文案实时编排分镜</li>
        <li><b>爆款图文工坊</b>：结合可编辑文案规范润色标题、正文与配图提示词</li>
      </ul>
    </td>
    <td width="50%" valign="top">
      <h3>🤖 居中式 AI 生成与多模型中心</h3>
      <ul>
        <li><b>多对话模型管理</b>：维护多组 OpenAI 兼容接口，支持拉取远程模型列表与切换默认模型</li>
        <li><b>多生图 / 生视频接入</b>：内置 JSON 请求模板拼装引擎，支持同步、异步轮询与本机 Webhook 回调</li>
        <li><b>精准参考顺序</b>：多图上传并通过 <code>@图片1</code>、<code>@图片2</code> 指定引用顺序</li>
        <li><b>首尾帧与时长钳制</b>：视频模式支持参考多模态素材或首尾帧切换，自动校验模型时长边界</li>
        <li><b>自动下载与全屏预览</b>：结果落盘本地自定义目录，支持点击全屏查看与历史回溯</li>
      </ul>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>🔍 爆款拆解、热度预测与观点库</h3>
      <ul>
        <li><b>爆款视频解析</b>：FFmpeg 切镜/响度探测 + 多模态视觉分析（支持关键帧与视频直传）</li>
        <li><b>热度与留存预测</b>：基于注意力衰减曲线评估完播率、前 5 秒跳出率与改进清单</li>
        <li><b>观点库灵感引擎</b>：输入主题批量产出强观点切入角度，一键导入创作台</li>
        <li><b>抖音单条解析与博主批量筛选</b>：支持分享链接解析无水印下载与按点赞阈值筛选抓取</li>
      </ul>
    </td>
    <td width="50%" valign="top">
      <h3>🎙️ 音频、封面、BGM 与自动质检</h3>
      <ul>
        <li><b>多引擎语音合成</b>：支持云端神经语音、OpenAI 兼容接口、本地离线语音与自定义 HTTP 接口</li>
        <li><b>本地语音识别（ASR）</b>：支持音频切分并发转写，一键导出 TXT / SRT 字幕</li>
        <li><b>零生图消耗封面工坊</b>：本地 Canvas 实时排版，内置 8 套横/竖版式与 6 套配色，支持保存自定义模板</li>
        <li><b>BGM 音乐库 & 自动质检</b>：集中管理背景音乐并在创作台联动调用；成片自动核验时长偏差、音轨完整性与文本相似度</li>
      </ul>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>✂️ 剪映工程联动与 Win32 自动导出</h3>
      <ul>
        <li><b>本地草稿管理</b>：自动探测本机草稿箱与设备凭证，安全校验明文草稿并支持文本回写备份</li>
        <li><b>规则引擎与模板批量克隆</b>：保留轨道样式与版式，批量替换文案、配音与 BGM 生成多条草稿</li>
        <li><b>Win10 / Win11 自动导出</b>：原生 Win32 置顶输入 + 系统中文 OCR + 青色主按钮定位，自动过弹窗并轮询 MP4 写入完成，零外部脚本依赖</li>
        <li><b>云端资源库读取</b>：自动解析本地云端音乐、音效与花字样式表</li>
      </ul>
    </td>
    <td width="50%" valign="top">
      <h3>📊 数据分析、热点追踪与 MCP 接入</h3>
      <ul>
        <li><b>多账号数据隔离</b>：支持抖音、小红书与微信视频号历史快照缓存及 AI 账号/留存双诊断报告</li>
        <li><b>热点广场追踪</b>：实时热榜与 9 大子榜聚合检索，一键「采用去创作」</li>
        <li><b>运营诊断建议</b>：自动识别 TOP3 置顶候选、低播排查与高跳出翻拍建议</li>
        <li><b>内置 MCP 服务</b>：支持外部 AI 客户端通过标准协议直接调用创作、检索与管理能力</li>
      </ul>
    </td>
  </tr>
</table>

---

## 视觉画风库

内置 **64 套**结构化视觉规范（Markdown `SKILL.md`），覆盖立体纸艺、极简代码动画、信息图卡片、科普拼贴、电影质感与东方水墨等风格，并支持用户批量导入自定义规范文件。

<table>
  <tr>
    <td align="center" width="25%">
      <img src="frontend/public/style-previews/paper-cut-collage.webp" alt="纸艺拼贴微缩" width="100%" /><br/>
      <sub><b>纸艺拼贴微缩</b></sub>
    </td>
    <td align="center" width="25%">
      <img src="frontend/public/style-previews/data-motion-story.webp" alt="动态数据叙事" width="100%" /><br/>
      <sub><b>动态数据叙事</b></sub>
    </td>
    <td align="center" width="25%">
      <img src="frontend/public/style-previews/bento-infographic-cards.webp" alt="模块化信息卡片" width="100%" /><br/>
      <sub><b>模块化信息卡片</b></sub>
    </td>
    <td align="center" width="25%">
      <img src="frontend/public/style-previews/chinese-ink-scroll.webp" alt="东方水墨长卷" width="100%" /><br/>
      <sub><b>东方水墨长卷</b></sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="25%">
      <img src="frontend/public/style-previews/motion-graphics-pro.webp" alt="动态图形设计" width="100%" /><br/>
      <sub><b>动态图形设计</b></sub>
    </td>
    <td align="center" width="25%">
      <img src="frontend/public/style-previews/scifi-cyberpunk-cinema.webp" alt="赛博科幻电影" width="100%" /><br/>
      <sub><b>赛博科幻电影</b></sub>
    </td>
    <td align="center" width="25%">
      <img src="frontend/public/style-previews/retro-film-diary.webp" alt="复古胶片日记" width="100%" /><br/>
      <sub><b>复古胶片日记</b></sub>
    </td>
    <td align="center" width="25%">
      <img src="frontend/public/style-previews/vfx-hollywood-blockbuster.webp" alt="大片特效质感" width="100%" /><br/>
      <sub><b>大片特效质感</b></sub>
    </td>
  </tr>
</table>

---

## 多平台自动化分发

每个账号绑定**独立本地浏览器 Profile 目录**，Cookie 与登录态完全隔离，发布前支持在线凭证核验、发布随机间隔与每日频控上限。

| 分类 | 平台 | 视频发布 | 图文发布 | 数据采集 |
| :--- | :--- | :---: | :---: | :---: |
| **短视频** | 抖音、小红书 | ✅ | ✅ | ✅ |
| **短视频** | 微信视频号 | ✅ | — | ✅ |
| **短视频** | 快手、B站 | ✅ | 快手支持 | — |
| **图文社区** | 知乎、微博 | ✅ | ✅ | — |
| **资讯平台** | 百家号、大鱼号、支付宝生活号、虎扑 | ✅ | — | — |
| **专栏金融** | 微信公众号、雪球 | — | ✅ | — |
| **海外平台** | TikTok、YouTube | ✅ | — | — |

每条成片按独立文件夹归档，包含 `video.mp4`、`cover.jpg`、`voice.*`、`subtitles.ass` 与 `metadata.json`，成片库支持一键打开所在文件夹、内置预览与推送发布队列。

---

## 系统架构

```mermaid
flowchart LR
    UI["React 19 + TypeScript<br/>14 个功能工作台"] -->|Wails v2 RPC| App["Go 1.26 应用宿主<br/>&amp; 本地媒体静态服务"]
    MCP["外部 AI 客户端<br/>(MCP Protocol)"] -->|stdio / JSON-RPC| App

    App --> DB[("SQLite (Pure Go)<br/>配置 · 任务 · 快照 · 模板")]
    App --> AI["多模型调度中心<br/>LLM / 生图 / 生视频 / 热度预测"]
    App --> Media["音视频与渲染引擎<br/>FFmpeg 单通合成 · Canvas 封面<br/>TTS / ASR · 自动质检"]
    App --> JY["剪映工程联动<br/>规则引擎 · 模板克隆<br/>Win32 + 原生 OCR 自动导出"]
    App --> Pub["浏览器自动化引擎<br/>独立 Profile 隔离 · 15 平台发布<br/>热点追踪 · 留存采集"]
```

### 技术栈

| 层级 | 选型 | 说明 |
| :--- | :--- | :--- |
| **桌面宿主** | Go 1.26 + Wails v2 | 原生轻量窗口、无黑窗后台子进程、内置媒体路由 |
| **前端界面** | React 19 + TypeScript + Vite 6 + Tailwind CSS v4 | 深浅双主题、4K 高刷友好渲染 |
| **本地存储** | Pure Go SQLite | 零 CGO 依赖，覆盖全部配置、历史记录与分析快照 |
| **音视频引擎** | FFmpeg / FFprobe | 单通渲染、字幕烧录、唱片声波频谱、气口裁剪与质检 |
| **自动化引擎** | Chromium / Chrome + Win32 / Windows.Media.Ocr | 网页动画录制、多平台发布、剪映 11.x 自动导出 |

---

## 快速开始

### 环境要求

- **操作系统**：Windows 10 / 11（需已安装 Microsoft Edge WebView2 运行时）
- **开发工具**：Go 1.26+、Node.js 18+、Wails CLI v2
- **媒体工具**：FFmpeg / FFprobe（加入 `PATH` 或放入项目 `bin/` 目录）
- **浏览器**：Google Chrome 或 Microsoft Edge（用于网页动画录制与多平台发布）

### 安装与启动

```bash
# 1. 克隆仓库
git clone https://github.com/werta666/MochiClip.git
cd MochiClip

# 2. 安装前端依赖
cd frontend && npm install && cd ..

# 3. 启动开发模式
wails dev
```

### 生产构建与测试

```bash
# 后端静态检查与单元测试
go vet ./...
go test -count=1 ./...

# 前端类型检查与打包
cd frontend && npm run build && cd ..

# 生成桌面可执行文件（输出位于 build/bin/MochiClip.exe）
wails build
```

> **提示**：首次启动后请在 **设置** 中配置 FFmpeg、对话 LLM 及自动下载目录（若 C 盘空间紧张，建议将输出与缓存目录迁移至 D/E 盘）。详细操作流程与常见问题见 [GUIDE.md](GUIDE.md)。

---

## 目录结构

```text
MochiClip/
├── app.go / app_*.go             # Wails RPC 服务层（创作台、AI 视频、封面/BGM、剪映联动、运营诊断）
├── main.go                       # 原生桌面入口与窗口/WebView2 配置
├── wails.json                    # Wails 构建配置
├── docs/assets/                  # README 头图、工作流 SVG 与概念预览图
├── frontend/
│   ├── public/style-previews/    # 64 套内置画风轻量 WebP 预览图
│   └── src/
│       ├── components/           # 通用UI、多模型面板、规则剪辑面板、热度评分弹窗
│       ├── pages/                # 14 大工作台页面（创作台/AI生成/观点/拆解/ASR/剪映/封面/成片/分析/发布/设置）
│       └── api.ts / types.ts     # 前后端强类型契约
├── internal/
│   ├── analyzer/                 # 视频切镜/响度探测与多模态爆款拆解
│   ├── animskill/                # 64 套内置画风 Markdown 规范加载
│   ├── asr/                      # 语音识别与本地环境检测
│   ├── editor/                   # FFmpeg 单通渲染、声波频谱与自动静音裁剪
│   ├── imagegen/ / videogen/     # 生图 / 生视频接口客户端
│   ├── jianying/                 # 草稿读写、规则引擎、模板克隆、云端库与 Win32+OCR 自动导出
│   ├── llm/                      # 多对话模型客户端、数据分析与 HKRR 留存预测
│   ├── mcpserver/                # 内置 MCP 协议服务端
│   ├── mediaagent/               # JSON 参数模板拼装与同步/轮询/回调执行器
│   ├── pipeline/                 # 全流程出片编排管道
│   ├── postskill/                # 爆款图文润色规范
│   ├── publisher/                # 15 平台浏览器发布、数据分析、热点追踪与下载器
│   ├── qc/                       # 成片时长、音轨与 ASR 文本相似度自动质检
│   ├── scheduler/                # 异步发布队列与频控
│   ├── stock/                    # 在线与本地素材检索缓存
│   ├── store/                    # 纯 Go SQLite 持久化层
│   ├── tts/                      # 多引擎语音合成与 ASS 字幕时间轴生成
│   └── webrender/                # 无头浏览器网页动画录制
└── skills/web-anim/              # 可扩展本地视觉规范目录（Markdown）
```

---

## 隐私与安全

- **全本地持久化**：所有 API Key、自定义请求头、账号 Cookie、浏览器 Profile、数据库与成片均保存在本地 `data/` 目录，不上传任何第三方统计服务器。
- **仓库隔离**：`.gitignore` 已默认排除 `build/bin/`、`data/`、`bin/`、`sidecar/`、`node_modules/`、`dist/`、`*.exe`、`*.db*`、`*.mp4`、`*.mp3`、`*.wav`、`*.m4a` 及 `.env` 文件。
- **合规声明**：请遵守各平台服务条款与内容发布规范，本项目仅用于提升个人与团队创作效率；提交代码前请务必确认未包含个人密钥或账号登录凭据。

<div align="center">
  <br/>
  <sub>Built with Go · Wails · React · FFmpeg — Local-first AI Short-Video Studio</sub>
</div>
