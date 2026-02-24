# 📱 ClipBridge Android 平台解决方案与开发计划

**文档版本**: v1.0  
**创建日期**: 2026-02-02  
**目标平台**: Android 8.0+ (API Level 26+)  
**开发语言**: Kotlin  

---

## 1. 项目背景

ClipBridge 已经完成了 Windows、macOS 和 iOS 平台的实现：
- **Windows/macOS**: 使用 Go 开发的桌面客户端，通过 WebSocket 实现实时双向同步
- **iOS**: 基于快捷指令的 HTTP 轮询方案，仅支持文本同步
- **后端**: Cloudflare Serverless 架构 (Worker + Durable Objects + R2)

Android 端需要提供与桌面端相同的**实时自动同步**能力，支持文本、图片和文件的跨设备剪贴板共享。

---

## 2. 技术架构设计

### 2.1 整体架构

```mermaid
graph TD
    subgraph Android_App [Android 应用]
        UI[UI Layer - Jetpack Compose]
        VM[ViewModel - StateFlow]
        Service[Foreground Service]
        Monitor[Clipboard Monitor]
        WS[WebSocket Client - OkHttp]
        FileManager[File Manager]
    end
    
    subgraph Android_System [Android 系统]
        ClipboardManager[ClipboardManager API]
        NotificationManager[Notification API]
        WorkManager[WorkManager - 后台任务]
    end
    
    subgraph Cloud [云端服务]
        Worker[Cloudflare Worker]
        DO[Durable Objects]
        R2[R2 Storage]
    end
    
    UI --> VM
    VM --> Service
    Service --> Monitor
    Service --> WS
    Monitor --> ClipboardManager
    Service --> FileManager
    WS <--> Worker
    FileManager <--> R2
    Worker <--> DO
    Service --> NotificationManager
    WorkManager --> Service
```

### 2.2 核心组件说明

#### A. Foreground Service（前台服务）
- **作用**: 保持 WebSocket 长连接，避免被系统杀死
- **实现**: 显示持久化通知，用户可见服务运行状态
- **生命周期**: 应用启动时自动启动，用户可手动停止

#### B. ClipboardManager（剪贴板监控）
- **监听机制**: 使用 `ClipboardManager.addPrimaryClipChangedListener()`
- **防回环**: 
  - 维护 `lastWriteHash` (SHA-256)，过滤自己写入的内容
  - 检查消息的 `sender_id`，丢弃本设备发送的消息
- **支持类型**:
  - 文本 (`MIMETYPE_TEXT_PLAIN`)
  - 图片 (`MIMETYPE_TEXT_HTML` 或 URI)
  - 文件 (Content URI)

#### C. WebSocket Client（网络通信）
- **库选择**: OkHttp WebSocket
- **断线重连**: 指数退避算法 (1s → 2s → 4s → ... → 最大60s)
- **心跳机制**: 每30秒发送 Ping，超时60秒自动重连
- **线程模型**: 使用 Kotlin Coroutines 处理异步操作

#### D. File Upload/Download（文件传输）
- **上传**: 
  - 使用 `Retrofit` + `OkHttp` 上传到 R2
  - 显示上传进度通知
  - 限制单文件 100MB
- **下载**:
  - 下载到应用私有目录 (`Context.getExternalFilesDir()`)
  - 使用 MediaStore API 将图片保存到相册（可选）
  - 显示下载进度通知

---

## 3. Android 平台特性与挑战

### 3.1 后台运行限制

| Android 版本 | 限制 | 解决方案 |
|-------------|------|---------|
| **Android 8.0+** | 后台服务限制 | 使用 Foreground Service + 持久化通知 |
| **Android 9.0+** | 省电模式杀进程 | 引导用户关闭电池优化 |
| **Android 12+** | 前台服务启动限制 | 使用 WorkManager 调度启动 |
| **Android 13+** | 通知权限 | 动态申请 `POST_NOTIFICATIONS` 权限 |

### 3.2 剪贴板访问限制

