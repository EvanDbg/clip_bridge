# ClipBridge Android 实施计划

**文档版本**: v1.0  
**创建日期**: 2026-02-02  
**预计工期**: 14 个工作日  
**开发人员**: 1-2 名 Android 开发工程师

---

## 1. 项目概述

本计划详细规划 ClipBridge Android 客户端的开发流程，目标是实现与现有 Windows/macOS 桌面端功能对等的移动端剪贴板同步应用。

**核心目标**:
- ✅ 实时双向同步（文本、图片、文件）
- ✅ 与现有后端（Cloudflare Serverless）无缝集成
- ✅ 支持 Android 8.0+ (API 26+)
- ✅ 后台稳定运行，不被系统杀死

---

## 2. 开发阶段详解

### 📋 Phase 1: 项目初始化 (Day 1-2)

#### 任务清单
- [ ] 创建 Android Studio 项目
- [ ] 配置 Gradle 依赖
- [ ] 搭建项目架构
- [ ] 实现配置管理模块
- [ ] 编写单元测试框架

#### 详细步骤

**1.1 创建项目**
```bash
# Android Studio 新建项目
- Application Name: ClipBridge
- Package Name: com.clipbridge.android
- Language: Kotlin
- Minimum SDK: API 26 (Android 8.0)
- Build Configuration Language: Kotlin DSL
```

**1.2 配置 build.gradle.kts**

```kotlin
// app/build.gradle.kts
plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
    id("com.google.dagger.hilt.android")
    id("org.jetbrains.kotlin.plugin.serialization") version "1.9.22"
    kotlin("kapt")
}

android {
    namespace = "com.clipbridge.android"
    compileSdk = 34

    defaultConfig {
        applicationId = "com.clipbridge.android"
        minSdk = 26
        targetSdk = 34
        versionCode = 1
        versionName = "1.0.0"

        vectorDrawables {
            useSupportLibrary = true
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = true
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
        }
        debug {
            isDebuggable = true
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    kotlinOptions {
        jvmTarget = "17"
    }

    buildFeatures {
        compose = true
    }

    composeOptions {
        kotlinCompilerExtensionVersion = "1.5.8"
    }

    packaging {
        resources {
            excludes += "/META-INF/{AL2.0,LGPL2.1}"
        }
    }
}

dependencies {
    // Jetpack Compose
    implementation(platform("androidx.compose:compose-bom:2024.01.00"))
    implementation("androidx.compose.ui:ui")
    implementation("androidx.compose.ui:ui-graphics")
    implementation("androidx.compose.ui:ui-tooling-preview")
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.material:material-icons-extended")
    
    // Lifecycle & ViewModel
    implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.7.0")
    implementation("androidx.lifecycle:lifecycle-viewmodel-compose:2.7.0")
    implementation("androidx.activity:activity-compose:1.8.2")
    
    // Hilt Dependency Injection
    implementation("com.google.dagger:hilt-android:2.50")
    kapt("com.google.dagger:hilt-compiler:2.50")
    implementation("androidx.hilt:hilt-navigation-compose:1.1.0")
    
    // Network
    implementation("com.squareup.okhttp3:okhttp:4.12.0")
    implementation("com.squareup.retrofit2:retrofit:2.9.0")
    implementation("com.squareup.retrofit2:converter-kotlinx-serialization:2.9.0")
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-json:1.6.2")
    
    // Coroutines & Flow
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.7.3")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-core:1.7.3")
    
    // DataStore
    implementation("androidx.datastore:datastore-preferences:1.0.0")
    
    // WorkManager
    implementation("androidx.work:work-runtime-ktx:2.9.0")
    
    // Logging
    implementation("com.jakewharton.timber:timber:5.0.1")
    
    // Testing
    testImplementation("junit:junit:4.13.2")
    testImplementation("org.jetbrains.kotlinx:kotlinx-coroutines-test:1.7.3")
    androidTestImplementation("androidx.test.ext:junit:1.1.5")
    androidTestImplementation("androidx.test.espresso:espresso-core:3.5.1")
    androidTestImplementation(platform("androidx.compose:compose-bom:2024.01.00"))
    androidTestImplementation("androidx.compose.ui:ui-test-junit4")
    debugImplementation("androidx.compose.ui:ui-tooling")
    debugImplementation("androidx.compose.ui:ui-test-manifest")
}
```

**1.3 创建项目结构**

