# ClipBridge 开发指南

面向开发者的技术文档

## 项目架构

### 整体架构

```
┌─────────────┐        ┌──────────────┐        ┌─────────────┐
│   Windows   │◄──────►│   Cloudflare │◄──────►│    macOS    │
│   Client    │  WSS   │    Worker    │  WSS   │   Client    │
└─────────────┘        └──────────────┘        └─────────────┘
                              │
                              │ HTTPS
                              ▼
                       ┌──────────────┐
                       │  R2 Bucket   │
                       │ (File Store) │
                       └──────────────┘
                              ▲
                              │ HTTPS
                              │
                       ┌──────────────┐
                       │     iOS      │
                       │  (Shortcuts) │
                       └──────────────┘
```

### 技术栈

| 组件 | 技术 | 用途 |
|------|------|------|
| 云端网关 | Cloudflare Workers | HTTP/WebSocket 路由 |
| 连接管理 | Durable Objects | WebSocket 连接池 |
| 文件存储 | R2 Object Storage | 图片和文件托管 |
| 桌面客户端 | Go 1.21+ | 跨平台剪贴板同步 |
| 剪贴板库 | golang.design/x/clipboard | 系统剪贴板操作 |
| WebSocket | gorilla/websocket | 实时通信 |
| 托盘图标 | getlantern/systray | 系统托盘 UI |

---

## 代码结构

### 云端代码 (cloudflare/)

```
cloudflare/
├── worker.js            # Worker 主入口
│   ├── fetch()          # 请求路由
│   ├── handleWebSocket()
│   ├── handleUpload()
│   ├── handleDownload()
│   └── handleClip()
├── durable-object.js    # Durable Object 实现
│   ├── ClipboardSession # 会话类
│   ├── handleWebSocket()
│   ├── handleMessage()
│   └── broadcast()
└── wrangler.toml        # 部署配置
```

### 客户端代码 (client/)

```
client/
├── main.go              # 程序入口
├── config/
│   └── config.go        # 配置文件解析
├── websocket/
│   └── client.go        # WebSocket 客户端
│       ├── Connect()
│       ├── Send()
│       ├── readLoop()
│       ├── heartbeat()
│       └── reconnect()
├── clipboard/
│   └── monitor.go       # 剪贴板监控
│       ├── Start()
│       ├── Write()
│       ├── checkClipboard()
│       └── monitorLoop()
├── tray/
│   └── tray.go          # 托盘图标
│       ├── Run()
│       ├── SetStatus()
│       ├── SetUploading()
│       └── SetDownloading()
├── file/
│   ├── uploader.go      # 文件上传
│   └── downloader.go    # 文件下载
└── utils/
    └── hash.go          # 哈希工具
```

---

## 核心功能实现

### 1. WebSocket 连接管理

#### Durable Object 连接池

```javascript
class ClipboardSession {
  constructor(state, env) {
    this.connections = new Map(); // device_id -> {ws, lastSeen}
    this.lastClip = null;
  }

  async handleWebSocket(request) {
    const deviceId = url.searchParams.get('device_id');
    const [client, server] = Object.values(new WebSocketPair());
    
    server.accept();
    this.connections.set(deviceId, {ws: server, lastSeen: Date.now()});
    
    // 发送历史内容
    if (this.lastClip) {
      server.send(JSON.stringify(this.lastClip));
    }
  }

  broadcast(msg, excludeId) {
    for (const [id, conn] of this.connections) {
      if (id !== excludeId && conn.ws.readyState === 1) {
        conn.ws.send(JSON.stringify(msg));
      }
    }
  }
}
```

#### Go 客户端重连机制

```go
func (c *Client) reconnect() {
    backoff := 1
    for {
        time.Sleep(time.Duration(backoff) * time.Second)
        if err := c.Connect(); err == nil {
            return
        }
        backoff = min(backoff*2, 60) // 指数退避，最大 60 秒
    }
}
```

---

### 2. 防回环机制

#### 原理
使用 SHA-256 哈希比对，记录最后写入剪贴板的内容哈希值，检测到剪贴板变化时先比对哈希，如果匹配则跳过。

#### 实现

```go
type Monitor struct {
    lastWriteHash string
}

func (m *Monitor) Write(text string) {
    m.lastWriteHash = utils.HashContent(text)
    clipboard.Write(clipboard.FmtText, []byte(text))
}

func (m *Monitor) checkClipboard() {
    data := clipboard.Read(clipboard.FmtText)
    text := string(data)
    hash := utils.HashContent(text)
    
    if hash == m.lastWriteHash {
        return // 忽略自己写入的内容
    }
    
    if m.onChange != nil {
        m.onChange(text)
    }
}
```

#### 服务端辅助
WebSocket 消息携带 `sender_id`，客户端收到消息后比对 ID，忽略自己发送的消息。

```go
ws.OnMessage(func(msg websocket.Message) {
    if msg.SenderID == cfg.DeviceID {
        return // 忽略
    }
    // 处理消息...
})
```

---

### 3. 文件同步流程

#### 上传流程

1. 检测到图片/文件复制
2. 调用 `uploader.Upload()` 或 `uploader.UploadBytes()`
3. Worker 接收 multipart/form-data 请求
4. 写入 R2 Bucket
5. 返回下载 URL
6. 通过 WebSocket 发送 `type: file` 消息

