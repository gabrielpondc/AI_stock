#! /bin/bash

echo "🚀 开始编译 go-stock (macOS Universal)..."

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

# 3. 编译两个架构
echo "🔨 编译后端 (ARM64)..."
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o app-arm64 .

echo "🔨 编译后端 (AMD64)..."
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o app-amd64 .

# 4. 合并为 Universal Binary
echo "🔗 合并为 Universal Binary..."
lipo -create -output app-darwin-universal app-arm64 app-amd64

# 5. 清理临时文件
rm app-arm64 app-amd64

echo "✅ 编译完成！"
echo ""
echo "输出文件: app-darwin-universal"
echo "运行方式: ./app-darwin-universal --web --addr=\"0.0.0.0:9090\""
