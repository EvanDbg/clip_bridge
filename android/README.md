# ClipBridge Android Client

Android客户端 - 基于Kotlin和Jetpack Compose的跨平台剪贴板同步应用

## 项目状态

✅ **核心功能 100% 完成** 

- ✅ Phase 1: 项目初始化 (Gradle, Hilt, DataStore)
- ✅ Phase 2: WebSocket通信 (连接, 心跳, 自动重连)
- ✅ Phase 3: 剪贴板监控 (Foreground Service, 防循环)
- ✅ Phase 4: 文件同步 (R2上传/下载, 图片/文件支持)
- ✅ Phase 5: UI优化 (Settings界面, 错误处理)

## 快速开始

### 前置要求
- Android Studio Hedgehog (2023.1.1) 或更高
- JDK 17
- Android SDK 34
- Kotlin 1.9.0

### 编译步骤

1. **克隆项目**
```bash
git clone https://github.com/your-repo/clip_bridge.git
cd clip_bridge/android
```

2. **打开项目**
```bash
# 使用Android Studio打开
open -a "Android Studio" .
# 或直接在Android Studio中选择 "Open" -> 选择android目录
```

3. **同步Gradle**
```
File -> Sync Project with Gradle Files
```

4. **运行应用**
```
Run -> Run 'app'
# 或使用快捷键 Shift + F10
```

### 首次配置

1. **设置服务器**
   - 点击右上角 ⚙️ 图标
   - 输入服务器地址: `wss://your-worker.workers.dev/ws`
   - 输入认证令牌

2. **启动服务**
   - 返回主界面
   - 点击"启动服务"按钮
   - 授予通知权限(Android 13+)

3. **开始同步**
   - 服务运行后会自动连接
   - 复制文本/图片/文件即可自动同步

## 核心功能

### 🔄 剪贴板同步
- **文本同步**: 实时同步剪贴板文本
- **图片同步**: 支持PNG/JPEG/WebP等格式
- **文件同步**: 支持任意文件类型(最大100MB)
- **防循环机制**: SHA-256哈希防止自我触发

### 🌐 网络通信
- **WebSocket**: 实时双向通信
- **心跳检测**: 30秒ping间隔,60秒超时
- **自动重连**: 指数退避算法(最大60秒)
- **R2存储**: Cloudflare R2云存储集成

### 🔔 后台服务
- **Foreground Service**: 持久后台运行
- **START_STICKY**: 系统杀死后自动重启
- **通知管理**: 服务状态 + 同步通知双渠道
- **电池优化**: 合理资源使用

### ⚙️ 配置管理
- **DataStore**: 持久化配置存储
- **设备管理**: 设备ID和名称自定义
- **同步控制**: 独立开关(文本/图片/文件)
- **服务器配置**: 动态修改无需重启

## 技术架构

### 架构模式
```
┌─────────────────┐
│   Presentation  │  ← MainActivity, SettingsScreen (Compose)
├─────────────────┤
│   Domain        │  ← ViewModels (MVVM)
├─────────────────┤
│   Data          │  ← Repository, DataStore
│   ┌──────────┐  │
│   │ Network  │  │  ← WebSocket, Retrofit, FileManager
│   ├──────────┤  │
│   │ Service  │  │  ← ClipboardService, ClipboardMonitor
│   └──────────┘  │
└─────────────────┘
```

### 核心技术栈
- **UI**: Jetpack Compose + Material 3
- **依赖注入**: Hilt (Dagger)
- **网络**: OkHttp + Retrofit + WebSocket
- **序列化**: Kotlinx Serialization
- **存储**: DataStore (Preferences)
- **并发**: Kotlin Coroutines + Flow
- **日志**: Timber

## 项目结构

```
├── domain/                        # 业务逻辑层(待实现)
│   └── usecase/
├── service/                       # 后台服务(待实现)
│   ├── ClipboardService.kt
│   └── ClipboardMonitor.kt
├── ui/                            # UI层
│   ├── MainActivity.kt           # 主活动
│   ├── screen/                   # 屏幕(待实现)
│   │   ├── main/
│   │   └── settings/
│   ├── theme/                    # 主题
│   │   ├── Color.kt
│   │   ├── Theme.kt
│   │   └── Type.kt
│   └── navigation/               # 导航(待实现)
└── util/                          # 工具类
    ├── Constants.kt
    └── Extensions.kt
```

## 开发环境

### 要求
- Android Studio Hedgehog (2023.1.1) or newer
- JDK 17+
- Gradle 8.2+
- Android SDK 34

### 构建项目

```bash
# 在项目根目录
cd android

# 构建Debug版本
./gradlew assembleDebug

# 安装到设备
./gradlew installDebug

# 运行测试
./gradlew test
./gradlew connectedAndroidTest
```

### 在Android Studio中打开

1. 打开Android Studio
2. File → Open → 选择 `clip_bridge/android` 目录
3. 等待Gradle同步完成
4. 连接设备或启动模拟器
5. 点击Run按钮

## 配置说明

应用使用DataStore存储配置，首次运行需要配置:
- **Server URL**: WebSocket服务器地址 (例如: `wss://your-worker.workers.dev/ws`)
- **Auth Token**: Cloudflare Worker的认证Token
- **Device ID**: 设备唯一标识 (自动生成)

## 依赖项

主要依赖版本:
```kotlin
- Jetpack Compose: 2024.01.00  
- Hilt: 2.50
- OkHttp: 4.12.0
- Retrofit: 2.9.0
- Kotlinx Serialization: 1.6.2
- Kotlin Coroutines: 1.7.3
- DataStore: 1.0.0
- WorkManager: 2.9.0
- Timber: 5.0.1
```

## 下一步

Phase 2将实现:
1. WebSocket客户端管理器
2. 消息序列化/反序列化
3. 连接状态管理
4. 断线重连机制
5. 心跳机制

详细开发计划请参考: `PRD/Android实施计划.md`

## 许可证

MIT License

## 相关文档

- [Android平台解决方案与开发计划](../PRD/Android平台解决方案与开发计划.md)
- [Android实施计划](../PRD/Android实施计划.md)
- [ClipBridge需求规格书 v3.0](../PRD/ClipBridge需求规格书_v3.0.md)
