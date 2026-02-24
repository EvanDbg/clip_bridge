# ClipBridge v1.0 实施计划

**项目名称**: ClipBridge Serverless 剪贴板同步系统  
**目标版本**: v1.0 (MVP)  
**计划工期**: 9 天  
**最后更新**: 2026-01-31

---

## 目标概述

实现一个功能完整的跨平台剪贴板同步系统，支持 Windows、macOS 和 iOS 设备间的文本和文件同步。严格按照需求规格书 v3.0 进行开发，确保核心功能稳定可用。

### 核心功能范围

✅ **包含功能**:
- WebSocket 实时文本同步（Windows/macOS）
- 图片和文件同步（≤ 100MB）
- R2 对象存储与24小时自动过期
- iOS HTTP 接口（快捷指令）
- 托盘图标状态指示
- Token 鉴权机制
- 防回环和断线重连

❌ **暂不包含**:
- 剪贴板历史记录
- 全局快捷键
- WebUI 管理界面
- 端到端加密
- 设备管理功能

---

## 技术栈总览

| 组件 | 技术选型 | 版本要求 |
|------|---------|---------|
| **云端网关** | Cloudflare Worker | N/A |
| **连接管理** | Durable Objects | N/A |
| **文件存储** | R2 Object Storage | N/A |
| **桌面客户端** | Go 1.21+ | ≥ 1.21 |
| **托盘库** | `getlantern/systray` | latest |
| **WebSocket库** | `gorilla/websocket` | v1.5+ |
| **剪贴板库** | `golang.design/x/clipboard` | v0.7+ |
| **iOS客户端** | Shortcuts (快捷指令) | iOS 15+ |

---

## Phase 1: 云端基建 (Day 1-2)

### 目标
搭建 Cloudflare Serverless 基础设施，实现 WebSocket 连接管理和文件存储功能。

---

### 1.1 Cloudflare 账号与环境准备

#### 任务清单
- [ ] 注册/登录 Cloudflare 账号
- [ ] 开通 Workers 服务（免费计划）
- [ ] 创建 R2 Bucket: `clipbridge-files`
- [ ] 生成认证 Token: `openssl rand -hex 16`

#### 验收标准
- Cloudflare Dashboard 可正常访问
- R2 Bucket 创建成功并显示在列表中

---

### 1.2 Worker 基础框架

#### 新建文件

##### [NEW] [worker.js](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/cloudflare/worker.js)

**核心功能**:
- HTTP/WebSocket 路由分发
- Token 鉴权中间件
- Durable Objects 绑定

**关键代码结构**:
```javascript
export default {
  async fetch(request, env, ctx) {
    const url = new URL(request.url);
    
    // Token 验证
    if (!authenticate(request, env.AUTH_TOKEN)) {
      return new Response('Unauthorized', { status: 401 });
    }
    
    // 路由分发
    if (url.pathname === '/ws') {
      return handleWebSocket(request, env);
    } else if (url.pathname === '/upload') {
      return handleUpload(request, env);
    } else if (url.pathname === '/clip') {
      return handleClip(request, env);
    } else if (url.pathname.startsWith('/download/')) {
      return handleDownload(request, env);
    }
    
    return new Response('Not Found', { status: 404 });
  }
};
```

**实现要点**:
1. 使用 `Authorization: Bearer <token>` 验证
2. WebSocket Upgrade 协议处理
3. 错误统一返回 JSON 格式

---

### 1.3 Durable Objects 连接管理

#### 新建文件

##### [NEW] [durable-object.js](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/cloudflare/durable-object.js)

**核心功能**:
- 维护 WebSocket 连接池
- 心跳检测（60秒超时）
- 文本广播
- 内存状态持久化

**数据结构**:
```javascript
class ClipboardSession {
  constructor(state, env) {
    this.state = state;
    this.connections = new Map(); // device_id -> WebSocket
    this.lastClip = null; // 最新剪贴板内容
  }
  
  async handleWebSocket(ws, deviceId) {
    this.connections.set(deviceId, ws);
    
    ws.addEventListener('message', async (msg) => {
      const data = JSON.parse(msg.data);
      
      if (data.type === 'sync') {
        this.lastClip = data;
        await this.state.storage.put('lastClip', data);
        this.broadcast(data, deviceId);
      } else if (data.type === 'ping') {
        ws.send(JSON.stringify({type: 'pong', timestamp: Date.now()}));
      }
    });
    
    ws.addEventListener('close', () => {
      this.connections.delete(deviceId);
    });
  }
  
  broadcast(data, excludeId) {
    for (const [id, ws] of this.connections) {
      if (id !== excludeId && ws.readyState === 1) {
        ws.send(JSON.stringify(data));
      }
    }
  }
}
```

