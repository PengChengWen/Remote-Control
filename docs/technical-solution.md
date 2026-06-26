# 远程桌面控制工具技术方案

## 1. 项目概述

本项目旨在实现一个类似 ToDesk、向日葵、RustDesk 的远程桌面控制工具。系统通过控制端和被控端 Agent 之间的安全通信，实现设备在线状态查看、实时屏幕画面传输、鼠标键盘远程控制、文件传输、剪贴板同步、会话授权和操作审计等能力。

考虑到一日内需要完成可演示版本，第一版优先实现远程控制核心闭环：被控端上线、控制端看到远程桌面画面、控制端可以进行鼠标和键盘操作。公网穿透、商业级编码、剪贴板、文件传输、多显示器、完整权限体系和中继服务作为后续迭代目标。

该工具仅用于授权环境下的远程控制演示，不设计隐蔽驻留、绕过安全软件、未授权控制、权限提升等能力。所有远程操作均需要身份认证、权限校验和日志记录。

## 2. 建设目标

### 2.1 功能目标

一日演示版核心目标：

- 支持 Windows 被控端 Agent 启动并连接控制端。
- 支持控制端页面显示被控端实时屏幕画面。
- 支持鼠标移动、点击、双击、右键和滚轮。
- 支持键盘基础输入。
- 支持被控端显示当前正在被远程控制。
- 支持控制端断开远程控制会话。

后续完整版本目标：

- 支持被控端 Agent 主动连接控制端服务。
- 支持控制端查看被控主机在线状态。
- 支持采集被控主机基础信息。
- 支持实时远程桌面画面传输。
- 支持鼠标移动、点击、滚轮等远程控制。
- 支持键盘输入和组合键发送。
- 支持多显示器选择和画质调节。
- 支持剪贴板同步。
- 支持文件上传和下载演示。
- 支持远程会话建立、暂停、恢复和断开。
- 支持远程操作日志记录。
- 支持 Token 或证书方式进行身份认证。
- 支持被控端显示授权和连接状态。

### 2.2 安全目标

- 所有被控端必须经过授权后才能接入系统。
- 控制端和 Agent 之间的通信应使用加密传输。
- 远程控制必须经过被控端授权或预先绑定授权。
- 所有操作必须记录审计日志。
- Agent 不提供隐藏运行、反检测、绕过安全策略等能力。
- 管理员可以撤销 Agent 授权或断开连接。

## 3. 总体架构

一日演示版采用控制端页面、控制端服务和被控端 Agent 三部分组成。所有通信先走 WebSocket，控制端服务负责页面访问、Agent 在线状态、屏幕帧转发和输入事件转发。

```text
+------------------+        WebSocket         +------------------+
|                  | <----------------------> |                  |
|   控制端页面      |                          |   控制端服务      |
|  Canvas 渲染      |                          |  帧转发/事件转发  |
|                  |                          |                  |
+------------------+                          +--------+---------+
                                                      ^
                                                      |
                                               WebSocket
                                                      |
                                                      v
                                             +--------+---------+
                                             |                  |
                                             |  Windows Agent   |
                                             | 截屏/输入注入     |
                                             |                  |
                                             +------------------+
```

完整版本采用控制端客户端、控制端服务、信令/中继服务和被控端 Agent 四部分组成。控制端服务负责账号、设备、权限和审计；信令服务负责远程桌面会话协商；中继服务用于 P2P 无法建立时转发音视频和控制数据。

```text
+------------------+        HTTPS/API         +------------------+
|                  | <----------------------> |                  |
|   控制端客户端    |                          |   控制端服务      |
|                  |                          |                  |
+--------+---------+                          +---------+--------+
         |                                              |
         | WebRTC / DataChannel                         | 设备、权限、审计
         |                                              |
+--------v---------+      Signaling / TURN      +-------v--------+
|                  | <------------------------> |                |
|   被控端 Agent   |                            | 信令/中继服务    |
|                  | <------------------------> |                |
+------------------+                            +----------------+
```

### 3.1 Web 管理端

