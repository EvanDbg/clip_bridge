# ClipBridge 剪切板同步问题调查报告

**日期**: 2026-02-02  
**问题描述**: Mac 可以将剪切板内容同步到 Windows 和 iPhone,但 Windows 和 iPhone 更新剪切板后,数据无法同步回 Mac

---

## 1. 问题现象

### 1.1 正常工作的场景
✅ Mac → Windows: 正常同步  
✅ Mac → iPhone: 正常同步

### 1.2 不正常的场景
❌ Windows → Mac: **无法同步**  
❌ iPhone → Mac: **无法同步**

---

## 2. 系统架构分析

### 2.1 整体架构
```
┌─────────┐     WebSocket      ┌──────────────────┐     WebSocket     ┌─────────┐
│   Mac   │ ←─────────────────→ │ Cloudflare Worker │ ←────────────────→ │ Windows │
│ Client  │                     │  Durable Object  │                    │ Client  │
└─────────┘                     └──────────────────┘                    └─────────┘
                                        ↑
                                        │ HTTP (POST/GET)
                                        ↓
                                  ┌──────────┐
                                  │  iPhone  │
                                  │ Shortcut │
                                  └──────────┘
```

### 2.2 关键组件

#### 2.2.1 客户端 (Mac/Windows)
- **文件**: [`client/clipboard/monitor.go`](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/clipboard/monitor.go)
- **功能**: 
  - 监控本地剪切板变化 (500ms 轮询)
  - 通过 WebSocket 发送变化到服务器
  - 接收服务器推送的剪切板更新
  - 写入剪切板 (带防回环机制)

#### 2.2.2 WebSocket 客户端
- **文件**: [`client/websocket/client.go`](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/websocket/client.go)
- **功能**:
  - 维持与服务器的 WebSocket 连接
  - 发送/接收消息
  - 断线重连 (指数退避)

#### 2.2.3 服务器端
- **文件**: [`cloudflare/durable-object.js`](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/cloudflare/durable-object.js)
- **功能**:
  - 维护所有设备的 WebSocket 连接
  - 广播消息到其他设备
  - 存储最新剪切板内容

#### 2.2.4 iOS 快捷指令
- **文档**: [`ios/README.md`](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/ios/README.md)
- **功能**:
  - 通过 HTTP POST 发送剪切板内容
  - 通过 HTTP GET 获取剪切板内容
  - **限制**: 无法维持 WebSocket 连接,需手动触发

---

## 3. 核心工作流程分析

### 3.1 正常的发送流程 (Mac → Windows/iPhone)

#### 步骤 1: Mac 检测到剪切板变化
```go
// client/clipboard/monitor.go:83-95 (monitorLoop)
func (m *Monitor) monitorLoop() {
    ticker := time.NewTicker(500 * time.Millisecond)
    for {
        select {
        case <-ticker.C:
            m.checkClipboard()  // 每500ms检查一次
        }
    }
}
```

#### 步骤 2: 计算哈希并检测是否为新内容
```go
// client/clipboard/monitor.go:118-124
text := string(textData)
hash := utils.HashContent(text)

// 防回环：忽略自己写入的内容
if hash == m.lastWriteHash {
    return
}
m.lastWriteHash = hash
```

#### 步骤 3: 触发 onChange 回调
```go
// client/main.go:90-110
clipMonitor.OnChange(func(text string) {
    err := ws.Send(websocket.Message{
        Type:    "sync",
        Content: text,
    })
})
```

#### 步骤 4: WebSocket 发送到服务器
```go
// client/websocket/client.go:103-115
func (c *Client) Send(msg Message) error {
    msg.SenderID = c.deviceID  // 设置发送者ID
    msg.Timestamp = time.Now().Unix()
    return c.conn.WriteJSON(msg)
}
```

#### 步骤 5: 服务器广播到其他设备
```javascript
// cloudflare/durable-object.js:131-141
case 'sync':
    msg.sender_id = senderDeviceId;
    this.lastClip = msg;
    await this.state.storage.put('lastClip', msg);
    this.broadcast(msg, senderDeviceId);  // 广播给其他设备
    break;
```

#### 步骤 6: Windows 客户端接收消息
```go
// client/main.go:55-78 (OnMessage回调)
ws.OnMessage(func(msg websocket.Message) {
    // 忽略自己发送的消息
    if msg.SenderID == cfg.DeviceID {
        return
    }
    
    switch msg.Type {
    case "sync":
        if msg.Content != "" {
            clipMonitor.Write(msg.Content)  // 写入剪切板
        }
    }
})
```