**实现要点**:
1. 使用 `state.storage.put()` 持久化最新内容
2. 心跳超时检测（定时器 + lastSeen 时间戳）
3. 连接断开时清理资源

---

### 1.4 R2 文件存储

#### 修改文件

##### [MODIFY] [worker.js](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/cloudflare/worker.js)

**新增功能**: 文件上传和下载接口

**上传接口 (`POST /upload`)**:
```javascript
async function handleUpload(request, env) {
  const formData = await request.formData();
  const file = formData.get('file');
  
  if (!file) {
    return jsonResponse({error: 'No file uploaded'}, 400);
  }
  
  // 检查文件大小 (100MB)
  if (file.size > 100 * 1024 * 1024) {
    return jsonResponse({error: 'FILE_TOO_LARGE'}, 413);
  }
  
  // 生成唯一文件名
  const fileId = crypto.randomUUID();
  const fileName = `${fileId}_${file.name}`;
  
  // 上传到 R2
  await env.R2_BUCKET.put(fileName, file.stream(), {
    customMetadata: {
      originalName: file.name,
      uploadTime: Date.now().toString()
    }
  });
  
  const downloadUrl = `${new URL(request.url).origin}/download/${fileName}`;
  
  return jsonResponse({
    url: downloadUrl,
    expires_at: Date.now() + 24 * 3600 * 1000,
    size: file.size
  });
}
```

**下载接口 (`GET /download/:filename`)**:
```javascript
async function handleDownload(request, env) {
  const url = new URL(request.url);
  const fileName = url.pathname.split('/').pop();
  
  const object = await env.R2_BUCKET.get(fileName);
  
  if (!object) {
    return new Response('File not found or expired', { status: 404 });
  }
  
  return new Response(object.body, {
    headers: {
      'Content-Type': object.httpMetadata.contentType || 'application/octet-stream',
      'Content-Disposition': `attachment; filename="${object.customMetadata.originalName}"`
    }
  });
}
```

---

### 1.5 生命周期配置

#### 配置步骤
1. 登录 Cloudflare Dashboard
2. 进入 **R2** → 选择 `clipbridge-files`
3. **Settings** → **Lifecycle Rules** → **Add Rule**
4. 配置规则:
   - Rule name: `auto-delete-24h`
   - Delete objects after: `1` day
   - Apply to: All objects
5. 点击 **Save**

---

### 1.6 部署配置

#### wrangler.toml 配置

##### [NEW] [wrangler.toml](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/cloudflare/wrangler.toml)

```toml
name = "clipbridge-worker"
main = "worker.js"
compatibility_date = "2024-01-01"

# Durable Objects 绑定
[[durable_objects.bindings]]
name = "CLIPBOARD_SESSION"
class_name = "ClipboardSession"
script_name = "clipbridge-worker"

# R2 绑定
[[r2_buckets]]
binding = "R2_BUCKET"
bucket_name = "clipbridge-files"

# 环境变量（部署后在 Dashboard 设置）
[vars]
# AUTH_TOKEN 应该在 Dashboard 中设置为 Secret
```

#### 部署命令
```bash
# 安装 Wrangler CLI
npm install -g wrangler

# 登录 Cloudflare
wrangler login

# 部署 Worker
wrangler deploy

# 设置 AUTH_TOKEN（在 Dashboard 中手动配置）
```

---

### Phase 1 验收标准

- [ ] Worker 成功部署并可通过 `curl` 访问
- [ ] R2 Bucket 配置 24h 生命周期规则
- [ ] Durable Objects 正常工作
- [ ] Token 鉴权生效（错误 Token 返回 401）

**测试命令**:
```bash
# 1. 测试未授权访问
curl https://your-worker.workers.dev/clip
# 预期: 401 Unauthorized

# 2. 测试授权访问
curl -H "Authorization: Bearer <your-token>" \
     https://your-worker.workers.dev/clip
# 预期: 200 或 204

# 3. 测试文件上传
curl -X POST \
  -H "Authorization: Bearer <your-token>" \
  -F "file=@test.png" \
  https://your-worker.workers.dev/upload
# 预期: 返回 JSON 包含 url 字段
```

