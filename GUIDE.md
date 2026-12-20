# MochiClip 操作说明

本文档面向两类读者：
- **创作者**：5 分钟跑通「配置 → 创作 → 分析 → 热点 → 发布」。
- **AI 助手 / 开发者**：快速掌握页面入口、数据流、核心 RPC 与常见排查口径。

> 安全提示：所有 API Key、Cookie、浏览器 Profile、数据库与成片均只保存在本地 `data/` 目录（`data/db/mochiclip.db`、`data/profiles/`、`data/cookies/`、`data/outputs/`），不会被推送到 Git 仓库。

---

## 一、5 分钟上手流程

1. **检查环境**：启动 `build/bin/MochiClip.exe`，进入 **偏好设置**：
   - 在「渲染与下载」确认 **FFmpeg / FFprobe** 已就绪（如未检测到，可点击自动下载或指定本地路径）。
   - 确认本机已安装 Google Chrome 或 Microsoft Edge（软件会自动按可用候选回退）。
   - 可在「渲染与下载」设置 AI 生图/生视频的 **自动下载目录**（默认为 `data/ai_gallery`）。
2. **配置模型**：在「偏好设置 → AI 模型」添加至少一个 **对话 LLM**（支持拉取 `/v1/models` 并设为默认）；如需出图/出视频，添加对应的 **生图 / 生视频模型**（支持同步、异步轮询、Webhook 回调，并可设置最低/最大秒数及参数拼装 LLM）。
3. **绑定平台账号**：进入 **发布中心 → 添加账号扫码登录**，选择平台与备注名，在弹出的独立 Chrome 窗口完成登录。每个账号独立隔离 Profile 和 Cookie。
4. **开始创作**：进入 **创作台** 或 **AI 生成** 产出视频、图文或图片，成片会自动按独立文件夹归档至 **成片库**。
5. **复盘与追热点**：进入 **数据分析** 同步账号数据、生成 AI 诊断报告，或在 **热榜追踪** 搜索热点后一键填入创作台。

---

## 二、功能速览（左侧 8 大入口）

| 入口 | 核心用途 |
| --- | --- |
| **创作台** | 5 种模式：`按模板生成`（支持多行批量主题）、`语义素材混剪`、`网页动画成片`、`极简音频配图`、`爆款图文工坊`；均可选择 **文案 Skill** 并切换安全区预览（`纯净 / 抖音安全区 / 小红书安全区`） |
| **AI 生成** | 居中对话框，支持生图（多图上传并用 `@图片1` `@图片2` 指定顺序）与视频（参考图/视频/音频或首尾帧模式），可叠加 **文案 Skill** 润色提示词；点击结果可全屏查看 |
| **模板库** | 3 个页签：`成片模板`（新建/编辑/复制/删除）、`动画 Skill`（本地 `skills/web-anim/*.md`）、`文案 Skill`（自定义系统规则，同步接入创作台 5 模式与 AI 生成） |
| **配音工坊** | 使用微软神经语音（免 Key）、OpenAI 兼容 TTS、Windows 本地离线语音或自定义 HTTP TTS 试听并导出 MP3，一键送入创作台融合 |
| **成片库** | 按独立文件夹管理每条成片（含 `video.mp4`、`cover.jpg`、`subtitles.ass`、`voice.*`、`metadata.json`）；支持一键打开所在文件夹、全屏预览与推送发布中心 |
| **数据分析** | 两个页签：`账号分析` 与 `热榜追踪`（详见第三、四节） |
| **发布中心** | 管理 15 大平台账号登录态（独立 Profile）、在线核验凭证、查看任务队列与失败截图 |
| **偏好设置** | 4 个全宽页签：`AI 模型`、`语音与素材`、`渲染与下载`、`发布与外观`（浅色/深色主题） |

---

## 三、数据分析（多账号隔离 + AI 复盘）

1. **支持平台**：目前已适配 **抖音**、**小红书**、**微信视频号**（其他平台仅在发布中心管理登录与发布）。
   - 切换账号时**直接读取本地 SQLite 历史快照**，不会反复启动浏览器。
   - 点击 **「同步当前账号数据」** 才启动该账号独立 Profile 的无头浏览器，通过 CDP 拦截后台真实 JSON 接口，免逆向签名。
2. **数据字段**（以抖音为例）：
   - 资料：头像、昵称、抖音号、简介、粉丝数、关注数、总获赞、作品数。
   - 近期总览：播放、净增粉丝、主页访问、点赞、评论、分享。
   - 作品明细：状态（区分 `私密` / `已发布`）、播放量与占比条、点赞/评论/分享/收藏、完播率、平均播放时长、2 秒跳出率、粉丝占比（悬停 `完播 / 均播` 可见 5 秒完播、均播占比、封面曝光、主页访问）。
