#! /bin/bash

echo "🚀 开始编译 go-stock (Linux amd64)..."

cd "$(dirname "$0")/.."

# 1. 编译前端
echo "📦 编译前端..."
cd frontend
npm install
npm run build
cd ..

# 2. 下载Go依赖
echo "📥 整理Go依赖..."
go mod tidy

# 3. 编译后端 for Linux
echo "🔨 编译后端 (Linux amd64)..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app-linux-amd64 .

echo "✅ 编译完成！"
echo ""
echo "输出文件: app-linux-amd64"
echo "运行方式: ./app-linux-amd64 --web --addr=\"0.0.0.0:9090\""
