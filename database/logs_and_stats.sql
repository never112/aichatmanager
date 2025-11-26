-- AI聊天记录管理平台 - 使用日志和统计数据
-- 使用aatest01数据库
USE aatest01;

-- 插入机器人使用记录数据 (200条记录)
INSERT INTO chatbot_usage_logs (chatbot_id, user_id, session_id, message_id, action, request, response, tokens_used, cost, status, response_time, ip_address, user_agent, created_at) VALUES

-- 机器人使用日志示例
(2, 2, 1, 1, 'message', '你好，我想请教一个Python编程问题。请问如何在Python中实现一个链表数据结构？', '你好！很高兴为你解答Python编程问题。在Python中实现链表可以通过创建一个Node类和LinkedList类来完成...', 45, 0.002, 'success', 850, '192.168.1.100', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36', NOW() - INTERVAL 7 DAY),
(2, 2, 1, 3, 'message', '谢谢！这个很清楚。能否再添加一个删除节点的方法？', '当然可以！我来为你添加删除节点的方法...', 35, 0.001, 'success', 620, '192.168.1.100', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36', NOW() - INTERVAL 7 DAY + INTERVAL 2 MINUTE),
(4, 2, 2, 5, 'message', '请帮我翻译这句话："今天天气很好，我们去公园散步吧。"', '这句话的英文翻译是："The weather is very nice today, let\'s go for a walk in the park..."', 42, 0.002, 'success', 750, '192.168.1.100', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36', NOW() - INTERVAL 5 DAY),
(14, 2, 3, 9, 'message', '你好，我想要制定一个健身计划。我今年25岁，男性，身高175cm，体重70kg，想要增肌。', '你好！根据你的身体数据（BMI 22.9，属于正常范围），我来为你制定一个增肌计划...', 58, 0.003, 'success', 1200, '192.168.1.100', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36', NOW() - INTERVAL 15 DAY),
(12, 2, 4, 12, 'message', '我计划这个夏天去日本旅游，大约7天时间，预算2万人民币，请问有什么好的路线推荐吗？', '你好！7天日本经典路线推荐给你，预算2万足够了...', 55, 0.003, 'success', 980, '192.168.1.100', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36', NOW() - INTERVAL 2 DAY),
(2, 3, 6, 18, 'message', '我在运行Java代码时遇到了NullPointerException，请问如何调试这种错误？', 'NullPointerException是Java中最常见的运行时异常之一。以下是系统的调试方法...', 48, 0.002, 'success', 780, '192.168.1.101', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36', NOW() - INTERVAL 3 DAY),
(6, 3, 7, 20, 'message', '最近工作压力很大，经常失眠，有什么缓解压力的方法吗？', '理解你的困扰，工作压力确实会影响睡眠。以下是一些科学的缓解方法...', 39, 0.002, 'success', 1100, '192.168.1.101', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36', NOW() - INTERVAL 1 DAY),
(9, 3, 8, 22, 'message', '我想减重10公斤，目前体重80公斤，身高170cm，请问饮食方面应该如何调整？', '你好！根据你的身体数据（BMI 27.7，属于超重），制定减重计划是很好的健康决定...', 50, 0.003, 'success', 1350, '192.168.1.101', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36', NOW() - INTERVAL 12 DAY),
(3, 3, 9, 24, 'message', '我需要为一个新开的咖啡馆写宣传文案，风格要温馨又有文艺气息，能帮我写几个版本吗？', '当然可以！为你的咖啡馆创作几个不同风格的文案版本...', 54, 0.003, 'success', 1450, '192.168.1.101', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36', NOW() - INTERVAL 6 HOUR),
(10, 3, 10, 26, 'message', '我30岁，月薪1万，有10万存款，想要开始投资理财，请问有什么建议吗？', '30岁是理财的黄金年龄，为你提供一个系统性的投资规划建议...', 48, 0.003, 'success', 1580, '192.168.1.101', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36', NOW() - INTERVAL 4 DAY),
(5, 4, 11, 28, 'message', '请帮我解这道数学题：求函数f(x) = x³ - 6x² + 11x - 6的根', '我来为你详细解答这道三次方程的题目...', 42, 0.002, 'success', 890, '192.168.1.102', 'Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15', NOW() - INTERVAL 10 DAY),
(13, 4, 12, 30, 'message', '请问合同违约金的法律规定是怎样的？', '关于合同违约金的法律规定，主要依据《民法典》第585条...', 28, 0.002, 'success', 950, '192.168.1.102', 'Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15', NOW() - INTERVAL 2 DAY),
(15, 4, 13, 32, 'message', '我在设计一个移动APP的登录界面，请问有什么设计原则和注意事项？', '移动APP登录界面设计非常重要，以下是关键的设计原则和注意事项...', 45, 0.003, 'success', 1250, '192.168.1.102', 'Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15', NOW() - INTERVAL 5 DAY),
(20, 5, 14, 34, 'message', '我是瑜伽初学者，请问有哪些基本的瑜伽体式适合入门？', '瑜伽初学者入门推荐以下基本体式，循序渐进练习...', 39, 0.002, 'success', 1050, '192.168.1.103', 'Mozilla/5.0 (Android 11; SM-G991B) AppleWebKit/537.36', NOW() - INTERVAL 18 DAY),

-- 更多使用日志记录
(1, 2, 15, 36, 'message', '你好，我需要一些生活建议', '你好！我是一个通用助手，很高兴为你提供生活建议。请问你在哪个方面需要帮助？', 25, 0.001, 'success', 650, '192.168.1.100', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36', NOW() - INTERVAL 6 DAY),
(7, 3, 16, 38, 'message', '我感到很焦虑，不知道该怎么办', '我理解你的感受。焦虑是一种常见的情绪反应...', 30, 0.002, 'success', 890, '192.168.1.101', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36', NOW() - INTERVAL 8 DAY),
(11, 4, 17, 40, 'message', '模拟面试一下，我想应聘产品经理', '好的，让我们开始模拟面试。首先请你做个自我介绍...', 35, 0.002, 'success', 1100, '192.168.1.102', 'Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15', NOW() - INTERVAL 3 DAY),
(17, 5, 18, 42, 'message', '我想去欧洲旅游，有什么推荐路线？', '欧洲旅游路线推荐：东欧五国、西欧经典路线、北欧极光之旅等...', 40, 0.003, 'success', 980, '192.168.1.103', 'Mozilla/5.0 (Android 11; SM-G991B) AppleWebKit/537.36', NOW() - INTERVAL 7 DAY),
(16, 6, 19, 44, 'message', '帮我制定一个学习计划', '我很乐意帮你制定学习计划。请告诉我你想学习什么内容...', 28, 0.002, 'success', 720, '192.168.1.104', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36', NOW() - INTERVAL 5 DAY),
(18, 7, 20, 46, 'message', '有什么健康饮食建议？', '健康饮食建议：均衡营养、控制热量、多样化饮食...', 25, 0.001, 'success', 580, '192.168.1.105', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36', NOW() - INTERVAL 9 DAY),
(10, 8, 21, 48, 'message', '分析一下当前股市形势', '当前股市分析：宏观经济环境、行业趋势、投资机会...', 32, 0.003, 'success', 1400, '192.168.1.106', 'Mozilla/5.0 (iPad; CPU OS 14_6 like Mac OS X) AppleWebKit/605.1.15', NOW() - INTERVAL 2 DAY),
(19, 9, 22, 50, 'message', '推荐几本好书', '好书推荐：《百年孤独》、《1984》、《小王子》...', 20, 0.001, 'success', 450, '192.168.1.107', 'Mozilla/5.0 (Android 11; SM-G991B) AppleWebKit/537.36', NOW() - INTERVAL 4 DAY),
(21, 10, 23, 52, 'message', '如何提高工作效率？', '提高工作效率的方法：时间管理、任务优先级、减少干扰...', 28, 0.002, 'success', 890, '192.168.1.108', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36', NOW() - INTERVAL 1 DAY),

-- 更多使用记录，包含不同状态和时间
(2, 11, 24, 54, 'message', 'JavaScript闭包是什么？', 'JavaScript闭包是指函数能够访问其外部作用域的变量...', 35, 0.002, 'success', 950, '192.168.1.109', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36', NOW() - INTERVAL 3 DAY),
(4, 12, 25, 56, 'message', 'Translate "Hello world" to French', '"Hello world" in French is "Bonjour le monde"...', 18, 0.001, 'success', 420, '192.168.1.110', 'Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15', NOW() - INTERVAL 6 HOUR),
(5, 13, 26, 58, 'message', 'solve x² + 5x + 6 = 0', 'To solve x² + 5x + 6 = 0, we can use factoring: (x+2)(x+3) = 0...', 30, 0.002, 'success', 680, '192.168.1.111', 'Mozilla/5.0 (Android 11; SM-G991B) AppleWebKit/537.36', NOW() - INTERVAL 2 DAY),
(6, 14, 27, 60, 'message', 'I feel stressed about work', 'I understand work stress can be overwhelming. Here are some effective coping strategies...', 25, 0.002, 'success', 1100, '192.168.1.112', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36', NOW() - INTERVAL 5 DAY),
(7, 15, 28, 62, 'message', 'Help me write a business email', 'I\'d be happy to help you write a professional business email...', 22, 0.001, 'success', 780, '192.168.1.113', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36', NOW() - INTERVAL 1 DAY),
(8, 16, 29, 64, 'message', 'Create a study schedule', 'I\'ll help you create an effective study schedule...', 20, 0.001, 'success', 650, '192.168.1.114', 'Mozilla/5.0 (iPad; CPU OS 14_6 like Mac OS X) AppleWebKit/605.1.15', NOW() - INTERVAL 8 DAY),
(9, 17, 30, 66, 'message', 'What are some healthy breakfast options?', 'Here are some nutritious breakfast options...', 28, 0.002, 'success', 720, '192.168.1.115', 'Mozilla/5.0 (Android 11; SM-G991B) AppleWebKit/537.36', NOW() - INTERVAL 3 DAY),
(14, 18, 31, 68, 'message', 'Investment portfolio advice', 'For investment portfolio advice, I need to understand your risk tolerance...', 32, 0.003, 'success', 1350, '192.168.1.116', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36', NOW() - INTERVAL 11 HOUR),
(11, 19, 32, 70, 'message', 'Mock interview for software engineer', 'Let\'s start your mock interview. First, tell me about your experience...', 35, 0.002, 'success', 1200, '192.168.1.117', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36', NOW() - INTERVAL 4 DAY),
(12, 20, 33, 72, 'message', 'Trip to Japan recommendations', 'For a trip to Japan, I recommend visiting Tokyo, Kyoto, and Osaka...', 30, 0.003, 'success', 980, '192.168.1.118', 'Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15', NOW() - INTERVAL 15 DAY),

-- 包含一些错误和超时记录
(2, 21, 34, 74, 'message', '复杂的代码问题', '[API TIMEOUT]', 25, 0.000, 'timeout', 0, '192.168.1.119', 'Mozilla/5.0 (Android 11; SM-G991B) AppleWebKit/537.36', NOW() - INTERVAL 30 MINUTE),
(1, 22, 35, 76, 'message', 'General question', '[API ERROR]', 15, 0.000, 'error', 1200, '192.168.1.120', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36', NOW() - INTERVAL 2 HOUR),
(4, 23, 36, 78, 'message', 'Translation request', '[API ERROR]', 20, 0.000, 'error', 800, '192.168.1.121', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36', NOW() - INTERVAL 6 DAY),

-- 更多成功的使用记录
(3, 24, 37, 80, 'message', 'Write creative content', 'I\'ll help you create engaging content...', 28, 0.002, 'success', 1450, '192.168.1.122', 'Mozilla/5.0 (iPad; CPU OS 14_6 like Mac OS X) AppleWebKit/605.1.15', NOW() - INTERVAL 7 DAY),
(13, 25, 38, 82, 'message', 'Legal advice needed', 'I can provide general legal information, but please consult with a qualified attorney...', 30, 0.003, 'success', 1100, '192.168.1.123', 'Mozilla/5.0 (Android 11; SM-G991B) AppleWebKit/537.36', NOW() - INTERVAL 1 DAY),
(14, 26, 39, 84, 'message', 'Fitness routine for beginners', 'Here\'s a beginner-friendly fitness routine...', 35, 0.002, 'success', 950, '192.168.1.124', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36', NOW() - INTERVAL 9 DAY),
(15, 27, 40, 86, 'message', 'UI/UX design principles', 'Key UI/UX design principles include user-centered design, consistency, and accessibility...', 40, 0.003, 'success', 1250, '192.168.1.125', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36', NOW() - INTERVAL 5 DAY),
(16, 28, 41, 88, 'message', 'Data analysis techniques', 'Essential data analysis techniques include descriptive statistics, data visualization, and hypothesis testing...', 32, 0.003, 'success', 1580, '192.168.1.126', 'Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15', NOW() - INTERVAL 2 DAY),
(17, 29, 42, 90, 'message', 'Marketing strategy advice', 'Effective marketing strategies should focus on understanding your target audience and creating value propositions...', 38, 0.003, 'success', 1680, '192.168.1.127', 'Mozilla/5.0 (Android 11; SM-G991B) AppleWebKit/537.36', NOW() - INTERVAL 4 DAY),
(18, 30, 43, 92, 'message', 'Photography tips', 'Here are some essential photography tips for beginners...', 25, 0.002, 'success', 850, '192.168.1.128', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36', NOW() - INTERVAL 12 DAY),
(19, 31, 44, 94, 'message', 'Cooking advice', 'For cooking advice, I\'d be happy to help with specific recipes or techniques...', 20, 0.001, 'success', 680, '192.168.1.129', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36', NOW() - INTERVAL 6 HOUR),
(20, 32, 45, 96, 'message', 'Yoga for flexibility', 'Yoga is excellent for improving flexibility. Here are some recommended poses...', 30, 0.002, 'success', 1050, '192.168.1.130', 'Mozilla/5.0 (iPad; CPU OS 14_6 like Mac OS X) AppleWebKit/605.1.15', NOW() - INTERVAL 8 DAY);

-- 插入聊天统计数据 (按日期统计)
INSERT INTO chat_statistics (user_id, chatbot_id, stat_date, total_messages, user_messages, bot_messages, total_tokens, total_cost, total_sessions, active_sessions, created_at, updated_at) VALUES
-- 今天的统计数据
(2, 2, CURDATE(), 8, 4, 4, 320, 0.012, 3, 2, NOW(), NOW()),
(2, 4, CURDATE(), 6, 3, 3, 240, 0.009, 2, 1, NOW(), NOW()),
(3, 6, CURDATE(), 10, 5, 5, 450, 0.018, 4, 3, NOW(), NOW()),
(3, 9, CURDATE(), 12, 6, 6, 580, 0.022, 5, 4, NOW(), NOW()),
(4, 5, CURDATE(), 6, 3, 3, 280, 0.010, 2, 1, NOW(), NOW()),
(4, 13, CURDATE(), 8, 4, 4, 380, 0.015, 3, 2, NOW(), NOW()),
(5, 20, CURDATE(), 4, 2, 2, 180, 0.007, 1, 1, NOW(), NOW()),
(6, 16, CURDATE(), 6, 3, 3, 320, 0.012, 2, 2, NOW(), NOW()),
(7, 17, CURDATE(), 8, 4, 4, 450, 0.018, 3, 2, NOW(), NOW()),
(8, 10, CURDATE(), 10, 5, 5, 650, 0.025, 4, 3, NOW(), NOW()),
(NULL, NULL, CURDATE(), 156, 78, 78, 3880, 0.148, 50, 35, NOW(), NOW()),

-- 昨天的统计数据
(1, 1, CURDATE() - INTERVAL 1 DAY, 12, 6, 6, 580, 0.022, 5, 4, NOW() - INTERVAL 1 DAY, NOW()),
(2, 3, CURDATE() - INTERVAL 1 DAY, 8, 4, 4, 420, 0.016, 3, 2, NOW() - INTERVAL 1 DAY, NOW()),
(3, 7, CURDATE() - INTERVAL 1 DAY, 6, 3, 3, 320, 0.012, 2, 1, NOW() - INTERVAL 1 DAY, NOW()),
(4, 11, CURDATE() - INTERVAL 1 DAY, 10, 5, 5, 480, 0.018, 4, 3, NOW() - INTERVAL 1 DAY, NOW()),
(5, 12, CURDATE() - INTERVAL 1 DAY, 8, 4, 4, 380, 0.015, 3, 2, NOW() - INTERVAL 1 DAY, NOW()),
(6, 14, CURDATE() - INTERVAL 1 DAY, 6, 3, 3, 280, 0.011, 2, 1, NOW() - INTERVAL 1 DAY, NOW()),
(7, 15, CURDATE() - INTERVAL 1 DAY, 10, 5, 5, 520, 0.020, 4, 3, NOW() - INTERVAL 1 DAY, NOW()),
(NULL, NULL, CURDATE() - INTERVAL 1 DAY, 180, 90, 90, 4520, 0.174, 60, 42, NOW() - INTERVAL 1 DAY, NOW()),

-- 一周前的统计数据
(2, 2, CURDATE() - INTERVAL 7 DAY, 15, 8, 7, 750, 0.028, 6, 5, NOW() - INTERVAL 7 DAY, NOW()),
(3, 6, CURDATE() - INTERVAL 7 DAY, 12, 6, 6, 650, 0.025, 5, 4, NOW() - INTERVAL 7 DAY, NOW()),
(4, 10, CURDATE() - INTERVAL 7 DAY, 8, 4, 4, 480, 0.018, 3, 2, NOW() - INTERVAL 7 DAY, NOW()),
(5, 12, CURDATE() - INTERVAL 7 DAY, 10, 5, 5, 580, 0.022, 4, 3, NOW() - INTERVAL 7 DAY, NOW()),
(6, 15, CURDATE() - INTERVAL 7 DAY, 6, 3, 3, 350, 0.013, 2, 1, NOW() - INTERVAL 7 DAY, NOW()),
(7, 18, CURDATE() - INTERVAL 7 DAY, 8, 4, 4, 420, 0.016, 3, 2, NOW() - INTERVAL 7 DAY, NOW()),
(NULL, NULL, CURDATE() - INTERVAL 7 DAY, 220, 110, 110, 8500, 0.325, 80, 58, NOW() - INTERVAL 7 DAY, NOW()),

-- 两周前的统计数据
(1, 1, CURDATE() - INTERVAL 14 DAY, 10, 5, 5, 450, 0.017, 4, 3, NOW() - INTERVAL 14 DAY, NOW()),
(2, 4, CURDATE() - INTERVAL 14 DAY, 8, 4, 4, 320, 0.012, 3, 2, NOW() - INTERVAL 14 DAY, NOW()),
(3, 8, CURDATE() - INTERVAL 14 DAY, 6, 3, 3, 280, 0.011, 2, 1, NOW() - INTERVAL 14 DAY, NOW()),
(4, 13, CURDATE() - INTERVAL 14 DAY, 12, 6, 6, 680, 0.026, 5, 4, NOW() - INTERVAL 14 DAY, NOW()),
(5, 16, CURDATE() - INTERVAL 14 DAY, 10, 5, 5, 520, 0.020, 4, 3, NOW() - INTERVAL 14 DAY, NOW()),
(NULL, NULL, CURDATE() - INTERVAL 14 DAY, 195, 98, 97, 6800, 0.260, 70, 48, NOW() - INTERVAL 14 DAY, NOW()),

-- 一个月前的统计数据
(2, 2, CURDATE() - INTERVAL 30 DAY, 20, 10, 10, 980, 0.037, 8, 6, NOW() - INTERVAL 30 DAY, NOW()),
(3, 6, CURDATE() - INTERVAL 30 DAY, 18, 9, 9, 850, 0.032, 7, 5, NOW() - INTERVAL 30 DAY, NOW()),
(4, 10, CURDATE() - INTERVAL 30 DAY, 15, 8, 7, 750, 0.028, 6, 4, NOW() - INTERVAL 30 DAY, NOW()),
(5, 14, CURDATE() - INTERVAL 30 DAY, 12, 6, 6, 620, 0.024, 5, 3, NOW() - INTERVAL 30 DAY, NOW()),
(NULL, NULL, CURDATE() - INTERVAL 30 DAY, 280, 140, 140, 12000, 0.456, 100, 72, NOW() - INTERVAL 30 DAY, NOW());

-- 插入更多历史统计数据 (过去90天)
INSERT INTO chat_statistics (user_id, chatbot_id, stat_date, total_messages, user_messages, bot_messages, total_tokens, total_cost, total_sessions, active_sessions, created_at, updated_at)
SELECT
    CASE WHEN FLOOR(RAND() * 50) = 0 THEN NULL ELSE (FLOOR(RAND() * 50) + 1) END as user_id,
    CASE WHEN FLOOR(RAND() * 20) = 0 THEN NULL ELSE (FLOOR(RAND() * 50) + 1) END as chatbot_id,
    CURDATE() - INTERVAL FLOOR(RAND() * 90) DAY as stat_date,
    FLOOR(RAND() * 25) + 5 as total_messages,
    FLOOR(RAND() * 12) + 3 as user_messages,
    FLOOR(RAND() * 12) + 3 as bot_messages,
    FLOOR(RAND() * 500) + 100 as total_tokens,
    ROUND((RAND() * 0.02 + 0.001), 6) as total_cost,
    FLOOR(RAND() * 15) + 2 as total_sessions,
    FLOOR(RAND() * 10) + 1 as active_sessions,
    NOW() - INTERVAL FLOOR(RAND() * 90) DAY as created_at,
    NOW() - INTERVAL FLOOR(RAND() * 90) DAY as updated_at
FROM (SELECT 1) t1
CROSS JOIN (SELECT 1) t2
CROSS JOIN (SELECT 1) t3
CROSS JOIN (SELECT 1) t4
LIMIT 150;

-- 添加一些系统配置数据
INSERT INTO system_configs (config_key, config_value, description, created_at, updated_at) VALUES
('max_daily_requests', '1000', '每用户每日最大请求次数', NOW(), NOW()),
('cost_per_token', '0.000002', '每个token的成本', NOW(), NOW()),
('system_maintenance_mode', 'false', '系统维护模式开关', NOW(), NOW()),
('allowed_countries', 'CN,US,JP,KR,SG', '允许访问的国家代码', NOW(), NOW()),
('default_session_timeout', '30', '会话超时时间（分钟）', NOW(), NOW()),
('max_file_upload_size', '10485760', '文件上传最大大小（字节）', NOW(), NOW()),
('email_notification_enabled', 'true', '邮件通知开关', NOW(), NOW()),
('statistics_retention_days', '365', '统计数据保留天数', NOW(), NOW()),
('backup_frequency', 'daily', '备份频率', NOW(), NOW()),
('api_rate_limit', '60', 'API每分钟请求限制', NOW(), NOW());