| Android 版本 | 限制 | 解决方案 |
|-------------|------|---------|
| **Android 10+** | 后台无法读取剪贴板 | 前台服务保持应用"前台"状态 |
| **Android 12+** | 剪贴板访问提示 | 用户首次使用时会看到系统提示，无法避免 |

### 3.3 文件访问权限

- **Android 10+**: Scoped Storage，需要使用 MediaStore API
- **外部存储**: 下载的文件默认保存在应用私有目录
- **共享文件**: 使用 `FileProvider` 共享文件给其他应用

---

## 4. 功能需求详细设计

### 4.1 核心功能

#### A. 实时文本同步

**发送流程**:
```kotlin
1. 监听剪贴板变化 (ClipboardManager)
2. 读取文本内容
3. 计算 SHA-256 哈希，检查是否为自己写入
4. 如果是新内容，通过 WebSocket 发送到服务器
5. 更新 lastWriteHash
```

**接收流程**:
```kotlin
1. WebSocket 收到 type: "sync" 消息
2. 检查 sender_id，如果是本设备则忽略
3. 计算内容哈希，更新 lastWriteHash
4. 写入剪贴板 (ClipData.newPlainText())
5. 显示系统通知："已同步文本"
```

#### B. 图片同步

**发送流程**:
```kotlin
1. 检测剪贴板包含图片 (MIME: image/*)
2. 读取图片 URI，转换为 Bitmap
3. 压缩为 PNG/JPEG 格式
4. 显示上传通知："正在上传图片..."
5. 上传到 R2，获取下载 URL
6. 通过 WebSocket 发送 file 消息
7. 更新通知："图片已同步"
```

**接收流程**:
```kotlin
1. 收到 type: "file" 消息，file_meta.mime 为 image/*
2. 显示下载通知："正在下载图片..."
3. 下载图片到本地缓存
4. 写入剪贴板 (ClipData.newUri() 或直接设置 Bitmap)
5. 可选：同时保存到相册（需要用户授权）
6. 更新通知："图片已同步"
```

#### C. 文件同步

**发送流程**:
```kotlin
1. 检测剪贴板包含文件 URI
2. 读取文件元数据（名称、大小、MIME）
3. 检查文件大小，如果 > 100MB 显示提示并跳过
4. 上传文件到 R2
5. 发送 file 消息
```

**接收流程**:
```kotlin
1. 收到 type: "file" 消息
2. 下载文件到应用私有目录
3. 将文件路径写入剪贴板（使用 Content URI）
4. 用户可以在文件管理器中粘贴
```

---

### 4.2 用户界面设计

#### A. 主界面 (Jetpack Compose)

**布局结构**:
```
┌─────────────────────────────┐
│  ClipBridge                  │  <-- TopAppBar
├─────────────────────────────┤
│  ● 已连接                    │  <-- 连接状态
│  设备ID: android_pixel7     │
│                              │
│  ┌─────────────────────────┐│
│  │ 最近同步                 ││
│  │ 📝 Hello World          ││  <-- 最后一条内容
│  │ 2分钟前                  ││
│  └─────────────────────────┘│
│                              │
│  ⏸️ 暂停同步  [ Toggle ]    │  <-- 暂停/恢复按钮
│                              │
│  ⚙️ 设置                     │  <-- 设置入口
│  📊 同步历史                 │
│  ℹ️ 关于                     │
└─────────────────────────────┘
```

**颜色方案**:
- 连接状态：🟢 绿色（在线）/ 🔴 红色（离线）
- 主题：支持 Material You 动态主题（Android 12+）

#### B. 通知设计

**持久化通知（Foreground Service）**:
```
ClipBridge 正在运行
● 已连接 | 最后同步: 2分钟前
[暂停] [设置]
```

**临时通知**:
- 上传中: "正在上传文件 screenshot.png (45%)"
- 下载中: "正在下载文件 document.pdf (78%)"
- 完成: "已同步图片 (2.3 MB)"

#### C. 设置界面

**配置项**:
1. **服务器配置**
   - Server URL: `wss://your-worker.workers.dev/ws`
   - Auth Token: `●●●●●●●●` (隐藏显示)
   - Device ID: `android_pixel7`