#### 步骤 7: Windows 写入到本地剪切板
```go
// client/clipboard/monitor.go:62-66
func (m *Monitor) Write(text string) {
    m.lastWriteHash = utils.HashContent(text)  // 记录哈希,防止回环
    clipboard.Write(clipboard.FmtText, []byte(text))
}
```

✅ **这个流程工作正常!**

---

### 3.2 问题流程分析 (Windows → Mac 不工作)

理论上应该遵循相同的流程:

1. ✅ Windows 检测到剪切板变化 (每 500ms)
2. ✅ 计算哈希,确认是新内容
3. ✅ 触发 onChange 回调
4. ✅ WebSocket 发送到服务器
5. ✅ 服务器广播到 Mac
6. ❓ **Mac 客户端接收消息后写入剪切板**
7. ❓ **Mac 检测到剪切板变化,但被防回环机制阻止?**

---

## 4. 可能的问题原因

### 4.1 主要怀疑: 防回环机制的问题 ⭐⭐⭐⭐⭐

#### 问题描述
在 [`client/clipboard/monitor.go:122-124`](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/clipboard/monitor.go#L122-L124) 中:

```go
// 防回环：忽略自己写入的内容
if hash == m.lastWriteHash {
    return
}
```

**潜在问题场景**:
1. Mac 收到来自 Windows 的消息
2. Mac 调用 `clipMonitor.Write(msg.Content)` 写入剪切板
3. `Write` 方法更新 `m.lastWriteHash = utils.HashContent(text)`
4. 500ms 后,`monitorLoop` 检测到剪切板变化
5. 计算新哈希,发现 `hash == m.lastWriteHash`
6. **被防回环机制拦截,不再触发 onChange**

✅ **这是正确的行为!** 防回环机制应该阻止这种情况!

#### 等等... 那为什么 Mac → Windows 工作正常?

让我重新审视工作流程:

**Mac → Windows 工作流程:**
1. Mac 用户手动复制内容
2. Mac 检测到剪切板变化,哈希 = H1
3. Mac 的 `lastWriteHash` 初始为空或不同,触发 onChange
4. Mac 通过 WebSocket 发送到服务器 (sender_id = "mac")
5. 服务器广播到 Windows (包含 sender_id = "mac")
6. Windows 收到消息,检查 `msg.SenderID != "windows"`,执行 `Write()`
7. Windows 更新 `lastWriteHash = H1`
8. Windows 的 `monitorLoop` 检测到变化,计算哈希 = H1
9. 匹配 `lastWriteHash`,**被正确阻止**

**Windows → Mac 工作流程:**
1. Windows 用户手动复制内容
2. Windows 检测到剪切板变化,哈希 = H2
3. Windows 通过 WebSocket 发送到服务器 (sender_id = "windows")
4. 服务器广播到 Mac (包含 sender_id = "windows")
5. Mac 收到消息,检查 `msg.SenderID != "mac"`,执行 `Write()`
6. Mac 更新 `lastWriteHash = H2`
7. Mac 的 `monitorLoop` 检测到变化,计算哈希 = H2
8. 匹配 `lastWriteHash`,**被正确阻止**

**结论**: 防回环机制在两个方向上都应该正常工作!

---

### 4.2 可能原因 2: sender_id 过滤逻辑问题 ⭐⭐⭐⭐

在 [`client/main.go:58-61`](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/main.go#L58-L61):

```go
// 忽略自己发送的消息
if msg.SenderID == cfg.DeviceID {
    return
}
```

**可能的问题**:
- 如果 Windows 的 `device_id` 在 `config.json` 中配置错误
- 或者 Mac 的 `device_id` 与 Windows 相同
- 导致 Mac 错误地过滤掉来自 Windows 的消息

**验证方法**:
检查 Mac 和 Windows 的 `config.json`,确保 `device_id` 不同

---

### 4.3 可能原因 3: WebSocket 连接问题 ⭐⭐⭐

**可能的问题**:
- Mac 客户端的 WebSocket 连接实际上已断开
- 但 `onDisconnect` 回调未被触发
- 导致托盘图标显示绿色 (已连接),但实际无法接收消息

**验证方法**:
1. 在 Mac 上查看日志,确认是否收到 `📨 Received message` 日志
2. 检查服务器端日志,确认 Mac 是否在连接池中

---

### 4.4 可能原因 4: 剪切板写入失败 (macOS 特定) ⭐⭐⭐

**可能的问题**:
- `golang.design/x/clipboard` 库在 macOS 上的写入操作失败
- 但没有返回错误,导致看起来写入成功
- 实际上剪切板内容未更新

在 [`client/clipboard/monitor.go:68-73`](file:///Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/client/clipboard/monitor.go#L68-L73):

```go
func (m *Monitor) WriteImage(data []byte) {
    m.lastWriteHash = utils.HashBytes(data)
    clipboard.Write(clipboard.FmtImage, data)  // 没有检查返回值!
    log.Println("✍️ Wrote image to clipboard (", len(data), "bytes )")
}
```

**注意**: `Write` 方法没有检查 `clipboard.Write()` 的返回值或错误!

---

### 4.5 可能原因 5: iPhone HTTP 接口问题 ⭐⭐

iPhone 使用 HTTP POST 接口发送内容:

```javascript
// cloudflare/durable-object.js:38-56
if (url.pathname === '/clip' && request.method === 'POST') {
    const data = await request.json();
    const msg = {
        type: 'sync',
        sender_id: data.device_id || 'ios_device',
        timestamp: Date.now(),
        content: data.content
    };
    
    this.lastClip = msg;
    await this.state.storage.put('lastClip', msg);
    
    // 广播给所有连接的设备
    this.broadcast(msg, msg.sender_id);
}
```

**可能的问题**:
- `broadcast` 方法只广播给 WebSocket 连接的设备
- 如果 Mac 的 WebSocket 连接有问题,就收不到广播

---

## 5. 问题诊断计划

### 5.1 步骤 1: 检查配置文件 (优先级: ⭐⭐⭐⭐⭐)

**目标**: 确认 Mac 和 Windows 的 `device_id` 不重复

**操作**:
1. 查看 Mac 上的 `config.json`:
   ```bash
   cat /Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/config.json
   ```
2. 查看 Windows 上的 `config.json`
3. 确认两者的 `device_id` 字段不同

**预期结果**:
- Mac: `"device_id": "mac_evan"`
- Windows: `"device_id": "windows_evan"`

**如果相同** → 这就是问题根源!

---

### 5.2 步骤 2: 启用详细日志 (优先级: ⭐⭐⭐⭐⭐)

**目标**: 在 Mac 上观察是否收到来自 Windows 的消息

**操作**:
1. 在 Mac 上重启 ClipBridge 客户端
2. 在 Windows 上复制一段文本
3. 立即查看 Mac 的终端日志

**预期看到的日志**:
```
📨 Received message: type=sync, sender=windows_evan
✅ Synced text: 123 bytes
✍️ Wrote text to clipboard ( 123 bytes )
```

**如果没有看到** → WebSocket 连接或服务器广播有问题

**如果看到了但剪切板没变化** → `clipboard.Write()` 失败

---

### 5.3 步骤 3: 检查 WebSocket 连接状态 (优先级: ⭐⭐⭐⭐)

**目标**: 确认 Mac 是否真正连接到服务器

**操作**:
1. 在服务器端查看日志:
   ```bash
   wrangler tail
   ```
2. 观察 Mac 连接时的日志:
   ```
   Device mac_evan connected. Total connections: 2
   ```
3. 发送心跳时的日志
4. 广播消息时的日志:
   ```
   Broadcast message to 1 devices (excluded: windows_evan)
   ```

**如果看不到 Mac 的 device_id** → 连接问题  
**如果广播数量为 0** → 连接池问题

---

### 5.4 步骤 4: 测试剪切板写入 (优先级: ⭐⭐⭐)

**目标**: 确认 `clipboard.Write()` 在 Mac 上是否正常工作

**操作**:
1. 在 `client/clipboard/monitor.go` 的 `Write` 方法中添加错误处理:
   ```go
   func (m *Monitor) Write(text string) {
       m.lastWriteHash = utils.HashContent(text)
       err := clipboard.Write(clipboard.FmtText, []byte(text))
       if err != nil {
           log.Println("❌ Failed to write clipboard:", err)
       } else {
           log.Println("✍️ Wrote text to clipboard (", len(text), "bytes )")
       }
   }
   ```
2. 重新编译并运行
3. 观察是否有错误日志

**注意**: 需要检查 `golang.design/x/clipboard` 的 API 文档,确认 `Write` 方法是否返回错误

---

### 5.5 步骤 5: 检查防回环逻辑 (优先级: ⭐⭐)

**目标**: 确认防回环机制是否误杀了合法的剪切板更新

**操作**:
1. 在 `checkClipboard` 方法中添加详细日志:
   ```go
   func (m *Monitor) checkClipboard() {
       textData := clipboard.Read(clipboard.FmtText)
       if len(textData) == 0 {
           return
       }
       
       text := string(textData)
       hash := utils.HashContent(text)
       
       log.Printf("🔍 Clipboard check: current_hash=%s, last_hash=%s", hash[:8], m.lastWriteHash[:8])
       
       if hash == m.lastWriteHash {
           log.Println("⏭️ Skipped: same as last write (anti-loop)")
           return
       }
       
       m.lastWriteHash = hash
       if m.onChange != nil {
           log.Println("🚀 Triggering onChange callback")
           m.onChange(text)
       }
   }
   ```

---

### 5.6 步骤 6: 测试 iPhone → Mac 同步 (优先级: ⭐⭐⭐)

**目标**: 确认 HTTP 接口广播是否正常

**操作**:
1. 在 iPhone 上运行 "ClipBridge Send" 快捷指令
2. 观察服务器日志中的广播信息
3. 观察 Mac 客户端是否收到消息

**如果 Mac 收不到** → HTTP POST 的广播逻辑有问题

---

## 6. 建议的修复方案 (待确认问题原因后制定)

### 6.1 如果是 device_id 重复问题

**修复方案**:
1. 修改 Windows 或 Mac 的 `config.json`
2. 确保每个设备有唯一的 `device_id`
3. 重启客户端

---

### 6.2 如果是 clipboard.Write() 错误未处理

**修复方案**:
1. 检查 `golang.design/x/clipboard` 的 API
2. 添加错误处理和日志
3. 可能需要在主线程调用 `clipboard.Write()`

**参考代码**:
```go
func (m *Monitor) Write(text string) error {
    m.lastWriteHash = utils.HashContent(text)
    
    // 添加错误处理
    if err := clipboard.Write(clipboard.FmtText, []byte(text)); err != nil {
        log.Println("❌ Failed to write clipboard:", err)
        return err
    }
    
    log.Println("✍️ Wrote text to clipboard (", len(text), "bytes )")
    return nil
}
```

---

### 6.3 如果是 WebSocket 连接问题

**修复方案**:
1. 增强连接状态检测
2. 定期发送 ping 消息并检查响应
3. 在托盘图标上显示更准确的连接状态

---

### 6.4 如果是防回环机制过于激进

**修复方案**:
1. 区分 "本地用户操作" 和 "远程同步写入"
2. 只对远程写入设置防回环标记
3. 添加时间戳判断,避免长时间的哈希碰撞

**参考逻辑**:
```go
type Monitor struct {
    lastWriteHash      string
    lastWriteTime      time.Time
    lastRemoteWriteHash string  // 新增:专门记录远程写入
}

func (m *Monitor) WriteFromRemote(text string) {
    hash := utils.HashContent(text)
    m.lastRemoteWriteHash = hash  // 只记录远程写入的哈希
    m.lastWriteTime = time.Now()
    clipboard.Write(clipboard.FmtText, []byte(text))
}

func (m *Monitor) checkClipboard() {
    text := string(clipboard.Read(clipboard.FmtText))
    hash := utils.HashContent(text)
    
    // 如果是远程刚写入的内容,跳过
    if hash == m.lastRemoteWriteHash && time.Since(m.lastWriteTime) < 2*time.Second {
        return
    }
    
    // 如果是本地用户新复制的内容,触发同步
    if m.onChange != nil {
        m.onChange(text)
    }
}
```

---

## 7. 后续建议

### 7.1 改进日志系统
1. 添加日志级别 (DEBUG/INFO/WARN/ERROR)
2. 在关键路径添加结构化日志
3. 支持日志文件持久化

### 7.2 添加测试用例
1. 单元测试: 防回环逻辑
2. 集成测试: Mac ↔ Windows 双向同步
3. 端到端测试: 多设备同步场景

### 7.3 改进错误处理
1. 所有 `clipboard.Write()` 调用添加错误检查
2. 网络错误重试机制
3. 用户友好的错误提示

---

## 8. 总结

### 最可能的问题原因 (按概率排序)

1. **⭐⭐⭐⭐⭐ device_id 重复或配置错误**  
   → 立即检查 `config.json`

2. **⭐⭐⭐⭐ clipboard.Write() 在 macOS 上失败且未处理错误**  
   → 添加错误日志验证

3. **⭐⭐⭐⭐ WebSocket 连接实际已断开但状态显示错误**  
   → 检查服务器日志和客户端日志

4. **⭐⭐⭐ 防回环机制误杀 (可能性较低,因为 Mac → Windows 工作正常)**  
   → 添加详细日志确认

5. **⭐⭐ HTTP 广播到 WebSocket 设备的逻辑问题**  
   → 测试 iPhone → Mac 场景

### 下一步行动

1. **立即执行**: 检查配置文件中的 `device_id`
2. **添加日志**: 在 Mac 客户端添加详细日志
3. **观察日志**: Windows → Mac 同步时的完整日志链路
4. **根据日志确定问题**: 制定具体修复方案

---

**报告完成时间**: 2026-02-02 10:07  
**调查人员**: Antigravity AI  
**状态**: 待用户确认诊断计划并执行