---

## Phase 2: 桌面客户端 MVP (Day 3-5)

### 目标
实现 Windows 和 macOS 客户端，支持文本实时同步、托盘图标和基础菜单。

---

### 2.1 项目初始化

#### 创建目录结构
```
clip_bridge/
├── cloudflare/          # 云端代码（Phase 1）
│   ├── worker.js
│   ├── durable-object.js
│   └── wrangler.toml
├── client/              # 客户端代码
│   ├── main.go          # 主程序入口
│   ├── config/
│   │   └── config.go    # 配置管理
│   ├── websocket/
│   │   └── client.go    # WebSocket 客户端
│   ├── clipboard/
│   │   └── monitor.go   # 剪贴板监听
│   ├── tray/
│   │   └── tray.go      # 托盘图标
│   └── utils/
│       └── hash.go      # 哈希工具
├── config.json.example  # 配置模板
├── go.mod
└── README.md
```

#### 初始化 Go 项目

##### [NEW] [go.mod](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/go.mod)

```bash
cd /Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge
go mod init github.com/yourusername/clipbridge
go get github.com/getlantern/systray
go get github.com/gorilla/websocket
go get golang.design/x/clipboard
```

---

### 2.2 配置文件管理

##### [NEW] [client/config/config.go](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/config/config.go)

```go
package config

import (
    "encoding/json"
    "os"
)

type Config struct {
    ServerURL string `json:"server_url"`
    Token     string `json:"token"`
    DeviceID  string `json:"device_id"`
}

func Load(path string) (*Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }
    
    var cfg Config
    if err := json.Unmarshal(data, &cfg); err != nil {
        return nil, err
    }
    
    return &cfg, nil
}
```

##### [NEW] [config.json.example](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/config.json.example)

```json
{
  "server_url": "wss://your-worker.your-subdomain.workers.dev/ws",
  "token": "paste-your-token-here",
  "device_id": "my_device_01"
}
```

---

### 2.3 WebSocket 客户端实现

##### [NEW] [client/websocket/client.go](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/websocket/client.go)

**核心功能**:
- WebSocket 连接管理
- 消息发送/接收
- 心跳维持
- 断线重连（指数退避）

**关键代码结构**:
```go
package websocket

import (
    "encoding/json"
    "log"
    "time"
    "github.com/gorilla/websocket"
)

type Message struct {
    Type      string            `json:"type"`
    SenderID  string            `json:"sender_id,omitempty"`
    Timestamp int64             `json:"timestamp"`
    Content   string            `json:"content,omitempty"`
    FileMeta  *FileMeta         `json:"file_meta,omitempty"`
}

type FileMeta struct {
    Name      string `json:"name"`
    Size      int64  `json:"size"`
    MIME      string `json:"mime"`
    URL       string `json:"url"`
    ExpiresAt int64  `json:"expires_at"`
}

type Client struct {
    serverURL string
    token     string
    deviceID  string
    conn      *websocket.Conn
    onMessage func(Message)
}

func (c *Client) Connect() error {
    header := http.Header{}
    header.Set("Authorization", "Bearer "+c.token)
    
    conn, _, err := websocket.DefaultDialer.Dial(c.serverURL, header)
    if err != nil {
        return err
    }
    
    c.conn = conn
    go c.readLoop()
    go c.heartbeat()
    
    return nil
}

func (c *Client) Send(msg Message) error {
    msg.SenderID = c.deviceID
    msg.Timestamp = time.Now().Unix()
    return c.conn.WriteJSON(msg)
}

func (c *Client) readLoop() {
    for {
        var msg Message
        if err := c.conn.ReadJSON(&msg); err != nil {
            log.Println("Read error:", err)
            c.reconnect()
            return
        }
        
        if c.onMessage != nil {
            c.onMessage(msg)
        }
    }
}

func (c *Client) heartbeat() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        c.Send(Message{Type: "ping", Timestamp: time.Now().Unix()})
    }
}

func (c *Client) reconnect() {
    backoff := 1
    for {
        log.Printf("Reconnecting in %d seconds...", backoff)
        time.Sleep(time.Duration(backoff) * time.Second)
        
        if err := c.Connect(); err == nil {
            log.Println("Reconnected successfully")
            return
        }
        
        backoff = min(backoff*2, 60)
    }
}
```