2. **同步选项**
   - ☑️ 自动同步文本
   - ☑️ 自动同步图片
   - ☑️ 自动同步文件
   - 文件大小限制: 100 MB

3. **高级选项**
   - ☑️ 省电模式下保持连接
   - ☑️ 图片自动保存到相册
   - ☑️ 显示同步通知
   - 清空本地缓存

4. **开机自启**
   - ☑️ 启动时自动运行服务

---

## 5. 技术栈选型

| 组件 | 技术选型 | 说明 |
|------|---------|------|
| **开发语言** | Kotlin | Android 官方推荐 |
| **UI 框架** | Jetpack Compose | 现代化声明式 UI |
| **架构模式** | MVVM + Repository | Google 推荐架构 |
| **依赖注入** | Hilt | 简化依赖管理 |
| **网络库** | OkHttp + Retrofit | WebSocket 和 HTTP |
| **异步处理** | Kotlin Coroutines + Flow | 协程和响应式流 |
| **本地存储** | DataStore (Preferences) | 配置持久化 |
| **后台任务** | WorkManager | 可靠的后台调度 |
| **日志** | Timber | 结构化日志 |
| **最低 API** | API 26 (Android 8.0) | 覆盖 95%+ 设备 |

---

## 6. 数据协议（与现有系统兼容）

### 6.1 WebSocket 消息格式（与桌面端一致）

**文本同步**:
```json
{
  "type": "sync",
  "sender_id": "android_pixel7",
  "timestamp": 1706248888,
  "content": "Hello from Android"
}
```

**文件同步**:
```json
{
  "type": "file",
  "sender_id": "android_pixel7",
  "timestamp": 1706248888,
  "file_meta": {
    "name": "screenshot.png",
    "size": 2359296,
    "mime": "image/png",
    "url": "https://worker.workers.dev/download/abc123.png",
    "expires_at": 1706335288
  }
}
```

**心跳**:
```json
{
  "type": "ping",
  "timestamp": 1706248888
}
```

### 6.2 HTTP 接口（与 iOS 兼容）

虽然主要使用 WebSocket，但保留 HTTP 接口作为降级方案：

- `POST /clip` - 上传文本
- `GET /clip` - 获取最新文本
- `POST /upload` - 上传文件
- `GET /download/:filename` - 下载文件

---

## 7. 实施路线图

### Phase 1: 项目初始化 (Day 1-2)

**任务**:
- [x] 创建 Android Studio 项目（Kotlin + Compose）
- [ ] 配置依赖（Hilt, OkHttp, Retrofit, Timber）
- [ ] 搭建 MVVM 架构骨架
- [ ] 实现配置管理（DataStore）

**验收标准**:
- 项目成功编译并运行
- 配置界面可以保存 Server URL、Token、Device ID
- 使用 Hilt 完成依赖注入

**技术要点**:
```kotlin
// build.gradle.kts
dependencies {
    // Jetpack Compose
    implementation("androidx.compose.ui:ui:1.6.0")
    implementation("androidx.compose.material3:material3:1.2.0")
    
    // ViewModel & Lifecycle
    implementation("androidx.lifecycle:lifecycle-viewmodel-compose:2.7.0")
    
    // Hilt DI
    implementation("com.google.dagger:hilt-android:2.50")
    kapt("com.google.dagger:hilt-compiler:2.50")
    
    // Network
    implementation("com.squareup.okhttp3:okhttp:4.12.0")
    implementation("com.squareup.retrofit2:retrofit:2.9.0")
    
    // Coroutines
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.7.3")
    
    // DataStore
    implementation("androidx.datastore:datastore-preferences:1.0.0")
    
    // Timber
    implementation("com.jakewharton.timber:timber:5.0.1")
}
```

---

### Phase 2: WebSocket 通信 (Day 3-4)

**任务**:
- [ ] 实现 WebSocket 客户端（OkHttp）
- [ ] 实现连接管理（连接、断线重连）
- [ ] 实现心跳机制
- [ ] 实现消息发送和接收

