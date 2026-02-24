# Android Studio项目导入与编译指南

## ✅ 环境准备完成

- **Android Studio**: 2025.2.3.9 (已安装)
- **项目路径**: `/Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/android`
- **代码状态**: 100%完成 (2630行Kotlin, 26个文件)

## 📱 导入项目步骤

### 方法1: 使用Android Studio GUI (推荐)

1. **打开Android Studio**
   ```bash
   open -a "Android Studio"
   ```
   
2. **导入项目**
   - 启动后选择 `Open`
   - 导航到: `/Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/android`
   - 点击 `Open`

3. **等待Gradle同步**
   - 首次打开会自动下载Gradle 8.2
   - 下载Android SDK组件 (Platform 34, Build Tools 34.0.0)
   - 同步依赖 (约5-10分钟)
   - 底部会显示进度条

4. **构建APK**
   - 菜单: `Build` → `Build Bundle(s) / APK(s)` → `Build APK(s)`
   - 或使用快捷键: `⌘ + Shift + F9`

5. **查找APK**
   - 构建成功后点击通知中的 `locate`
   - 或手动查看: `app/build/outputs/apk/debug/app-debug.apk`

### 方法2: 使用命令行

```bash
# 进入项目目录
cd /Users/evan/Documents/seafile/Seafile/00_Dev/Github/clip_bridge/android

# 使用studio命令打开
studio .

# 或者直接打开特定项目
open -a "Android Studio" .
```

## 🛠️ 可能遇到的问题

### 1. Gradle同步失败

**问题**: "Failed to download..."

**解决**:
```bash
# 配置代理 (在Android Studio中)
# Settings → Appearance & Behavior → System Settings → HTTP Proxy
# Manual proxy configuration:
# Host: 127.0.0.1
# Port: 7890
```

或通过gradle.properties:
```properties
# 文件位置: ~/.gradle/gradle.properties
systemProp.http.proxyHost=127.0.0.1
systemProp.http.proxyPort=7890
systemProp.https.proxyHost=127.0.0.1
systemProp.https.proxyPort=7890
```

### 2. SDK未安装

**现象**: "Android SDK is not found"

**解决**:
- Tools → SDK Manager
- 安装 Android 14.0 (API 34)
- 安装 Android SDK Build-Tools 34.0.0

### 3. JDK版本问题

**现象**: "Unsupported Java version"

**解决**: Android Studio会自动使用内置JDK 17，无需配置

## 📦 编译配置

### Debug版本 (开发测试)
```bash
# 在终端中
./gradlew assembleDebug

# 输出位置
app/build/outputs/apk/debug/app-debug.apk
```

### Release版本 (正式发布)
需要配置签名密钥:
1. Build → Generate Signed Bundle / APK
2. 创建新密钥或使用现有密钥
3. 选择release variant
4. 输出: `app/build/outputs/apk/release/app-release.apk`

## 🧪 测试设置

### 在Android Studio中运行

1. **连接设备/模拟器**
   - 真机: USB调试模式
   - 模拟器: Tools → Device Manager → Create Device

2. **运行应用**
   - 点击绿色播放按钮 ▶️
   - 或按 `Ctrl + R`
   - 选择目标设备

### 日志查看
- 底部 `Logcat` 标签
- 过滤: `com.clipbridge.android`
- 查看Timber日志输出

## 📋 项目信息

### 技术栈
- Kotlin 1.9.22
- Jetpack Compose (UI)
- Hilt (依赖注入)
- Retrofit + OkHttp (网络)
- Kotlin Coroutines + Flow (异步)
- DataStore (配置存储)

### 核心功能
1. ✅ WebSocket实时通信
2. ✅ 剪贴板监控 (前台服务)
3. ✅ 文本/图片/文件同步
4. ✅ Cloudflare R2存储集成
5. ✅ Material 3 UI
6. ✅ 防环路机制

### 配置项
首次运行后需在Settings中配置:
- **Server URL**: WebSocket服务器地址
- **Auth Token**: 认证令牌
- **Device Name**: 设备名称

## 🎯 下一步

1. ✅ 导入项目到Android Studio
2. ⏳ 等待Gradle同步完成
3. ⏳ 构建Debug APK
4. ⏳ 在真机/模拟器测试
5. ⏳ 验证所有功能正常工作

---

**准备时间**: 首次导入约10-15分钟  
**编译时间**: Debug APK约2-5分钟  
**项目大小**: APK约8-10MB
