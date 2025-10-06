#!/bin/bash

# API测试脚本

API_BASE="http://localhost:8080/api"

echo "🧪 开始API测试..."

# 测试用户注册
echo "📝 测试用户注册..."
REGISTER_RESPONSE=$(curl -s -X POST "$API_BASE/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "123456"
  }')

echo "注册响应: $REGISTER_RESPONSE"

# 测试用户登录
echo "🔐 测试用户登录..."
LOGIN_RESPONSE=$(curl -s -X POST "$API_BASE/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "123456"
  }')

echo "登录响应: $LOGIN_RESPONSE"

# 提取token
TOKEN=$(echo $LOGIN_RESPONSE | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
echo "获取到token: $TOKEN"

if [ -z "$TOKEN" ]; then
    echo "❌ 登录失败，无法获取token"
    exit 1
fi

# 测试获取用户信息
echo "👤 测试获取用户信息..."
curl -s -X GET "$API_BASE/users/profile" \
  -H "Authorization: Bearer $TOKEN" | jq .

# 测试创建对话
echo "💬 测试创建对话..."
CONVERSATION_RESPONSE=$(curl -s -X POST "$API_BASE/conversations" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "测试对话",
    "model": "doubao-pro-4k"
  }')

echo "创建对话响应: $CONVERSATION_RESPONSE"

# 提取对话ID
CONVERSATION_ID=$(echo $CONVERSATION_RESPONSE | grep -o '"id":[0-9]*' | cut -d':' -f2)
echo "获取到对话ID: $CONVERSATION_ID"

if [ -z "$CONVERSATION_ID" ]; then
    echo "❌ 创建对话失败"
    exit 1
fi

# 测试发送消息
echo "📤 测试发送消息..."
curl -s -X POST "$API_BASE/conversations/$CONVERSATION_ID/messages" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "content": "你好，这是一个测试消息",
    "role": "user"
  }' | jq .

# 测试获取对话列表
echo "📋 测试获取对话列表..."
curl -s -X GET "$API_BASE/conversations" \
  -H "Authorization: Bearer $TOKEN" | jq .

# 测试创建标签
echo "🏷️  测试创建标签..."
TAG_RESPONSE=$(curl -s -X POST "$API_BASE/tags" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "测试标签",
    "color": "#ff0000"
  }')

echo "创建标签响应: $TAG_RESPONSE"

# 测试获取标签列表
echo "📋 测试获取标签列表..."
curl -s -X GET "$API_BASE/tags" \
  -H "Authorization: Bearer $TOKEN" | jq .

# 测试上传文档
echo "📄 测试上传文档..."
curl -s -X POST "$API_BASE/documents/upload" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "测试文档",
    "content": "这是一个测试文档的内容",
    "file_type": "txt"
  }' | jq .

# 测试获取文档列表
echo "📚 测试获取文档列表..."
curl -s -X GET "$API_BASE/documents" \
  -H "Authorization: Bearer $TOKEN" | jq .

# 测试创建团队
echo "👥 测试创建团队..."
TEAM_RESPONSE=$(curl -s -X POST "$API_BASE/teams" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "测试团队"
  }')

echo "创建团队响应: $TEAM_RESPONSE"

# 测试获取团队列表
echo "👥 测试获取团队列表..."
curl -s -X GET "$API_BASE/teams" \
  -H "Authorization: Bearer $TOKEN" | jq .

# 测试获取使用统计
echo "📊 测试获取使用统计..."
curl -s -X GET "$API_BASE/monitor/stats" \
  -H "Authorization: Bearer $TOKEN" | jq .

echo "✅ API测试完成！"


