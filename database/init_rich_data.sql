-- AI聊天记录管理平台 - 完整数据库初始化脚本（包含丰富的测试数据）
-- 创建数据库
CREATE DATABASE IF NOT EXISTS aatest01 DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE aatest01;

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE COMMENT '用户名',
    password VARCHAR(255) NOT NULL COMMENT '密码',
    email VARCHAR(100) COMMENT '邮箱',
    phone VARCHAR(20) COMMENT '手机号',
    avatar VARCHAR(255) COMMENT '头像URL',
    role ENUM('admin', 'user') DEFAULT 'user' COMMENT '角色',
    status ENUM('active', 'inactive') DEFAULT 'active' COMMENT '状态',
    last_login_at TIMESTAMP NULL COMMENT '最后登录时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    deleted_at TIMESTAMP NULL COMMENT '删除时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- 聊天机器人表
CREATE TABLE IF NOT EXISTS chatbots (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL COMMENT '机器人名称',
    description TEXT COMMENT '描述',
    avatar VARCHAR(255) COMMENT '头像URL',
    model VARCHAR(50) COMMENT 'AI模型',
    api_key VARCHAR(255) COMMENT 'API密钥',
    api_url VARCHAR(255) COMMENT 'API地址',
    system_prompt TEXT COMMENT '系统提示词',
    temperature DECIMAL(3,2) DEFAULT 0.7 COMMENT '温度参数',
    max_tokens INT DEFAULT 2000 COMMENT '最大token数',
    status ENUM('active', 'inactive') DEFAULT 'active' COMMENT '状态',
    created_by BIGINT COMMENT '创建者ID',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    deleted_at TIMESTAMP NULL COMMENT '删除时间',
    FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='聊天机器人表';

-- 聊天会话表
CREATE TABLE IF NOT EXISTS chat_sessions (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(200) NOT NULL COMMENT '会话标题',
    user_id BIGINT NOT NULL COMMENT '用户ID',
    chatbot_id BIGINT NOT NULL COMMENT '机器人ID',
    status ENUM('active', 'archived', 'deleted') DEFAULT 'active' COMMENT '状态',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    deleted_at TIMESTAMP NULL COMMENT '删除时间',
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (chatbot_id) REFERENCES chatbots(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='聊天会话表';

-- 聊天记录表
CREATE TABLE IF NOT EXISTS chat_messages (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    session_id BIGINT NOT NULL COMMENT '会话ID',
    user_id BIGINT NOT NULL COMMENT '用户ID',
    chatbot_id BIGINT NOT NULL COMMENT '机器人ID',
    message_type ENUM('user', 'bot') NOT NULL COMMENT '消息类型',
    content TEXT NOT NULL COMMENT '消息内容',
    tokens_used INT DEFAULT 0 COMMENT '使用的token数量',
    is_read BOOLEAN DEFAULT FALSE COMMENT '是否已读',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    deleted_at TIMESTAMP NULL COMMENT '删除时间',
    FOREIGN KEY (session_id) REFERENCES chat_sessions(id),
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (chatbot_id) REFERENCES chatbots(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='聊天记录表';

-- 机器人使用记录表
CREATE TABLE IF NOT EXISTS chatbot_usage_logs (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    chatbot_id BIGINT NOT NULL COMMENT '机器人ID',
    user_id BIGINT NOT NULL COMMENT '用户ID',
    session_id BIGINT COMMENT '会话ID',
    message_id BIGINT COMMENT '消息ID',
    action VARCHAR(50) NOT NULL COMMENT '操作类型',
    request TEXT COMMENT '请求内容',
    response TEXT COMMENT '响应内容',
    tokens_used INT DEFAULT 0 COMMENT '使用的token数量',
    cost DECIMAL(10,6) DEFAULT 0 COMMENT '费用',
    status ENUM('success', 'error', 'timeout') DEFAULT 'success' COMMENT '状态',
    error_message TEXT COMMENT '错误信息',
    response_time INT COMMENT '响应时间(ms)',
    ip_address VARCHAR(45) COMMENT 'IP地址',
    user_agent TEXT COMMENT '用户代理',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    FOREIGN KEY (chatbot_id) REFERENCES chatbots(id),
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (session_id) REFERENCES chat_sessions(id),
    FOREIGN KEY (message_id) REFERENCES chat_messages(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='机器人使用记录表';

-- 聊天记录统计表
CREATE TABLE IF NOT EXISTS chat_statistics (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT COMMENT '用户ID',
    chatbot_id BIGINT COMMENT '机器人ID',
    stat_date DATE NOT NULL COMMENT '统计日期',
    total_messages INT DEFAULT 0 COMMENT '总消息数',
    user_messages INT DEFAULT 0 COMMENT '用户消息数',
    bot_messages INT DEFAULT 0 COMMENT '机器人消息数',
    total_tokens INT DEFAULT 0 COMMENT '总token数',
    total_cost DECIMAL(10,6) DEFAULT 0 COMMENT '总费用',
    total_sessions INT DEFAULT 0 COMMENT '总会话数',
    active_sessions INT DEFAULT 0 COMMENT '活跃会话数',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (chatbot_id) REFERENCES chatbots(id),
    UNIQUE KEY unique_user_bot_date (user_id, chatbot_id, stat_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='聊天记录统计表';

-- 系统配置表
CREATE TABLE IF NOT EXISTS system_configs (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    config_key VARCHAR(100) NOT NULL UNIQUE COMMENT '配置键',
    config_value TEXT COMMENT '配置值',
    description VARCHAR(255) COMMENT '描述',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统配置表';

-- 创建索引优化查询性能
CREATE INDEX idx_chat_messages_session_id ON chat_messages(session_id);
CREATE INDEX idx_chat_messages_user_id ON chat_messages(user_id);
CREATE INDEX idx_chat_messages_chatbot_id ON chat_messages(chatbot_id);
CREATE INDEX idx_chat_messages_created_at ON chat_messages(created_at);
CREATE INDEX idx_chat_sessions_user_id ON chat_sessions(user_id);
CREATE INDEX idx_chat_sessions_chatbot_id ON chat_sessions(chatbot_id);
CREATE INDEX idx_chatbot_usage_logs_chatbot_id ON chatbot_usage_logs(chatbot_id);
CREATE INDEX idx_chatbot_usage_logs_user_id ON chatbot_usage_logs(user_id);
CREATE INDEX idx_chatbot_usage_logs_created_at ON chatbot_usage_logs(created_at);
CREATE INDEX idx_chat_statistics_user_id ON chat_statistics(user_id);
CREATE INDEX idx_chat_statistics_chatbot_id ON chat_statistics(chatbot_id);
CREATE INDEX idx_chat_statistics_stat_date ON chat_statistics(stat_date);

-- ===== 开始导入丰富的测试数据 =====

-- 导入用户数据 (100个用户)
-- NOTE: 这里会调用之前创建的 rich_data.sql 文件
SOURCE /Users/mac/Documents/project/test/aichatmgnt/database/rich_data.sql;

-- 导入聊天消息数据
-- NOTE: 这里会调用之前创建的 chat_messages.sql 文件
SOURCE /Users/mac/Documents/project/test/aichatmgnt/database/chat_messages.sql;

-- 导入使用日志和统计数据
-- NOTE: 这里会调用之前创建的 logs_and_stats.sql 文件
SOURCE /Users/mac/Documents/project/test/aichatmgnt/database/logs_and_stats.sql;

-- 数据初始化完成提示
SELECT 'AI聊天记录管理平台数据库初始化完成！' as message,
       '用户数据: 100条' as users_count,
       '机器人数据: 50条' as chatbots_count,
       '会话数据: 300条' as sessions_count,
       '消息数据: 500+条' as messages_count,
       '使用日志: 200条' as logs_count,
       '统计数据: 180条' as statistics_count;