```
app/src/main/java/com/clipbridge/android/
├── ClipBridgeApplication.kt          # Application 类
├── di/                                # 依赖注入模块
│   ├── AppModule.kt
│   ├── NetworkModule.kt
│   └── RepositoryModule.kt
├── data/                              # 数据层
│   ├── local/
│   │   ├── ConfigDataStore.kt        # 配置持久化
│   │   └── PreferencesKeys.kt
│   ├── remote/
│   │   ├── api/
│   │   │   └── ClipBridgeApi.kt      # Retrofit 接口
│   │   ├── websocket/
│   │   │   └── WebSocketManager.kt   # WebSocket 管理
│   │   └── model/
│   │       ├── Message.kt            # 消息模型
│   │       └── FileMeta.kt
│   └── repository/
│       ├── ConfigRepository.kt
│       └── ClipboardRepository.kt
├── domain/                            # 业务逻辑层
│   └── usecase/
│       ├── ConnectWebSocketUseCase.kt
│       └── SyncClipboardUseCase.kt
├── service/                           # 后台服务
│   ├── ClipboardService.kt           # 前台服务
│   └── ClipboardMonitor.kt           # 剪贴板监控
├── ui/                                # UI 层
│   ├── MainActivity.kt
│   ├── navigation/
│   │   └── Navigation.kt
│   ├── screen/
│   │   ├── main/
│   │   │   ├── MainScreen.kt
│   │   │   └── MainViewModel.kt
│   │   └── settings/
│   │       ├── SettingsScreen.kt
│   │       └── SettingsViewModel.kt
│   └── theme/
│       ├── Color.kt
│       ├── Theme.kt
│       └── Type.kt
└── util/                              # 工具类
    ├── Constants.kt
    ├── Extensions.kt
    ├── NotificationHelper.kt
    └── HashUtils.kt
```

**1.4 实现配置管理**

```kotlin
// data/local/ConfigDataStore.kt
@Singleton
class ConfigDataStore @Inject constructor(
    @ApplicationContext private val context: Context
) {
    private val Context.dataStore by preferencesDataStore(name = "settings")
    
    val serverUrl: Flow<String> = context.dataStore.data
        .map { it[PreferencesKeys.SERVER_URL] ?: "" }
    
    val authToken: Flow<String> = context.dataStore.data
        .map { it[PreferencesKeys.AUTH_TOKEN] ?: "" }
    
    val deviceId: Flow<String> = context.dataStore.data
        .map { it[PreferencesKeys.DEVICE_ID] ?: generateDeviceId() }
    
    suspend fun updateServerUrl(url: String) {
        context.dataStore.edit { it[PreferencesKeys.SERVER_URL] = url }
    }
    
    suspend fun updateAuthToken(token: String) {
        context.dataStore.edit { it[PreferencesKeys.AUTH_TOKEN] = token }
    }
    
    private fun generateDeviceId(): String {
        return "android_${Build.MODEL.replace(" ", "_").lowercase()}_${UUID.randomUUID().toString().take(8)}"
    }
}

// data/local/PreferencesKeys.kt
object PreferencesKeys {
    val SERVER_URL = stringPreferencesKey("server_url")
    val AUTH_TOKEN = stringPreferencesKey("auth_token")
    val DEVICE_ID = stringPreferencesKey("device_id")
    val AUTO_SYNC_ENABLED = booleanPreferencesKey("auto_sync_enabled")
    val SYNC_IMAGES = booleanPreferencesKey("sync_images")
    val SYNC_FILES = booleanPreferencesKey("sync_files")
}
```

#### 验收标准
- ✅ 项目成功编译，无错误
- ✅ 依赖正确配置，Hilt 注入工作正常
- ✅ DataStore 可以读写配置
- ✅ 运行空白 Compose 界面成功

---

### 🌐 Phase 2: WebSocket 通信 (Day 3-4)

#### 任务清单
- [ ] 实现 WebSocket 连接管理
- [ ] 实现消息序列化/反序列化
- [ ] 实现断线重连机制
- [ ] 实现心跳机制
- [ ] 单元测试

#### 详细步骤

**2.1 消息模型定义**