---

### 2.4 剪贴板监听与防回环

##### [NEW] [client/clipboard/monitor.go](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/clipboard/monitor.go)

```go
package clipboard

import (
    "crypto/sha256"
    "encoding/hex"
    "time"
    "golang.design/x/clipboard"
)

type Monitor struct {
    lastWriteHash string
    onChange      func(string)
}

func (m *Monitor) Start() {
    clipboard.Init()
    
    ticker := time.NewTicker(500 * time.Millisecond)
    defer ticker.Stop()
    
    for range ticker.C {
        data := clipboard.Read(clipboard.FmtText)
        if len(data) == 0 {
            continue
        }
        
        text := string(data)
        hash := hashContent(text)
        
        // 防回环：忽略自己写入的内容
        if hash == m.lastWriteHash {
            continue
        }
        
        if m.onChange != nil {
            m.onChange(text)
        }
    }
}

func (m *Monitor) Write(text string) {
    m.lastWriteHash = hashContent(text)
    clipboard.Write(clipboard.FmtText, []byte(text))
}

func hashContent(s string) string {
    h := sha256.Sum256([]byte(s))
    return hex.EncodeToString(h[:])
}
```

---

### 2.5 托盘图标与菜单

##### [NEW] [client/tray/tray.go](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/tray/tray.go)

```go
package tray

import (
    "github.com/getlantern/systray"
)

func Run(deviceID string, onExit func()) {
    systray.Run(func() {
        // 设置图标（需要嵌入 icon 文件）
        systray.SetIcon(getIcon())
        systray.SetTitle("ClipBridge")
        systray.SetTooltip("ClipBridge - Disconnected")
        
        // 创建菜单
        mDeviceID := systray.AddMenuItem("Device: "+deviceID, "")
        mDeviceID.Disable()
        
        systray.AddSeparator()
        
        mStatus := systray.AddMenuItem("Status: Offline", "")
        mStatus.Disable()
        
        systray.AddSeparator()
        
        mQuit := systray.AddMenuItem("Quit", "Exit ClipBridge")
        
        go func() {
            <-mQuit.ClickedCh
            onExit()
            systray.Quit()
        }()
    }, func() {})
}

func SetStatus(connected bool) {
    if connected {
        systray.SetTooltip("ClipBridge - Connected")
        // 设置绿色图标
    } else {
        systray.SetTooltip("ClipBridge - Disconnected")
        // 设置红色图标
    }
}
```

---

### 2.6 主程序集成

##### [NEW] [client/main.go](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/main.go)

```go
package main

import (
    "log"
    "clipbridge/client/config"
    "clipbridge/client/websocket"
    "clipbridge/client/clipboard"
    "clipbridge/client/tray"
)

func main() {
    // 加载配置
    cfg, err := config.Load("config.json")
    if err != nil {
        log.Fatal("Failed to load config:", err)
    }
    
    // 初始化 WebSocket 客户端
    ws := websocket.NewClient(cfg.ServerURL, cfg.Token, cfg.DeviceID)
    ws.OnMessage(func(msg websocket.Message) {
        if msg.Type == "sync" && msg.SenderID != cfg.DeviceID {
            clipMonitor.Write(msg.Content)
        }
    })
    
    // 连接服务器
    if err := ws.Connect(); err != nil {
        log.Fatal("Failed to connect:", err)
    }
    
    // 启动剪贴板监听
    clipMonitor := &clipboard.Monitor{}
    clipMonitor.OnChange(func(text string) {
        ws.Send(websocket.Message{
            Type:    "sync",
            Content: text,
        })
    })
    go clipMonitor.Start()
    
    // 启动托盘图标
    tray.Run(cfg.DeviceID, func() {
        log.Println("Exiting...")
    })
}
```

---

### Phase 2 验收标准

- [ ] Windows 和 macOS 客户端能成功连接 WebSocket
- [ ] 文本复制在两端实时同步（延迟 < 2s）
- [ ] 断线后能在 30 秒内自动重连
- [ ] 托盘图标正确显示连接状态（红/绿）
- [ ] 防回环机制生效（复制内容不会无限循环）

