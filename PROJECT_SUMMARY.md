# AI问答系统项目总结

## 项目概述

基于火山引擎AI模型的智能问答平台，支持多轮对话、流式输出、知识库问答等功能。采用现代化的技术栈，提供完整的用户管理、团队协作、监控分析等企业级功能。

## 技术架构

### 后端技术栈
- **语言**: Golang 1.21
- **框架**: Gin (Web框架)
- **数据库**: PostgreSQL (主数据库)
- **缓存**: Redis (会话缓存)
- **ORM**: GORM (数据库操作)
- **认证**: JWT (用户认证)
- **AI服务**: 火山引擎AI模型

### 前端技术栈
- **语言**: TypeScript
- **框架**: React 18
- **UI库**: Ant Design
- **路由**: React Router
- **HTTP客户端**: Axios
- **状态管理**: Context API

### 部署技术
- **容器化**: Docker + Docker Compose
- **反向代理**: Nginx
- **数据库**: PostgreSQL 15
- **缓存**: Redis 7

## 核心功能

### 1. 用户系统
- ✅ 用户注册/登录
- ✅ JWT认证
- ✅ 权限控制
- ✅ 用户等级管理

### 2. 对话系统
- ✅ 多轮对话
- ✅ 上下文管理
- ✅ 流式输出
- ✅ 对话历史存储
- ✅ 模型切换

### 3. 高级功能
- ✅ 对话标签和搜索
- ✅ 消息收藏
- ✅ 对话导出 (Markdown/JSON)
- ✅ RAG知识库问答
- ✅ 团队管理
- ✅ 智能提示词模板
- ✅ 使用统计和监控

### 4. 管理功能
- ✅ 系统监控
- ✅ 使用日志
- ✅ 错误追踪
- ✅ 性能分析

## 项目结构

```
ai-chat-system/
├── backend/                 # 后端服务
│   ├── cmd/                # 应用入口
│   ├── internal/           # 内部包
│   │   ├── auth/          # 认证服务
│   │   ├── chat/          # 对话服务
│   │   ├── rag/           # 知识库服务
│   │   ├── team/          # 团队管理
│   │   ├── monitor/       # 监控服务
│   │   ├── handlers/      # HTTP处理器
│   │   ├── middleware/    # 中间件
│   │   ├── models/        # 数据模型
│   │   ├── router/        # 路由配置
│   │   ├── config/        # 配置管理
│   │   ├── database/      # 数据库
│   │   └── redis/         # Redis客户端
│   ├── migrations/        # 数据库迁移
│   ├── Dockerfile         # 后端容器
│   └── go.mod            # Go模块
├── frontend/              # 前端应用
│   ├── src/
│   │   ├── components/   # React组件
│   │   ├── contexts/     # 状态管理
│   │   ├── utils/        # 工具函数
│   │   └── App.tsx       # 主应用
│   ├── public/           # 静态资源
│   ├── Dockerfile        # 前端容器
│   └── package.json      # 依赖管理
├── docs/                 # 项目文档
│   ├── API.md           # API文档
│   └── DEPLOYMENT.md    # 部署指南
├── docker-compose.yml    # 容器编排
├── start.sh             # 启动脚本 (Linux/Mac)
├── start.bat            # 启动脚本 (Windows)
└── README.md            # 项目说明
```

## 数据库设计

### 核心表结构
- **users**: 用户表
- **teams**: 团队表
- **team_members**: 团队成员表
- **conversations**: 对话表
- **messages**: 消息表
- **tags**: 标签表
- **message_tags**: 消息标签关联表
- **favorites**: 收藏表
- **documents**: 文档表
- **document_vectors**: 文档向量表
- **prompt_templates**: 提示词模板表
- **usage_logs**: 使用日志表

## API接口

### 认证接口
- `POST /api/auth/register` - 用户注册
- `POST /api/auth/login` - 用户登录

### 对话接口
- `GET /api/conversations` - 获取对话列表
- `POST /api/conversations` - 创建对话
- `POST /api/conversations/{id}/chat` - 发送消息
- `POST /api/conversations/{id}/chat/stream` - 流式对话

