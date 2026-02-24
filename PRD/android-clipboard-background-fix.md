# Android 后台剪贴板读取问题分析与修复计划

## 问题分析

### 现象
- ✅ 后台接收云端剪贴板并写入本地：**正常**
- ❌ 后台复制内容同步到其他平台：**不工作**

### 根本原因

> [!WARNING]
> **Android 10+ 剪贴板访问限制**
> 
> 即使在无障碍服务中，调用 `clipboardManager.primaryClip` 在应用后台时也会返回 `null`。
> 这是 Android 系统级安全限制，无法绕过。

### 当前实现的问题

```mermaid
graph LR
    A[ClipboardAccessibilityService] -->|轮询| B[clipboardManager.primaryClip]
    B -->|后台时| C[返回 null ❌]
    
    D[ClipboardMonitor] -->|Listener| E[收到事件]
    E -->|读取内容| F[clipboardManager.primaryClip]
    F -->|后台时| G[返回 null ❌]
```

---

## 解决方案

### 方案：使用 AccessibilityEvent 文本监听

无障碍服务可以通过监听系统事件在后台获取复制的文本，而不是直接访问 ClipboardManager。

**原理**：
1. 当用户复制文本时，通常会触发 `TYPE_VIEW_TEXT_SELECTION_CHANGED` 事件
2. 无障碍服务可以读取事件中的文本内容
3. 结合 `TYPE_NOTIFICATION_STATE_CHANGED` 监听系统剪贴板通知

**关键代码改动**：

```kotlin
override fun onAccessibilityEvent(event: AccessibilityEvent?) {
    event ?: return
    
    when (event.eventType) {
        AccessibilityEvent.TYPE_VIEW_TEXT_SELECTION_CHANGED -> {
            // 用户选择了文本（可能在复制）
            val text = event.text.joinToString("")
            if (text.isNotEmpty()) {
                checkAndSyncClipboard(text)
            }
        }
        AccessibilityEvent.TYPE_ANNOUNCEMENT -> {
            // 某些应用会在复制时发送公告
        }
    }
}
```

---

## 修改计划

### 修改文件清单

| 文件 | 修改内容 |
|------|----------|
| `ClipboardAccessibilityService.kt` | 改用 AccessibilityEvent 监听 |
| `accessibility_service_config.xml` | 更新监听的事件类型 |

### 详细步骤

1. **更新 accessibility_service_config.xml**
   - 添加更多事件类型：`typeViewTextSelectionChanged|typeNotificationStateChanged|typeWindowContentChanged`

2. **重写 onAccessibilityEvent**
   - 监听文本选择变化事件
   - 当检测到疑似复制操作时，尝试读取剪贴板
   - 使用延迟读取技巧（复制后短暂延迟再读取）

3. **添加应用前台检测**
   - 当 ClipBridge 自身获得焦点时，可以直接读取剪贴板
   - 监听 `TYPE_WINDOW_STATE_CHANGED` 检测窗口切换

4. **备选方案：通知监听**
   - 监听系统剪贴板通知（Android 13+）
   - 当系统显示"已复制到剪贴板"通知时，尝试读取

---

## 技术限制说明

> [!IMPORTANT]
> **即使采用上述方案，仍存在以下限制**：
> 
> 1. 无法 100% 保证后台剪贴板读取成功
> 2. 部分三方输入法/应用可能不触发标准事件
> 3. Android 版本不同，行为可能有差异
> 
> 这是 Android 隐私设计的一部分，目的是防止恶意应用在后台窃取剪贴板内容。

---

## 替代方案建议

如果上述方案效果不佳，可考虑：

### 方案 B：悬浮窗快捷按钮
- 显示悬浮窗小按钮
- 用户复制后点击按钮同步
- 点击时应用获得焦点，可读取剪贴板

### 方案 C：分享菜单集成
- 注册为系统分享目标
- 用户通过"分享到 ClipBridge"同步文本

---

*分析时间: 2026-02-03*
