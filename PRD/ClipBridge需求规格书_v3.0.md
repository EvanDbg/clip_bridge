# 📋 项目需求规格书: ClipBridge (Serverless Edition)

**项目名称**: ClipBridge  
**版本号**: v3.0 (Final)  
**最后更新**: 2026-01-31  
**架构类型**: Serverless (Cloudflare Worker + Durable Objects + R2)

---

## 1. 项目概况 (Project Overview)

ClipBridge 是一款专为开发者和极客设计的轻量级、私有化跨平台剪贴板同步系统。

- **核心目标**: 实现 Windows、macOS 和 iOS 设备间安全、实时、支持富媒体（图片/文件）的剪贴板同步。
- **技术路线**: 摒弃传统的自建服务器（VPS/Docker）方案，全面拥抱 Cloudflare Serverless 生态，利用其全球边缘网络实现低延迟、零维护成本和高可用性。
- **隐私策略**: 数据存储在用户私有的 Cloudflare 账号下，且配置自动过期策略，确保隐私安全。

---

## 2. 系统架构 (System Architecture)

系统采用 **控制流与数据流分离 (Separation of Control and Data Plane)** 的混合架构。

### 2.1 架构拓扑图

```mermaid
graph TD
    subgraph Client_Side [客户端设备]
        Win[Windows PC - Go]
        Mac[macOS - Go]
        iOS[iOS 快捷指令]
    end

    subgraph Cloudflare_Ecosystem [云端服务]
        LB[Cloudflare Worker<br/>网关]
        DO[Durable Object<br/>信令控制]
        R2[R2 Bucket<br/>文件存储]
    end

    %% 控制流 (WebSocket / HTTP)
    Win <-->|WebSocket<br/>文本/信号| LB
    Mac <-->|WebSocket<br/>文本/信号| LB
    iOS -->|HTTPS POST/GET<br/>仅文本| LB
    LB <--> DO

    %% 数据流 (HTTPS)
    Win -->|HTTPS PUT<br/>大文件/图片| R2
    Mac -->|HTTPS PUT<br/>大文件/图片| R2
    R2 -->|HTTPS GET<br/>下载| Win
    R2 -->|HTTPS GET<br/>下载| Mac
```

### 2.2 架构说明

- **信令控制面 (Control Plane)**: 使用 Durable Objects 维护 WebSocket 连接池，负责广播文本内容和文件下载通知。
- **数据存储面 (Data Plane)**: 使用 R2 对象存储托管大文件和图片，解决 WebSocket 无法传输大文件的问题。

> [!IMPORTANT]
> **iOS实时性限制**: 由于 iOS 快捷指令无法维持 WebSocket 长连接，iOS 端采用传统的 HTTP 轮询模式。桌面端的剪贴板更新**不会实时推送**到 iOS，需要用户手动运行 "Get" 快捷指令拉取最新内容。

---

## 3. 功能需求 (Functional Requirements)

### 3.1 云端服务端 (Cloudflare Worker)

#### A. 连接管理 (Durable Object)
- 维护所有在线设备的 WebSocket 连接池
- 实现心跳检测（Ping/Pong），防止连接僵死
- 超时阈值: 60秒无响应自动断开连接

#### B. 文本广播
- 收到文本消息 → 更新内存状态 → 持久化存储 (`storage.put`) → 广播给其他所有连接
- 保留最新一条文本内容，供 HTTP GET 接口查询

#### C. 文件处理 (Worker + R2)
- **接口**: `POST /upload`
- **逻辑**: 接收客户端上传的文件流 → 写入 R2 Bucket → 返回文件的下载 URL
- **限制**: V1 版本限制单文件 100MB (Worker 内存限制)
- **优化方向**: 后续版本可升级为预签名 URL 直传 (支持 5GB+)

#### D. 生命周期管理
- 配置 R2 Bucket 规则：对象上传 **24 小时后自动删除**，防止存储空间超标

#### E. 鉴权 (Security)
- 所有请求（WS连接、HTTP上传/下载）必须携带 `Authorization` Header
- Token 验证失败立即返回 `401 Unauthorized`