**验收标准**:
- 成功连接到 Cloudflare Worker
- 断网后自动重连（指数退避）
- 能够发送和接收 JSON 消息
- UI 显示实时连接状态

**技术要点**:
```kotlin
class WebSocketManager @Inject constructor(
    private val okHttpClient: OkHttpClient,
    private val config: ConfigRepository
) {
    private var webSocket: WebSocket? = null
    private val scope = CoroutineScope(Dispatchers.IO + SupervisorJob())
    
    fun connect() {
        val request = Request.Builder()
            .url(config.serverUrl)
            .addHeader("Authorization", "Bearer ${config.token}")
            .build()
        
        webSocket = okHttpClient.newWebSocket(request, WebSocketListener())
    }
    
    private inner class WebSocketListener : okhttp3.WebSocketListener() {
        override fun onOpen(webSocket: WebSocket, response: Response) {
            Timber.i("WebSocket connected")
            _connectionState.value = ConnectionState.Connected
            startHeartbeat()
        }
        
        override fun onMessage(webSocket: WebSocket, text: String) {
            handleMessage(text)
        }
        
        override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
            Timber.e(t, "WebSocket failed")
            scheduleReconnect()
        }
    }
}
```

---

### Phase 3: 剪贴板监控与文本同步 (Day 5-6)

**任务**:
- [ ] 实现 Foreground Service
- [ ] 集成 ClipboardManager 监听
- [ ] 实现文本发送功能
- [ ] 实现文本接收功能
- [ ] 实现防回环机制

**验收标准**:
- 前台服务正常运行，显示持久化通知
- 在 Android 设备复制文本后，其他设备（Windows/macOS）自动接收
- 其他设备复制文本，Android 自动接收并写入剪贴板
- 不会出现无限循环同步

**技术要点**:
```kotlin
class ClipboardService : Service() {
    private var lastWriteHash: String = ""
    
    private val clipboardListener = ClipboardManager.OnPrimaryClipChangedListener {
        handleClipboardChange()
    }
    
    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        startForeground(NOTIFICATION_ID, createNotification())
        
        val clipboardManager = getSystemService(ClipboardManager::class.java)
        clipboardManager.addPrimaryClipChangedListener(clipboardListener)
        
        return START_STICKY
    }
    
    private fun handleClipboardChange() {
        val clip = clipboardManager.primaryClip ?: return
        if (clip.itemCount == 0) return
        
        val text = clip.getItemAt(0).text?.toString() ?: return
        val hash = text.sha256()
        
        // 防回环：检查是否为自己刚写入的内容
        if (hash == lastWriteHash) {
            Timber.d("Ignoring self-written content")
            return
        }
        
        // 发送到服务器
        webSocketManager.sendText(text)
    }
    
    fun writeTextToClipboard(text: String) {
        lastWriteHash = text.sha256()
        val clip = ClipData.newPlainText("ClipBridge", text)
        clipboardManager.setPrimaryClip(clip)
    }
}
```

---

### Phase 4: 图片和文件同步 (Day 7-9)

**任务**:
- [ ] 实现文件上传（Retrofit Multipart）
- [ ] 实现文件下载
- [ ] 集成图片剪贴板处理
- [ ] 实现上传/下载进度通知
- [ ] 处理 Content URI 和文件路径

**验收标准**:
- 复制图片后自动上传到 R2，其他设备收到并下载
- 复制文件后上传，其他设备可粘贴文件
- 超过 100MB 的文件显示提示并跳过
- 上传/下载过程显示进度通知

**技术要点**:
```kotlin
interface ClipBridgeApi {
    @Multipart
    @POST("/upload")
    suspend fun uploadFile(
        @Header("Authorization") auth: String,
        @Part file: MultipartBody.Part
    ): UploadResponse
}

class FileUploader @Inject constructor(
    private val api: ClipBridgeApi,
    private val config: ConfigRepository
) {
    suspend fun uploadImage(uri: Uri): Result<UploadResponse> = withContext(Dispatchers.IO) {
        try {
            val inputStream = contentResolver.openInputStream(uri)
            val file = inputStream?.readBytes()
            
            val requestFile = file.toRequestBody("image/*".toMediaTypeOrNull())
            val body = MultipartBody.Part.createFormData("file", "image.png", requestFile)
            
            val response = api.uploadFile("Bearer ${config.token}", body)
            Result.success(response)
        } catch (e: Exception) {
            Timber.e(e, "Upload failed")
            Result.failure(e)
        }
    }
}
```

