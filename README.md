# AI问答系统

基于火山引擎AI模型的智能问答平台，支持多轮对话、流式输出、知识库问答等功能。

## 功能特性

### 基础功能
- 用户注册/登录系统
- 多轮对话与上下文管理
- 流式输出体验
- 对话历史存储
- 权限控制系统

### 高级功能
- 对话标签与搜索
- 收藏与导出功能
- RAG知识库问答
- 多模型切换
- 团队账号管理
- 智能提示词模板
- 监控与日志系统

## 技术栈

- **后端**: Golang + Gin + GORM
- **数据库**: PostgreSQL + Redis
- **前端**: React + TypeScript + Ant Design
- **AI服务**: 火山引擎AI模型
- **部署**: Docker + Docker Compose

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
│   │   └── monitor/       # 监控服务
│   ├── pkg/               # 公共包
│   └── migrations/        # 数据库迁移
├── frontend/              # 前端应用
├── docker-compose.yml     # 容器编排
└── README.md
```

## 快速开始

1. 克隆项目
2. 配置环境变量
3. 启动服务：`docker-compose up -d`
4. 访问：http://localhost:3000

## 开发计划

- [x] 系统架构设计
- [ ] 后端基础框架
- [ ] 用户认证系统
- [ ] AI对话服务
- [ ] 前端界面开发
- [ ] 高级功能实现
- [ ] 测试与部署

