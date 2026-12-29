# AGENTS.md

给接手本项目的编码 Agent 的交接说明。本文件位于公开仓库，**禁止写入任何敏感信息**（NAS 地址、账号密码、frps 服务器/Token、测试凭据等）。

## 项目概况

- **Frpc 客户端**：绿联 NAS（UGOS Pro）原生应用，Go 管理服务驱动官方 `frpc` 二进制，Vue 3 + Vite 前端做图形化配置。
- AppID：`com.personal.oshima.frpc`；`product_series: nasync`；当前版本 `0.73.0`（已发布 `v0.73.0.0010`，frpc v0.73.0）。
- 公开仓库：https://github.com/yougood6/ugreen-frpc-public （唯一需要手动推送的 remote；Gitee 仓库由平台自动从 GitHub 同步）
- 第三方应用商店源：根目录 `apps.json`，商店读取 https://raw.githubusercontent.com/yougood6/ugreen-frpc-public/main/apps.json

## 工作目录（重要）

- **只在本目录（`ugreen-frpc-public`）开发、构建、打包。**
- 同级旧目录 `..\ugreen-frpc` 是历史私有仓库，已落后，仅作资料存档（`submission/` 上架材料、logo 源文件、旧截图）。不要在那里改代码；也不要把 `submission/` 等含服务器/Token/账号的材料拷进本仓库。
- 本仓库 `frpc/rootfs_*/bin/` 下的 `frpc`、`frpc-server` 以及 `frpc/build_dir/`、`data/`、`log/` 都被 `.gitignore` 忽略，不进 Git。

## 目录结构

```text
go/                 Go 管理服务（HTTP API、进程管理、日志轮转）
  main.go           路由与业务逻辑
  logwriter.go      日志轮转（2 MB × 最多 2 个备份）
  process_*.go      跨平台进程检测
  build.ps1/.sh     交叉编译 linux/amd64、arm64
frpc-web/           Vue 3 + Vite 前端（单页 App.vue 为主，CodeMirror TOML）
frpc/               UGOS 应用包骨架
  project.yaml      应用清单（AppID、版本、链接、i18n）
  rootfs_*/bin/     app.sh 与编译产物（产物不入 Git）
  rootfs_common/    icon.png 等
scripts/            fetch-frp.ps1/.sh：下载官方 frpc 二进制（默认 v0.73.0）
docs/               README、截图、脱敏后的自测说明
apps.json           第三方商店应用源
pack.ps1/.bat       Windows 一键构建 + 打包入口
```

## 构建与打包

环境：Go 1.26.4（本机装的是 1.27.4，但**必须**由 `go/build.ps1` 通过 `GOTOOLCHAIN=go1.26.4` 固定）、Node 20+、pnpm、`ugcli`（在 PATH 或 `%LOCALAPPDATA%\ugcli\ugcli.exe`）。

> UGOS 会设置 `GODEBUG=tlskyber=0`，Go 1.27 已移除该设置，用 1.27 直接编译会在 NAS 启动失败。不要绕过 `GOTOOLCHAIN`。

```powershell
# 首次或升级 frpc 后：拉取官方二进制（默认 v0.73.0，可用 -Version 指定）
powershell -ExecutionPolicy Bypass -File .\scripts\fetch-frp.ps1

# 一键打包（前端构建 → Go 交叉编译 → ugcli pack）
powershell -ExecutionPolicy Bypass -File .\pack.ps1 -Build 1
# 不带 -Build 时使用 frpc/.build-number 的上一值 +1；可加 -SkipWeb -SkipGo -Arch amd64|arm64
```

产物：`frpc/build_dir/pkgs/upk/{amd64,arm64}_nasync_com.personal.oshima.frpc_<version>.<4位build>.upk`

本地调试：