3. **双 AI 报告**（按 `account_id` 本地缓存）：
   - **AI 账号诊断报告**：输出健康分（0–100）、阶段定位、优势/短板、7 天执行清单、更新节奏，以及 3 条推荐选题（点「去创作」直接带入创作台）。
   - **AI 近期作品留存复盘**：优先分析含 `完播率 / 2秒跳出率 / 均播 / 5秒完播` 的作品，拆解 2 秒钩子与中段节奏，给出逐条改写钩子和可复用脚本模板。

---

## 四、热榜追踪（抖音热榜 + 抖音热点宝）

进入 **数据分析 → 热榜追踪**：

1. **抖音热榜（实时飙升）**
   - 免登录直连热搜总榜，秒级返回 50 条热词、热度、时间与 `新 / 热 / 爆` 标签。
2. **抖音热点宝（热榜广场）**
   - 对接 `https://douhot.douyin.com/square/hotspot?active_tab=hotspot_all&platform=service_market`。
   - **首次使用**：点击右上角 **「登录热点宝」**，在弹出的可见浏览器里点击「确定」完成一次授权（创作者中心 Cookie 不会自动登录热点宝子站）。登录成功后徽章变为绿色 **`已登录 · 昵称`**，状态持久化保存。
   - **按词检索**：在搜索框输入关键词（如 `情感`、`AI视频`）回车或点「搜索热点宝」，程序会自动清空旧默认请求后触发搜索，并按 **时间** 与 **9 大子榜聚合** 展示：`搜索榜`、`飙升搜索榜`、`话题榜`、`飙升话题榜`、`视频总榜`、`低粉爆款榜`、`高完播率榜`、`高涨粉率榜`、`高点赞率榜`。
   - 点击任意热点的 **「采用去创作」** 会自动跳转创作台并填入主题。

---

## 五、常见问题与 AI 排查口径

| 现象 | 原因 | 处理 |
| --- | --- | --- |
| 抖音私密作品播放量显示 `—` | 抖音后台本身隐藏私密作品播放量（网页显示 `-`，接口 `view_count` 为 `"0"`） | 属正常平台行为，并非抓取错误 |
| 较早作品没有完播率 / 2 秒跳出率 | 抖音对发布时间较久的作品停止保留精细留存数据（后台显示 `--` / 提示发布时间过久） | 属正常平台限制，并非限流 |
| 提示「尚未登录抖音热点宝」 | 热点宝子站需要单独一次授权登录 | 点击「登录热点宝」授权完成后重试，绿色徽章亮起即代表生效 |
| 浏览器启动报错 `side-by-side configuration is incorrect` | 系统中某份 Chrome（如 32 位旧版）损坏 | 应用已内置多候选自动回退到可用 Chrome / Edge；也可在偏好设置手动指定 `chrome.exe` / `msedge.exe` |
| 点「打开文件夹 / 打开成品目录」没反应 | 旧版本带空格路径（如 `My code life`）引号处理有误 | 已改为 Windows 原生 `ShellExecuteW` 与原始 `/select,"<路径>"` 命令行，确认使用最新版 exe |
| 「按模板生成」右侧安全区无法切换 | 旧版本预览写死了模板默认值 | 已修复并支持实时切换且透传到批量生成任务 |
| 4K 240Hz 全屏鼠标发涩 | Windows DWM/MPO + 高刷 AMD 显卡叠加层已知冲突 | 应用已关闭无边框玻璃扩展、去除卡片多层阴影并启用防叠加层参数；如仍发涩，可在 AMD Adrenalin 将 FreeSync 改为「仅全屏」测试 |

---

## 六、给 AI 协作助手的快速索引

- **窗口与 WebView2**：[main.go](main.go)（`DisableFramelessWindowDecorations: true`、`ResizeDebounceMS: 16`、`--disable-direct-composition-video-overlays`）
- **应用 RPC 层**：[app.go](app.go)（所有前端调用均经 `window.go.main.App` 暴露，接口契约见 [frontend/src/api.ts](frontend/src/api.ts) 与 [frontend/src/types.ts](frontend/src/types.ts)）
- **SQLite 持久化**：[internal/store/store.go](internal/store/store.go)（含 `templates`、`copy_skills`、`account_snapshots`、`account_works`、`account_ai_reports`、`hot_trends` 与通用 `settings` KV）
- **平台采集与热点**：[internal/publisher/analytics.go](internal/publisher/analytics.go)、[douyin_analytics.go](internal/publisher/douyin_analytics.go)、[xhs_analytics.go](internal/publisher/xhs_analytics.go)、[tencent_analytics.go](internal/publisher/tencent_analytics.go)、[hot_trends.go](internal/publisher/hot_trends.go)
- **AI 分析提示词**：[internal/llm/analytics.go](internal/llm/analytics.go)（`AnalyzeAccount` / `AnalyzeWorks`）
- **构建与测试命令**：
  ```powershell
  go vet ./...
  go test -count=1 ./...
  cd frontend; npm run build; cd ..
  wails build -skipbindings
  ```
- **数据边界**：小红书与视频号采集模块已完成协议解析与单测，尚待真实账号扫码实测校验线上响应字段。