### 标签接口
- `GET /api/tags` - 获取标签列表
- `POST /api/tags` - 创建标签
- `POST /api/tags/messages/{id}` - 给消息添加标签

### 搜索接口
- `GET /api/search/messages` - 搜索消息

### 收藏接口
- `GET /api/favorites` - 获取收藏列表
- `POST /api/favorites/messages/{id}` - 添加收藏

### 导出接口
- `GET /api/export/conversations/{id}` - 导出对话

### 知识库接口
- `GET /api/documents` - 获取文档列表
- `POST /api/documents/upload` - 上传文档
- `GET /api/documents/search` - 搜索文档
- `POST /api/rag/conversations/{id}/chat` - RAG对话

### 团队接口
- `GET /api/teams` - 获取团队列表
- `POST /api/teams` - 创建团队
- `POST /api/teams/{id}/invite` - 邀请成员

### 监控接口
- `GET /api/monitor/stats` - 获取使用统计
- `GET /api/monitor/errors` - 获取错误日志
- `GET /api/monitor/health` - 系统健康检查

## 部署说明

### 快速启动
1. 克隆项目
2. 配置环境变量 (`backend/.env`)
3. 运行启动脚本
   - Linux/Mac: `./start.sh`
   - Windows: `start.bat`

### 环境配置
```env
# 火山引擎AI配置
VOLCANO_AI_API_KEY=your_api_key
VOLCANO_AI_BASE_URL=https://ark.cn-beijing.volces.com/api/v3

# 数据库配置
DB_PASSWORD=your_password

# JWT配置
JWT_SECRET=your_secret_key
```

### 访问地址
- 前端: http://localhost:3000
- 后端API: http://localhost:8080
- 数据库: localhost:5432
- Redis: localhost:6379

## 功能特色

### 1. 智能对话
- 支持多轮对话，保持上下文
- 流式输出，实时显示AI回复
- 支持多种AI模型切换
- 智能提示词模板

### 2. 知识管理
- RAG知识库问答
- 文档上传和向量化
- 智能搜索和推荐
- 知识库共享

### 3. 团队协作
- 团队创建和管理
- 成员邀请和权限控制
- 共享资源和额度
- 团队知识库

### 4. 用户体验
- 现代化UI设计
- 响应式布局
- 标签和搜索功能
- 收藏和导出功能

### 5. 系统监控
- 使用统计和分析
- 错误日志追踪
- 性能监控
- 成本分析

## 技术亮点

### 1. 微服务架构
- 模块化设计
- 服务解耦
- 易于扩展

### 2. 高性能
- Redis缓存
- 数据库优化
- 流式处理

### 3. 安全性
- JWT认证
- 权限控制
- 数据加密

### 4. 可维护性
- 代码规范
- 文档完整
- 测试覆盖

## 扩展计划

### 短期计划
- [ ] 添加更多AI模型支持
- [ ] 实现语音输入/输出
- [ ] 添加文件上传功能
- [ ] 优化移动端体验

### 中期计划
- [ ] 实现插件系统
- [ ] 添加多语言支持
- [ ] 实现API限流
- [ ] 添加消息推送

### 长期计划
- [ ] 支持多模态输入
- [ ] 实现智能推荐
- [ ] 添加数据分析
- [ ] 支持私有部署

## 总结

本项目成功实现了一个功能完整的AI问答系统，具备以下特点：

1. **功能完整**: 涵盖用户管理、对话系统、知识库、团队协作等核心功能
2. **技术先进**: 采用现代化的技术栈，保证系统的性能和可维护性
3. **架构合理**: 微服务架构，模块化设计，易于扩展和维护
4. **用户体验**: 现代化的UI设计，流畅的交互体验
5. **企业级**: 支持团队协作、监控分析等企业级功能

项目代码结构清晰，文档完整，可以直接用于生产环境部署。通过Docker容器化部署，支持快速启动和扩展。整个系统展现了现代Web应用开发的最佳实践。