---

### 3.2 桌面客户端 (Windows & macOS)

**开发语言**: Go (Golang)  
**核心库**: 
- `systray` (托盘UI)
- `gorilla/websocket` (网络通信)
- `golang.design/x/clipboard` (支持文件/图片的剪贴板库)

#### A. 核心逻辑

##### 智能监听
- **文本**: 轮询 (Polling) 或监听系统事件
- **文件/图片**: 
  - 仅当用户执行"复制"操作且文件大小 < 100MB 时触发同步
  - 若 > 100MB，弹窗提示 "文件过大，跳过同步"

##### 防回环 (Loop Prevention) - 改进方案
采用 **内容哈希比对机制** 替代简单的 Sleep 延迟：

1. **维护状态变量**:
   ```go
   var lastWriteHash string  // 最后一次写入剪贴板内容的 SHA-256 哈希
   ```

2. **写入剪贴板时**:
   ```go
   content := downloadedContent
   hash := sha256(content)
   lastWriteHash = hash
   clipboard.Write(content)
   ```

3. **检测剪贴板变化时**:
   ```go
   newContent := clipboard.Read()
   newHash := sha256(newContent)
   if newHash == lastWriteHash {
       return // 忽略自己写入的内容
   }
   // 继续正常同步流程
   ```

4. **发送消息携带 sender_id**:
   - 接收消息时比对 ID，若与本地 device_id 相同则丢弃

##### 断线重连
- 实现 **指数退避算法 (Exponential Backoff)**
- 网络断开后自动尝试重连: 1s → 2s → 4s → 8s → 16s → 最大 60s
- 最大重试次数: 无限制（除非用户手动退出）

##### 错误处理
- **上传失败**: 
  - 最多重试 3 次（间隔 2s）
  - 失败后显示系统通知: "文件上传失败，请稍后重试"
  - 本次同步跳过，不影响后续操作
  
- **下载失败**:
  - 检测到 404 / 410 状态码时，显示通知: "文件已过期（超过24小时）"
  - 不写入剪贴板，避免用户误操作

#### B. 用户界面 (GUI)

##### 托盘图标状态
- 🔴 **红色**: 未连接/断网
- 🟢 **绿色**: 在线 (Ready)
- 🔵 **蓝色闪烁**: 正在下载文件/接收文本
- 🟡 **黄色闪烁**: 正在上传文件

##### 菜单项
- 显示当前 Device ID
- 显示连接状态 (Online/Offline)
- "清空云端缓存" (可选功能)
- "打开配置文件"
- "退出程序"

#### C. 文件同步流程

##### 发送端
1. 检测到图片/文件复制事件
2. 调用 `POST /upload` 上传到 R2
3. 获取返回的下载 URL
4. 通过 WebSocket 发送 `type: file` 消息（包含元数据和URL）

