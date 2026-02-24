# Android 后台剪贴板读取 - Shizuku + Logcat 方案

## 需求背景

Android 10+ 系统限制后台应用读取剪贴板。即使使用前台服务，只要 App 没有输入焦点，`ClipboardManager.getText()` 就会返回 null。

## 技术方案

### 四层架构

1. **容器层 (前台服务)** - 保活 WebSocket 连接，托管 Logcat 监听
2. **侦察层 (Logcat 监听)** - 使用 Shizuku 的 READ_LOGS 权限监听系统日志
3. **突击层 (透明 Activity)** - 检测到剪贴板变化后弹出透明 Activity 获取焦点
4. **通信层 (广播)** - 将读取到的内容传回 Service 发送到云端

### 工作流程

```
用户复制 → 系统日志输出 → Logcat 检测到关键词 
    → 启动透明 Activity → 获取焦点读取剪贴板 
    → 广播回传 Service → WebSocket 发送云端
```

## 依赖要求

- **Shizuku App**：用户需安装并激活 Shizuku
- **ADB 或 Root**：首次激活 Shizuku 需要 ADB 命令或 Root 权限

## 用户使用步骤

1. 安装 Shizuku App（从 Google Play 或 GitHub）
2. 通过 ADB 激活 Shizuku：
   ```
   adb shell sh /storage/emulated/0/Android/data/moe.shizuku.privileged.api/start.sh
   ```
3. 打开 ClipBridge 设置，授权 Shizuku 权限
4. 开启后台剪贴板同步开关

## 技术限制

- 需要用户主动安装 Shizuku 并激活
- 每次手机重启后需重新激活 Shizuku（除非使用无线 ADB 或 Root）
- 透明 Activity 弹出时用户可能会看到短暂闪烁
