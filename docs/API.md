# API文档

## 认证接口

### 用户注册
```
POST /api/auth/register
```

**请求体：**
```json
{
  "username": "string",
  "email": "string",
  "password": "string"
}
```

**响应：**
```json
{
  "message": "注册成功",
  "user": {
    "id": 1,
    "username": "string",
    "email": "string",
    "role": "user",
    "level": 1
  }
}
```

### 用户登录
```
POST /api/auth/login
```

**请求体：**
```json
{
  "username": "string",
  "password": "string"
}
```

**响应：**
```json
{
  "user": {
    "id": 1,
    "username": "string",
    "email": "string",
    "role": "user",
    "level": 1
  },
  "token": "jwt_token"
}
```

## 对话接口

### 获取对话列表
```
GET /api/conversations?page=1&page_size=20
```

**响应：**
```json
{
  "conversations": [
    {
      "id": 1,
      "title": "string",
      "model": "doubao-pro-4k",
      "created_at": "2023-01-01T00:00:00Z",
      "updated_at": "2023-01-01T00:00:00Z"
    }
  ],
  "total": 10,
  "page": 1,
  "page_size": 20
}
```

### 创建对话
```
POST /api/conversations
```

**请求体：**
```json
{
  "title": "string",
  "model": "doubao-pro-4k"
}
```

### 发送消息
```
POST /api/conversations/{id}/chat
```

**请求体：**
```json
{
  "message": "string",
  "stream": false
}
```

### 流式对话
```
POST /api/conversations/{id}/chat/stream
```

**请求体：**
```json
{
  "message": "string",
  "stream": true
}
```

## 标签接口

### 获取标签列表
```
GET /api/tags
```

### 创建标签
```
POST /api/tags
```

**请求体：**
```json
{
  "name": "string",
  "color": "#1890ff"
}
```

### 给消息添加标签
```
POST /api/tags/messages/{id}
```

**请求体：**
```json
{
  "tag_id": 1
}
```

## 搜索接口

### 搜索消息
```
GET /api/search/messages?keyword=搜索词&tag_id=1
```

## 收藏接口

### 获取收藏列表
```
GET /api/favorites?page=1&page_size=20
```

### 添加收藏
```
POST /api/favorites/messages/{id}
```

### 取消收藏
```
DELETE /api/favorites/messages/{id}
```

## 导出接口

### 导出对话
```
GET /api/export/conversations/{id}?format=markdown
```

支持格式：`markdown`, `json`

## 知识库接口

### 获取文档列表
```
GET /api/documents?page=1&page_size=20
```

### 上传文档
```
POST /api/documents/upload
```

**请求体：**
```json
{
  "title": "string",
  "content": "string",
  "file_type": "txt"
}
```

### 搜索文档
```
GET /api/documents/search?query=搜索词&top_k=5
```

### RAG对话
```
POST /api/rag/conversations/{id}/chat
```

**请求体：**
```json
{
  "query": "string"
}
```

## 团队接口

### 获取团队列表
```
GET /api/teams
```

### 创建团队
```
POST /api/teams
```

**请求体：**
```json
{
  "name": "string"
}
```

### 邀请成员
```
POST /api/teams/{id}/invite
```

**请求体：**
```json
{
  "user_id": 1,
  "role": "member"
}
```

## 监控接口

### 获取使用统计
```
GET /api/monitor/stats?start_date=2023-01-01&end_date=2023-12-31
```

### 获取错误日志
```
GET /api/monitor/errors?limit=50
```

### 系统健康检查
```
GET /api/monitor/health
```