Web 管理端或桌面控制端用于给操作人员提供可视化操作界面，主要包含：

- 登录认证页面。
- 设备列表页面。
- 设备详情页面。
- 远程桌面控制页面。
- 画质、帧率、显示器选择控制。
- 剪贴板同步面板。
- 文件传输页面。
- 操作日志页面。

### 3.2 控制端服务

控制端服务负责系统核心业务逻辑，包括：

- 用户认证和权限管理。
- Agent 注册和认证。
- 会话创建、授权和状态管理。
- 信令连接管理。
- 文件传输管理。
- 日志审计。
- 数据持久化。

### 3.3 被控端 Agent

被控端 Agent 安装或运行在授权测试机器上，负责：

- 主动连接控制端服务。
- 上报主机基础信息。
- 维护心跳。
- 采集屏幕画面并编码传输。
- 接收鼠标、键盘、剪贴板等控制事件。
- 将控制事件注入到本机桌面会话。
- 传输文件和会话状态。
- 展示当前连接和授权状态。

## 4. 技术选型

### 4.0 一日演示版技术路线

一日演示版优先采用实现成本更低、链路更短的方案：

| 模块 | 一日演示版方案 | 说明 |
| --- | --- | --- |
| 控制端服务 | Go + Gin + WebSocket | 同时提供页面、Agent 连接和控制消息转发 |
| 控制端页面 | HTML + JavaScript + Canvas | Canvas 显示远程画面并捕获鼠标键盘事件 |
| 屏幕传输 | Agent 截屏后压缩 JPEG，经 WebSocket 二进制帧发送 | 目标 5-10 FPS，满足演示远程控制效果 |
| 输入控制 | WebSocket JSON 事件 + Agent 调用 SendInput/robotgo | 实现鼠标移动、点击、滚轮和键盘输入 |
| 网络环境 | 本机或局域网 | 不做公网 NAT 穿透和 TURN 中继 |
| 权限安全 | 固定演示 Token + Agent 可见状态 | 保证演示授权可见，不做完整用户权限体系 |

该路线牺牲画质、帧率和弱网能力，换取一天内实现“看得到、点得动、能输入”的核心演示效果。完整版本再切换为 WebRTC、硬件编码和中继穿透方案。

### 4.1 后端服务

| 模块 | 技术方案 | 说明 |
| --- | --- | --- |
| 开发语言 | Golang | 高性能、部署简单、适合网络服务 |
| Web 框架 | Gin 或 Fiber | 提供 REST API 和中间件能力 |
| 信令通信 | WebSocket | 用于远程桌面会话协商、设备心跳和控制消息路由 |
| 实时传输 | WebRTC | 用于低延迟屏幕画面、音频和输入事件传输 |
| 中继服务 | TURN / 自研 Relay | P2P 失败时转发媒体流和控制数据 |
| 数据库 | SQLite / MySQL | 演示版可用 SQLite，正式环境可换 MySQL |
| 日志 | zap / logrus | 记录服务运行日志和审计日志 |
| 配置 | YAML / TOML / ENV | 支持不同环境配置 |

### 4.2 被控端 Agent

| 模块 | 技术方案 | 说明 |
| --- | --- | --- |
| 开发语言 | Golang | 可编译为单文件，便于部署 |
| 信令协议 | WebSocket over TLS | 保持在线状态和会话协商 |
| 远程桌面传输 | WebRTC / DataChannel | 传输屏幕流、鼠标键盘事件和剪贴板数据 |
| 系统信息 | gopsutil | 获取 CPU、内存、磁盘、系统版本等信息 |
| 服务管理 | kardianos/service | 支持注册为 Windows Service 或 Linux systemd 服务 |
| 屏幕采集 | Windows Graphics Capture / DXGI Desktop Duplication | Windows 下低延迟采集桌面画面 |
| 视频编码 | H.264 / VP8 | 降低带宽占用并提升实时性 |
| 输入控制 | Win32 SendInput / 平台 API | 注入鼠标、键盘、滚轮等事件 |
| 剪贴板 | 系统剪贴板 API | 支持授权会话内剪贴板同步 |

