# 喵搜 MiaoSou

> **免登 Telegram 账号 · 零风控 · 零菠菜广告 · Zine 贴纸美学** 的 Android 独立聚合搜索引擎（手机 & 平板全适配）

基于 [PanSou](https://github.com/fish2018/pansou)（MIT）内核二次开发增强，将 Go 并发聚合引擎直接内嵌打包进 Android 原生 Jetpack Compose APK：**打开即搜，无需服务器、无需登录任何 TG 账号**。

---

## 核心特性

- **100% 零账号风控**：纯 HTTP 抓取 Telegram 公开频道网页预览（`t.me/s/`）+ 第三方资源插件，不走 MTProto，不登录个人账号。
- **三合一 SSE 实时流式搜索**：
  - **网盘资源**：并发扫内置大而全公开频道库 + 100+ PanSou 插件，自动识别 13+ 主流网盘（夸克/阿里/百度/115/UC/123/天翼/迅雷/磁力等）并提取提取码。
  - **TG 纯帖**：直接返回软件/APK/教程/外网讨论完整原帖、图文与直链，一键直达 Telegram 原帖。
  - **全网发现**：聚合 Bing / DuckDuckGo / Yandex（`site:t.me/s/`）与 TGStat，发现新公开频道可**一键「+ 收录为我的频道源」**。
- **实时多频道折叠去重**：同一部影视或软件在不同频道反复发布，自动归一化折叠成 1 张贴纸卡片，展开即可挑最快的网盘。
- **单按钮三态成人内容开关**：
  - 默认：**关闭**（仅搜常规内容，严格隔离）
  - 单击：**开启**（常规 + 成人/小众混合搜索）
  - 双击：**仅成人**（纯成人/小众频道检索，自动停用常规插件且不写入搜索历史）
- **净化与黑名单**：内置洗掉菠菜/诈骗/强关广告；长按任意卡片一键拉黑垃圾频道；支持自定义屏蔽词与 `/正则/`。
- **喵映同源 Zine 贴纸美学**：网点纸底纹、硬偏移印刷阴影、物理弹簧按压与触觉反馈；支持跟随系统/暗夜墨黑/暖纸手账 + 4 套喵系配色；平板宽屏自动切换侧边栏 + 双列网格。
- **双端一致同步 & 双模后端**：一键导出/导入全量配置包 JSON（频道源 + 黑名单 + 本地收藏夹），平板与手机随时同步；支持在本地内嵌引擎与远程自建后端间一键切换。

---

## 架构概览

```text
MiaoSou Android App (Kotlin + Jetpack Compose, arm64-v8a)
├── Native UI (Zine Sticker Design System, 144Hz responsive)
├── MiaoSouStore (Local JSON state + Full Backup Sync)
├── EngineProcessManager (Manages embedded libmiaosou_engine.so on 127.0.0.1:18868)
└── Go Enhanced Engine (engine/miaosou/ mounted at /api/v2/*)
    ├── POST /api/v2/stream         (SSE streaming: pan / posts / discover)
    ├── GET  /api/v2/presets        (Curated regular + isolated adult channels)
    ├── POST /api/v2/runtime-config (Hot-reload HTTP/SOCKS5 proxy & t.me mirror)
    └── GET  /api/v2/health         (Engine health & reachability)
```

---

## 本地构建

### 1. 编译内嵌 Go 引擎 (`arm64-v8a`)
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
或直接推送到 GitHub，通过内置的 `.github/workflows/android-build.yml` 自动完成 Go 引擎编译、单元测试与 APK 打包发布。

---

## 致谢与免责声明

- 搜索引擎底座基于 [fish2018/pansou](https://github.com/fish2018/pansou)（MIT License）。
- 本项目仅提供公开网页信息的聚合检索工具，不存储、不分发任何第三方资源内容。请遵守当地法律法规，仅用于合法合规的个人学习与信息检索。
