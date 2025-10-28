#!/bin/bash

# FeedStream Video - 本地开发环境初始化脚本

set -e

echo "================================"
echo "FeedStream Video 环境初始化"
echo "================================"

# 检查 Docker 是否安装
if ! command -v docker &> /dev/null; then
    echo "❌ Docker 未安装，请先安装 Docker"
    exit 1
fi

# 检查 Docker Compose 是否安装
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose 未安装，请先安装 Docker Compose"
    exit 1
fi

echo ""
echo "📦 启动依赖服务..."
docker-compose -f deployments/docker-compose.yml up -d

echo ""
echo "⏳ 等待服务启动..."
sleep 10

echo ""
echo "📥 下载 Go 依赖..."
go mod download
go mod tidy

echo ""
echo "🔨 编译 Proto 文件..."
if ! command -v protoc &> /dev/null; then
    echo "⚠️  protoc 未安装，跳过 Proto 编译"
else
    make gen-proto
fi

echo ""
echo "✅ 环境初始化完成！"
echo ""
echo "接下来的步骤："
echo "1. 运行数据库迁移: make migrate"
echo "2. 启动服务: make run-user-service"
echo ""
