# ClipBridge - Cloudflare Worker 部署指南

## 前置条件

- Cloudflare 账号（免费计划即可）
- Node.js 18+ 和 npm

## 部署步骤

### 1. 安装 Wrangler CLI

```bash
npm install -g wrangler
```

### 2. 登录 Cloudflare

```bash
wrangler login
```
这将打开浏览器进行授权。

### 3. 创建 R2 Bucket

```bash
wrangler r2 bucket create clipbridge-files
```

### 4. 配置生命周期规则

1. 登录 [Cloudflare Dashboard](https://dash.cloudflare.com/)
2. 进入 **R2** → 选择 `clipbridge-files`
3. **Settings** → **Lifecycle Rules** → **Add Rule**
4. 配置：
   - Rule name: `auto-delete-24h`
   - Delete objects after: `1` day
   - Apply to: All objects
5. 点击 **Save**

### 5. 生成认证 Token

```bash
openssl rand -hex 16
```

复制输出的 Token（例如：`a3f8b9c2d5e6f7a8b9c0d1e2f3a4b5c6`）

### 6. 设置环境变量

在 Cloudflare Dashboard 中设置 `AUTH_TOKEN`:

1. 进入 **Workers & Pages**
2. 选择你的 Worker（部署后）
3. **Settings** → **Variables**
4. 点击 **Add variable**：
   - Variable name: `AUTH_TOKEN`
   - Value: 粘贴刚才生成的 Token
   - Type: Secret
5. 点击 **Save**

### 7. 部署 Worker

```bash
cd cloudflare
wrangler deploy
```

部署成功后会显示 Worker URL，例如：
```
https://clipbridge-worker.your-subdomain.workers.dev
```

### 8. 验证部署

#### 测试未授权访问

```bash
curl https://clipbridge-worker.your-subdomain.workers.dev/clip
```
预期输出：`{"error":"Unauthorized","code":"MISSING_TOKEN"}`

#### 测试授权访问

```bash
curl -H "Authorization: Bearer YOUR_TOKEN_HERE" \
     https://clipbridge-worker.your-subdomain.workers.dev/clip
```
预期输出：`null` 或 `{"content":"...", ...}`（状态码 200 或 204）

#### 测试健康检查

```bash
curl -H "Authorization: Bearer YOUR_TOKEN_HERE" \
     https://clipbridge-worker.your-subdomain.workers.dev/health
```
预期输出：`{"status":"ok","timestamp":1706789012345}`

## 更新 Worker

修改代码后重新部署：

```bash
cd cloudflare
wrangler deploy
```

## 查看日志

实时查看 Worker 日志：

```bash
wrangler tail
```

## 常见问题

### 1. 部署失败：Durable Objects 未绑定

确保 `wrangler.toml` 中正确配置了 Durable Objects 绑定。

### 2. R2 Bucket 未找到

检查 Bucket 名称是否与 `wrangler.toml` 中的 `bucket_name` 一致。

### 3. Token 验证失败

确保在 Dashboard 中正确设置了 `AUTH_TOKEN` Secret。

## 下一步

完成云端部署后，继续配置客户端：
- 将 Worker URL 和 Token 填入客户端的 `config.json`
- 启动桌面客户端进行测试