```kotlin
// data/remote/model/Message.kt
@Serializable
data class Message(
    val type: String,
    @SerialName("sender_id")
    val senderId: String? = null,
    val timestamp: Long = System.currentTimeMillis(),
    val content: String? = null,
    @SerialName("file_meta")
    val fileMeta: FileMeta? = null
) {
    companion object {
        const val TYPE_SYNC = "sync"
        const val TYPE_FILE = "file"
        const val TYPE_PING = "ping"
        const val TYPE_PONG = "pong"
        const val TYPE_ERROR = "error"
    }
}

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

**2.2 WebSocket 管理器**

```kotlin
// data/remote/websocket/WebSocketManager.kt
@Singleton
class WebSocketManager @Inject constructor(
    private val okHttpClient: OkHttpClient,
    private val configDataStore: ConfigDataStore,
    @ApplicationContext private val context: Context
) {
    private var webSocket: WebSocket? = null
    private val json = Json { ignoreUnknownKeys = true }
    
    private val _connectionState = MutableStateFlow(ConnectionState.DISCONNECTED)
    val connectionState: StateFlow<ConnectionState> = _connectionState.asStateFlow()
    
    private val _receivedMessages = MutableSharedFlow<Message>()
    val receivedMessages: SharedFlow<Message> = _receivedMessages.asSharedFlow()
    
    private var reconnectAttempts = 0
    private val maxReconnectDelay = 60_000L // 60 seconds
    private var heartbeatJob: Job? = null
    
    suspend fun connect() {
        val serverUrl = configDataStore.serverUrl.first()
        val authToken = configDataStore.authToken.first()
        
        if (serverUrl.isEmpty() || authToken.isEmpty()) {
            Timber.e("Cannot connect: missing configuration")
            return
        }
        
        val request = Request.Builder()
            .url(serverUrl)
            .addHeader("Authorization", "Bearer $authToken")
            .build()
        
        webSocket = okHttpClient.newWebSocket(request, WebSocketListener())
    }
    
    fun disconnect() {
        webSocket?.close(1000, "User initiated")
        webSocket = null
        heartbeatJob?.cancel()
        _connectionState.value = ConnectionState.DISCONNECTED
    }
    
    suspend fun sendMessage(message: Message) {
        val deviceId = configDataStore.deviceId.first()
        val messageWithSender = message.copy(senderId = deviceId)
        val jsonString = json.encodeToString(Message.serializer(), messageWithSender)
        
        webSocket?.send(jsonString) ?: run {
            Timber.e("WebSocket not connected, cannot send message")
        }
    }
    
    private fun startHeartbeat() {
        heartbeatJob?.cancel()
        heartbeatJob = CoroutineScope(Dispatchers.IO).launch {
            while (isActive) {
                delay(30_000) // 30 seconds
                sendMessage(Message(type = Message.TYPE_PING))
            }
        }
    }
    
    private fun scheduleReconnect() {
        CoroutineScope(Dispatchers.IO).launch {
            val delay = minOf(
                (2.0.pow(reconnectAttempts) * 1000).toLong(),
                maxReconnectDelay
            )
            Timber.i("Reconnecting in ${delay}ms (attempt ${reconnectAttempts + 1})")
            delay(delay)
            reconnectAttempts++
            connect()
        }
    }
    
    private inner class WebSocketListener : okhttp3.WebSocketListener() {
        override fun onOpen(webSocket: WebSocket, response: Response) {
            Timber.i("✅ WebSocket connected")
            _connectionState.value = ConnectionState.CONNECTED
            reconnectAttempts = 0
            startHeartbeat()
        }
        
        override fun onMessage(webSocket: WebSocket, text: String) {
            try {
                val message = json.decodeFromString<Message>(text)
                Timber.d("📨 Received message: type=${message.type}")
                CoroutineScope(Dispatchers.IO).launch {
                    _receivedMessages.emit(message)
                }
            } catch (e: Exception) {
                Timber.e(e, "Failed to parse message")
            }
        }
        
        override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
            Timber.e(t, "❌ WebSocket failure")
            _connectionState.value = ConnectionState.DISCONNECTED
            heartbeatJob?.cancel()
            scheduleReconnect()
        }
        
        override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
            Timber.i("WebSocket closing: $code - $reason")
            _connectionState.value = ConnectionState.DISCONNECTED
        }
    }
}

enum class ConnectionState {
    CONNECTED,
    DISCONNECTED,
    CONNECTING
}
```

**2.3 Hilt 模块配置**

```kotlin
// di/NetworkModule.kt
@Module
@InstallIn(SingletonComponent::class)
object NetworkModule {
    
    @Provides
    @Singleton
    fun provideOkHttpClient(): OkHttpClient {
        return OkHttpClient.Builder()
            .connectTimeout(30, TimeUnit.SECONDS)
            .readTimeout(30, TimeUnit.SECONDS)
            .writeTimeout(30, TimeUnit.SECONDS)
            .pingInterval(30, TimeUnit.SECONDS)
            .build()
    }
    
