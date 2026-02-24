# ClipBridge 部署指南

完整的部署和配置教程

## 目录

1. [云端部署](#1-云端部署)
2. [客户端配置](#2-客户端配置)
3. [iOS 配置](#3-ios-配置)
4. [验证测试](#4-验证测试)
5. [常见问题](#5-常见问题)

---

## 1. 云端部署

### 1.1 准备工作

#### 注册 Cloudflare 账号
1. 访问 [Cloudflare](https://dash.cloudflare.com/sign-up)
2. 注册免费账号
3. 验证邮箱

#### 安装 Wrangler CLI
```bash
npm install -g wrangler
```

验证安装：
```bash
wrangler --version
```

#### 登录 Cloudflare
```bash
wrangler login
```
这将打开浏览器进行授权，点击「允许」即可。

---

### 1.2 创建 R2 Bucket

```bash
wrangler r2 bucket create clipbridge-files
```

成功输出：
```
✅ Created bucket clipbridge-files
```

---

### 1.3 配置生命周期规则

1. 登录 [Cloudflare Dashboard](https://dash.cloudflare.com/)
2. 左侧菜单选择 **R2**
3. 点击刚创建的 `clipbridge-files`
4. 进入 **Settings** 标签
5. 找到 **Lifecycle Rules**，点击 **Add Rule**
6. 配置如下：
   - **Rule name**: `auto-delete-24h`
   - **Delete objects after**: `1` day
   - **Apply to prefix**: 留空（应用到所有对象）
7. 点击 **Add Rule**

---

### 1.4 生成认证 Token

```bash
openssl rand -hex 16
```

示例输出：
```
a3f8b9c2d5e6f7a8b9c0d1e2f3a4b5c6
```

**请妥善保存此 Token，后续配置需要使用！**

---

### 1.5 部署 Worker

```bash
cd /Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/cloudflare
wrangler deploy
```

成功输出：
```
✅ Successfully deployed clipbridge-worker
   https://clipbridge-worker.your-subdomain.workers.dev
```

**记录下你的 Worker URL！**

---

### 1.6 配置 AUTH_TOKEN

1. 在 Cloudflare Dashboard 中，进入 **Workers & Pages**
2. 点击你的 Worker: `clipbridge-worker`
3. 进入 **Settings** 标签
4. 找到 **Variables**
5. 点击 **Add variable**
6. 配置：
   - **Variable name**: `AUTH_TOKEN`
   - **Value**: 粘贴之前生成的 Token
   - **Type**: 勾选 **Encrypt**
7. 点击 **Save and Deploy**

---

### 1.7 验证部署

#### 测试未授权访问
```bash
curl https://clipbridge-worker.your-subdomain.workers.dev/health
```

预期输出：
```json
{"error":"Unauthorized","code":"MISSING_TOKEN"}
```

#### 测试授权访问
```bash
curl -H "Authorization: Bearer YOUR_TOKEN" \
     https://clipbridge-worker.your-subdomain.workers.dev/health
```

预期输出：
```json
{"status":"ok","timestamp":1706789012345}
```

---

## 2. 客户端配置

### 2.1 准备配置文件

```bash
cd /Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge
cp config.json.example config.json
```

### 2.2 编辑配置

编辑 `config.json`：

```json
{
  "server_url": "wss://clipbridge-worker.your-subdomain.workers.dev/ws",
  "token": "a3f8b9c2d5e6f7a8b9c0d1e2f3a4b5c6",
  "device_id": "macbook_pro"
}
```

**配置说明**:
- `server_url`: Worker URL，将 `https://` 替换为 `wss://`，并添加 `/ws` 路径
- `token`: 之前生成的 AUTH_TOKEN
- `device_id`: 设备唯一标识，建议使用易识别的名称

### 2.3 安装 Go 依赖

```bash
go mod download
```

### 2.4 运行客户端

#### macOS / Linux
```bash
go run client/main.go
```

#### Windows
```bash
go run client/main.go
```

### 2.5 验证运行

成功输出示例：
```
🚀 ClipBridge starting...
📝 Config loaded: Device=macbook_pro, Server=wss://...
📋 Clipboard monitor started
✅ WebSocket connected to wss://...
🟢 Status: Online
```

查看系统托盘，应该出现 ClipBridge 图标（绿色表示已连接）。

---

### 2.6 编译可执行文件（可选）

如果不想每次都运行 `go run`，可以编译成可执行文件：

```bash
# macOS Intel
GOOS=darwin GOARCH=amd64 go build -o clipbridge client/main.go

# macOS Apple Silicon
GOOS=darwin GOARCH=arm64 go build -o clipbridge client/main.go

# Windows
GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui" -o clipbridge.exe client/main.go
```

然后直接运行 `./clipbridge` 或 `clipbridge.exe`。

---

## 3. iOS 配置

详细步骤请查看 [ios/README.md](ios/README.md)

### 快速步骤

1. 创建「ClipBridge Send」快捷指令
2. 创建「ClipBridge Get」快捷指令
3. 在快捷指令中配置：
   - Server URL: `https://clipbridge-worker.your-subdomain.workers.dev`
   - Token: 你的 AUTH_TOKEN
   - Device ID: `iphone_14`（或其他标识）

---

## 4. 验证测试

### 4.1 文本同步测试

1. 在 macOS 上复制一段文本
2. 查看终端日志，应显示:
   ```
   📋 Clipboard changed: text (XX bytes)
   ✅ Text synced to server
   ```
3. 在 Windows 上自动接收并写入剪贴板
4. 粘贴验证（Ctrl+V 或 Cmd+V）

### 4.2 图片同步测试

1. 截图或复制一张图片
2. 查看日志:
   ```
   📋 Clipboard changed: image (XXXX bytes)
   🟡 Uploading...
   ✅ Image uploaded: https://...
   ```
3. 在另一台设备自动接收
4. 粘贴到聊天应用或图片编辑器

### 4.3 断线重连测试

1. 断开网络
2. 托盘图标变红，日志显示:
   ```
   ❌ Read error: ...
   🔴 Status: Offline
   🔄 Reconnecting in 1 seconds...
   ```
3. 恢复网络
4. 自动重连，图标变绿:
   ```
   ✅ Reconnected successfully
   🟢 Status: Online
   ```

### 4.4 iOS 同步测试

1. 在桌面端复制文本
2. 在 iOS 上运行「ClipBridge Get」快捷指令
3. 粘贴验证

4. 在 iOS 上复制文本
5. 运行「ClipBridge Send」快捷指令
6. 在桌面端自动接收

---

## 5. 常见问题

### Q1: 托盘图标一直显示红色

**可能原因**:
- Token 配置错误
- Worker 未正确部署
- 网络无法访问 Cloudflare

**解决方案**:
1. 检查 `config.json` 中的 `token` 是否与 Worker 的 AUTH_TOKEN 一致
2. 在浏览器访问 Worker URL，确认返回 401（说明 Worker 正常）
3. 如果在中国大陆，可能需要配置代理

---

### Q2: 文件上传失败

**可能原因**:
- 文件超过 100MB
- R2 Bucket 未正确绑定
- 网络超时

**解决方案**:
1. 确认文件大小 < 100MB
2. 在 Worker 设置中检查 R2 绑定
3. 查看 Worker 日志: `wrangler tail`

---

### Q3: 剪贴板内容循环同步

**可能原因**:
- 防回环机制失效
- 多个客户端使用相同的 `device_id`

**解决方案**:
1. 确保每台设备的 `device_id` 唯一
2. 重启客户端程序

---

### Q4: iOS 快捷指令报错 "Unauthorized"

**可能原因**:
- Token 填写错误
- Token 格式有误（包含多余空格）

**解决方案**:
1. 重新复制 Token（避免首尾空格）
2. 确认快捷指令中的 `Authorization` Header 格式为: `Bearer <token>`

---

### Q5: 图片粘贴失败

**可能原因**:
- 图片格式不支持
- 剪贴板写入失败

**解决方案**:
1. 查看终端日志排查错误
2. 尝试重启客户端
3. 确认 `golang.design/x/clipboard` 库在当前系统上工作正常

---

## 6. 进阶配置

### 6.1 开机自启动

#### macOS
创建 LaunchAgent:

```bash
cat > ~/Library/LaunchAgents/com.clipbridge.plist << EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.clipbridge</string>
    <key>ProgramArguments</key>
    <array>
        <string>/path/to/clipbridge</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
</dict>
</plist>
EOF

launchctl load ~/Library/LaunchAgents/com.clipbridge.plist
```

#### Windows
1. 按 `Win + R`，输入 `shell:startup`
2. 在打开的文件夹中创建快捷方式，指向 `clipbridge.exe`

---

### 6.2 查看 Worker 日志

```bash
cd cloudflare
wrangler tail
```

实时查看所有请求和错误信息。

---

### 6.3 更新 Worker

修改代码后重新部署：

```bash
cd cloudflare
wrangler deploy
```

---

### 6.4 调整生命周期

如果希望文件保留时间更短（节省存储空间）：

1. 登录 Cloudflare Dashboard
2. R2 → `clipbridge-files` → Settings → Lifecycle Rules
3. 编辑规则，将 `1 day` 改为 `12 hours` 或其他值

---

## 7. 性能优化建议

### 7.1 网络优化
- 在中国大陆使用时，可配置 Cloudflare CDN 加速
- 使用代理提高连接稳定性

### 7.2 存储优化
- 定期清理 R2 临时文件
- 调整生命周期为 12 小时（如果文件同步频繁）

### 7.3 客户端优化
- 大文件（> 10MB）同步时可以增加上传超时时间
- 减少剪贴板检测频率（如果 CPU 占用过高）

---

## 8. 安全建议

### 8.1 Token 管理
- 定期更换 Token（建议每 90 天）
- 不要将 Token 分享给他人
- 配置文件权限设置为 600（仅所有者可读写）

### 8.2 数据隐私
- 敏感内容不要同步（如密码）
- 定期清空云端缓存
- 使用强 Token（至少 32 位）

---

## 9. 卸载指南

### 9.1 删除客户端
```bash
# macOS
rm -rf ~/Library/LaunchAgents/com.clipbridge.plist
rm /path/to/clipbridge
rm /path/to/config.json

# Windows
# 删除开机自启动快捷方式
# 删除 clipbridge.exe 和 config.json
```

### 9.2 删除云端服务
```bash
# 删除 Worker
wrangler delete clipbridge-worker

# 删除 R2 Bucket
wrangler r2 bucket delete clipbridge-files
```

---

**部署完成！享受跨平台剪贴板同步的便利吧！** 🎉
