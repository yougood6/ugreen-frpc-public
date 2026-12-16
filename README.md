# Frpc Client for UGOS Pro

Frpc Client 是一个面向绿联 NAS（UGOS Pro）的第三方 frp 图形化客户端。它通过官方 `frpc` 二进制连接用户自建的 `frps` 服务器，把 NAS 上的本地服务映射到公网。

> 本项目是独立的第三方客户端，与 frp 项目官方、绿联官方均无隶属或合作关系。

## 功能

- 图形化填写 frps 地址、端口和认证 Token。
- 首次启动展示隐私政策与用户协议，明确同意后才进入应用。
- 添加、编辑、删除多条代理映射。
- 简易模式支持 TCP/UDP 端口映射；HTTP、HTTPS、STCP、XTCP 等高级协议使用 TOML 编辑器配置。
- 一键启动/停止，运行中可编辑并「保存并重启」。
- 显示运行状态、进程 PID 和运行日志。
- 配置、日志和 PID 保存在 NAS 本地应用数据目录。
- 支持 amd64 / arm64。

## 界面预览

简易模式：左侧是配置说明与连接信息，右侧是代理列表，支持 TCP / UDP。

![简易模式](docs/screenshots/ui-simple-pc.png)

TOML 模式：完整 frpc 配置，带行号与语法高亮，两套配置互不影响。运行中不能切换 Tab，需要先停止。

![TOML 模式](docs/screenshots/ui-toml-pc.png)

移动端（手机浏览器访问 NAS 时）：

<img src="docs/screenshots/ui-simple-mobile.png" width="300" alt="移动端简易模式">
<img src="docs/screenshots/ui-toml-mobile.png" width="300" alt="移动端 TOML 模式">

## 目录结构

```text
go/                 Go 管理服务（HTTP API、进程管理、日志轮转）
frpc-web/           Vue 3 + Vite 前端
frpc/               UGOS 应用包骨架
  project.yaml      应用清单
  rootfs_*/bin/     app.sh 等脚本
  rootfs_common/    图标
docs/               脱敏后的说明和自测材料
scripts/            获取官方 frpc 二进制的脚本
pack.ps1            Windows 一键构建/打包入口
```

## 构建环境

- Go **1.26.4**（`go/build.ps1` 和 `go/build.sh` 会通过 `GOTOOLCHAIN` 固定该版本）
- Node.js 20+、pnpm 9+
- UGOS 开发者工具 `ugcli` 1.1.0.25
- Windows 打包时，`ugcli` 可放在 PATH，或放在 `%LOCALAPPDATA%\ugcli\ugcli.exe`

> UGOS 会设置 `GODEBUG=tlskyber=0`。Go 1.27 已移除该设置，直接用 Go 1.27 编译会在 NAS 上启动失败。请使用项目脚本构建，不要绕过 `GOTOOLCHAIN`。

## 获取官方 frpc

公开仓库不包含官方二进制。首次构建前执行：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\fetch-frp.ps1
```

Linux/macOS：

```sh
sh scripts/fetch-frp.sh
```

脚本默认下载 frp `v0.72.1`，并放到：

- `frpc/rootfs_amd64/bin/frpc`
- `frpc/rootfs_arm64/bin/frpc`
- `go/frpc.exe`（Windows 本地调试）

## 打包

```powershell
powershell -ExecutionPolicy Bypass -File .\pack.ps1 -Build 1
```

生成文件位于 `frpc/build_dir/pkgs/upk/`。

## 本地开发

```powershell
# 1. 编译 Windows 调试版管理服务
powershell -ExecutionPolicy Bypass -File .\go\build.ps1 -Windows

# 2. 启动后端（监听 15443）
.\go\frpc-server.exe

# 3. 启动前端（另开终端）
cd frpc-web
pnpm install
pnpm run dev
```

前端开发服务器默认把 `/frpc` 代理到 `http://127.0.0.1:15443`。

## 数据与隐私

- 应用不创建账号，不收集账号信息，不包含统计、广告或第三方追踪 SDK。
- 服务器地址、端口、Token、代理配置和日志只保存在 NAS 本地应用数据目录。
- Token 以明文 JSON 保存，依赖 NAS 文件权限保护；请保护 NAS 登录权限。
- 启动 frpc 后，配置会发送到用户自己指定的 frps 服务器；开发者不运营该服务器，也无法读取用户配置。
- 详见 [PRIVACY.md](PRIVACY.md)。

## 安全提示

- 不要把 NAS 管理端口、SSH 等敏感服务直接暴露到公网。
- 使用强 Token，并限制 frps 的访问来源。
- 管理接口默认只监听 `127.0.0.1:15443`，不对局域网开放；如需调试可临时用 `FRPC_BIND_ADDR` 覆盖，不建议改成 `0.0.0.0`。

## 链接

- 源码仓库：`https://github.com/yougood6/ugreen-frpc-public`
- 帮助文档：[HELP.md](HELP.md)
- 隐私政策：[PRIVACY.md](PRIVACY.md)
- 用户协议：[USER_AGREEMENT.md](USER_AGREEMENT.md)
- 技术支持：`https://github.com/yougood6/ugreen-frpc-public/issues`
- 联系邮箱：`yougood6@qq.com`

> 发布前请把上述 `ugreen-frpc-public` 地址替换为实际公开仓库地址，并同步修改 `frpc/project.yaml`。

## 许可

本项目代码使用 Apache License 2.0。官方 frp 项目同样使用 Apache License 2.0，详见 [LICENSE](LICENSE) 与上游仓库。
