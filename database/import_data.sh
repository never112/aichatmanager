#!/bin/bash

# AI聊天管理平台 - 数据库快速导入脚本
# 使用方法: ./import_data.sh [mysql_host] [mysql_port] [mysql_user] [mysql_password] [database_name]

# 默认参数
MYSQL_HOST=${1:-localhost}
MYSQL_PORT=${2:-3306}
MYSQL_USER=${3:-root}
MYSQL_PASSWORD=${4:-}
MYSQL_DATABASE=${5:-aatest01}

echo "🚀 开始导入AI聊天管理平台数据..."
echo "📊 数据库配置:"
echo "   主机: $MYSQL_HOST"
echo "   端口: $MYSQL_PORT"
echo "   用户: $MYSQL_USER"
echo "   数据库: $MYSQL_DATABASE"

# 检查MySQL连接
echo ""
echo "🔍 检查数据库连接..."
mysql -h$MYSQL_HOST -P$MYSQL_PORT -u$MYSQL_USER -p$MYSQL_PASSWORD -e "SELECT VERSION();" > /dev/null 2>&1

if [ $? -ne 0 ]; then
    echo "❌ 数据库连接失败，请检查配置"
    exit 1
fi

echo "✅ 数据库连接成功"

# 创建数据库（如果不存在）
echo ""
echo "📝 创建数据库..."
mysql -h$MYSQL_HOST -P$MYSQL_PORT -u$MYSQL_USER -p$MYSQL_PASSWORD -e "CREATE DATABASE IF NOT EXISTS $MYSQL_DATABASE DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;" 2>/dev/null

if [ $? -eq 0 ]; then
    echo "✅ 数据库创建成功"
else
    echo "⚠️  数据库可能已存在，继续导入数据"
fi

# 导入基础结构和数据
echo ""
echo "🏗️  导入基础数据库结构..."
mysql -h$MYSQL_HOST -P$MYSQL_PORT -u$MYSQL_USER -p$MYSQL_PASSWORD $MYSQL_DATABASE < init.sql 2>/dev/null

if [ $? -eq 0 ]; then
    echo "✅ 基础结构导入成功"
else
    echo "❌ 基础结构导入失败"
    exit 1
fi

# 导入丰富的数据
echo ""
echo "📊 导入丰富的测试数据..."
echo "   导入用户和机器人数据..."
mysql -h$MYSQL_HOST -P$MYSQL_PORT -u$MYSQL_USER -p$MYSQL_PASSWORD $MYSQL_DATABASE < rich_data.sql 2>/dev/null

if [ $? -eq 0 ]; then
    echo "   ✅ 用户和机器人数据导入成功"
else
    echo "   ⚠️  用户和机器人数据导入失败，尝试导入部分数据"
fi

echo "   导入聊天消息数据..."
mysql -h$MYSQL_HOST -P$MYSQL_PORT -u$MYSQL_USER -p$MYSQL_PASSWORD $MYSQL_DATABASE < chat_messages.sql 2>/dev/null

if [ $? -eq 0 ]; then
    echo "   ✅ 聊天消息数据导入成功"
else
    echo "   ⚠️  聊天消息数据导入失败"
fi

echo "   导入日志和统计数据..."
mysql -h$MYSQL_HOST -P$MYSQL_PORT -u$MYSQL_USER -p$MYSQL_PASSWORD $MYSQL_DATABASE < logs_and_stats.sql 2>/dev/null

if [ $? -eq 0 ]; then
    echo "   ✅ 日志和统计数据导入成功"
else
    echo "   ⚠️  日志和统计数据导入失败"
fi

# 验证数据导入
echo ""
echo "🔍 验证数据导入..."
USER_COUNT=$(mysql -h$MYSQL_HOST -P$MYSQL_PORT -u$MYSQL_USER -p$MYSQL_PASSWORD -sN -e "SELECT COUNT(*) FROM $MYSQL_DATABASE.users;" 2>/dev/null)
CHATBOT_COUNT=$(mysql -h$MYSQL_HOST -P$MYSQL_PORT -u$MYSQL_USER -p$MYSQL_PASSWORD -sN -e "SELECT COUNT(*) FROM $MYSQL_DATABASE.chatbots;" 2>/dev/null)
SESSION_COUNT=$(mysql -h$MYSQL_HOST -P$MYSQL_PORT -u$MYSQL_USER -p$MYSQL_PASSWORD -sN -e "SELECT COUNT(*) FROM $MYSQL_DATABASE.chat_sessions;" 2>/dev/null)
MESSAGE_COUNT=$(mysql -h$MYSQL_HOST -P$MYSQL_PORT -u$MYSQL_USER -p$MYSQL_PASSWORD -sN -e "SELECT COUNT(*) FROM $MYSQL_DATABASE.chat_messages;" 2>/dev/null)
LOG_COUNT=$(mysql -h$MYSQL_HOST -P$MYSQL_PORT -u$MYSQL_USER -p$MYSQL_PASSWORD -sN -e "SELECT COUNT(*) FROM $MYSQL_DATABASE.chatbot_usage_logs;" 2>/dev/null)

echo "📈 数据导入统计:"
echo "   👥 用户数据: ${USER_COUNT:-0} 条"
echo "   🤖 聊天机器人: ${CHATBOT_COUNT:-0} 个"
echo "   💬 聊天会话: ${SESSION_COUNT:-0} 个"
echo "   📨 聊天消息: ${MESSAGE_COUNT:-0} 条"
echo "   📋 使用日志: ${LOG_COUNT:-0} 条"

# 显示登录信息
echo ""
echo "🔑 默认登录账号:"
echo "   用户名: admin"
echo "   密码: 123456"

echo ""
echo "🎉 数据导入完成！"
echo "🌐 现在可以启动应用程序了"
echo ""
echo "💡 提示:"
echo "   - 如果某些数据导入失败，可以单独执行对应的SQL文件"
echo "   - 完整初始化请使用: mysql -h$MYSQL_HOST -P$MYSQL_PORT -u$MYSQL_USER -p$MYSQL_PASSWORD $MYSQL_DATABASE < init_rich_data.sql"
echo "   - 更多信息请查看 database/README.md"