```go
// 客户端
resp, err := uploader.UploadBytes(imgData, "image.png")
ws.Send(websocket.Message{
    Type: "file",
    FileMeta: &websocket.FileMeta{
        URL: resp.URL,
        // ...
    },
})
```

```javascript
// Worker
const fileId = crypto.randomUUID();
await env.R2_BUCKET.put(fileName, file.stream());
return jsonResponse({url: downloadUrl, ...});
```

#### 下载流程

1. 收到 `type: file` 消息
2. 提取 `file_meta.url`
3. 判断是否为图片（根据 MIME）
4. 图片下载到内存 → 写入剪贴板
5. 文件下载到临时目录 → 路径写入剪贴板

```go
if isImage {
    imgData, _ := downloader.DownloadToBytes(meta.URL)
    clipMonitor.WriteImage(imgData)
} else {
    localPath, _ := downloader.Download(meta.URL, tempDir)
    clipMonitor.WriteFiles([]string{localPath})
}
```

---

### 4. 心跳机制

#### 客户端定时发送 ping

```go
func (c *Client) heartbeat() {
    ticker := time.NewTicker(30 * time.Second)
    for range ticker.C {
        c.Send(Message{Type: "ping", Timestamp: time.Now().Unix()})
    }
}
```

#### 服务端响应 pong

```javascript
case 'ping':
    ws.send(JSON.stringify({type: 'pong', timestamp: Date.now()}));
    break;
```

#### 超时检测

Durable Object 定期清理超时连接（60 秒无活动）：

```javascript
cleanupStaleConnections() {
    const timeout = 60000;
    const now = Date.now();
    for (const [deviceId, conn] of this.connections) {
        if (now - conn.lastSeen > timeout) {
            conn.ws.close();
            this.connections.delete(deviceId);
        }
    }
}
```

---

## 开发环境设置

### 1. 安装依赖

```bash
# Go 环境（>= 1.21）
go version

# npm（用于 Wrangler）
npm --version

# 安装 Wrangler
npm install -g wrangler

# 下载 Go 依赖
go mod download
```

### 2. 本地开发

#### 云端本地测试
```bash
cd cloudflare
wrangler dev
```

这将启动本地开发服务器（通常在 http://localhost:8787）。

#### 客户端本地运行
```bash
# 修改 config.json 的 server_url 为本地地址
{
  "server_url": "ws://localhost:8787/ws"
}

# 运行
go run client/main.go
```

---

## 调试技巧

### 1. 查看 Worker 日志

```bash
wrangler tail
```

实时查看所有请求、错误和 `console.log` 输出。

### 2. Go 客户端调试

在代码中添加日志：
```go
log.Printf("Debug: %+v", someVariable)
```

或使用 VSCode 的 Go 调试器。

### 3. WebSocket 调试

使用 [wscat](https://github.com/websockets/wscat) 测试 WebSocket:

```bash
npm install -g wscat
wscat -c "wss://your-worker.workers.dev/ws?device_id=test" \
      -H "Authorization: Bearer YOUR_TOKEN"
```

---

## 性能优化

### 1. 减少剪贴板轮询频率

当前 500ms 检测一次，如果 CPU 占用过高，可调整为 1000ms：

```go
ticker := time.NewTicker(1000 * time.Millisecond)
```

### 2. 启用 R2 CDN 缓存

在 Worker 中设置缓存头：

```javascript
return new Response(object.body, {
    headers: {
        'Cache-Control': 'public, max-age=86400', // 24 小时
    }
});
```

### 3. 压缩大文本

超过 10KB 的文本可用 gzip 压缩后传输：

```javascript
import pako from 'pako';
const compressed = pako.deflate(text);
```

---

## 测试

### 单元测试

#### Go 测试
```bash
go test ./client/...
```

#### Worker 测试
使用 Wrangler 的测试功能：

```bash
wrangler dev --test
```

### 集成测试

运行 `test.sh` 脚本：

```bash
./test.sh
```

---

## 发布流程

### 1. 版本号管理

在 `README.md` 和 `wrangler.toml` 中更新版本号。

### 2. 编译发布版本

```bash
./build.sh
```

生成的二进制文件在 `build/` 目录。

### 3. 创建 GitHub Release

```bash
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

在 GitHub 上创建 Release，上传编译好的二进制文件。

### 4. 部署 Worker

```bash
cd cloudflare
wrangler deploy
```

---

## 扩展开发

### 添加新的消息类型

1. 在 `websocket/client.go` 的 `Message` 结构中添加字段
2. 在 `durable-object.js` 的 `handleMessage()` 中添加处理逻辑
3. 在 `main.go` 的消息处理回调中添加对应逻辑

### 添加新的 HTTP 接口

1. 在 `worker.js` 的 `fetch()` 中添加路由
2. 实现对应的处理函数
3. 在客户端添加调用代码

---

## 贡献指南

1. Fork 项目
2. 创建功能分支: `git checkout -b feature/amazing-feature`
3. 提交更改: `git commit -m 'Add amazing feature'`
4. 推送到分支: `git push origin feature/amazing-feature`
5. 提交 Pull Request

---

## 许可证

MIT License

---

**Happy Coding! 🚀**
