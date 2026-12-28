# 喵搜 MiaoSou

> **免登 Telegram 账号 · 零风控 · 零菠菜广告 · 双通道全网多语种聚合 · Zine 贴纸美学** 的 Android 独立搜索引擎（手机 & 平板全适配）

基于 [PanSou](https://github.com/fish2018/pansou)（MIT）内核深度二次开发，将静态编译的 Go 并发聚合引擎（`arm64-v8a`）直接内嵌打包进原生 Jetpack Compose APK：**打开即搜，无需服务器、无需登录任何 Telegram 账号**。

---

## 核心特性（v1.5.1）

### 1. 双主通道彻底分离 + 搜前精准分类路由
- **`Telegram` 通道**：并发检索 **362 个严格身份审计的实测活跃公开频道**（覆盖中/英/俄/日软件破解、安卓 Mod APK、PC/Switch/掌机游戏、电子书、无损音频与精简旗舰影视）+ 75 个梯队调度的 PanSou 网盘插件，自动识别 13+ 主流网盘（夸克/阿里/百度/115/UC/123/天翼/迅雷/PikPak/磁力/GitHub 等）并提取提取码。
- **`全网种子/开放站` 通道**：彻底告别反爬验证码网页抓取，原生对接 **9 大免反爬多语种开放引擎**：
  - **`Knaben`**（聚合 1337x / TPB / RuTracker / TorrentGalaxy / LimeTorrents，带做种数、精确体积与分类 ID 路由）
  - **`Nyaa RSS`**（动漫、软件、游戏、漫画、无损音频）
  - **`Sukebei RSS`**（严格 `18+` 隔离，支持 5 大成人细分精准路由）
  - **`FitGirl Repacks`** / **`DODI Repacks`** / **`SteamRIP`**（PC 破解/预装游戏官方源）
  - **`GitHub API`** / **`F-Droid API`**（开源软件、工具与安卓纯净 APK）
  - **`Rutor`**（俄区破解游戏与软件大盘）
- **搜前精准分类路由 + 搜后守门员**：
  - 常规分类：`全部` | `软件·APK` | `游戏` | `视频·动漫` | `电子书·漫` | `音频·无损`（选「软件/电子书/音频」时自动关闭影视网盘插件并剔除 Knaben 游戏大类）。
  - 开启成人后自动解锁 5 大细分：`里番·3D` | `黄油·Gal` | `同人·漫画` | `JAV·FC2` | `Cosplay·写真`。

### 2. 多语种联动搜索 + 双层高质量翻译（拒绝机翻）
- 搜索栏一键勾选 **`+英` / `+日` / `+俄`**，TG 频道按**语种分桶配额**优先调度，全网开放引擎同步按外语词并发检索；结果顶栏提供带计数的 **`全语种 / 中文 / EN / JA / RU`** 一键筛选。
- **主力：AI 语境精翻**：设置页支持填入任意 **OpenAI 兼容接口**（内置硅基流动免费 Qwen2.5 / 智谱免费 GLM-4-Flash / DeepSeek 一键预设，支持自定义中转 + 一键「实测翻译效果」）。搜前生成外网社区地道搜词，搜后批量打包精翻卡片并带内存缓存，强制保留软件名、版本号、破解组名与番号不乱翻。
- **兜底：零配置术语保护免费翻译**：未填 API Key 时自动启用资源圈术语保护词典 + Google GTX / MyMemory 双免费接口自动回退。
- **双语对照卡片**：精翻后的中文主标题下方直接附带柔和原版外文标题，并支持一键切换「译文 / 原文」。

### 3. 历史游标零重复翻页 + 源健康度自愈
- 重复点击搜索或底部「继续深挖」时，自动沿 Telegram `&before=<msgId>` 历史游标向更早消息深挖并唤醒下一梯队频道，严格排除 `seen_ids` / `seen_urls`，翻页 **0 重复**。
- 自动追踪频道健康度并降权死源；支持一键从 GitHub 远程订阅源 `presets/channels.json` 热更新活源库，无需重装 APK。

### 4. 单按钮三态成人隔离 + 防社死视觉与下载联动
- **三态成人按钮**：默认 **关闭**（严格隔离零泄漏）→ 单击 **全量·含成人** → 双击 **仅搜成人**（停用常规插件且不记录搜索历史）。
- **智能彩色贴纸 & 资源健康度**：自动提取高亮 `Switch NSP/XCI`、`PS4/PS5`、`FitGirl/DODI/SteamRIP`、`Mod APK`、`v1.x`、`4K`、`无修正`、`FC2-PPV` / 番号，并直出翡翠绿做种数、文件大小与来源站徽标（支持按「做种最多 / 综合相关 / 最新发布 / 来源最多」排序）。
- **配图预览 & 详情抽屉**：卡片自动加载封面配图，**18+ 卡片默认高斯模糊防社死**（点图片或右上角详情按钮呼出 **Zine 详情抽屉** 查看高清图集、完整双语正文与全部链接）。
- **磁力三键直达 + 远程离线推送**：每条磁力行直出 **「复制 / 唤起本地 App / 云推送」** 三键，支持配置远程 **Aria2 JSON-RPC** 或 **qBittorrent WebUI** 一键离线推送到 NAS / 电脑。
- **双端同步 & 双模后端**：一键导出/导入全量 JSON 配置包（频道源 + 黑名单 + 收藏夹 + 代理/反代），平板与手机无缝同步；支持在本地内嵌引擎与远程后端间自由切换。

---

## 架构概览

```text
MiaoSou Android App (Kotlin + Jetpack Compose, arm64-v8a)
├── Native UI (Zine Sticker Design System, Coil 3, 144Hz responsive)
├── MiaoSouStore (Local JSON state + Full Backup Sync + schema auto-upgrade)
├── EngineProcessManager (Version-checked libmiaosou_engine.so lifecycle on 127.0.0.1:18868)
└── Go Enhanced Engine (engine/miaosou/ mounted at /api/v2/*)
    ├── POST /api/v2/stream         (SSE streaming: telegram / torrents + category & multi-lang)
    ├── POST /api/v2/translate-test (Live test for LLM / glossary-protected fallback)
    ├── POST /api/v2/rpc-push       (Aria2 JSON-RPC & qBittorrent WebUI offline push)
    ├── GET  /api/v2/presets        (362 embedded audited channels + PanSou plugin list)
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
