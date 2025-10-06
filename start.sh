#!/bin/bash

# AI问答系统启动脚本

echo "🚀 启动AI问答系统..."

# 检查Docker是否安装
if ! command -v docker &> /dev/null; then
    echo "❌ Docker未安装，请先安装Docker"
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose未安装，请先安装Docker Compose"
    exit 1
fi

# 创建环境配置文件
if [ ! -f backend/.env ]; then
    echo "📝 创建环境配置文件..."
    cp backend/env.example backend/.env
    echo "⚠️  请编辑 backend/.env 文件，配置火山引擎API密钥"
fi

# 构建并启动服务
echo "🔨 构建并启动服务..."
docker-compose up --build -d

# 等待服务启动
echo "⏳ 等待服务启动..."
sleep 10

# 检查服务状态
echo "🔍 检查服务状态..."
docker-compose ps

echo "✅ 服务启动完成！"
echo "🌐 前端地址: http://localhost:3000"
echo "🔧 后端地址: http://localhost:8080"
echo "📊 数据库地址: localhost:5432"
echo "🗄️  Redis地址: localhost:6379"

echo ""
echo "📖 使用说明："
echo "1. 访问 http://localhost:3000 注册账户"
echo "2. 在 backend/.env 中配置火山引擎API密钥"
echo "3. 重启服务: docker-compose restart"
echo ""
echo "🛠️  管理命令："
echo "查看日志: docker-compose logs -f"
echo "停止服务: docker-compose down"
echo "重启服务: docker-compose restart"

