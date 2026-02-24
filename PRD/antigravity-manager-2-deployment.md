# 部署第二个 Antigravity Manager 容器需求文档

## 概述

在 arm2-ssh-server (`arm2.yfyf.fun`) 上部署第二个 antigravity-manager 实例，使用端口 8046，通过 Cloudflare Tunnel 访问，数据与现有容器隔离。

## 背景

- 现有 antigravity-manager 容器运行在端口 8045
- 需要一个独立的新实例，避免数据冲突
- 使用 docker-compose 进行部署管理

## 需求

### 功能需求

1. **独立实例**: 新容器与现有容器完全隔离
2. **端口配置**: 使用端口 8046
3. **代理配置**: 继承现有代理环境变量配置
4. **持久化**: 容器自动重启 (restart: unless-stopped)

### 技术需求

1. 使用独立目录 `/root/antigravity-manager-2/`
2. 使用独立的 docker-compose.yml 配置文件
3. 容器命名为 `antigravity-manager-2`

## 配置详情

### 目录结构

```
/root/
├── antigravity-manager/          # 现有实例 (端口 8045)
│   └── docker-compose.yml
└── antigravity-manager-2/        # 新实例 (端口 8046)
    └── docker-compose.yml
```

### Docker Compose 配置

```yaml
version: '3.8'

services:
  antigravity-manager-2:
    image: lbjlaq/antigravity-manager:latest
    container_name: antigravity-manager-2
    ports:
      - "8046:8046"
    environment:
      - PORT=8046
      - HTTP_PROXY=socks5://evan1sAa:Aa552618@9.142.15.241:6397
      - HTTPS_PROXY=socks5://evan1sAa:Aa552618@9.142.15.241:6397
      - ALL_PROXY=socks5://evan1sAa:Aa552618@9.142.15.241:6397
    restart: unless-stopped
```

## 部署步骤

1. SSH 连接到 arm2.yfyf.fun
2. 创建目录: `mkdir -p /root/antigravity-manager-2`
3. 创建 docker-compose.yml 配置文件
4. 启动容器: `cd /root/antigravity-manager-2 && docker-compose up -d`
5. 配置 Cloudflare Tunnel 指向 localhost:8046

## 验证

- `docker ps | grep antigravity-manager-2` 确认容器运行
- `curl -I http://localhost:8046` 确认服务响应
- 通过 Cloudflare Tunnel 域名访问确认可达

## 后续操作

用户需自行配置 Cloudflare Tunnel 将域名指向 localhost:8046