---

### Phase 5: UI 完善与体验优化 (Day 10-11)

**任务**:
- [ ] 完善 Compose UI（主界面、设置界面）
- [ ] 实现同步历史记录（可选）
- [ ] 实现暂停/恢复功能
- [ ] 优化通知样式
- [ ] 添加错误提示和重试机制

**验收标准**:
- UI 美观，符合 Material Design 3 规范
- 支持深色模式
- 用户可以方便地查看连接状态和最后同步内容
- 通知清晰易懂，不干扰用户

---

### Phase 6: 权限引导与省电优化 (Day 12)

**任务**:
- [ ] 动态申请通知权限（Android 13+）
- [ ] 引导用户关闭电池优化
- [ ] 处理 Doze 模式（使用 PowerManager）
- [ ] 添加权限说明界面

**验收标准**:
- 首次启动时引导用户授予必要权限
- 提供指引关闭电池优化
- 在省电模式下服务仍然运行

**技术要点**:
```kotlin
// 引导用户关闭电池优化
fun requestIgnoreBatteryOptimization(context: Context) {
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
        val intent = Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS).apply {
            data = Uri.parse("package:${context.packageName}")
        }
        context.startActivity(intent)
    }
}
```

---

### Phase 7: 测试与打包 (Day 13-14)

**任务**:
- [ ] 单元测试（WebSocket、文件上传下载）
- [ ] UI 测试（Compose Testing）
- [ ] 在多个 Android 版本测试（API 26-34）
- [ ] 与其他平台（Windows/macOS/iOS）联调测试
- [ ] 性能优化（内存泄漏检测）
- [ ] 打包 APK/AAB

**验收标准**:
- 所有核心功能通过测试
- 在 Android 8.0 - Android 14 上运行正常
- 无明显内存泄漏或崩溃
- 生成签名 APK

---

## 8. 核心代码示例

### 8.1 项目结构

```
app/src/main/java/com/clipbridge/android/
├── di/                          # Hilt 依赖注入
│   ├── AppModule.kt
│   └── NetworkModule.kt
├── data/                        # 数据层
│   ├── repository/
│   │   ├── ConfigRepository.kt
│   │   └── ClipboardRepository.kt
│   ├── network/
│   │   ├── WebSocketManager.kt
│   │   ├── ClipBridgeApi.kt
│   │   └── FileUploader.kt
│   └── model/
│       └── Message.kt
├── domain/                      # 业务逻辑层（可选）
├── ui/                          # UI 层
│   ├── main/
│   │   ├── MainScreen.kt
│   │   └── MainViewModel.kt
│   ├── settings/
│   │   ├── SettingsScreen.kt
│   │   └── SettingsViewModel.kt
│   └── theme/
│       └── Theme.kt
├── service/                     # 服务
│   └── ClipboardService.kt
└── util/                        # 工具类
    ├── Extensions.kt
    └── NotificationHelper.kt
```

### 8.2 消息数据模型

```kotlin
@Serializable
data class Message(
    val type: String,                    // "sync", "file", "ping", "pong"
    @SerialName("sender_id")
    val senderId: String? = null,
    val timestamp: Long = System.currentTimeMillis(),
    val content: String? = null,
    @SerialName("file_meta")
    val fileMeta: FileMeta? = null
)

@Serializable
data class FileMeta(
    val name: String,
    val size: Long,
    val mime: String,
    val url: String,
    @SerialName("expires_at")
    val expiresAt: Long
)
```

---

## 9. 风险与挑战

