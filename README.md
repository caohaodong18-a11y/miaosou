# 喵搜 MiaoSou

> **免登 Telegram 账号 · 零风控 · 零菠菜广告 · 三通道全网多语种极速聚合 · Zine 贴纸美学** 的 Android 独立搜索引擎（手机 & 平板全适配）

基于 [PanSou](https://github.com/fish2018/pansou)（MIT）内核深度二次开发，将静态编译的 Go 并发聚合引擎（`arm64-v8a`）直接内嵌打包进原生 Jetpack Compose APK：**打开即搜，无需服务器、无需登录任何 Telegram 账号**。

---

## 核心特性（v2.0.0）

### 1. 三主通道架构 + 统一 11 类精准路由与高级语法
- **`全网联合` 通道（默认）**：一键并发通搜 `Telegram / 网盘插件` + `全网种子 / 垂直开放站`，并通过 **InfoHash（自动将 32 位 Base32 归一为 40 位 Hex）+ 网盘 ShareID** 一级内容指纹跨通道去重折叠。
- **`Telegram` 通道**：并发检索 **368 个精洗实测活跃公开频道**（支持多分类归属标签，覆盖中/英/俄/日软件破解、安卓 Mod APK、PC/Switch/掌机游戏、电子书、无损音频、影视与精细拆分的 5 大成人子类）+ 75 个按分类路由的 PanSou 网盘插件，自动识别 **20+ 国内外网盘与下载协议**（夸克 / 阿里 / 百度 / 115 / UC / 123 / 天翼 / 迅雷 / 移动 / PikPak / Gofile / Pixeldrain / MEGA / MediaFire / Buzzheavier / Qiwi / 1Fichier / Workupload / 磁力 / 电驴 / GitHub 等）并提取提取码/解压密码。
- **`全网种子/开放站` 通道**：彻底告别反爬验证码网页抓取，原生对接 **20+ 实测直通免反爬多语种开放引擎**：
  - **通用与聚合种子**：`Knaben`（聚合 1337x / TPB / RuTracker / TorrentGalaxy）、`SolidTorrents API`、`Nyaa RSS`、`Sukebei RSS`（严格 18+ 5 细分路由）
  - **软件破解与开源**：`Rutor 软件专类 (cat=9)`、`LiteAPKs`、`APKVision`、`GetIntoPC`、`GitHub API`、`F-Droid API`
  - **PC 游戏与中文番剧**：`FitGirl Repacks`、`DODI Repacks`、`SteamRIP`、`Rutor 游戏专类 (cat=8)`、`Mikan 蜜柑计划 RSS`
  - **成人五大细分专属矩阵**（默认完全隔离，仅在开启成人模式后激活）：
    - `黄油·Gal`：`Otomi-Games`（DLsite RJ/RPGM）、`RyuuGames`（Galgame/汉化）、`Fap-Nation`（欧美 3D SLG/Ren'Py）、`DikGames`（PC/安卓双端）、`HGameFree`、`Itch.io 18+`、`Kemono`、`Sukebei 1_3`
    - `JAV·FC2`：`JavDB`、`Jav.Guru`、`Sukebei 2_2`、`SolidTorrents`、`Knaben`
    - `Cosplay·写真`：`Coomer`、`CosplayTele`、`Sukebei 2_1`
    - `同人·漫画`：`NHentai`、`Sukebei 1_4`
    - `里番·3D`：`Rule34Video`、`Kemono`、`Sukebei 1_1`
- **统一内容分类器 + 高级搜索语法**：
  - 基于来源先验 + 扩展名/引擎/番号信号 + 语义打分自动判类，搜前硬路由 + 搜后守门员双重防串台（即使上游漏标 18+，常规模式下亦严格拦截）。
  - 搜索框原生支持 **`-排除词`**（如 `photoshop -教程 -壁纸`）与 **`site:站名`**（如 `site:rutor` / `site:otomi`）精确筛选。

### 2. 10x 极速引擎：连接池 + 单飞缓存 + 0ms 秒推异步微批翻译
- **按代理键池化的全局共享 HTTP/2 Transport**：复用 TCP Keep-Alive 与 TLS 会话，告别冷启动反复握手与连接泄露；单遍 `x/net/html` DOM 遍历解析 TG 频道（~1ms / 20 帖）。
- **源级 TTL + In-flight 单飞防击穿缓存**：切通道、换分类或重复检索 **0ms 命中源缓存**（冷启首卡 < 1s，缓存重放首卡 < 50ms），亦支持顶栏一键「强制刷新」跳过缓存。
- **两阶段零阻塞微批翻译流水线**：
  - 原文卡片 **0ms 秒推上屏**，后台将多源外文卡攒批合并翻译，完成后通过轻量 SSE `event: translate_patch` 原地热更新译文（同时向后兼容旧版客户端）。
  - **主力：AI 语境精翻**（任意 OpenAI 兼容接口，内置硅基流动 / 智谱 / DeepSeek 预设，保护版本号、破解组、引擎名、DLsite RJ 与番号不乱翻）。
  - **兜底：零配置多通道免费翻译**（按 `en/ja/ru` 分桶显式传源语种避开混合中文元数据误判，集成 `clients5` / `Google GTX` / `MyMemory` + 429 自动 60 秒熔断切流）。

### 3. 历史游标零重复深挖 + 全链路源遥测
- 重复点击搜索或底部「继续深挖」时，沿 Telegram `&before=<msgId>` 历史游标向更早消息深挖并唤醒下一梯队频道，严格排除 `seen_ids` / `seen_urls`，翻页 **0 重复**。
- **源状态遥测 & 点站即滤**：结果顶栏实时展示各命中站点及条数，点任意站点胶囊即可瞬间只看该站结果；配合「仅有做种」开关与网盘/语种筛选胶囊高效定位资源。
- 自动追踪频道健康度并降权死源；支持从 `presets/channels.json` 一键远程热更新活源库。

### 4. 单按钮三态成人隔离 + 顺滑 144Hz Compose 交互
- **三态成人按钮**：默认 **关闭**（严格隔离零泄漏）→ 单击 **全量·含成人** → 双击 **仅搜成人**（停用常规插件且不记录搜索历史）。
- **防社死封面 + 全屏高清大图灯箱**：卡片直出高清封面配图，**18+ 卡片默认高斯模糊防社死**，点开即预览并支持全屏高清灯箱；**可滚动 Zine 详情抽屉**展示完整双语正文、高清图集、**一键复制全部链接**与动态来源直达。
- **智能彩色贴纸 & 收藏夹归档**：自动提取 `DLsite RJ`、`RPGM`、`Ren'Py`、`Switch NSP/XCI`、`PS4/PS5`、`FitGirl/DODI/SteamRIP`、`Pre-Activated`、`Mod APK`、`4K`、`无修正`、`FC2-PPV` / 番号；收藏时可自由选择归档文件夹，本地状态采用 **IO 协程防抖异步原子落盘**，主线程零卡顿。
- **磁力三键直达 + 远程离线推送**：每条磁力行直出 **「复制 / 唤起本地 App / 云推送」** 三键，支持一键推送至远程 **Aria2 JSON-RPC** 或 **qBittorrent WebUI**。
- **双端同步 & 双模后端**：一键导出/导入全量 JSON 配置包（频道源 + 黑名单 + 收藏夹 + 代理/反代），支持在本地内嵌引擎与远程后端间自由切换。

---

## 架构概览

```text
MiaoSou Android App (Kotlin + Jetpack Compose, arm64-v8a)
├── Native UI (Zine Sticker Design System, Coil 3, 144Hz throttled SSE rendering)
├── MiaoSouStore (Debounced async atomic JSON persistence + Backup Sync + schema v6 auto-upgrade)
├── EngineProcessManager (Version-checked libmiaosou_engine.so lifecycle on 127.0.0.1:18868)
└── Go Enhanced Engine (engine/miaosou/ v2.0.0-miaosou mounted at /api/v2/*)
    ├── POST /api/v2/stream         (SSE: progress / batch / translate_patch / done + source_stats)
    ├── POST /api/v2/cache/clear    (Flush in-memory source TTL cache)
    ├── POST /api/v2/translate-test (Live test for LLM / glossary-protected fallback)
    ├── POST /api/v2/rpc-push       (Aria2 JSON-RPC & qBittorrent WebUI offline push)
    ├── GET  /api/v2/presets        (368 embedded audited multi-category channels + PanSou plugins)
    ├── GET  /api/v2/health/sources (Runtime source liveness & dead-channel demotion)
    ├── POST /api/v2/runtime-config (Hot-reload HTTP/SOCKS5 proxy & t.me mirror)
    ├── POST /api/v2/shutdown       (Graceful exit on app overwrite upgrade)
    └── GET  /api/v2/health         (Engine version, preset count & reachability)
```

---

## 本地构建与 CI 发布

### 1. 运行 Go 单元测试并编译内嵌引擎 (`arm64-v8a`)
```bash
cd engine
go vet ./miaosou/...
go test -v ./miaosou/...
mkdir -p ../app/src/main/jniLibs/arm64-v8a
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" \
  -o ../app/src/main/jniLibs/arm64-v8a/libmiaosou_engine.so .
```

### 2. 编译 Android APK
```bash
gradle assembleRelease
```
推送 `v*` 标签到 GitHub 会自动触发 `.github/workflows/android-build.yml` 完成单元测试、静态 Go 引擎编译、持久化签名打包并发布 GitHub Release（配置 `MIAOSOU_KEYSTORE_BASE64`、`MIAOSOU_KEYSTORE_PASS`、`MIAOSOU_KEYSTORE_ALIAS` Secrets 即可保持固定签名覆盖安装）。

---

## 致谢与免责声明

- 搜索引擎底座基于 [fish2018/pansou](https://github.com/fish2018/pansou)（MIT License）。
- 本项目仅提供公开网页信息的聚合检索工具，不存储、不分发任何第三方资源内容。请遵守当地法律法规，仅用于合法合规的个人学习与信息检索。