### 4.3 前端页面

| 模块 | 技术方案 | 说明 |
| --- | --- | --- |
| 前端框架 | Vue / React | 构建管理界面 |
| UI 组件 | Element Plus / Ant Design | 快速构建后台页面 |
| 远控页面 | WebRTC video + Canvas overlay | 展示远程屏幕并捕获鼠标键盘事件 |
| 通信方式 | REST API + WebSocket + WebRTC | REST 用于管理，WebSocket 用于信令，WebRTC 用于实时控制 |

### 4.4 客户端形态选择

控制端可以有两种形态：

| 形态 | 说明 | 优点 | 缺点 |
| --- | --- | --- | --- |
| Web 控制端 | 浏览器中打开远程桌面页面 | 部署简单，无需安装控制端 | 浏览器对组合键、剪贴板、全局快捷键支持有限 |
| 桌面控制端 | 使用 Wails / Fyne / Electron 封装客户端 | 更接近 ToDesk 体验，可处理更多快捷键 | 需要额外打包客户端 |

完整版本建议先实现 Web 控制端，完成屏幕流、鼠标键盘、文件传输和审计；后续再补桌面控制端提升体验。

## 5. 功能设计

### 5.1 Agent 注册与认证

Agent 首次启动时读取本地配置中的控制端地址和接入 Token，然后主动向控制端发起连接。

注册流程：

1. Agent 启动并读取配置。
2. Agent 通过 HTTPS 请求控制端注册接口。
3. 控制端校验 Token 是否有效。
4. 校验通过后生成 Agent ID。
5. Agent 建立 WebSocket 长连接。
6. 控制端将 Agent 标记为在线。

Agent 上报信息包括：

- Agent ID。
- 主机名。
- 操作系统类型和版本。
- 内网 IP。
- CPU 信息。
- 内存容量。
- 当前登录用户。
- Agent 版本。

### 5.2 心跳与在线状态

Agent 与控制端之间保持 WebSocket 长连接，同时定期发送心跳包。

心跳内容包括：

- Agent ID。
- 当前时间。
- CPU 使用率。
- 内存使用率。
- 当前连接状态。

如果控制端在指定时间内未收到心跳，则将 Agent 状态更新为离线。

### 5.3 远程会话建立

控制端用户选择一台在线 Agent 后发起远程控制请求。控制端服务负责校验用户权限、设备授权状态和会话策略，然后通过信令服务协调控制端与 Agent 建立实时连接。

一日演示版会话流程采用简化方式：

1. 启动控制端服务。
2. 启动 Windows Agent，并携带固定演示 Token 连接服务端。
3. 控制端页面进入 `/remote/:agent_id`。
4. 服务端通知 Agent 开始远程控制。
5. Agent 开始采集屏幕并持续发送 JPEG 帧。
6. 控制端 Canvas 显示远程画面。
7. 控制端捕获鼠标键盘事件并通过 WebSocket 转发给 Agent。
8. Agent 调用系统输入 API 执行远程鼠标键盘操作。

完整版本会话建立流程：

1. 控制端用户在设备详情页点击远程控制。
2. 控制端服务校验用户权限、Agent 状态和设备授权。
3. Agent 端弹出授权确认窗口，或使用已绑定设备的预授权策略。
4. 控制端和 Agent 通过 WebSocket 信令交换 WebRTC Offer、Answer 和 ICE Candidate。
5. 双方优先尝试 P2P 连接。
6. P2P 失败时自动切换 TURN 或自研 Relay 中继。
7. WebRTC 连接建立后开始传输屏幕流和控制事件。
8. 会话结束后释放连接并写入审计日志。

会话状态包括：

- pending：等待授权。
- connecting：正在建立连接。
- connected：远程控制中。
- paused：会话暂停。
- disconnected：会话断开。
- failed：连接失败。

### 5.4 实时屏幕传输