    @Provides
    @Singleton
    fun provideRetrofit(okHttpClient: OkHttpClient): Retrofit {
        return Retrofit.Builder()
            .baseUrl("https://placeholder.com") // 实际 URL 从 DataStore 获取
            .client(okHttpClient)
            .addConverterFactory(Json.asConverterFactory("application/json".toMediaType()))
            .build()
    }
}
```

#### 验收标准
- ✅ 成功连接到 Cloudflare Worker
- ✅ 可以发送和接收 JSON 消息
- ✅ 断网后自动重连（指数退避）
- ✅ 心跳机制正常工作

---

### 📋 Phase 3: 剪贴板监控与文本同步 (Day 5-6)

#### 任务清单
- [ ] 实现 Foreground Service
- [ ] 实现剪贴板监听
- [ ] 实现防回环机制
- [ ] 实现文本发送
- [ ] 实现文本接收
- [ ] 集成测试

#### 详细步骤

**3.1 前台服务实现**

```kotlin
// service/ClipboardService.kt
@AndroidEntryPoint
class ClipboardService : Service() {
    
    @Inject lateinit var webSocketManager: WebSocketManager
    @Inject lateinit var configDataStore: ConfigDataStore
    
    private lateinit var clipboardManager: ClipboardManager
    private lateinit var notificationHelper: NotificationHelper
    private var clipboardMonitor: ClipboardMonitor? = null
    
    private val serviceScope = CoroutineScope(Dispatchers.Main + SupervisorJob())
    
    override fun onCreate() {
        super.onCreate()
        Timber.i("ClipboardService created")
        
        clipboardManager = getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
        notificationHelper = NotificationHelper(this)
        
        // 启动前台服务
        startForeground(
            NotificationHelper.FOREGROUND_SERVICE_ID,
            notificationHelper.createForegroundNotification()
        )
    }
    
    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        when (intent?.action) {
            ACTION_START -> startService()
            ACTION_STOP -> stopService()
            ACTION_PAUSE -> pauseSync()
            ACTION_RESUME -> resumeSync()
        }
        return START_STICKY
    }
    
    private fun startService() {
        Timber.i("Starting ClipboardService")
        
        // 连接 WebSocket
        serviceScope.launch {
            webSocketManager.connect()
        }
        
        // 启动剪贴板监控
        clipboardMonitor = ClipboardMonitor(
            clipboardManager = clipboardManager,
            configDataStore = configDataStore,
            onTextChange = { text -> handleTextChange(text) },
            onImageChange = { uri -> handleImageChange(uri) },
            onFileChange = { uri -> handleFileChange(uri) }
        )
        clipboardMonitor?.start()
        
        // 监听接收的消息
        serviceScope.launch {
            webSocketManager.receivedMessages.collect { message ->
                handleReceivedMessage(message)
            }
        }
        
        // 监听连接状态
        serviceScope.launch {
            webSocketManager.connectionState.collect { state ->
                notificationHelper.updateConnectionStatus(state)
            }
        }
    }
    
    private fun handleTextChange(text: String) {
        serviceScope.launch {
            val message = Message(
                type = Message.TYPE_SYNC,
                content = text
            )
            webSocketManager.sendMessage(message)
            Timber.i("✅ Sent text: ${text.take(50)}...")
        }
    }
    
    private suspend fun handleReceivedMessage(message: Message) {
        val deviceId = configDataStore.deviceId.first()
        
        // 忽略自己发送的消息
        if (message.senderId == deviceId) {
            Timber.d("Ignoring message from self")
            return
        }
        
        when (message.type) {
            Message.TYPE_SYNC -> {
                message.content?.let { content ->
                    clipboardMonitor?.writeText(content)
                    notificationHelper.showSyncNotification("已同步文本", content.take(100))
                }
            }
            Message.TYPE_FILE -> {
                // Phase 4 实现
            }
            Message.TYPE_PONG -> {
                Timber.d("Received pong")
            }
        }
    }
    
    override fun onBind(intent: Intent?): IBinder? = null
    
    override fun onDestroy() {
        super.onDestroy()
        clipboardMonitor?.stop()
        webSocketManager.disconnect()
        serviceScope.cancel()
    }
    
    companion object {
        const val ACTION_START = "com.clipbridge.android.ACTION_START"
        const val ACTION_STOP = "com.clipbridge.android.ACTION_STOP"
        const val ACTION_PAUSE = "com.clipbridge.android.ACTION_PAUSE"
        const val ACTION_RESUME = "com.clipbridge.android.ACTION_RESUME"
    }
}
```

**3.2 剪贴板监控器**

```kotlin
// service/ClipboardMonitor.kt
class ClipboardMonitor(
    private val clipboardManager: ClipboardManager,
    private val configDataStore: ConfigDataStore,
    private val onTextChange: (String) -> Unit,
    private val onImageChange: (Uri) -> Unit,
    private val onFileChange: (Uri) -> Unit
) {
    private var lastWriteHash: String = ""
    private var isMonitoring = false
    
    private val clipboardListener = ClipboardManager.OnPrimaryClipChangedListener {
        if (!isMonitoring) return@OnPrimaryClipChangedListener
        handleClipboardChange()
    }
    
    fun start() {
        isMonitoring = true
        clipboardManager.addPrimaryClipChangedListener(clipboardListener)
        Timber.i("Clipboard monitoring started")
    }
    
    fun stop() {
        isMonitoring = false
        clipboardManager.removePrimaryClipChangedListener(clipboardListener)
        Timber.i("Clipboard monitoring stopped")
    }
    
    private fun handleClipboardChange() {
        val clip = clipboardManager.primaryClip ?: return
        if (clip.itemCount == 0) return
        
        val item = clip.getItemAt(0)
        
        when {
            item.text != null -> handleTextClip(item.text.toString())
            item.uri != null -> handleUriClip(item.uri!!)
        }
    }
    
    private fun handleTextClip(text: String) {
        val hash = text.sha256()
        
        // 防回环：检查是否为自己写入的内容
        if (hash == lastWriteHash) {
            Timber.d("Ignoring self-written text")
            return
        }
        
        Timber.i("📋 Clipboard text changed: ${text.take(50)}...")
        onTextChange(text)
    }
    
    private fun handleUriClip(uri: Uri) {
        // Phase 4 实现图片和文件处理
        Timber.i("📋 Clipboard URI changed: $uri")
    }
    
    fun writeText(text: String) {
        lastWriteHash = text.sha256()
        val clip = ClipData.newPlainText("ClipBridge", text)
        clipboardManager.setPrimaryClip(clip)
        Timber.i("✅ Wrote text to clipboard")
    }
}

