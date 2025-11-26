#!/bin/bash

# AI聊天管理平台启动脚本

echo "🚀 启动AI聊天管理平台..."

# 检查环境
echo "📋 检查环境依赖..."

# 检查Go
if ! command -v go &> /dev/null; then
    echo "❌ Go未安装，请先安装Go 1.21+"
    exit 1
fi

# 检查Node.js
if ! command -v node &> /dev/null; then
    echo "❌ Node.js未安装，请先安装Node.js 16+"
    exit 1
fi

# 检查MySQL
if ! command -v mysql &> /dev/null; then
    echo "⚠️  MySQL命令未找到，请确保MySQL已安装并运行"
fi

echo "✅ 环境检查完成"

# 初始化数据库
echo "🗄️  初始化数据库..."
read -p "请输入MySQL root密码: " mysql_password

if mysql -u root -p$mysql_password -e "USE aichatmgnt;" 2>/dev/null; then
    echo "✅ 数据库已存在"
else
    echo "📝 创建数据库和表结构..."
    mysql -u root -p$mysql_password < database/init.sql
    if [ $? -eq 0 ]; then
        echo "✅ 数据库初始化完成"
    else
        echo "❌ 数据库初始化失败"
        exit 1
    fi
fi

# 启动后端
echo "🔧 启动后端服务..."
cd backend

# 安装Go依赖
echo "📦 安装Go依赖..."
go mod download

# 检查配置文件
if [ ! -f "config/config.yaml" ]; then
    echo "📝 创建配置文件..."
    mkdir -p config
    cat > config/config.yaml << EOF
server:
  port: 8080
  mode: debug

database:
  host: localhost
  port: 3306
  username: root
  password: "$mysql_password"
  database: aichatmgnt
  charset: utf8mb4
  parse_time: true
  loc: Local

jwt:
  secret: aichatmgnt-secret-key
  expire_hours: 24

cors:
  allow_origins: ["*"]
  allow_methods: ["GET", "POST", "PUT", "DELETE", "OPTIONS"]
  allow_headers: ["Origin", "Content-Type", "Authorization"]

upload:
  max_size: 10485760
  path: ./uploads
EOF
    echo "✅ 配置文件创建完成"
fi

# 启动后端（后台运行）
echo "🚀 启动后端服务（端口8080）..."
nohup go run main.go > ../logs/backend.log 2>&1 &
BACKEND_PID=$!
echo "✅ 后端服务已启动，PID: $BACKEND_PID"

cd ..

# 启动前端
echo "🎨 启动前端服务..."
cd frontend

# 安装依赖
if [ ! -d "node_modules" ]; then
    echo "📦 安装前端依赖..."
    npm install
fi

# 启动前端（后台运行）
echo "🚀 启动前端服务（端口3000）..."
nohup npm run serve > ../logs/frontend.log 2>&1 &
FRONTEND_PID=$!
echo "✅ 前端服务已启动，PID: $FRONTEND_PID"

cd ..

# 创建日志目录
mkdir -p logs

# 保存PID到文件
echo $BACKEND_PID > logs/backend.pid
echo $FRONTEND_PID > logs/frontend.pid

echo ""
echo "🎉 AI聊天管理平台启动完成！"
echo ""
echo "📱 前端地址: http://localhost:3000"
echo "🔧 后端地址: http://localhost:8080"
echo "📊 API文档: http://localhost:8080/health"
echo ""
echo "👤 默认账号: admin"
echo "🔑 默认密码: 123456"
echo ""
echo "📝 日志文件:"
echo "   - 后端日志: logs/backend.log"
echo "   - 前端日志: logs/frontend.log"
echo ""
echo "🛑 停止服务: ./stop.sh"
echo ""

# 等待服务启动
echo "⏳ 等待服务启动..."
sleep 5

# 检查服务状态
if kill -0 $BACKEND_PID 2>/dev/null; then
    echo "✅ 后端服务运行正常"
else
    echo "❌ 后端服务启动失败，请检查日志: logs/backend.log"
fi

if kill -0 $FRONTEND_PID 2>/dev/null; then
    echo "✅ 前端服务运行正常"
else
    echo "❌ 前端服务启动失败，请检查日志: logs/frontend.log"
fi