| 风险 | 影响 | 缓解措施 |
|------|------|---------|
| **后台限制** | 服务被系统杀死，无法同步 | 1. 使用前台服务<br>2. 引导关闭电池优化<br>3. 使用 WorkManager 定期唤醒 |
| **剪贴板权限** | Android 12+ 每次读取都提示 | 无法避免，在设置界面说明给用户 |
| **文件访问** | Scoped Storage 限制 | 使用应用私有目录和 MediaStore API |
| **内存占用** | 大文件上传下载占用内存 | 使用流式传输，限制文件大小 |
| **网络稳定性** | 移动网络不稳定 | 实现可靠的断线重连和重试机制 |

---

## 10. 成功指标

**功能指标**:
- ✅ 文本同步延迟 < 2 秒
- ✅ 支持图片和文件（≤ 100MB）
- ✅ 断网后 60 秒内自动重连
- ✅ 服务在后台运行 24 小时不被杀死

**性能指标**:
- ✅ 内存占用 < 80MB（空闲状态）
- ✅ 电量消耗 < 5% / 天（中度使用）
- ✅ APK 大小 < 10MB

**用户体验**:
- ✅ 启动时间 < 2 秒
- ✅ UI 流畅，无卡顿（60 FPS）
- ✅ 权限申请流程清晰易懂

---

## 11. 后续优化方向

### V2.0 计划
- [ ] 支持端到端加密（E2E）
- [ ] 历史记录查看和搜索
- [ ] 多账号支持（家庭/工作账号切换）
- [ ] 智能同步（识别敏感信息，询问是否同步）
- [ ] Widget（快捷指令小组件）

### V3.0 计划
- [ ] 平板优化（分栏布局）
- [ ] Wear OS 支持
- [ ] 剪贴板内容分类（文本/图片/链接/代码）
- [ ] OCR 识别（图片转文字）
- [ ] 翻译集成

---

## 12. 开发环境要求

**软件**:
- Android Studio Hedgehog (2023.1.1) 或更新
- JDK 17+
- Gradle 8.0+
- Kotlin 1.9+

**设备**:
- 开发测试机：Android 8.0+ 真机
- 推荐：至少 2-3 台不同版本的 Android 设备测试

**工具**:
- ADB (Android Debug Bridge)
- Logcat 日志分析
- Android Profiler（性能监控）

---

## 13. 文档交付物

**用户文档**:
- [ ] Android 安装使用指南
- [ ] 权限设置教程
- [ ] 常见问题解答

**开发文档**:
- [ ] 架构设计文档（本文档）
- [ ] API 接口文档
- [ ] 代码注释和 KDoc

---

## 附录 A: Android 版本兼容性矩阵

| 功能 | API 26 (8.0) | API 29 (10) | API 31 (12) | API 33 (13) |
|------|--------------|-------------|-------------|-------------|
| 前台服务 | ✅ | ✅ | ✅ | ✅ |
| 剪贴板监听 | ✅ | ⚠️ 后台限制 | ⚠️ + 提示 | ⚠️ + 提示 |
| 文件访问 | ✅ | ⚠️ Scoped Storage | ⚠️ | ⚠️ |
| 通知 | ✅ | ✅ | ✅ | ⚠️ 需权限 |
| 开机自启 | ✅ | ✅ | ⚠️ 限制 | ⚠️ 限制 |

---

## 附录 B: 参考资料

**官方文档**:
- [Android Foreground Service](https://developer.android.com/guide/components/foreground-services)
- [ClipboardManager API](https://developer.android.com/reference/android/content/ClipboardManager)
- [OkHttp WebSocket](https://square.github.io/okhttp/features/websockets/)
- [Jetpack Compose](https://developer.android.com/jetpack/compose)

**第三方库**:
- [Hilt Dependency Injection](https://dagger.dev/hilt/)
- [Retrofit](https://square.github.io/retrofit/)
- [Kotlin Serialization](https://github.com/Kotlin/kotlinx.serialization)
- [Timber Logging](https://github.com/JakeWharton/timber)

---

**文档维护者**: ClipBridge Team  
**最后更新**: 2026-02-02  
**版本**: v1.0