**测试场景**:
1. 在 Windows 复制文本 → macOS 自动接收并写入剪贴板
2. 断开网络 → 图标变红 → 恢复网络 → 自动重连并变绿
3. 同时在两端快速复制 → 不会触发循环同步

---

## Phase 3: 文件功能集成 (Day 6-7)

### 目标
实现图片和文件的上传、下载和剪贴板写入功能。

---

### 3.1 文件上传实现

##### [MODIFY] [client/clipboard/monitor.go](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/clipboard/monitor.go)

**新增功能**: 检测图片和文件复制

```go
func (m *Monitor) Start() {
    clipboard.Init()
    
    ticker := time.NewTicker(500 * time.Millisecond)
    defer ticker.Stop()
    
    for range ticker.C {
        // 检测文件列表
        files := clipboard.Read(clipboard.FmtFiles)
        if len(files) > 0 {
            if m.onFileChange != nil {
                m.onFileChange(parseFiles(files))
            }
            continue
        }
        
        // 检测图片
        img := clipboard.Read(clipboard.FmtImage)
        if len(img) > 0 {
            if m.onImageChange != nil {
                m.onImageChange(img)
            }
            continue
        }
        
        // 检测文本（与之前相同）
        // ...
    }
}
```

##### [NEW] [client/file/uploader.go](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/file/uploader.go)

```go
package file

import (
    "bytes"
    "io"
    "mime/multipart"
    "net/http"
    "os"
)

func Upload(serverURL, token, filePath string) (string, error) {
    file, err := os.Open(filePath)
    if err != nil {
        return "", err
    }
    defer file.Close()
    
    // 检查文件大小
    fileInfo, _ := file.Stat()
    if fileInfo.Size() > 100*1024*1024 {
        return "", errors.New("FILE_TOO_LARGE")
    }
    
    // 创建 multipart 请求
    body := &bytes.Buffer{}
    writer := multipart.NewWriter(body)
    
    part, _ := writer.CreateFormFile("file", filepath.Base(filePath))
    io.Copy(part, file)
    writer.Close()
    
    // 发送请求
    req, _ := http.NewRequest("POST", serverURL+"/upload", body)
    req.Header.Set("Authorization", "Bearer "+token)
    req.Header.Set("Content-Type", writer.FormDataContentType())
    
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != 200 {
        return "", errors.New("Upload failed: " + resp.Status)
    }
    
    var result struct {
        URL string `json:"url"`
    }
    json.NewDecoder(resp.Body).Decode(&result)
    
    return result.URL, nil
}
```

---

### 3.2 文件下载实现

##### [NEW] [client/file/downloader.go](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/file/downloader.go)

```go
package file

import (
    "io"
    "net/http"
    "os"
    "path/filepath"
)

func Download(url, token, saveDir string) (string, error) {
    req, _ := http.NewRequest("GET", url, nil)
    req.Header.Set("Authorization", "Bearer "+token)
    
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode == 404 || resp.StatusCode == 410 {
        return "", errors.New("文件已过期")
    }
    
    // 提取文件名
    fileName := filepath.Base(url)
    savePath := filepath.Join(saveDir, fileName)
    
    // 保存文件
    out, _ := os.Create(savePath)
    defer out.Close()
    
    io.Copy(out, resp.Body)
    
    return savePath, nil
}
```

---

### 3.3 文件同步流程集成

##### [MODIFY] [client/main.go](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/main.go)

```go
// 处理文件复制
clipMonitor.OnFileChange(func(files []string) {
    for _, filePath := range files {
        // 上传文件
        url, err := file.Upload(cfg.ServerURL, cfg.Token, filePath)
        if err != nil {
            log.Println("Upload failed:", err)
            showNotification("文件上传失败")
            continue
        }
        
        // 发送文件消息
        ws.Send(websocket.Message{
            Type: "file",
            FileMeta: &websocket.FileMeta{
                Name: filepath.Base(filePath),
                Size: getFileSize(filePath),
                MIME: detectMIME(filePath),
                URL:  url,
            },
        })
    }
})

// 处理接收文件消息
ws.OnMessage(func(msg websocket.Message) {
    if msg.Type == "file" && msg.SenderID != cfg.DeviceID {
        // 下载文件
        tempDir := os.TempDir() + "/ClipBridge"
        os.MkdirAll(tempDir, 0755)
        
        localPath, err := file.Download(msg.FileMeta.URL, cfg.Token, tempDir)
        if err != nil {
            log.Println("Download failed:", err)
            return
        }
        
        // 写入剪贴板
        clipboard.Write(clipboard.FmtFiles, []byte(localPath))
    }
})
```