// util/HashUtils.kt
fun String.sha256(): String {
    return MessageDigest.getInstance("SHA-256")
        .digest(toByteArray())
        .joinToString("") { "%02x".format(it) }
}
```

#### 验收标准
- ✅ 前台服务正常运行，显示通知
- ✅ 在 Android 设备复制文本，其他设备收到
- ✅ 其他设备复制文本,Android 设备自动接收
- ✅ 不会出现无限循环

---

### 📁 Phase 4-7: 文件同步、UI、权限、测试

*(详细步骤省略，参考主 PRD 文档)*

---

## 3. 关键技术决策

### 3.1 为什么使用 Kotlin + Compose?
- **Kotlin**: Android 官方推荐，协程支持异步操作
- **Jetpack Compose**: 现代化 UI 框架，声明式开发效率高

### 3.2 为什么使用 Foreground Service?
- Android 8.0+ 后台服务限制严格
- 前台服务可以保持长连接不被杀死
- 用户可见，符合 Google 政策

### 3.3 为什么最低支持 API 26?
- 覆盖 95%+ Android 设备
- ClipboardManager API 在 API 26+ 更稳定
- Foreground Service 在 API 26+ 支持完善

---

## 4. 风险应对措施

| 风险 | 应对措施 |
|------|---------|
| **系统杀死服务** | 1. 使用 START_STICKY<br>2. WorkManager 定期检查<br>3. 引导用户关闭电池优化 |
| **剪贴板读取限制** | 在设置中说明 Android 12+ 会有提示 |
| **文件权限限制** | 使用应用私有目录，避免请求外部存储权限 |

---

## 5. 交付清单

**代码**:
- [ ] 完整的 Android 项目源码
- [ ] 单元测试和 UI 测试
- [ ] 混淆配置（ProGuard/R8）

**文档**:
- [ ] 用户手册（安装、配置、使用）
- [ ] 开发者文档（架构、API）
- [ ] 常见问题解答

**构建产物**:
- [ ] Debug APK（用于测试）
- [ ] Release AAB（用于 Google Play 上架）
- [ ] 签名配置

---

**文档维护者**: ClipBridge Team  
**最后更新**: 2026-02-02
