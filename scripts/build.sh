#! /bin/bash

echo "🚀 开始编译 go-stock..."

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

# 3. 编译后端 (当前平台)
echo "🔨 编译后端..."
go build -o app .

echo "✅ 编译完成！"
echo ""
echo "运行方式: ./app --web --addr=\"0.0.0.0:8080\""