Agent 需要持续采集被控端屏幕画面，经过编码后发送给控制端。控制端将远程屏幕渲染到 video 元素或桌面客户端窗口中。

一日演示版屏幕传输采用 JPEG 帧流：

- Agent 按固定帧率截取主屏幕。
- Agent 将图片缩放到合适尺寸，例如 1280x720。
- Agent 将图片压缩为 JPEG。
- Agent 通过 WebSocket 二进制消息发送给控制端服务。
- 控制端服务转发给浏览器。
- 浏览器将 JPEG 帧绘制到 Canvas。

建议演示参数：

| 参数 | 建议值 |
| --- | --- |
| 分辨率 | 1280x720 |
| 帧率 | 5-10 FPS |
| JPEG 质量 | 50-70 |
| 网络 | 本机或局域网 |

该方式不是商业级远控的最终方案，但足以在一日内演示“实时看到远程桌面并进行控制”的核心效果。

完整版本屏幕传输流程：

1. Agent 获取显示器列表、分辨率、缩放比例和当前活动显示器。
2. Agent 使用系统 API 采集屏幕帧。
3. Agent 将画面编码为 H.264 或 VP8。
4. Agent 通过 WebRTC MediaStream 推送到控制端。
5. 控制端根据窗口大小自适应显示远程画面。
6. 控制端支持切换显示器、画质、帧率和缩放模式。

建议性能目标：

| 指标 | 目标 |
| --- | --- |
| 分辨率 | 1920x1080 起步，支持按网络情况降级 |
| 帧率 | 15-30 FPS |
| 延迟 | 局域网 100ms 内，公网中继 300ms 内作为优化目标 |
| 编码 | 优先硬件编码，无法使用时降级软件编码 |
| 自适应 | 根据带宽和丢包率动态调整码率、帧率和分辨率 |

### 5.5 鼠标键盘控制

控制端在远程桌面画面上捕获鼠标和键盘事件，通过 WebRTC DataChannel 发送给 Agent。Agent 将事件转换为本机系统输入事件。

支持的鼠标事件：

- 鼠标移动。
- 左键、右键、中键点击。
- 双击。
- 拖拽。
- 滚轮。
- 坐标缩放映射。

支持的键盘事件：

- 普通字符输入。
- 功能键。
- 组合键。
- Ctrl、Alt、Shift、Win 等修饰键。
- 常用快捷键发送。

输入处理要点：

- 控制端坐标需要根据远程分辨率、显示缩放和控制端窗口尺寸转换。
- 键盘事件需要区分物理按键和字符输入。
- 对 Ctrl+Alt+Del 等系统级组合键，Windows 上需要单独设计实现方式或在第一版中标记为暂不支持。
- Agent 需要在会话结束时释放可能残留的按键状态。

### 5.6 剪贴板同步

剪贴板同步用于在授权会话内传递文本内容，提升远程控制体验。

建议第一版仅支持文本剪贴板：

- 控制端复制文本后可同步到被控端。
- 被控端复制文本后可同步到控制端。
- 单次同步内容大小需要限制。
- 剪贴板同步需要有开关，并记录审计日志。

### 5.7 文件传输

文件传输用于演示远程上传或下载指定文件，不提供全盘任意访问能力。

建议限制：

- 仅允许访问 Agent 配置中的演示目录。
- 限制单文件大小。
- 限制文件类型。
- 上传文件需要记录来源用户、目标 Agent、文件名和时间。
- 下载文件需要记录下载路径和操作者。

### 5.8 日志审计

系统需要记录两类日志。

服务运行日志：

- 服务启动和停止。
- Agent 上线和离线。
- WebSocket 连接异常。
- 数据库访问异常。

操作审计日志：

- 用户登录。
- Agent 注册。
- 远程控制会话创建。
- 被控端授权确认。
- 远程控制会话开始、暂停和结束。
- 剪贴板同步。
- 关键会话参数变更。
- 文件上传和下载。
- 授权撤销。

审计日志字段建议：