##### 接收端
1. 收到 `type: file` 消息
2. 自动下载文件到临时目录 (`/tmp/ClipBridge/` 或 `%TEMP%\ClipBridge\`)
3. 将文件路径（文件）或图片数据（图片）写入系统剪贴板
4. 用户按 `Ctrl+V` / `Cmd+V` 即可粘贴

#### D. 部署配置

##### Windows
- 编译参数: `-ldflags -H=windowsgui` (隐藏黑窗口)
- 开机自启: 写入注册表 `HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Run`

##### macOS
- `Info.plist` 配置 `LSUIElement=1` (隐藏 Dock 图标)
- 开机自启: 创建 `~/Library/LaunchAgents/com.clipbridge.plist`

##### 配置文件 (config.json)
```json
{
  "server_url": "wss://your-worker.workers.dev",
  "token": "your-secret-token-32-chars",
  "device_id": "windows_pc_main"
}
```

---

### 3.3 移动端 (iOS/iPadOS)

**实现方式**: iOS 快捷指令 (Shortcuts)

#### 发送 (Send)
1. 获取剪贴板内容（仅文本）
2. 调用 `POST /clip` 发送到 Worker

#### 接收 (Get)
1. 调用 `GET /clip` 获取最新文本
2. 写入剪贴板

> [!WARNING]
> **V1 版本限制**: iOS 端暂不支持文件/图片同步，仅支持文本。未来可通过 iOS App（Swift + URLSession）支持富媒体。

---

## 4. 数据协议定义 (API Specification)

### 4.1 WebSocket 消息模型 (JSON)

#### 文本同步消息
```json
{
  "type": "sync",
  "sender_id": "mac_m2_pro",
  "timestamp": 1706248888,
  "content": "Hello World"
}
```

#### 文件同步消息
```json
{
  "type": "file",
  "sender_id": "windows_pc",
  "timestamp": 1706248888,
  "file_meta": {
    "name": "screenshot.png",
    "size": 102400,
    "mime": "image/png",
    "url": "https://your-worker.workers.dev/download/uuid_screenshot.png",
    "expires_at": 1706335288
  }
}
```

#### 心跳消息
```json
{
  "type": "ping",
  "timestamp": 1706248888
}
```

**服务端响应**:
```json
{
  "type": "pong",
  "timestamp": 1706248890
}
```

#### 错误响应
```json
{
  "type": "error",
  "code": "FILE_TOO_LARGE",
  "message": "文件大小超过100MB限制"
}
```

**错误代码枚举**:
- `UNAUTHORIZED`: Token 验证失败
- `FILE_TOO_LARGE`: 文件超过大小限制
- `UPLOAD_FAILED`: R2 上传失败
- `INVALID_MESSAGE`: 消息格式错误

---

### 4.2 HTTP 接口规范

#### POST /upload
**描述**: 上传文件到 R2  
**Headers**:
```
Authorization: Bearer <your-token>
Content-Type: multipart/form-data
```

**请求体**:
```
file: <binary data>
```

**成功响应** (200 OK):
```json
{
  "url": "https://your-worker.workers.dev/download/abc123_file.png",
  "expires_at": 1706335288,
  "size": 102400
}
```

**错误响应**:
- `401 Unauthorized`: Token 无效
- `413 Payload Too Large`: 文件超过 100MB
- `500 Internal Server Error`: R2 写入失败

---

#### POST /clip
**描述**: 上传文本内容（iOS 使用）  
**Headers**:
```
Authorization: Bearer <your-token>
Content-Type: application/json
```

**请求体**:
```json
{
  "content": "要同步的文本",
  "device_id": "iphone_14"
}
```

**成功响应** (200 OK):
```json
{
  "status": "ok",
  "timestamp": 1706248888
}
```

---

#### GET /clip
**描述**: 获取最新文本内容（iOS 使用）  
**Headers**:
```
Authorization: Bearer <your-token>
```

**成功响应** (200 OK):
```json
{
  "content": "最新的剪贴板文本",
  "timestamp": 1706248888,
  "sender_id": "mac_m2_pro"
}
```

**无内容响应** (204 No Content):
- 当前无剪贴板内容

---

#### GET /download/:filename
**描述**: 下载文件（从 R2 代理）  
**Headers**:
```
Authorization: Bearer <your-token>
```

**成功响应** (200 OK):
- 返回文件二进制流
- `Content-Type`: 根据文件类型自动设置
- `Content-Disposition`: `attachment; filename="<原始文件名>"`

**错误响应**:
- `404 Not Found`: 文件不存在或已过期
- `410 Gone`: 文件已被自动删除（超过24小时）

---

## 5. 安全与隐私 (Security & Privacy)

### 5.1 Token 管理机制

#### Token 生成
```bash
# 推荐使用 32 位随机十六进制字符串
openssl rand -hex 16
# 输出示例: a3f8b9c2d5e6f7a8b9c0d1e2f3a4b5c6
```

#### Token 配置流程
1. **服务端**: 在 Cloudflare Worker Dashboard 设置环境变量 `AUTH_TOKEN`
2. **客户端**: 将 Token 保存在本地 `config.json` 文件中
3. **传输方式**: 通过 `Authorization: Bearer <token>` Header 传递

#### Token 轮换策略
- **建议周期**: 每 90 天更新一次
- **更新步骤**:
  1. 在 Worker 中更新 `AUTH_TOKEN` 环境变量
  2. 部署新版本 Worker
  3. 更新所有设备的 `config.json`
  4. 重启客户端应用

#### 泄露应对
- 立即在 Cloudflare Dashboard 更新 Token
- 旧 Token 会在 Worker 重新部署后失效
- 通知所有设备用户更新配置

---

### 5.2 数据隐私保护

- **存储位置**: 所有数据存储在用户私有的 Cloudflare 账号下
- **自动过期**: R2 对象 24 小时后自动删除
- **传输加密**: 所有连接强制使用 TLS 1.3
- **访问控制**: 仅持有正确 Token 的设备可访问

---

## 6. 成本评估 (Cost Estimation)

### 6.1 Cloudflare 免费额度

| 服务 | 免费额度 | 说明 |
|------|---------|------|
| **Worker 请求** | 100,000 次/天 | 包含 HTTP 和 WebSocket 连接 |
| **Durable Objects** | 1,000,000 请求/月 | WebSocket 消息处理 |
| **R2 存储** | 10 GB | 文件存储空间 |
| **R2 Class A 操作** | 1,000,000 次/月 | PUT/POST/DELETE 操作 |
| **R2 Class B 操作** | 10,000,000 次/月 | GET/HEAD 操作 |
| **数据传出** | 10 GB/月 | 文件下载流量（超出后免费）|

### 6.2 实际使用估算

**假设场景**: 5 台设备，每小时同步 10 次（文本 + 偶尔文件）

| 项目 | 每日用量 | 每月用量 | 占用额度 |
|------|---------|---------|---------|
| WebSocket 消息 | ~1,200 次 | ~36,000 次 | **3.6%** |
| 文件上传 | ~50 次 | ~1,500 次 | **0.15%** |
| 文件下载 | ~50 次 | ~1,500 次 | **0.015%** |
| 存储空间（按100MB/文件计算）| ~5GB峰值 | ~5GB | **50%** |

**结论**: **完全在免费额度内，月成本 $0**

> [!TIP]
> 如果文件同步频繁，建议将 R2 生命周期缩短为 **12 小时**，进一步降低存储占用。

---

## 7. 实施路线图 (Roadmap)

### Phase 1: 云端基建 (Day 1)

**任务**:
- 注册 Cloudflare 账号，开通 R2 和 Durable Objects
- 部署 Worker 代码，绑定 R2 Bucket 和 Durable Objects
- 设置 R2 生命周期规则（24h 删除）

**验收标准**:
- [ ] Worker 成功部署并可通过 `curl` 访问
- [ ] R2 Bucket 创建成功并配置 24h 生命周期
- [ ] Durable Objects 绑定成功
- [ ] 环境变量 `AUTH_TOKEN` 正确配置

**测试命令**:
```bash
# 测试 Worker 响应
curl -H "Authorization: Bearer <token>" \
     https://your-worker.workers.dev/clip

# 预期: 返回 204 (无内容) 或 200 (有内容)
```

---

### Phase 2: 客户端 MVP (Day 2-3)

**任务**:
- Go 客户端跑通 WebSocket 文本同步
- 实现 Windows/macOS 交叉编译
- 实现托盘图标和基础菜单

**验收标准**:
- [ ] Windows 和 macOS 客户端能成功连接 WebSocket
- [ ] 文本复制在两端实时同步（延迟 < 2s）
- [ ] 断线后能在 30 秒内自动重连
- [ ] 托盘图标正确显示连接状态（红/绿/蓝）
- [ ] 防回环机制生效（复制内容不会无限循环）

**测试场景**:
1. 在 Windows 复制文本 → macOS 自动接收并写入剪贴板
2. 断开网络 → 图标变红 → 恢复网络 → 自动重连并变绿
3. 同时在两端快速复制 → 不会触发循环同步

---

### Phase 3: 文件功能集成 (Day 4-5)

**任务**:
- 实现 `POST /upload` 接口
- 集成 `golang.design/x/clipboard` 库处理图片/文件
- 实现文件下载和剪贴板写入

**验收标准**:
- [ ] 复制图片后自动上传到 R2
- [ ] 其他设备收到文件通知后自动下载到本地
- [ ] 图片可直接粘贴到应用（如微信、QQ）
- [ ] 文件可粘贴到文件管理器
- [ ] 超过 100MB 的文件显示提示并跳过
- [ ] 上传失败时显示系统通知

**测试场景**:
1. 截图后立即在另一台设备粘贴 → 成功粘贴图片
2. 复制一个 50MB 的 PDF → 另一台设备成功下载并粘贴
3. 尝试复制 150MB 文件 → 显示 "文件过大" 提示

---

### Phase 4: 体验优化 (Day 6)

**任务**:
- 完善托盘图标动画（上传/下载闪烁）
- 编写 iOS 快捷指令（Send/Get）
- 编写用户文档和配置模板

**验收标准**:
- [ ] 上传文件时图标变黄色闪烁
- [ ] 下载文件时图标变蓝色闪烁
- [ ] iOS 快捷指令能成功发送和获取文本
- [ ] `README.md` 包含完整的部署教程
- [ ] 提供 `config.json.example` 模板

**交付物**:
- Windows/macOS 可执行文件（.exe / .app）
- iOS 快捷指令分享链接
- 部署文档（包含 Cloudflare 配置步骤）

---

## 8. 用户指南 (User Guide)

### 8.1 首次部署

#### 步骤 1: 部署 Cloudflare Worker

1. 登录 [Cloudflare Dashboard](https://dash.cloudflare.com/)
2. 进入 **Workers & Pages** → **Create Application** → **Create Worker**
3. 复制项目中的 `worker.js` 代码并粘贴
4. 点击 **Save and Deploy**

#### 步骤 2: 配置 R2 Bucket

1. 进入 **R2** → **Create Bucket**
2. 命名为 `clipbridge-files`
3. 在 Worker 设置中绑定 R2: **Settings** → **Variables** → **R2 Bucket Bindings**
   - Variable name: `R2_BUCKET`
   - R2 bucket: `clipbridge-files`

#### 步骤 3: 配置生命周期规则

1. 进入 `clipbridge-files` Bucket
2. **Settings** → **Lifecycle Rules** → **Add Rule**
3. 配置:
   - Rule name: `auto-delete-24h`
   - Delete objects after: `1` day

#### 步骤 4: 设置 Token

1. Worker **Settings** → **Variables and Secrets**
2. 添加环境变量:
   - Name: `AUTH_TOKEN`
   - Value: 运行 `openssl rand -hex 16` 生成的值
3. 点击 **Encrypt** 和 **Save**

---

### 8.2 客户端配置

#### Windows / macOS

1. 下载对应平台的可执行文件
2. 在同目录创建 `config.json`:

```json
{
  "server_url": "wss://your-worker.your-subdomain.workers.dev",
  "token": "a3f8b9c2d5e6f7a8b9c0d1e2f3a4b5c6",
  "device_id": "windows_office_pc"
}
```

3. 双击运行程序
4. 查看托盘图标是否变绿（表示连接成功）

#### iOS

1. 导入快捷指令: [ClipBridge Send](链接) 和 [ClipBridge Get](链接)
2. 编辑快捷指令，修改以下变量:
   - `ServerURL`: `https://your-worker.your-subdomain.workers.dev`
   - `Token`: 你的 AUTH_TOKEN

3. 添加到主屏幕方便快速调用

---

### 8.3 日常使用

#### 桌面端
- **发送**: 直接复制文本/图片/文件（< 100MB），自动同步
- **接收**: 自动接收并写入剪贴板，无需手动操作
- **状态查看**: 托盘图标颜色指示连接状态

#### iOS 端
- **发送**: 复制内容后，运行 "ClipBridge Send" 快捷指令
- **接收**: 运行 "ClipBridge Get" 快捷指令，自动写入剪贴板

---

## 9. 常见问题 (Troubleshooting)

### 问题 1: 托盘图标一直显示红色（未连接）

**可能原因**:
- Token 配置错误
- Worker 未正确部署
- 网络无法访问 Cloudflare（需要代理）

**解决方案**:
1. 检查 `config.json` 中的 `token` 是否与 Worker 环境变量一致
2. 在浏览器访问 Worker URL，确认是否返回 401（说明 Worker 正常）
3. 如果在中国大陆，尝试配置系统代理

---

### 问题 2: 文件上传失败

**可能原因**:
- 文件超过 100MB
- R2 Bucket 未正确绑定
- 网络超时

**解决方案**:
1. 确认文件大小 < 100MB
2. 在 Worker 设置中检查 R2 绑定是否存在
3. 增加重试次数或更换网络环境

---

### 问题 3: iOS 快捷指令报错 "Unauthorized"

**可能原因**:
- Token 填写错误
- Token 格式有误（包含多余空格）

**解决方案**:
1. 重新复制 Token（避免首尾空格）
2. 确认快捷指令中的 `Authorization` Header 格式为: `Bearer <token>`

---

### 问题 4: 剪贴板内容循环同步

**可能原因**:
- 防回环机制失效
- 多个客户端使用相同的 `device_id`

**解决方案**:
1. 确保每台设备的 `device_id` 唯一
2. 更新客户端到最新版本（使用哈希比对机制）

---

### 问题 5: 下载文件时提示 "文件已过期"

**可能原因**:
- 文件上传超过 24 小时被自动删除

**解决方案**:
- 这是正常的隐私保护机制
- 如需长期保存，请使用其他云存储服务（如网盘）

---

## 10. 限制与约束 (Constraints)

| 限制项 | 当前值 | 说明 |
|--------|--------|------|
| 单文件大小 | 100 MB | Worker 内存限制，V2 可升级为预签名直传（5GB+）|
| 文件保存时长 | 24 小时 | R2 自动删除策略，可调整为 12/48 小时 |
| 网络要求 | 需访问 Cloudflare | 部分地区可能需要配置代理 |
| 存储空间 | 10 GB | 免费额度，通常足够个人使用 |
| iOS 端限制 | 仅支持文本 | 快捷指令无法处理文件，需开发原生 App |

---

## 11. 未来演进方向 (Future Enhancements)

### V2.0 计划
- [ ] 支持预签名 URL 直传，单文件上限提升至 5GB
- [ ] 开发 iOS 原生 App，支持文件/图片同步
- [ ] 增加历史记录功能（可选保存最近 10 条）
- [ ] 支持剪贴板内容加密（端到端加密）

### V3.0 计划
- [ ] Android 平台支持
- [ ] 浏览器插件（Chrome/Firefox）
- [ ] 多账号支持（家庭/工作分离）
- [ ] WebUI 管理界面（查看在线设备、清空缓存）

---

## 附录 A: 技术栈总结

| 组件 | 技术选型 | 用途 |
|------|---------|------|
| 云端网关 | Cloudflare Worker | HTTP/WebSocket 路由 |
| 连接管理 | Durable Objects | 维护 WebSocket 连接池 |
| 文件存储 | R2 Object Storage | 托管图片和文件 |
| 桌面客户端 | Go + systray + websocket | Windows/macOS 跨平台 |
| 剪贴板库 | golang.design/x/clipboard | 支持文件/图片操作 |
| iOS 客户端 | Shortcuts（临时方案）| 文本同步 |

---

## 附录 B: 参考资料

- [Cloudflare Workers 文档](https://developers.cloudflare.com/workers/)
- [Durable Objects 指南](https://developers.cloudflare.com/durable-objects/)
- [R2 存储文档](https://developers.cloudflare.com/r2/)
- [golang.design/x/clipboard](https://github.com/golang-design/clipboard)
- [gorilla/websocket](https://github.com/gorilla/websocket)

---

**文档版本**: v3.0  
**维护者**: ClipBridge Team  
**最后更新**: 2026-01-31