---

### Phase 3 验收标准

- [ ] 复制图片后自动上传到 R2
- [ ] 其他设备收到文件通知后自动下载到本地
- [ ] 图片可直接粘贴到应用（如微信、浏览器）
- [ ] 文件可粘贴到文件管理器
- [ ] 超过 100MB 的文件显示提示并跳过
- [ ] 上传失败时显示系统通知

**测试场景**:
1. 截图后立即在另一台设备粘贴 → 成功粘贴图片
2. 复制一个 50MB 的 PDF → 另一台设备成功下载并粘贴
3. 尝试复制 150MB 文件 → 显示 "文件过大" 提示

---

## Phase 4: 体验优化 (Day 8)

### 目标
完善托盘图标状态、编写 iOS 快捷指令、准备配置文档。

---

### 4.1 托盘图标状态管理

##### [MODIFY] [client/tray/tray.go](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/tray/tray.go)

**新增功能**: 动态状态指示

```go
const (
    StatusOffline    = 0 // 红色
    StatusOnline     = 1 // 绿色
    StatusDownload   = 2 // 蓝色闪烁
    StatusUpload     = 3 // 黄色闪烁
)

func SetStatus(status int) {
    switch status {
    case StatusOffline:
        systray.SetIcon(iconRed)
        systray.SetTooltip("ClipBridge - Offline")
    case StatusOnline:
        systray.SetIcon(iconGreen)
        systray.SetTooltip("ClipBridge - Online")
    case StatusDownload:
        startBlinking(iconBlue)
    case StatusUpload:
        startBlinking(iconYellow)
    }
}

func startBlinking(icon []byte) {
    // 闪烁 3 次后恢复绿色
    for i := 0; i < 3; i++ {
        systray.SetIcon(icon)
        time.Sleep(200 * time.Millisecond)
        systray.SetIcon(iconGreen)
        time.Sleep(200 * time.Millisecond)
    }
}
```

---

### 4.2 iOS 快捷指令

#### Send 快捷指令

**功能**: 发送剪贴板文本到云端

**步骤**:
1. 获取剪贴板内容 (`Get Clipboard`)
2. 构建 JSON:
   ```json
   {
     "content": "<剪贴板内容>",
     "device_id": "iphone_14"
   }
   ```
3. 发送 POST 请求到 `/clip`
   - URL: `https://your-worker.workers.dev/clip`
   - Method: `POST`
   - Headers: `Authorization: Bearer <token>`
   - Body: JSON

4. 显示通知: "已同步"

---

#### Get 快捷指令

**功能**: 从云端获取最新文本

**步骤**:
1. 发送 GET 请求到 `/clip`
   - URL: `https://your-worker.workers.dev/clip`
   - Method: `GET`
   - Headers: `Authorization: Bearer <token>`

2. 解析返回的 JSON
3. 提取 `content` 字段
4. 写入剪贴板
5. 显示通知: "已获取"

---

### 4.3 跨平台打包

#### Windows

```bash
# 64位
GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui" -o clipbridge-windows-amd64.exe client/main.go

# 创建安装脚本（添加开机自启）
# install.bat
```

#### macOS

```bash
# Intel
GOOS=darwin GOARCH=amd64 go build -o clipbridge-darwin-amd64 client/main.go

# Apple Silicon
GOOS=darwin GOARCH=arm64 go build -o clipbridge-darwin-arm64 client/main.go

# 创建 .app 包
# 配置 Info.plist 设置 LSUIElement=1
```

---

### Phase 4 验收标准

- [ ] 上传文件时图标变黄色闪烁
- [ ] 下载文件时图标变蓝色闪烁
- [ ] iOS 快捷指令能成功发送和获取文本
- [ ] Windows/macOS 可执行文件可直接运行

---

## Phase 5: 测试与部署 (Day 9)

### 目标
全面测试、编写文档、发布 v1.0 版本。

---

### 5.1 功能测试清单

