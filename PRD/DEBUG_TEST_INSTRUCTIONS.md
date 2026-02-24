# 剪切板同步调试测试说明

## 📋 测试目标
确定为什么 Windows/iPhone → Mac 的剪切板同步不工作

## ✅ 已完成的准备工作
1. ✅ 确认 device_id 不重复
2. ✅ 添加详细调试日志
3. ✅ 编译调试版本客户端

## 🧪 测试步骤

### 步骤 1: 启动 Mac 客户端

在终端运行:
```bash
cd /Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge
./clipbridge-debug
```

**预期看到的启动日志**:
```
🚀 ClipBridge starting...
📝 Config loaded: Device=my_device, Server=wss://clipbridge.yfyf.fun/ws
📋 Clipboard monitor started
🎯 Tray initialized, starting services...
✅ WebSocket connected to wss://clipbridge.yfyf.fun/ws
✅ Connected to server
```

### 步骤 2: 在 Windows 上复制文本

1. 在 Windows 上打开任意文本编辑器
2. 复制一段独特的文本,例如: `TEST_FROM_WINDOWS_2026`
3. 等待 2-3 秒

### 步骤 3: 观察 Mac 终端日志

**场景 A: 如果收到消息 (应该看到)**:
```
📨 [RECEIVE] Message received: type=sync, sender=windows_device, timestamp=1738467xxx
🔍 [RECEIVE] Current device_id=my_device, message sender=windows_device
✅ [RECEIVE] Processing message from different device
📝 [RECEIVE] Text sync message: 23 bytes, calling clipMonitor.Write()
📝 [WRITE] Writing to clipboard: length=23 bytes, hash=a1b2c3d4
✍️ [WRITE] Completed. lastWriteHash updated to: a1b2c3d4
✅ [RECEIVE] Synced text: 23 bytes
```

**之后会看到 (monitorLoop 检测到剪切板变化)**:
```
🔍 [CHECK] Text detected: length=23 bytes, current_hash=a1b2c3d4, last_hash=a1b2c3d4
⏭️ [CHECK] Text hash matches lastWriteHash, skipping (anti-loop)
```

✅ **这是正常的!** 防回环机制应该阻止重复触发。

**场景 B: 如果根本没收到消息 (问题所在)**:
```
(没有任何 [RECEIVE] 日志)
```

❌ **这说明**: WebSocket 连接或服务器广播有问题

**场景 C: 收到消息但 sender_id 相同**:
```
📨 [RECEIVE] Message received: type=sync, sender=my_device, timestamp=1738467xxx
🔍 [RECEIVE] Current device_id=my_device, message sender=my_device
⏭️ [RECEIVE] Ignoring message from self (sender_id matches device_id)
```

❌ **这说明**: Windows 客户端的 device_id 配置错误!

### 步骤 4: 检查 Mac 剪切板

在终端运行:
```bash
pbpaste
```

**预期结果**:
- ✅ 如果显示 `TEST_FROM_WINDOWS_2026` → 同步成功!
- ❌ 如果显示其他内容 → `clipboard.Write()` 失败或被覆盖

## 🔍 日志分析指南

### 关键日志标签说明

| 标签 | 位置 | 含义 |
|------|------|------|
| `[RECEIVE]` | main.go | WebSocket 消息接收和处理 |
| `[WRITE]` | monitor.go | 写入剪切板操作 |
| `[CHECK]` | monitor.go | 定期检查剪切板变化 (500ms) |

### 正常的日志流程

**完整的同步流程应该是**:
```
1. Windows 复制 → Windows 客户端检测到变化
2. Windows 发送 WebSocket 消息到服务器
3. 服务器广播到 Mac
4. Mac 收到消息 [RECEIVE]
5. Mac 调用 Write() [WRITE]
6. Mac 的 monitorLoop 检测到变化 [CHECK]
7. 防回环机制阻止重复触发 [CHECK] ⏭️
```

## 📊 问题判断矩阵

| 日志现象 | 问题原因 | 下一步 |
|---------|---------|--------|
| 没有 [RECEIVE] 日志 | WebSocket 未收到消息 | 检查服务器日志,检查网络 |
| [RECEIVE] 但 sender_id 相同 | Windows device_id 配置错误 | 修改 Windows config.json |
| [RECEIVE] + [WRITE] 但 pbpaste 无变化 | clipboard.Write() 失败 | 检查 macOS 权限,查看是否有错误日志 |
| [RECEIVE] + [WRITE] + [CHECK] 全有 | 正常工作! | 问题可能在其他地方 |

## 🎯 测试 iPhone → Mac (可选)

如果想测试 iPhone:

1. 在 iPhone 上复制文本: `TEST_FROM_IPHONE_2026`
2. 运行 "ClipBridge Send" 快捷指令
3. 观察 Mac 日志

**预期**: 应该看到相同的 `[RECEIVE]` 日志

## 📝 收集日志

请将完整的日志复制保存,特别是:
1. 启动时的日志
2. Windows 复制后的 3-5 秒内的日志
3. 执行 `pbpaste` 的输出

## ⚠️ 注意事项

1. **不要在测试期间在 Mac 上手动复制其他内容**  
   这会干扰测试结果

2. **Windows 客户端也要运行**  
   确保 Windows 上的 ClipBridge 正在运行

3. **观察托盘图标颜色**  
   🟢 绿色 = 已连接  
   🔴 红色 = 未连接

4. **如果看不到日志**  
   确保你运行的是 `./clipbridge-debug` 而不是其他版本

---

**准备就绪!** 现在可以开始测试了 🚀
