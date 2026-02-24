package tray

import (
	"fmt"
	"sync"
	"time"

	"github.com/getlantern/systray"
)

var (
	mStatus      *systray.MenuItem
	mLastContent *systray.MenuItem
	mPauseSync   *systray.MenuItem
	mDeviceCount *systray.MenuItem

	currentStatus int
	isPaused      bool
	pauseMutex    sync.Mutex
	onPauseChange func(bool)

	// 最后同步的内容预览
	lastContentPreview string
)

const (
	StatusOffline     = 0
	StatusOnline      = 1
	StatusUploading   = 2
	StatusDownloading = 3
	StatusPaused      = 4
)

// Run 启动托盘图标
func Run(deviceID string, onExit func(), onReady func()) {
	systray.Run(func() {
		onReadyInternal(deviceID, onExit)
		// 托盘图标初始化完成后，执行用户提供的 onReady 回调
		if onReady != nil {
			go onReady()
		}
	}, func() {
		// 退出时的清理
	})
}

// OnPauseChange 设置暂停状态变化回调
func OnPauseChange(callback func(bool)) {
	onPauseChange = callback
}

// IsPaused 返回当前是否暂停同步
func IsPaused() bool {
	pauseMutex.Lock()
	defer pauseMutex.Unlock()
	return isPaused
}

// onReadyInternal 托盘图标就绪回调
func onReadyInternal(deviceID string, onExit func()) {
	// 设置初始图标和提示
	systray.SetIcon(getIconRed())
	systray.SetTitle("")
	systray.SetTooltip("ClipBridge - 连接中...")

	// === 设备信息 ===
	mDevice := systray.AddMenuItem("📱 "+deviceID, "当前设备 ID")
	mDevice.Disable()

	systray.AddSeparator()

	// === 连接状态 ===
	mStatus = systray.AddMenuItem("⚫ 离线", "连接状态")
	mStatus.Disable()

	mDeviceCount = systray.AddMenuItem("📡 在线设备: -", "当前在线设备数")
	mDeviceCount.Disable()

	systray.AddSeparator()

	// === 最近内容预览 ===
	mLastContent = systray.AddMenuItem("📋 暂无内容", "最近同步的内容")
	mLastContent.Disable()

	systray.AddSeparator()

	// === 控制选项 ===
	mPauseSync = systray.AddMenuItem("⏸️ 暂停同步", "暂停/恢复剪贴板同步")

	systray.AddSeparator()

	// === 退出 ===
	mQuit := systray.AddMenuItem("❌ 退出", "关闭 ClipBridge")

	// 监听菜单事件
	go func() {
		for {
			select {
			case <-mPauseSync.ClickedCh:
				togglePause()
			case <-mQuit.ClickedCh:
				if onExit != nil {
					onExit()
				}
				systray.Quit()
				return
			}
		}
	}()
}

// togglePause 切换暂停状态
func togglePause() {
	pauseMutex.Lock()
	isPaused = !isPaused
	paused := isPaused
	pauseMutex.Unlock()

	if paused {
		mPauseSync.SetTitle("▶️ 恢复同步")
		systray.SetIcon(getIconGray())
		systray.SetTooltip("ClipBridge - 已暂停")
		if mStatus != nil {
			mStatus.SetTitle("⏸️ 已暂停")
		}
	} else {
		mPauseSync.SetTitle("⏸️ 暂停同步")
		systray.SetIcon(getIconGreen())
		systray.SetTooltip("ClipBridge - 已连接")
		if mStatus != nil {
			mStatus.SetTitle("🟢 在线")
		}
	}

	if onPauseChange != nil {
		onPauseChange(paused)
	}
}

// SetStatus 设置连接状态
func SetStatus(online bool) {
	if isPaused {
		return // 暂停时不更新状态
	}

	if online {
		currentStatus = StatusOnline
		systray.SetIcon(getIconGreen())
		systray.SetTooltip("ClipBridge - 已连接")
		if mStatus != nil {
			mStatus.SetTitle("🟢 在线")
		}
	} else {
		currentStatus = StatusOffline
		systray.SetIcon(getIconRed())
		systray.SetTooltip("ClipBridge - 未连接")
		if mStatus != nil {
			mStatus.SetTitle("🔴 离线")
		}
	}
}

// SetUploading 设置上传状态（黄色闪烁）
func SetUploading() {
	if isPaused {
		return
	}
	go blinkIcon(getIconYellow(), "上传中...", 3)
}

// SetDownloading 设置下载状态（蓝色闪烁）
func SetDownloading() {
	if isPaused {
		return
	}
	go blinkIcon(getIconBlue(), "下载中...", 3)
}

// blinkIcon 图标闪烁动画
func blinkIcon(icon []byte, tooltip string, times int) {
	originalIcon := getIconGreen()
	originalTooltip := "ClipBridge - 已连接"

	for i := 0; i < times; i++ {
		systray.SetIcon(icon)
		systray.SetTooltip("ClipBridge - " + tooltip)
		time.Sleep(200 * time.Millisecond)

		systray.SetIcon(originalIcon)
		systray.SetTooltip(originalTooltip)
		time.Sleep(200 * time.Millisecond)
	}
}

// SetLastContent 设置最近同步的内容预览
func SetLastContent(content string, contentType string) {
	var preview string

	switch contentType {
	case "text":
		// 文本预览，最多显示 30 字符
		if len(content) > 30 {
			preview = "📝 " + content[:30] + "..."
		} else {
			preview = "📝 " + content
		}
	case "image":
		preview = "🖼️ [图片] " + content
	case "file":
		preview = "📄 [文件] " + content
	default:
		preview = "📋 " + content
	}

	lastContentPreview = preview
	if mLastContent != nil {
		mLastContent.SetTitle(preview)
	}
}

// SetDeviceCount 设置在线设备数
func SetDeviceCount(count int) {
	if mDeviceCount != nil {
		mDeviceCount.SetTitle(fmt.Sprintf("📡 在线设备: %d", count))
	}
}

// ShowNotification 显示通知（依赖系统）
func ShowNotification(title, message string) {
	// macOS/Windows 的系统通知需要额外库支持
	// 这里仅更新 tooltip 作为简单实现
	systray.SetTooltip(fmt.Sprintf("ClipBridge - %s: %s", title, message))

	// 3秒后恢复
	go func() {
		time.Sleep(3 * time.Second)
		if currentStatus == StatusOnline {
			systray.SetTooltip("ClipBridge - 已连接")
		}
	}()
}
