# 隐私政策 / Privacy Policy

生效日期：2026-11-17
适用应用：Frpc 客户端（`com.personal.oshima.frpc`）

## 中文

### 1. 我们收集什么

Frpc 客户端不创建账号，不收集账号、通讯录、位置、设备标识、浏览历史等个人信息，也不包含统计、广告或第三方追踪 SDK。

应用需要用户主动填写 frps 服务器地址、端口、认证 Token 和代理映射参数，才能建立内网穿透连接。这些信息属于用户的连接配置，由用户自行提供。

### 2. 本地保存的信息

应用会在 NAS 本地应用数据目录保存以下内容：

- frps 服务器地址和端口
- 认证 Token
- 代理名称、类型、本地 IP、本地端口、远程端口及高级 JSON 配置
- frpc 运行日志和服务日志
- 运行状态和进程 PID

默认目录为 `/volume1/@appdata/com.personal.oshima.frpc`。Token 以明文 JSON 保存在本地配置文件中，应用依赖 NAS 的文件权限和登录权限进行保护，不会对 Token 做额外加密。

### 3. 数据传输

- 应用不会把上述配置上传到开发者服务器。
- 用户点击启动后，官方 `frpc` 二进制会使用这些配置连接用户自己指定的 `frps` 服务器。
- 开发者不运营用户的 `frps`，无法读取用户的服务器配置、Token 或穿透流量。
- 应用不包含开发者自建的遥测、统计或广告服务。

### 4. 权限

应用仅申请访问互联网的权限，用于连接用户指定的 frps 服务器。应用不会主动扫描 NAS 文件，也不会读取与代理配置无关的个人文件。

### 5. 第三方组件

- 官方 frp 项目：Apache License 2.0，https://github.com/fatedier/frp
- UGREEN UGOS 前端 SDK：用于应用窗口和运行环境集成

第三方组件的行为以其各自文档和许可证为准。

### 6. 保存期限与删除

- 配置在用户主动删除或卸载应用前持续保存在本地。
- 运行日志按 2 MB 轮转，最多保留 2 个备份。
- 用户可以在应用内修改配置，或删除应用数据目录来清除本地配置和日志。
- 卸载应用时，是否保留应用数据由 UGOS 的卸载策略决定；如需彻底删除，请在卸载后检查 `/volume1/@appdata/com.personal.oshima.frpc`。

### 7. 用户权利

用户可以随时查看、修改或删除本地配置，也可以停止 frpc 以中断连接。对隐私政策有疑问，可通过 `yougood6@qq.com` 联系开发者。

### 8. 未成年人

本应用适合 3 周岁及以上用户使用。应用不面向儿童收集任何个人信息。

### 9. 安全建议

- 使用强 Token，并定期更换。
- 不要将 NAS 管理端口、SSH 等敏感服务直接暴露到公网。
- 保护 NAS 登录账号，避免他人读取本地配置中的 Token。
- 仅连接自己信任的 frps 服务器。

### 10. 政策变更

如本政策发生重大变更，会更新本文件并在应用说明中注明生效日期。

---

## English

### 1. What we collect

Frpc Client does not create user accounts and does not collect account data, contacts, location, device identifiers, browsing history, or other personal information. It contains no analytics, advertising, or third-party tracking SDK.

Users voluntarily enter their frps server address, port, authentication token, and proxy settings to establish a tunnel. These are user-provided connection settings.

### 2. Data stored locally

The app stores the following in the NAS application data directory:

- frps server address and port
- authentication token
- proxy names, types, local IP/port, remote port, and advanced JSON configuration
- frpc and service logs
- runtime status and process ID

The default directory is `/volume1/@appdata/com.personal.oshima.frpc`. The token is stored as plaintext JSON and is protected by NAS file and login permissions; it is not additionally encrypted by the app.

### 3. Data transmission

- The app does not upload these settings to a developer-operated server.
- When the user starts the client, the official `frpc` binary connects to the user's own frps server.
- The developer does not operate the user's frps and cannot read the user's configuration, token, or tunneled traffic.
- The app contains no developer-operated telemetry, analytics, or advertising service.

### 4. Permissions

The app requests internet access only, to connect to the user-specified frps server. It does not scan NAS files or read personal files unrelated to the proxy configuration.

### 5. Third-party components

- frp: Apache License 2.0, https://github.com/fatedier/frp
- UGREEN UGOS frontend SDK: used for app window and runtime integration

Third-party components are governed by their own documentation and licenses.

### 6. Retention and deletion

- Settings remain local until the user deletes them or uninstalls the app.
- Runtime logs rotate at 2 MB with at most 2 backups.
- Users can edit settings in the app or delete the application data directory to remove local settings and logs.
- Whether app data is retained after uninstall depends on UGOS uninstall behavior. To remove all data, check `/volume1/@appdata/com.personal.oshima.frpc` after uninstalling.

### 7. Your rights

You may view, edit, or delete local settings at any time, and stop frpc to terminate the tunnel. For privacy questions, contact `yougood6@qq.com`.

### 8. Children

This app is suitable for users aged 3 and above. It does not collect personal information from children.

### 9. Security recommendations

- Use a strong token and rotate it periodically.
- Do not expose NAS administration, SSH, or other sensitive services directly to the public internet.
- Protect the NAS login account so others cannot read the locally stored token.
- Only connect to frps servers you trust.

### 10. Changes

Material changes to this policy will be reflected in this file with a new effective date.
