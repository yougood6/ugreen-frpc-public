# Frpc 客户端帮助文档

## 1. 应用是什么

Frpc 客户端是绿联 NAS 上的第三方 frp 图形化客户端。它调用官方 `frpc` 二进制，把 NAS 本地的 Web、SSH、文件服务等映射到用户自己的 `frps` 服务器，从而通过公网访问。

> 本应用不提供 frps 服务器，也不与 frp 项目官方存在隶属关系。

## 2. 使用前准备

你需要：

1. 一台有公网 IP 或公网域名的服务器，并已安装 `frps`。
2. frps 的地址、监听端口和认证 Token。
3. NAS 上已经运行的本地服务，例如：
   - Web 服务：`127.0.0.1:8080`
   - SSH：`127.0.0.1:22`
   - 文件服务：`127.0.0.1:5000`

示例测试参数（仅用于文档展示，不是实际服务器）：

```text
服务器：frps.example.com
端口：7000
Token：YOUR_TEST_TOKEN
代理：tcp，127.0.0.1:8080 -> 远程端口 39001
访问：frps.example.com:39001
```

## 3. 首次配置

1. 打开 Frpc 客户端。
2. 阅读并同意隐私政策和用户协议。
3. 在「连接配置」填写：
   - 服务器：frps 的 IP 或域名
   - 端口：frps 服务端口
   - Token：与 frps 配置一致
4. 点击「保存配置」。

![简易模式](docs/screenshots/ui-simple-pc.png)

## 4. 添加代理

点击「+ 添加代理」，填写：

| 字段 | 说明 |
|---|---|
| 名称 | 代理标识，例如 `web`、`ssh` |
| 类型 | `tcp`、`udp` |
| 本地 IP | NAS 上服务的地址，通常是 `127.0.0.1` |
| 本地端口 | NAS 上服务的端口 |
| 远程端口 | frps 上对外暴露的端口 |

TCP/UDP 示例：

```text
名称：web
类型：tcp
本地 IP：127.0.0.1
本地端口：8080
远程端口：39001
```

### 高级类型说明

- 简易模式只提供 `tcp`、`udp` 端口映射。
- `http` / `https` 需要 `customDomains` 或 `subdomain` 等字段。
- `stcp` / `xtcp` 需要 `sk`，访问端还需要对应的 visitor 配置。
- 以上高级协议请切换到「TOML 模式」，直接编辑完整配置。

## 5. 启动、停止与修改

- 停止状态下点击「保存配置」，只保存不启动。
- 点击「启动」，应用会保存当前配置并启动 frpc。
- 运行中可以直接修改当前 Tab 的表单或 TOML，然后点击「保存并重启」让新配置生效。
- 运行中不能切换到另一个 Tab，需要先停止服务。
- 运行中点击「停止」会中断当前穿透连接。
- 如果只是修改配置但不想立即生效，可以先停止，再保存。

## 6. 查看状态和日志

- 顶部状态栏显示「运行中 · 简易模式/TOML 模式 · PID」或「已停止」。
- 点击「运行日志」查看 frpc 输出。
- 日志窗口只加载最近 256 KB，运行中每 2 秒刷新。
- 日志文件达到 2 MB 后自动轮转，最多保留 2 个备份。

## 7. 访问服务

对于 TCP/UDP 代理，访问地址为：

```text
frps 公网地址:远程端口
```

例如 `frps.example.com:39001`。

对于 HTTP/HTTPS，按你在 JSON 中配置的域名访问。

## 8. 常见问题

### 8.1 启动后立即停止

优先查看运行日志。常见原因：

- `serverAddr` 或 `serverPort` 写错。
- Token 与 frps 不一致。
- frps 未启动或防火墙未放行。
- 远程端口已被占用。

### 8.2 登录成功，但代理启动失败

- 检查 `remotePort` 是否被其他客户端占用。
- 检查本地 IP/端口是否可访问。
- 检查代理名称是否与已有代理重复。
- 查看 frpc 日志中的 `start proxy error` 详细信息。

### 8.3 公网无法访问

- 确认云服务器安全组和系统防火墙已放行远程端口。
- 确认访问的是 frps 公网地址，不是 NAS 内网地址。
- 确认本地服务监听在 `127.0.0.1` 或 `0.0.0.0` 且端口正确。
- 确认 frps 的 `allowPorts` 配置允许该远程端口。

### 8.4 修改配置后没有生效

- 运行中请点击「保存并重启」。
- 停止状态下请点击「保存配置」，再点击「启动」。
- 修改 JSON 后请让输入框失焦，确认没有 JSON 格式错误。

### 8.5 页面打开但接口请求失败

- 确认管理服务监听 `15443` 端口。
- 确认 UGOS 应用服务处于运行状态。
- 如果通过反向代理访问，确认 `/frpc` 路径已正确转发到 `127.0.0.1:15443`。

### 8.6 NAS 上服务启动失败（开发者）

如果日志出现：

```text
fatal error: removed GODEBUG "tlskyber" set to old value "0"
```

说明使用了 Go 1.27 编译。UGOS 环境包含 `GODEBUG=tlskyber=0`，请使用项目脚本构建，脚本会把 `GOTOOLCHAIN` 固定为 `go1.26.4`。

## 9. 安全建议

- 使用强 Token，不要使用空 Token。
- 不要暴露 NAS 管理端口、SSH 等敏感服务；如必须暴露，限制来源 IP 并启用强认证。
- 不要把 Token 截图或公开到仓库、论坛或聊天记录中。
- 定期检查 frps 日志和已开放的远程端口。
- 仅使用自己信任的 frps 服务器。

## 10. 数据删除

- 在应用内删除代理和配置。
- 停止 frpc 后卸载应用。
- 如需彻底清除，检查 `/volume1/@appdata/com.personal.oshima.frpc` 并删除残留数据。

## 11. 技术支持

- 邮箱：`yougood6@qq.com`
- Issue：`https://github.com/yougood6/ugreen-frpc-public/issues`

---

## English Quick Start

1. Prepare your own frps server and note its address, port, and token.
2. Open Frpc Client, accept the privacy policy and user agreement, then enter the server settings.
3. Add a TCP/UDP proxy with local IP, local port, and remote port.
4. Save the configuration and click Start.
5. Access the service at `frps-address:remote-port`.

For HTTP/HTTPS/STCP/XTCP, edit the JSON configuration to add `customDomains`, `subdomain`, or `sk` as required. For troubleshooting, check the runtime log first.
