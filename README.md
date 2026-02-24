# ClipBridge

跨平台剪贴板同步系统 - Serverless Edition

## 功能特性

- ✅ 实时文本同步（Windows/macOS）
- ✅ 图片和文件同步（≤ 100MB）
- ✅ 基于 Cloudflare Serverless（零维护成本）
- ✅ 私有化部署（数据在你的 Cloudflare 账号下）
- ✅ 24小时自动过期（隐私保护）
- ✅ iOS 支持（通过快捷指令）

## 快速开始

### 1. 部署云端服务

参见 [cloudflare/README.md](cloudflare/README.md) 详细部署步骤。

简要步骤：
```bash
# 安装 Wrangler
npm install -g wrangler

# 登录 Cloudflare
wrangler login

# 创建 R2 Bucket
wrangler r2 bucket create clipbridge-files

# 部署 Worker
cd cloudflare
wrangler deploy

# 生成并设置 Token
openssl rand -hex 16
# 在 Cloudflare Dashboard 中配置 AUTH_TOKEN Secret
```

### 2. 配置客户端

复制配置模板：
```bash
cp config.json.example config.json
```

编辑 `config.json`：
```json
{
  "server_url": "wss://clipbridge-worker.your-subdomain.workers.dev/ws",
  "token": "your-generated-token-here",
  "device_id": "my_laptop"
}
```

### 3. 运行客户端

#### macOS/Linux
```bash
# 安装依赖
go mod download

# 运行
go run client/main.go
```

#### Windows
```bash
go run client/main.go
```

## 编译

### macOS
```bash
# Intel
GOOS=darwin GOARCH=amd64 go build -o clipbridge-darwin-amd64 client/main.go

# Apple Silicon
GOOS=darwin GOARCH=arm64 go build -o clipbridge-darwin-arm64 client/main.go
```

### Windows
```bash
# 64位（隐藏控制台窗口）
GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui" -o clipbridge-windows-amd64.exe client/main.go
```

### Linux
```bash
GOOS=linux GOARCH=amd64 go build -o clipbridge-linux-amd64 client/main.go
```

## 使用说明

### 桌面端（Windows/macOS）

1. 启动程序后，托盘会出现 ClipBridge 图标
2. 图标颜色说明：
   - 🔴 红色：未连接
   - 🟢 绿色：已连接
   - 🟡 黄色闪烁：正在上传
   - 🔵 蓝色闪烁：正在下载

3. 复制文本/图片/文件，会自动同步到其他设备
4. 右键托盘图标可查看状态和退出程序

### iOS 端

1. 导入快捷指令（见 `ios/` 目录）
2. **发送**：复制内容后运行 "ClipBridge Send"
3. **接收**：运行 "ClipBridge Get" 获取最新内容

> ⚠️ iOS 端暂不支持自动同步，需手动运行快捷指令

## 项目结构

```
clip_bridge/
├── cloudflare/              # 云端代码
│   ├── worker.js            # Worker 主入口
│   ├── durable-object.js    # Durable Objects 实现
│   ├── wrangler.toml        # 部署配置
│   └── README.md            # 部署文档
├── client/                  # 客户端代码
│   ├── main.go              # 主程序
│   ├── config/              # 配置管理
│   ├── websocket/           # WebSocket 客户端
│   ├── clipboard/           # 剪贴板监控
│   ├── tray/                # 托盘图标
│   ├── file/                # 文件上传/下载
│   └── utils/               # 工具函数
├── config.json.example      # 配置模板
├── go.mod                   # Go 依赖
└── README.md                # 本文件
```

## 常见问题

### 1. 托盘图标一直显示红色

- 检查 `config.json` 中的 Token 是否正确
- 确认 Worker 已成功部署
- 查看终端日志排查连接错误

### 2. 文件上传失败

- 确认文件大小 < 100MB
- 检查网络连接
- 查看 Worker 日志（`wrangler tail`）

### 3. 剪贴板内容不同步

- 确保设备已连接（图标为绿色）
- 检查是否触发了防回环机制
- 重启客户端程序

### 4. iOS 快捷指令报 401 错误

- 检查快捷指令中的 Token 是否正确
- 确认 Worker 的 AUTH_TOKEN 已设置

## 限制

- 单文件大小：100 MB
文件保存时长：24 小时
- iOS 端：仅支持文本同步
- 网络要求：需访问 Cloudflare

## 开发路线图

- [ ] Phase 1: 云端基建 ✅
- [ ] Phase 2: 桌面客户端 MVP ✅
- [ ] Phase 3: 文件功能集成 🚧
- [ ] Phase 4: 体验优化
- [ ] Phase 5: 测试与发布

## 许可证

MIT License

## 致谢

- Cloudflare Workers & Durable Objects
- golang.design/x/clipboard
- gorilla/websocket
- getlantern/systray
