# ClipBridge iOS 快捷指令

由于 iOS 快捷指令无法维持 WebSocket 长连接，iOS 端采用 HTTP 接口进行同步。

## 快捷指令列表

1. **ClipBridge Send** - 发送剪贴板内容到云端
2. **ClipBridge Get** - 从云端获取最新内容

## 安装步骤

### 1. ClipBridge Send

**功能**: 将 iOS 剪贴板内容发送到云端，供其他设备获取

**创建步骤**:

1. 打开「快捷指令」App
2. 点击右上角 `+` 创建新快捷指令
3. 添加以下操作：

#### 操作 1: 获取剪贴板
- 搜索并添加「获取剪贴板」操作

#### 操作 2: 设置变量 - Server URL
- 添加「文本」操作
- 输入: `https://clipbridge.yfyf.fun`
- 将结果存储为变量 `ServerURL`

#### 操作 3: 设置变量 - Token
- 添加「文本」操作
- 输入: `db9428507db2c65c798fba2054c950a0`
- 将结果存储为变量 `Token`

#### 操作 4: 设置变量 - Device ID
- 添加「文本」操作
- 输入: `iphone`（或你的设备名）
- 将结果存储为变量 `DeviceID`

#### 操作 5: 构建 JSON
- 添加「词典」操作
- 添加两个键值对：
  - `content`: 变量「剪贴板」
  - `device_id`: 变量「DeviceID」

#### 操作 6: 发送 HTTP 请求
- 添加「获取 URL 内容」操作
- URL: 变量「ServerURL」+ `/clip`
- 方法: `POST`
- Headers:
  - `Authorization`: `Bearer ` + 变量「Token」
  - `Content-Type`: `application/json`
- 请求体: 变量「词典」(JSON 格式)

#### 操作 7: 显示通知
- 添加「显示通知」操作
- 内容: `已同步到云端`

**完整流程示例**:
```
获取剪贴板
↓
设置 ServerURL = "https://..."
设置 Token = "xxx"
设置 DeviceID = "iphone_14"
↓
构建词典:
  content: 剪贴板
  device_id: DeviceID
↓
获取 URL 内容:
  URL: ServerURL/clip
  方法: POST
  Headers: Authorization, Content-Type
  请求体: 词典
↓
显示通知: "已同步到云端"
```

---

### 2. ClipBridge Get

**功能**: 从云端获取最新剪贴板内容

**创建步骤**:

1. 打开「快捷指令」App
2. 点击右上角 `+` 创建新快捷指令
3. 添加以下操作：

#### 操作 1: 设置变量 - Server URL
- 添加「文本」操作
- 输入: `https://clipbridge.yfyf.fun`
- 将结果存储为变量 `ServerURL`

#### 操作 2: 设置变量 - Token
- 添加「文本」操作
- 输入: `db9428507db2c65c798fba2054c950a0`
- 将结果存储为变量 `Token`

#### 操作 3: 发送 HTTP 请求
- 添加「获取 URL 内容」操作
- URL: 变量「ServerURL」+ `/clip`
- 方法: `GET`
- Headers:
  - `Authorization`: `Bearer ` + 变量「Token」

#### 操作 4: 从 JSON 获取值
- 添加「从输入获取词典值」操作
- 键: `content`

#### 操作 5: 复制到剪贴板
- 添加「拷贝到剪贴板」操作
- 内容: 上一步的结果

#### 操作 6: 显示通知
- 添加「显示通知」操作
- 内容: `已获取云端内容`

**完整流程示例**:
```
设置 ServerURL = "https://..."
设置 Token = "xxx"
↓
获取 URL 内容:
  URL: ServerURL/clip
  方法: GET
  Headers: Authorization
↓
从 JSON 获取 "content" 值
↓
拷贝到剪贴板
↓
显示通知: "已获取云端内容"
```

---

## 快捷使用技巧

### 添加到主屏幕
1. 长按快捷指令
2. 选择「详细信息」
3. 选择「添加到主屏幕」
4. 自定义图标和名称

### 添加到共享表单
1. 在快捷指令详细信息中
2. 开启「在共享表单中显示」
3. 选择接受的内容类型: 文本

### 自动化触发（高级）
1. 打开「自动化」标签
2. 创建个人自动化
3. 触发条件: 连接特定 Wi-Fi / 到达特定位置
4. 操作: 运行「ClipBridge Get」

---

## 配置说明

### 修改服务器地址
1. 打开快捷指令编辑
2. 找到「文本」操作（ServerURL）
3. 修改为你的 Worker URL

### 修改 Token
1. 打开快捷指令编辑
2. 找到「文本」操作（Token）
3. 修改为你的 AUTH_TOKEN

### 修改设备 ID
1. 打开快捷指令编辑（仅 Send 快捷指令）
2. 找到「文本」操作（DeviceID）
3. 修改为唯一的设备标识

---

## 常见问题

### Q: 快捷指令报 401 错误
A: 检查 Token 是否正确配置，确保与 Worker 的 AUTH_TOKEN 一致

### Q: 没有获取到内容（204 状态）
A: 云端当前没有剪贴板内容，先在其他设备复制内容或运行 Send 快捷指令

### Q: 可以自动同步吗？
A: iOS 快捷指令无法实现自动同步，需要手动运行。如需自动同步，请期待 iOS 原生 App（V2.0 计划）

---

## 进阶用法

### 结合 Siri
1. 编辑快捷指令
2. 设置快捷指令名称为: "发送剪贴板" 或 "获取剪贴板"
3. 对 Siri 说: "嘿 Siri，发送剪贴板"

### 结合 NFC 标签
1. 购买 NFC 标签
2. 在「自动化」中创建 NFC 触发
3. 扫描标签即可快速同步

---

## 限制

- ⚠️ iOS 端仅支持文本同步（不支持图片和文件）
- ⚠️ 无法实时自动同步（需手动触发）
- ⚠️ 依赖网络连接

---

## 未来计划

V2.0 将开发 iOS 原生 App，支持：
- ✅ 实时自动同步
- ✅ 图片和文件同步
- ✅ 后台运行
- ✅ 更好的用户体验