#### 文本同步测试
- [ ] Windows → macOS 文本同步
- [ ] macOS → Windows 文本同步
- [ ] iOS → 桌面 文本同步
- [ ] 桌面 → iOS 文本同步（手动 Get）
- [ ] 中文、Emoji、特殊字符测试
- [ ] 大文本（10KB+）测试

#### 文件同步测试
- [ ] 图片同步（PNG、JPG、GIF）
- [ ] 文档同步（PDF、DOCX、TXT）
- [ ] 压缩包同步（ZIP、RAR）
- [ ] 100MB 边界测试
- [ ] 超大文件（150MB）拒绝测试

#### 容错测试
- [ ] 断网重连测试
- [ ] Token 错误处理
- [ ] 文件过期（24h后）测试
- [ ] 防回环验证
- [ ] 多设备同时操作测试

---

### 5.2 文档编写

##### [NEW] [README.md](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/README.md)

**内容大纲**:
1. 项目简介
2. 功能特性
3. 部署教程
   - 云端部署（Cloudflare）
   - 客户端配置
   - iOS 快捷指令导入
4. 使用指南
5. 常见问题
6. 开发路线图

##### [NEW] [DEPLOYMENT.md](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/DEPLOYMENT.md)

**详细部署步骤**（面向小白用户）

---

### 5.3 发布检查清单

- [ ] 代码提交到 Git 仓库
- [ ] 创建 GitHub Release (v1.0)
- [ ] 上传编译好的二进制文件
- [ ] 分享 iOS 快捷指令链接
- [ ] 发布中文和英文文档
- [ ] 创建部署视频教程（可选）

---

## 验证计划

### 自动化测试

暂不实施（v2.0 考虑）

### 手动验证

#### 环境准备
- Windows 10/11 PC
- macOS (Intel/Apple Silicon)
- iPhone/iPad (iOS 15+)

#### 测试流程

1. **云端验证**:
   ```bash
   # 验证 Worker 部署
   curl -I https://your-worker.workers.dev
   
   # 验证鉴权
   curl -H "Authorization: Bearer wrong-token" \
        https://your-worker.workers.dev/clip
   # 预期: 401
   ```

2. **桌面端验证**:
   - 启动客户端，观察托盘图标变绿
   - 在设备 A 复制文本，在设备 B 粘贴
   - 截图并在另一台设备粘贴到聊天软件
   - 断网测试重连机制

3. **iOS 验证**:
   - 运行 Send 快捷指令
   - 在桌面端粘贴验证
   - 在桌面端复制后运行 Get 快捷指令

---

## 里程碑与时间线

| 阶段 | 任务 | 预计时间 | 交付物 |
|------|------|---------|--------|
| **Phase 1** | 云端基建 | 2 天 | Worker + R2 部署完成 |
| **Phase 2** | 桌面客户端 MVP | 3 天 | 文本同步可用 |
| **Phase 3** | 文件功能集成 | 2 天 | 文件同步可用 |
| **Phase 4** | 体验优化 | 1 天 | iOS 快捷指令 + 打包 |
| **Phase 5** | 测试与部署 | 1 天 | 发布 v1.0 |

**总计**: 9 天

---

## 风险与应对

| 风险 | 概率 | 影响 | 应对措施 |
|------|------|------|---------|
| Cloudflare 免费额度不足 | 低 | 中 | 监控用量，调整生命周期为12h |
| 剪贴板库兼容性问题 | 中 | 高 | 提前测试 `golang.design/x/clipboard`，备选 `atotto/clipboard` |
| WebSocket 连接不稳定 | 中 | 中 | 实现健壮的重连机制 |
| iOS 快捷指令限制 | 低 | 低 | 已知限制，v2.0 开发原生 App |
| 跨平台打包问题 | 中 | 中 | 使用 GitHub Actions 自动化构建 |

---

## 成功标准

### 功能完整性
- ✅ 文本实时同步正常（延迟 < 2s）
- ✅ 文件同步成功率 > 95%
- ✅ 自动重连成功率 > 90%

### 性能指标
- ✅ WebSocket 连接稳定性 > 99%
- ✅ 文件上传速度 > 1MB/s
- ✅ 内存占用 < 50MB

### 用户体验
- ✅ 配置流程 < 10 分钟
- ✅ 托盘图标状态准确
- ✅ 无需手动操作即可同步（桌面端）

---

**文档维护者**: ClipBridge Development Team  
**最后更新**: 2026-01-31
