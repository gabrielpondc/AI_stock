#! /bin/bash

echo "🚀 开始编译 go-stock (Windows amd64)..."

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

# 3. 交叉编译后端 for Windows
echo "🔨 交叉编译后端 (Windows amd64)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o app.exe .

echo "✅ 编译完成！"
echo ""
echo "输出文件: app.exe"
echo "运行方式: .\\app.exe --web --addr=\"0.0.0.0:9090\" --chrome \"C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe\""