| 字段 | 说明 |
| --- | --- |
| id | 日志 ID |
| user_id | 操作用户 |
| agent_id | 被控端 ID |
| action | 操作类型 |
| session_id | 会话 ID |
| result | 操作结果 |
| ip | 操作来源 IP |
| created_at | 操作时间 |

## 6. 数据库设计

### 6.1 users 用户表

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | INTEGER / BIGINT | 用户 ID |
| username | VARCHAR | 用户名 |
| password_hash | VARCHAR | 密码哈希 |
| role | VARCHAR | 用户角色 |
| created_at | DATETIME | 创建时间 |
| updated_at | DATETIME | 更新时间 |

### 6.2 agents 被控端表

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | VARCHAR | Agent ID |
| hostname | VARCHAR | 主机名 |
| os | VARCHAR | 操作系统 |
| ip | VARCHAR | IP 地址 |
| version | VARCHAR | Agent 版本 |
| status | VARCHAR | online / offline |
| last_seen_at | DATETIME | 最后心跳时间 |
| created_at | DATETIME | 创建时间 |
| updated_at | DATETIME | 更新时间 |

### 6.3 sessions 远程会话表

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | VARCHAR | 会话 ID |
| agent_id | VARCHAR | Agent ID |
| user_id | INTEGER / BIGINT | 操作用户 |
| status | VARCHAR | pending / connecting / connected / paused / disconnected / failed |
| mode | VARCHAR | view_only / control |
| transport | VARCHAR | p2p / relay |
| video_codec | VARCHAR | h264 / vp8 |
| started_at | DATETIME | 开始时间 |
| ended_at | DATETIME | 结束时间 |
| created_at | DATETIME | 创建时间 |

### 6.4 file_transfers 文件传输表

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | VARCHAR | 文件传输 ID |
| session_id | VARCHAR | 会话 ID |
| agent_id | VARCHAR | Agent ID |
| user_id | INTEGER / BIGINT | 操作用户 |
| direction | VARCHAR | upload / download |
| filename | VARCHAR | 文件名 |
| size | BIGINT | 文件大小 |
| status | VARCHAR | pending / running / success / failed |
| created_at | DATETIME | 创建时间 |
| finished_at | DATETIME | 完成时间 |

### 6.5 audit_logs 审计日志表

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | INTEGER / BIGINT | 日志 ID |
| user_id | INTEGER / BIGINT | 操作用户 |
| agent_id | VARCHAR | Agent ID |
| session_id | VARCHAR | 会话 ID |
| action | VARCHAR | 操作类型 |
| detail | TEXT / JSON | 操作详情 |
| result | VARCHAR | 操作结果 |
| ip | VARCHAR | 来源 IP |
| created_at | DATETIME | 创建时间 |

## 7. API 设计

### 7.1 Web 管理端 API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | /api/login | 用户登录 |
| GET | /api/agents | 获取 Agent 列表 |
| GET | /api/agents/:id | 获取 Agent 详情 |
| POST | /api/agents/:id/sessions | 创建远程控制会话 |
| GET | /api/sessions/:id | 获取会话详情 |
| POST | /api/sessions/:id/close | 结束远程控制会话 |
| POST | /api/agents/:id/upload | 上传文件 |
| GET | /api/agents/:id/download | 下载文件 |
| GET | /api/audit-logs | 查询审计日志 |

### 7.2 Agent 接入 API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | /api/agent/register | Agent 注册 |
| GET | /api/agent/ws | Agent WebSocket 连接 |
| POST | /api/agent/session/:id/authorize | Agent 确认或拒绝远控会话 |
| POST | /api/agent/file-result | 上传文件传输结果 |

## 8. 通信协议设计

一日演示版中，WebSocket 同时负责设备心跳、会话控制、屏幕帧转发和鼠标键盘事件转发。屏幕画面使用 JPEG 二进制帧，控制消息使用 JSON。完整版本中再升级为 WebSocket 信令 + WebRTC MediaStream/DataChannel。

### 8.1 心跳消息

