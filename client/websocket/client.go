package websocket

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Message WebSocket 消息结构
type Message struct {
	Type      string    `json:"type"`
	SenderID  string    `json:"sender_id,omitempty"`
	Timestamp int64     `json:"timestamp"`
	Content   string    `json:"content,omitempty"`
	FileMeta  *FileMeta `json:"file_meta,omitempty"`
}

// FileMeta 文件元数据
type FileMeta struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	MIME      string `json:"mime"`
	URL       string `json:"url"`
	ExpiresAt int64  `json:"expires_at"`
}

// Client WebSocket 客户端
type Client struct {
	serverURL string
	token     string
	deviceID  string
	conn      *websocket.Conn
	mu        sync.Mutex
	onMessage func(Message)
	onConnect func()
	onDisconnect func()
	stopChan  chan struct{}
}

// NewClient 创建新的 WebSocket 客户端
func NewClient(serverURL, token, deviceID string) *Client {
	return &Client{
		serverURL: serverURL,
		token:     token,
		deviceID:  deviceID,
		stopChan:  make(chan struct{}),
	}
}

// OnMessage 设置消息接收回调
func (c *Client) OnMessage(handler func(Message)) {
	c.onMessage = handler
}

// OnConnect 设置连接成功回调
func (c *Client) OnConnect(handler func()) {
	c.onConnect = handler
}

// OnDisconnect 设置断开连接回调
func (c *Client) OnDisconnect(handler func()) {
	c.onDisconnect = handler
}

// Connect 连接到 WebSocket 服务器
func (c *Client) Connect() error {
	// 构建 URL（添加 device_id 参数）
	url := fmt.Sprintf("%s?device_id=%s", c.serverURL, c.deviceID)

	// 设置请求头
	header := http.Header{}
	header.Set("Authorization", "Bearer "+c.token)

	// 建立连接
	conn, _, err := websocket.DefaultDialer.Dial(url, header)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	c.mu.Lock()
	c.conn = conn
	c.mu.Unlock()

	log.Println("✅ WebSocket connected to", c.serverURL)

	// 触发连接回调
	if c.onConnect != nil {
		c.onConnect()
	}

	// 启动读取和心跳协程
	go c.readLoop()
	go c.heartbeat()

	return nil
}

// Send 发送消息
func (c *Client) Send(msg Message) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return fmt.Errorf("not connected")
	}

	msg.SenderID = c.deviceID
	msg.Timestamp = time.Now().Unix()

	return c.conn.WriteJSON(msg)
}

// Close 关闭连接
func (c *Client) Close() {
	close(c.stopChan)
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
	}
}

// readLoop 读取消息循环
func (c *Client) readLoop() {
	defer func() {
		if c.onDisconnect != nil {
			c.onDisconnect()
		}
		c.reconnect()
	}()

	for {
		var msg Message
		c.mu.Lock()
		conn := c.conn
		c.mu.Unlock()

		if conn == nil {
			return
		}

		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Println("❌ Read error:", err)
			return
		}

		// 处理消息
		if msg.Type == "pong" {
			// 心跳响应，忽略
			continue
		}

		if c.onMessage != nil {
			c.onMessage(msg)
		}
	}
}

// heartbeat 心跳保持连接
func (c *Client) heartbeat() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			err := c.Send(Message{
				Type:      "ping",
				Timestamp: time.Now().Unix(),
			})
			if err != nil {
				log.Println("❌ Heartbeat failed:", err)
				return
			}

		case <-c.stopChan:
			return
		}
	}
}

// reconnect 断线重连（指数退避）
func (c *Client) reconnect() {
	backoff := 1

	for {
		select {
		case <-c.stopChan:
			return
		default:
		}

		log.Printf("🔄 Reconnecting in %d seconds...", backoff)
		time.Sleep(time.Duration(backoff) * time.Second)

		err := c.Connect()
		if err == nil {
			log.Println("✅ Reconnected successfully")
			return
		}

		log.Println("❌ Reconnect failed:", err)

		// 指数退避，最大 60 秒
		backoff = min(backoff*2, 60)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