```powershell
powershell -ExecutionPolicy Bypass -File .\go\build.ps1 -Windows   # 生成 go\frpc-server.exe
.\go\frpc-server.exe                                                # 监听 127.0.0.1:15443
cd frpc-web; pnpm install; pnpm run dev                              # /frpc 代理到 127.0.0.1:15443
```

## 版本发布流程

1. 升级 `frpc/project.yaml` 的 `version`（x.y.z）；同步更新 `CHANGELOG.md`；若升级 frpc，改 `scripts/fetch-frp.*` 默认版本并重新 `fetch-frp`。
2. `pack.ps1 -Build <N>` 生成 upk。
3. 在 GitHub 建 Release，tag 为 `v<version>.<4位build>`（如 `v0.72.1.0001`），上传 amd64 / arm64 两个 upk。
4. 更新 `apps.json`：`version`、`upk_version`、`release_tag`、`updated_at`、`download_urls`、`assets`（url / file_name / size / sha256）、`release_notes`。
5. 推送到 `origin`（GitHub）。Gitee 由平台自动从 GitHub 同步，不再手动推送。商店从 GitHub 读取 `apps.json`，并校验包内 appId 与 `apps.json` 的 `appname` 一致。
6. 由用户在 NAS 上实机验证。

## 架构与行为约束

- 后端默认只监听 `127.0.0.1:15443`，可用环境变量 `FRPC_BIND_ADDR` 覆盖。**不要随意改回 `0.0.0.0`**：接口没有鉴权、不校验 Origin/Host、POST 不校验 Content-Type；若要放开局域网访问，必须先补鉴权与 Origin/Host 校验。
- 数据目录 `<app>/data`：`frpc.json`（简易模式）、`frpc.toml`（TOML 模式）、`frpc.type`（当前激活模式）、`frpc.pid`、`frpc.log`。
- 接口：`/frpc/config/json`、`/frpc/config/toml`、`/frpc/run`、`/frpc/stop`、`/frpc/status`、`/frpc/log`（只返回最近 256 KB）。
- 双 Tab：**简易模式**（仅 TCP/UDP 端口映射）和 **TOML 模式**（CodeMirror，行号 + 语法高亮），两套配置独立保存、互不影响；当前 tab 记在 `localStorage` 的 `frpc.activeTab.v1`。
- 运行中禁止切换 Tab（前端弹窗提示先停止）；运行中可直接编辑当前模式，保存走「保存并重启」（`?restart=1`）；普通保存运行中返回 `409`。
- 运行中刷新页面会自动切到正在运行模式对应的 Tab。
- 首次启动弹出隐私政策与用户协议，同意后才进入应用；不收集任何用户数据。
- frpc 和本服务日志均按 2 MB 轮转、最多保留 2 个备份。

## 已知待办 / 注意点

- 应用内外链已统一改为 GitHub。`project.yaml` 和 `frpc-web/src/App.vue` 的链接会打进 upk：`v0.73.0.0010` 起包内链接已为 GitHub（`v0.72.1.0009` 及更早的包内仍是旧 Gitee 链接）。
- 上架资质（备案、软著、身份证、承诺函等）与绿联官方商店流程暂缓；当前以论坛发布 + 社区第三方商店为主。
- 若实机打开页面空白：先确认 UGOS 应用代理是否经 `127.0.0.1` 访问；必要时回退监听地址并补 Origin/Host 校验，不要裸开 `0.0.0.0`。

## 协作约定

- 中文沟通；改动最小化，保持现有代码风格；不修无关问题。
- **不要主动编译/类型检查；不要主动 commit / push**，除非用户明确要求。
- 提交信息：Conventional Commits，`type(scope): 中文简短描述`（如 `fix(server): 管理接口仅监听回环地址`），不以句号结尾。
- 不要在公开仓库、提交信息、文档、截图里出现真实 NAS 地址、账号密码、frps 服务器与 Token；测试材料只放在本仓库之外。
- 用户提供 NAS 测试环境时按需使用，用完不要落盘到仓库。
