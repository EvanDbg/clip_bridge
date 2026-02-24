/**
 * ClipboardSession Durable Object
 * 维护 WebSocket 连接池和剪贴板状态
 */
export class ClipboardSession {
  constructor(state, env) {
    this.state = state;
    this.env = env;
    this.connections = new Map(); // device_id -> {ws, lastSeen}
    this.lastClip = null;
    
    // 定期清理超时连接
    this.heartbeatInterval = setInterval(() => {
      this.cleanupStaleConnections();
    }, 30000); // 每 30 秒检查一次
  }

  async fetch(request) {
    const url = new URL(request.url);

    // WebSocket 升级请求
    if (request.headers.get('Upgrade') === 'websocket') {
      return this.handleWebSocket(request);
    }

    // HTTP 接口：获取最新剪贴板内容（给 iOS 使用）
    if (url.pathname === '/clip' && request.method === 'GET') {
      this.lastClip = await this.state.storage.get('lastClip');
      if (!this.lastClip) {
        return new Response(null, { status: 204 }); // No Content
      }
      return new Response(JSON.stringify(this.lastClip), {
        headers: { 'Content-Type': 'application/json' }
      });
    }

    // HTTP 接口：设置剪贴板内容（给 iOS 使用）
    if (url.pathname === '/clip' && request.method === 'POST') {
      const data = await request.json();
      const msg = {
        type: 'sync',
        sender_id: data.device_id || 'ios_device',
        timestamp: Date.now(),
        content: data.content
      };
      
      this.lastClip = msg;
      await this.state.storage.put('lastClip', msg);
      
      // 广播给所有连接的设备
      this.broadcast(msg, msg.sender_id);
      
      return new Response(JSON.stringify({ status: 'ok', timestamp: msg.timestamp }), {
        headers: { 'Content-Type': 'application/json' }
      });
    }

    return new Response('Not Found', { status: 404 });
  }

  async handleWebSocket(request) {
    const url = new URL(request.url);
    const deviceId = url.searchParams.get('device_id') || 'unknown';

    const pair = new WebSocketPair();
    const [client, server] = Object.values(pair);

    // 接受 WebSocket 连接
    server.accept();

    // 保存连接
    this.connections.set(deviceId, {
      ws: server,
      lastSeen: Date.now()
    });

    console.log(`Device ${deviceId} connected. Total connections: ${this.connections.size}`);

    // 发送历史内容（如果有）
    this.lastClip = await this.state.storage.get('lastClip');
    if (this.lastClip) {
      server.send(JSON.stringify(this.lastClip));
    }

    // 监听消息
    server.addEventListener('message', async (event) => {
      try {
        const msg = JSON.parse(event.data);
        await this.handleMessage(msg, deviceId);
      } catch (err) {
        console.error('Message parse error:', err);
        server.send(JSON.stringify({
          type: 'error',
          code: 'INVALID_MESSAGE',
          message: 'Invalid JSON format'
        }));
      }
    });

    // 监听关闭
    server.addEventListener('close', () => {
      this.connections.delete(deviceId);
      console.log(`Device ${deviceId} disconnected. Total connections: ${this.connections.size}`);
    });

    return new Response(null, {
      status: 101,
      webSocket: client
    });
  }

  async handleMessage(msg, senderDeviceId) {
    // 更新最后活跃时间
    const conn = this.connections.get(senderDeviceId);
    if (conn) {
      conn.lastSeen = Date.now();
    }

    switch (msg.type) {
      case 'ping':
        // 心跳响应
        const ws = this.connections.get(senderDeviceId)?.ws;
        if (ws) {
          ws.send(JSON.stringify({
            type: 'pong',
            timestamp: Date.now()
          }));
        }
        break;

      case 'sync':
        // 文本同步
        msg.sender_id = senderDeviceId;
        msg.timestamp = msg.timestamp || Date.now();
        
        this.lastClip = msg;
        await this.state.storage.put('lastClip', msg);
        
        // 广播给其他设备
        this.broadcast(msg, senderDeviceId);
        break;

      case 'file':
        // 文件同步
        msg.sender_id = senderDeviceId;
        msg.timestamp = msg.timestamp || Date.now();
        
        this.lastClip = msg;
        await this.state.storage.put('lastClip', msg);
        
        // 广播给其他设备
        this.broadcast(msg, senderDeviceId);
        break;

      default:
        console.warn('Unknown message type:', msg.type);
    }
  }

  broadcast(msg, excludeDeviceId) {
    let sentCount = 0;
    for (const [deviceId, conn] of this.connections) {
      if (deviceId !== excludeDeviceId && conn.ws.readyState === 1) {
        try {
          conn.ws.send(JSON.stringify(msg));
          sentCount++;
        } catch (err) {
          console.error(`Failed to send to ${deviceId}:`, err);
        }
      }
    }
    console.log(`Broadcast message to ${sentCount} devices (excluded: ${excludeDeviceId})`);
  }

  cleanupStaleConnections() {
    const timeout = 60000; // 60 秒超时
    const now = Date.now();
    
    for (const [deviceId, conn] of this.connections) {
      if (now - conn.lastSeen > timeout) {
        console.log(`Cleaning up stale connection: ${deviceId}`);
        conn.ws.close();
        this.connections.delete(deviceId);
      }
    }
  }
}
