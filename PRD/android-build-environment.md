# ClipBridge Android 构建环境搭建需求

## 需求背景

为 ClipBridge Android 项目配置可编译打包的环境，确保能成功生成 Debug/Release APK。

---

## 环境分析

### 项目要求

| 组件 | 版本要求 | 来源 |
|------|---------|------|
| JDK | 17 | build.gradle.kts |
| Android SDK Platform | android-34 | compileSdk = 34 |
| Build Tools | 34.0.0 | targetSdk = 34 |
| Gradle | 8.9 | gradle-wrapper.properties |
| Kotlin | 2.0.21 | build.gradle.kts |

### 当前本地环境 (Windows)

| 组件 | 状态 | 版本 |
|------|------|------|
| JDK | ✅ 已安装 | Temurin-17.0.17 |
| Docker | ✅ 已安装 | 28.5.1 |
| Android SDK | ✅ 已安装 | C:\Android |
| - platforms | ⚠️ 版本不匹配 | android-35 (需要 android-34) |
| - build-tools | ⚠️ 版本不匹配 | 35.0.0 (需要 34.0.0) |

### 发现的问题

1. **`local.properties` 路径错误**: 当前指向 macOS 路径 `/Users/evan/Library/Android/sdk`，需修改为 `C:\Android`
2. **SDK 版本不匹配**: 本地安装的是 android-35，项目配置需要 android-34

---

## 解决方案

### 方案一：本地构建（推荐）

**优点**: 编译速度快，便于调试

**步骤**:
1. 修复 `local.properties` 文件
2. 安装缺失的 SDK 组件 (android-34, build-tools 34.0.0)
3. 运行 `gradlew.bat assembleDebug`

### 方案二：Docker 构建（备用）

**优点**: 环境隔离，可复现

**适用场景**: 本地构建失败时使用

---

## 预期结果

- 成功编译 Debug APK
- APK 输出路径: `app\build\outputs\apk\debug\app-debug.apk`

---

## 相关文档

- [README.md](../android/README.md) - 项目说明
- [BUILD_ISSUES.md](../android/BUILD_ISSUES.md) - 之前的构建问题记录

---

*创建时间: 2026-02-03*