```json
{
  "type": "heartbeat",
  "agent_id": "agent-001",
  "payload": {
    "cpu_usage": 12.5,
    "memory_usage": 48.2
  }
}
```

### 8.2 会话请求消息

```json
{
  "type": "session_request",
  "session_id": "sess-20260626-000001",
  "agent_id": "agent-001",
  "payload": {
    "mode": "control",
    "require_agent_confirm": true
  }
}
```

### 8.3 WebRTC 信令消息

```json
{
  "type": "webrtc_signal",
  "session_id": "sess-20260626-000001",
  "payload": {
    "signal_type": "offer",
    "sdp": "..."
  }
}
```

### 8.4 鼠标键盘事件消息

一日演示版鼠标键盘事件通过 WebSocket JSON 消息传输，格式如下：

```json
{
  "type": "input_event",
  "session_id": "sess-20260626-000001",
  "payload": {
    "event": "mouse_move",
    "x": 960,
    "y": 540,
    "screen_width": 1920,
    "screen_height": 1080
  }
}
```

### 8.5 屏幕帧消息

Agent 发送屏幕帧时使用 WebSocket 二进制消息。二进制内容为 JPEG 图片数据，服务端根据当前 Agent 连接关系转发给对应控制端页面。

为了便于浏览器渲染，控制端页面收到二进制帧后转换为 Blob URL，再绘制到 Canvas。

键盘事件示例：

```json
{
  "type": "input_event",
  "session_id": "sess-20260626-000001",
  "payload": {
    "event": "key_down",
    "key": "A",
    "code": "KeyA",
    "modifiers": ["ctrl"]
  }
}
```

## 9. 安全设计

### 9.1 身份认证

- Web 管理端用户使用账号密码登录。
- 密码使用 bcrypt 或 argon2 进行哈希存储。
- Agent 使用 Token 或客户端证书接入。
- Token 支持过期和撤销。

### 9.2 传输安全

- 生产或正式演示环境使用 HTTPS 和 WSS。
- 禁止明文传输认证 Token。
- 请求中增加时间戳和请求 ID，便于追踪。

### 9.3 权限控制

- 普通用户只能查看设备状态。
- 操作员可以发起远程查看或远程控制会话。
- 管理员可以管理 Agent 授权和用户。
- 高风险操作需要二次确认。

### 9.4 Agent 安全限制

- 默认仅允许访问配置中的演示目录。
- 默认不注册隐藏服务。
- 默认显示连接和授权状态。
- 支持本地一键断开连接。
- 支持禁用远程控制、剪贴板同步和文件传输等能力。

## 10. 部署方案

### 10.1 演示环境部署

演示版可以采用单机部署方式：

```text
Windows / Linux Server
├── control-server
├── web
├── data/app.db
└── logs
```

控制端服务启动后监听指定端口，Web 管理端通过浏览器访问。

### 10.2 Agent 部署

Agent 配置文件示例：

```yaml
server_url: "wss://127.0.0.1:8443/api/agent/ws"
register_url: "https://127.0.0.1:8443/api/agent/register"
token: "replace-with-demo-token"
agent_name: "demo-agent-001"
allow_remote_control: true
allow_clipboard: false
allow_file_transfer: false
allowed_dir: "C:\\RemoteControlDemo"
capture_width: 1280
capture_height: 720
max_fps: 10
jpeg_quality: 60
require_confirm: true
```

Windows 下可直接运行：

```powershell
agent.exe --config agent.yaml
```

也可注册为 Windows Service：

```powershell
agent.exe install
agent.exe start
```

## 11. 开发计划

### 一日演示版开发计划

一日演示版只实现远程控制核心能力，不实现公网穿透、WebRTC、文件传输、剪贴板、多用户权限和审计报表。

### 09:00-10:30 基础工程和连接

- 搭建 Go 控制端服务。
- 实现静态控制端页面。
- 实现 Agent WebSocket 连接。
- 实现固定 Token 校验。
- 实现 Agent 在线状态展示。

### 10:30-12:30 屏幕画面传输

