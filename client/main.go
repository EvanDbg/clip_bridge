package main

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/yourusername/clipbridge/client/clipboard"
	"github.com/yourusername/clipbridge/client/config"
	"github.com/yourusername/clipbridge/client/file"
	"github.com/yourusername/clipbridge/client/tray"
	"github.com/yourusername/clipbridge/client/websocket"
)

func main() {
	log.Println("🚀 ClipBridge starting...")

	// 加载配置
	cfg, err := config.Load("")
	if err != nil {
		log.Fatal("❌ Failed to load config:", err)
	}

	log.Printf("📝 Config loaded: Device=%s, Server=%s\n", cfg.DeviceID, cfg.ServerURL)

	// 创建临时目录
	tempDir := filepath.Join(os.TempDir(), "ClipBridge")
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		log.Fatal("❌ Failed to create temp directory:", err)
	}

	// 初始化 WebSocket 客户端
	ws := websocket.NewClient(cfg.ServerURL, cfg.Token, cfg.DeviceID)

	// 初始化文件上传/下载器
	uploader := file.NewUploader(cfg.ServerURL, cfg.Token)
	downloader := file.NewDownloader(cfg.Token)

	// 初始化剪贴板监控器
	clipMonitor := clipboard.NewMonitor()

	// 设置连接状态回调
	ws.OnConnect(func() {
		log.Println("✅ Connected to server")
		tray.SetStatus(true)
	})

	ws.OnDisconnect(func() {
		log.Println("❌ Disconnected from server")
		tray.SetStatus(false)
	})

	// 设置消息接收回调
	ws.OnMessage(func(msg websocket.Message) {
		log.Printf("📨 [RECEIVE] Message received: type=%s, sender=%s, timestamp=%d\n", msg.Type, msg.SenderID, msg.Timestamp)
		log.Printf("🔍 [RECEIVE] Current device_id=%s, message sender=%s\n", cfg.DeviceID, msg.SenderID)

		// 忽略自己发送的消息
		if msg.SenderID == cfg.DeviceID {
			log.Printf("⏭️ [RECEIVE] Ignoring message from self (sender_id matches device_id)\n")
			return
		}

		log.Printf("✅ [RECEIVE] Processing message from different device\n")

		switch msg.Type {
		case "sync":
			// 文本同步
			if msg.Content != "" {
				log.Printf("📝 [RECEIVE] Text sync message: %d bytes, calling clipMonitor.Write()\n", len(msg.Content))
				clipMonitor.Write(msg.Content)
				log.Printf("✅ [RECEIVE] Synced text: %d bytes\n", len(msg.Content))
			} else {
				log.Printf("⚠️ [RECEIVE] Text sync message has empty content\n")
			}

		case "file":
			// 文件同步
			if msg.FileMeta != nil {
				log.Printf("📁 [RECEIVE] File sync message: name=%s, size=%d\n", msg.FileMeta.Name, msg.FileMeta.Size)
				tray.SetDownloading()
				handleFileMessage(msg, downloader, clipMonitor, tempDir)
			}
		}
	})

	// 设置暂停状态回调
	tray.OnPauseChange(func(paused bool) {
		if paused {
			log.Println("⏸️ Sync paused by user")
		} else {
			log.Println("▶️ Sync resumed by user")
		}
	})

	// 设置剪贴板变化回调 - 文本
	clipMonitor.OnChange(func(text string) {
		// 检查是否暂停
		if tray.IsPaused() {
			return
		}

		log.Printf("📋 Clipboard changed: text (%d bytes)\n", len(text))

		err := ws.Send(websocket.Message{
			Type:    "sync",
			Content: text,
		})

		if err != nil {
			log.Println("❌ Failed to send text:", err)
		} else {
			log.Println("✅ Text synced to server")
			// 更新托盘内容预览
			tray.SetLastContent(text, "text")
		}
	})

	// 设置剪贴板变化回调 - 图片
	clipMonitor.OnImageChange(func(imgData []byte) {
		// 检查是否暂停
		if tray.IsPaused() {
			return
		}

		log.Printf("📋 Clipboard changed: image (%d bytes)\n", len(imgData))

		tray.SetUploading()

		// 上传图片
		filename := "clipboard_" + time.Now().Format("20060102_150405") + ".png"
		resp, err := uploader.UploadBytes(imgData, filename)
		if err != nil {
			log.Println("❌ Failed to upload image:", err)
			return
		}

		log.Printf("✅ Image uploaded: %s\n", resp.URL)

		// 发送文件消息
		ws.Send(websocket.Message{
			Type: "file",
			FileMeta: &websocket.FileMeta{
				Name:      resp.Name,
				Size:      resp.Size,
				MIME:      "image/png",
				URL:       resp.URL,
				ExpiresAt: resp.ExpiresAt,
			},
		})
	})

	// 启动托盘图标（阻塞主线程，在 onReady 回调中启动网络服务）
	tray.Run(cfg.DeviceID, func() {
		// 退出时的清理工作
		log.Println("👋 Exiting ClipBridge...")
		clipMonitor.Stop()
		ws.Close()
	}, func() {
		// onReady 回调：托盘图标初始化完成后执行
		log.Println("🎯 Tray initialized, starting services...")

		// 连接到服务器
		if err := ws.Connect(); err != nil {
			log.Println("❌ Failed to connect:", err)
			tray.SetStatus(false)
		}

		// 启动剪贴板监听
		if err := clipMonitor.Start(); err != nil {
			log.Fatal("❌ Failed to start clipboard monitor:", err)
		}
	})
}

// handleFileMessage 处理文件消息
func handleFileMessage(msg websocket.Message, downloader *file.Downloader, clipMonitor *clipboard.Monitor, tempDir string) {
	meta := msg.FileMeta

	log.Printf("📥 Downloading file: %s (%d bytes)\n", meta.Name, meta.Size)

	// 判断是否为图片
	isImage := meta.MIME == "image/png" || meta.MIME == "image/jpeg" || meta.MIME == "image/gif"

	if isImage {
		// 图片下载到内存
		imgData, err := downloader.DownloadToBytes(meta.URL)
		if err != nil {
			log.Println("❌ Failed to download image:", err)
			return
		}

		clipMonitor.WriteImage(imgData)
		log.Printf("✅ Image downloaded and written to clipboard: %d bytes\n", len(imgData))

	} else {
		// 文件下载到临时目录
		localPath, err := downloader.Download(meta.URL, tempDir)
		if err != nil {
			log.Println("❌ Failed to download file:", err)
			return
		}

		// 将文件路径写入剪贴板（用户可以粘贴）
		clipMonitor.WriteFiles([]string{localPath})
		log.Printf("✅ File downloaded: %s\n", localPath)
	}
}
