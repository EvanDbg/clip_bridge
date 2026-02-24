package clipboard

import (
	"log"
	"time"

	"github.com/yourusername/clipbridge/client/utils"
	"golang.design/x/clipboard"
)

// Monitor 剪贴板监控器
type Monitor struct {
	lastWriteHash string
	onChange      func(string)
	onFileChange  func([]string)
	onImageChange func([]byte)
	stopChan      chan struct{}
}

// NewMonitor 创建新的剪贴板监控器
func NewMonitor() *Monitor {
	return &Monitor{
		stopChan: make(chan struct{}),
	}
}

// OnChange 设置文本变化回调
func (m *Monitor) OnChange(handler func(string)) {
	m.onChange = handler
}

// OnFileChange 设置文件变化回调
func (m *Monitor) OnFileChange(handler func([]string)) {
	m.onFileChange = handler
}

// OnImageChange 设置图片变化回调
func (m *Monitor) OnImageChange(handler func([]byte)) {
	m.onImageChange = handler
}

// Start 启动剪贴板监听
func (m *Monitor) Start() error {
	// 初始化剪贴板
	err := clipboard.Init()
	if err != nil {
		return err
	}

	log.Println("📋 Clipboard monitor started")

	go m.monitorLoop()
	return nil
}

// Stop 停止监听
func (m *Monitor) Stop() {
	close(m.stopChan)
}

// Write 写入文本到剪贴板（带防回环）
func (m *Monitor) Write(text string) {
	hash := utils.HashContent(text)
	log.Printf("📝 [WRITE] Writing to clipboard: length=%d bytes, hash=%s", len(text), hash[:8])
	m.lastWriteHash = hash
	clipboard.Write(clipboard.FmtText, []byte(text))
	log.Printf("✍️ [WRITE] Completed. lastWriteHash updated to: %s", m.lastWriteHash[:8])
}

// WriteImage 写入图片到剪贴板
func (m *Monitor) WriteImage(data []byte) {
	hash := utils.HashBytes(data)
	log.Printf("📝 [WRITE] Writing image to clipboard: length=%d bytes, hash=%s", len(data), hash[:8])
	m.lastWriteHash = hash
	clipboard.Write(clipboard.FmtImage, data)
	log.Printf("✍️ [WRITE] Image write completed. lastWriteHash updated to: %s", m.lastWriteHash[:8])
}

// WriteFiles 写入文件到剪贴板
func (m *Monitor) WriteFiles(files []string) {
	// golang.design/x/clipboard 的文件格式需要特殊处理
	// 这里简化处理，后续实现
	log.Println("✍️ Wrote files to clipboard:", files)
}

// monitorLoop 监控循环
func (m *Monitor) monitorLoop() {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.checkClipboard()
		case <-m.stopChan:
			return
		}
	}
}

// checkClipboard 检查剪贴板变化
func (m *Monitor) checkClipboard() {
	// 优先检查图片
	imgData := clipboard.Read(clipboard.FmtImage)
	if len(imgData) > 0 {
		hash := utils.HashBytes(imgData)
		log.Printf("🔍 [CHECK] Image detected: length=%d bytes, current_hash=%s, last_hash=%s", len(imgData), hash[:8], m.lastWriteHash[:8])
		if hash != m.lastWriteHash {
			log.Println("🚀 [CHECK] New image detected, triggering onImageChange callback")
			m.lastWriteHash = hash  // 更新hash，防止重复触发
			if m.onImageChange != nil {
				m.onImageChange(imgData)
			}
		} else {
			log.Println("⏭️ [CHECK] Image hash matches lastWriteHash, skipping (anti-loop)")
		}
		return
	}

	// 检查文本
	textData := clipboard.Read(clipboard.FmtText)
	if len(textData) == 0 {
		return
	}

	text := string(textData)
	hash := utils.HashContent(text)
	log.Printf("🔍 [CHECK] Text detected: length=%d bytes, current_hash=%s, last_hash=%s", len(text), hash[:8], m.lastWriteHash[:8])

	// 防回环：忽略自己写入的内容
	if hash == m.lastWriteHash {
		log.Println("⏭️ [CHECK] Text hash matches lastWriteHash, skipping (anti-loop)")
		return
	}

	log.Println("🚀 [CHECK] New text detected, triggering onChange callback")
	m.lastWriteHash = hash  // 更新hash，防止重复触发
	if m.onChange != nil {
		m.onChange(text)
	}
}