- Agent 实现主屏幕截图。
- 截图缩放为 1280x720。
- JPEG 压缩并通过 WebSocket 发送。
- 服务端转发屏幕帧。
- 浏览器 Canvas 渲染远程画面。

### 13:30-15:30 鼠标键盘控制

- 控制端捕获鼠标移动、点击、双击、右键和滚轮。
- 控制端将 Canvas 坐标转换为远程屏幕坐标。
- Agent 接收鼠标事件并调用系统输入 API。
- 控制端捕获键盘事件。
- Agent 接收键盘事件并输入到本机桌面。

### 15:30-17:00 演示体验补齐

- 被控端显示“正在远程控制”状态。
- 实现被控端本地一键断开。
- 控制端增加开始、停止、连接状态显示。
- 增加基础错误提示和自动重连。
- 优化帧率、JPEG 质量和鼠标坐标映射。

### 17:00-18:00 打包和演示准备

- 编译 Windows Agent。
- 准备启动脚本。
- 编写简单演示说明。
- 完成一次端到端演示测试。
- 录制或截图留存演示效果。

### 后续版本迭代计划

- 使用 WebRTC 替代 JPEG over WebSocket。
- 增加硬件编码和码率自适应。
- 增加公网中继和 NAT 穿透。
- 增加用户登录、权限控制和完整审计。
- 增加剪贴板同步、文件传输和多显示器。

## 12. 项目目录建议

```text
Remote-Control
├── cmd
│   ├── server
│   └── agent
├── internal
│   ├── auth
│   ├── config
│   ├── database
│   ├── models
│   ├── server
│   ├── websocket
│   └── agent
├── web
├── configs
├── docs
│   └── technical-solution.md
├── scripts
├── go.mod
└── README.md
```

## 13. 风险与应对

| 风险 | 说明 | 应对措施 |
| --- | --- | --- |
| 未授权访问 | 非授权人员尝试连接或控制设备 | Token、证书、权限控制、审计日志 |
| 远程输入误操作 | 鼠标键盘控制可能影响被控端操作 | 会话授权、本地断开、权限分级、操作审计 |
| 数据泄露 | 远程画面、剪贴板或文件传输可能包含敏感信息 | 授权确认、剪贴板开关、目录限制、日志审计 |
| 网络不稳定 | Agent 和控制端连接中断或画面卡顿 | 心跳检测、自动重连、码率自适应、中继 fallback |
| 跨平台差异 | Windows、Linux API 不一致 | 分平台封装 Agent 能力 |

## 14. 验收标准

一日演示版验收标准：

- 控制端服务可以正常启动。
- 浏览器可以打开远程控制页面。
- Windows Agent 可以连接控制端并显示在线。
- 控制端可以看到被控端实时屏幕画面。
- 屏幕画面在局域网或本机环境下达到 5 FPS 以上。
- 控制端可以远程移动鼠标。
- 控制端可以远程左键、右键、双击和滚轮操作。
- 控制端可以向被控端输入基础键盘内容。
- 被控端可以显示当前正在被远程控制。
- 控制端或被控端可以主动断开远程控制。
- 断开后鼠标键盘控制不再生效。

不纳入一日演示版验收的内容：

- 公网 NAT 穿透。
- TURN 中继。
- WebRTC 低延迟传输。
- 多用户登录和完整权限系统。
- 文件传输。
- 剪贴板同步。
- 多显示器切换。
- 商业级画质、帧率和弱网优化。

## 15. 总结

本方案的一日演示版采用 Golang 实现控制端服务和 Windows Agent，通过 WebSocket 传输 JPEG 屏幕帧和鼠标键盘事件，以最快方式完成远程控制核心闭环。完整版本再升级为 WebSocket 信令、WebRTC 屏幕流、DataChannel 控制事件、硬件编码和中继穿透。

该方案适合作为类似 ToDesk 的远程桌面控制项目，能够体现设备接入、信令协商、屏幕采集编码、输入注入、文件传输、权限控制和审计追踪等核心技术点，同时满足可运行程序、源代码和相关设计文档的提交要求。
