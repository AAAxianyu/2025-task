# 部署指南

## 环境要求

- Docker 20.10+
- Docker Compose 2.0+
- 8GB+ RAM
- 20GB+ 磁盘空间

## 快速部署

### 1. 克隆项目
```bash
git clone <repository-url>
cd ai-chat-system
```

### 2. 配置环境变量
```bash
cp backend/env.example backend/.env
```

编辑 `backend/.env` 文件，配置以下参数：
```env
# 火山引擎AI配置
VOLCANO_AI_API_KEY=your_volcano_ai_api_key_here
VOLCANO_AI_BASE_URL=https://ark.cn-beijing.volces.com/api/v3

# JWT密钥（生产环境请使用强密钥）
JWT_SECRET=your_strong_jwt_secret_key_here

# 数据库密码（生产环境请使用强密码）
DB_PASSWORD=your_strong_database_password_here
```

### 3. 启动服务
```bash
# Linux/Mac
./start.sh

# Windows
start.bat
```

### 4. 访问系统
- 前端：http://localhost:3000
- 后端API：http://localhost:8080
- 数据库：localhost:5432
- Redis：localhost:6379

## 生产环境部署

### 1. 使用Docker Swarm
```bash
# 初始化Swarm
docker swarm init

# 部署服务
docker stack deploy -c docker-compose.yml ai-chat
```

### 2. 使用Kubernetes
```bash
# 创建命名空间
kubectl create namespace ai-chat

# 部署配置
kubectl apply -f k8s/
```

### 3. 使用云服务
推荐使用以下云服务：
- 阿里云容器服务 ACK
- 腾讯云容器服务 TKE
- AWS ECS/EKS

## 配置说明

### 数据库配置
- 生产环境建议使用云数据库（RDS）
- 配置主从复制
- 定期备份数据

### Redis配置
- 生产环境建议使用云Redis
- 配置持久化
- 设置内存限制

### 反向代理
推荐使用Nginx作为反向代理：

```nginx
upstream backend {
    server backend:8080;
}

upstream frontend {
    server frontend:3000;
}

server {
    listen 80;
    server_name your-domain.com;

    location /api/ {
        proxy_pass http://backend;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    location / {
        proxy_pass http://frontend;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### SSL证书
使用Let's Encrypt获取免费SSL证书：

```bash
# 安装certbot
sudo apt install certbot python3-certbot-nginx

# 获取证书
sudo certbot --nginx -d your-domain.com
```

## 监控和日志

### 1. 应用监控
- 使用Prometheus + Grafana监控系统指标
- 配置告警规则
- 监控API响应时间和错误率

### 2. 日志管理
- 使用ELK Stack收集和分析日志
- 配置日志轮转
- 设置日志级别

### 3. 性能优化
- 启用Gzip压缩
- 配置CDN加速
- 使用Redis缓存
- 数据库查询优化

## 备份和恢复

### 1. 数据库备份
```bash
# 创建备份
docker exec postgres pg_dump -U ai_chat ai_chat > backup.sql

# 恢复备份
docker exec -i postgres psql -U ai_chat ai_chat < backup.sql
```

### 2. 文件备份
```bash
# 备份上传文件
tar -czf uploads.tar.gz uploads/

# 恢复文件
tar -xzf uploads.tar.gz
```

## 安全配置

### 1. 网络安全
- 配置防火墙规则
- 使用VPN访问管理接口
- 限制数据库和Redis的访问

### 2. 应用安全
- 定期更新依赖包
- 使用HTTPS
- 配置CORS策略
- 实施API限流

### 3. 数据安全
- 加密敏感数据
- 定期备份
- 访问权限控制
- 审计日志

## 故障排除

### 1. 常见问题
- 服务启动失败：检查端口占用和配置
- 数据库连接失败：检查网络和凭据
- AI调用失败：检查API密钥和网络

### 2. 日志查看
```bash
# 查看所有服务日志
docker-compose logs -f

# 查看特定服务日志
docker-compose logs -f backend
```

### 3. 性能调优
- 调整数据库连接池大小
- 优化Redis内存使用
- 配置应用缓存策略

## 更新和维护

### 1. 版本更新
```bash
# 拉取最新代码
git pull origin main

# 重新构建和部署
docker-compose up --build -d
```

### 2. 数据迁移
```bash
# 运行数据库迁移
docker-compose exec backend ./migrate up
```

### 3. 清理资源
```bash
# 清理未使用的镜像
docker image prune -f

# 清理未使用的容器
docker container prune -f
```
