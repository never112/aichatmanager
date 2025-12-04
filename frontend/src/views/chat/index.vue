<template>
  <div class="chat-container">
    <div class="chat-layout">
      <!-- 会话列表侧边栏 -->
      <div class="session-sidebar">
        <div class="session-header">
          <h3>聊天会话</h3>
          <el-button type="primary" size="small" @click="createNewSession">
            <el-icon><Plus /></el-icon>
            新建会话
          </el-button>
        </div>
        <div class="session-list">
          <div
            v-for="session in sessions"
            :key="session.id"
            :class="['session-item', { active: currentSessionId === session.id }]"
            @click="selectSession(session)"
          >
            <div class="session-avatar">
              <el-avatar :size="32" :src="session.chatbot.avatar">
                <el-icon><UserFilled /></el-icon>
              </el-avatar>
            </div>
            <div class="session-info">
              <div class="session-title">{{ session.title }}</div>
              <div class="session-meta">
                <span class="session-bot">{{ session.chatbot.name }}</span>
                <span class="session-time">{{ formatTime(session.updated_at) }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 聊天区域 -->
      <div class="chat-main">
        <div v-if="!currentSession" class="chat-empty">
          <el-icon :size="64"><ChatLineSquare /></el-icon>
          <p>选择一个会话开始聊天</p>
        </div>
        <div v-else class="chat-content">
          <!-- 聊天头部 -->
          <div class="chat-header">
            <div class="chat-info">
              <el-avatar :size="32" :src="currentSession.chatbot.avatar">
                <el-icon><UserFilled /></el-icon>
              </el-avatar>
              <div class="chat-title">
                <h4>{{ currentSession.title }}</h4>
                <span>{{ currentSession.chatbot.name }}</span>
              </div>
            </div>
            <el-button type="text" @click="backToSessions">
              <el-icon><ArrowLeft /></el-icon>
              返回列表
            </el-button>
          </div>

          <!-- 消息列表 -->
          <div ref="messageContainer" class="message-list">
            <div
              v-for="message in messages"
              :key="message.id"
              :class="['message-item', message.message_type]"
            >
              <div class="message-content">
                <div class="message-bubble">{{ message.content }}</div>
                <div class="message-time">{{ formatMessageTime(message.created_at) }}</div>
              </div>
            </div>
          </div>

          <!-- 输入区域 -->
          <div class="message-input">
            <div class="input-toolbar">
              <el-button type="text" size="small">
                <el-icon><Paperclip /></el-icon>
              </el-button>
            </div>
            <div class="input-area">
              <el-input
                v-model="messageInput"
                type="textarea"
                :rows="3"
                placeholder="输入消息..."
                @keydown.ctrl.enter="sendMessage"
              />
              <el-button
                type="primary"
                :loading="sending"
                @click="sendMessage"
              >
                发送
              </el-button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, reactive, onMounted, nextTick } from 'vue'
import { useStore } from 'vuex'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  Plus,
  UserFilled,
  ChatLineSquare,
  ArrowLeft,
  Paperclip
} from '@element-plus/icons-vue'
import { formatDistanceToNow } from 'date-fns'
import { zhCN } from 'date-fns/locale'

export default {
  name: 'Chat',
  components: {
    Plus,
    UserFilled,
    ChatLineSquare,
    ArrowLeft,
    Paperclip
  },
  setup() {
    const store = useStore()
    const route = useRoute()
    const router = useRouter()

    const sessions = ref([])
    const currentSession = ref(null)
    const currentSessionId = ref(null)
    const messages = ref([])
    const messageInput = ref('')
    const sending = ref(false)
    const messageContainer = ref(null)

    const formatTime = (time) => {
      return formatDistanceToNow(new Date(time), {
        addSuffix: true,
        locale: zhCN
      })
    }

    const formatMessageTime = (time) => {
      return new Date(time).toLocaleTimeString('zh-CN', {
        hour: '2-digit',
        minute: '2-digit'
      })
    }

    const loadSessions = async () => {
      try {
        const response = await store.dispatch('session/getUserSessions', {
          page: 1,
          page_size: 50
        })
        sessions.value = response.data.data || []
      } catch (error) {
        ElMessage.error('获取会话列表失败')
        console.error('获取会话列表失败:', error)
      }
    }

    const selectSession = async (session) => {
      currentSession.value = session
      currentSessionId.value = session.id
      await loadMessages(session.id)
    }

    const loadMessages = async (sessionId) => {
      try {
        const response = await store.dispatch('message/getSessionMessages', {
          page: 1,
          page_size: 50,
          session_id: sessionId
        })
        messages.value = response.data.data || []
        scrollToBottom()
      } catch (error) {
        ElMessage.error('获取消息列表失败')
        console.error('获取消息列表失败:', error)
      }
    }

    const scrollToBottom = () => {
      nextTick(() => {
        if (messageContainer.value) {
          messageContainer.value.scrollTop = messageContainer.value.scrollHeight
        }
      })
    }

    const createNewSession = async () => {
      try {
        // 这里应该先选择机器人，为了简化直接使用第一个机器人
        const chatbots = await store.dispatch('chatbot/getActiveChatbots')
        if (chatbots.data.data.length === 0) {
          ElMessage.warning('没有可用的聊天机器人')
          return
        }

        const chatbot = chatbots.data.data[0]
        const response = await store.dispatch('session/createSession', {
          title: '新的对话',
          chatbot_id: chatbot.id,
          user_id: store.getters['auth/user'].id
        })

        const newSession = response.data
        sessions.value.unshift(newSession)
        await selectSession(newSession)
      } catch (error) {
        ElMessage.error('创建会话失败')
      }
    }

    const sendMessage = async () => {
      if (!messageInput.value.trim()) return
      if (!currentSession.value) return

      const content = messageInput.value.trim()
      messageInput.value = ''
      sending.value = true

      try {
        // 发送用户消息
        const userMessage = {
          session_id: currentSession.value.id,
          user_id: store.getters['auth/user'].id,
          chatbot_id: currentSession.value.chatbot_id,
          message_type: 'user',
          content: content
        }

        const response = await store.dispatch('message/createMessage', userMessage)
        messages.value.push(response.data)
        scrollToBottom()

        // 模拟机器人回复（实际应该调用API）
        setTimeout(() => {
          const botMessage = {
            session_id: currentSession.value.id,
            user_id: store.getters['auth/user'].id,
            chatbot_id: currentSession.value.chatbot_id,
            message_type: 'bot',
            content: '这是一个模拟的机器人回复。在实际应用中，这里会调用相应的AI接口。'
          }

          store.dispatch('message/createMessage', botMessage).then(res => {
            messages.value.push(res.data)
            scrollToBottom()
          })
        }, 1000)

      } catch (error) {
        ElMessage.error('发送消息失败')
      } finally {
        sending.value = false
      }
    }

    const backToSessions = () => {
      currentSession.value = null
      currentSessionId.value = null
      messages.value = []
    }

    onMounted(async () => {
      await loadSessions()

      // 如果路由中有sessionId，则选择对应的会话
      const sessionId = route.params.sessionId
      if (sessionId) {
        const session = sessions.value.find(s => s.id == sessionId)
        if (session) {
          await selectSession(session)
        }
      }
    })

    return {
      sessions,
      currentSession,
      currentSessionId,
      messages,
      messageInput,
      sending,
      messageContainer,
      formatTime,
      formatMessageTime,
      selectSession,
      createNewSession,
      sendMessage,
      backToSessions
    }
  }
}
</script>

<style lang="scss" scoped>
.chat-container {
  height: calc(100vh - 60px);
  overflow: hidden;
}

.chat-layout {
  display: flex;
  height: 100%;
}

.session-sidebar {
  width: 300px;
  background: white;
  border-right: 1px solid #e6e6e6;
  display: flex;
  flex-direction: column;

  .session-header {
    padding: 20px;
    border-bottom: 1px solid #e6e6e6;
    display: flex;
    justify-content: space-between;
    align-items: center;

    h3 {
      margin: 0;
      font-size: 16px;
      color: #333;
    }
  }

  .session-list {
    flex: 1;
    overflow-y: auto;
  }

  .session-item {
    display: flex;
    align-items: center;
    padding: 12px 20px;
    cursor: pointer;
    border-bottom: 1px solid #f0f0f0;

    &:hover {
      background: #f5f5f5;
    }

    &.active {
      background: #e6f7ff;
      border-right: 3px solid #1890ff;
    }

    .session-avatar {
      margin-right: 12px;
    }

    .session-info {
      flex: 1;
      min-width: 0;

      .session-title {
        font-size: 14px;
        color: #333;
        margin-bottom: 4px;
        white-space: nowrap;
        overflow: hidden;
        text-overflow: ellipsis;
      }

      .session-meta {
        font-size: 12px;
        color: #999;
        display: flex;
        justify-content: space-between;
        align-items: center;

        .session-bot {
          flex: 1;
          white-space: nowrap;
          overflow: hidden;
          text-overflow: ellipsis;
        }
      }
    }
  }
}

.chat-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: #f5f5f5;
}

.chat-empty {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  color: #999;

  p {
    margin-top: 20px;
    font-size: 16px;
  }
}

.chat-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: white;
}

.chat-header {
  padding: 16px 20px;
  border-bottom: 1px solid #e6e6e6;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: white;

  .chat-info {
    display: flex;
    align-items: center;

    .chat-title {
      margin-left: 12px;

      h4 {
        margin: 0;
        font-size: 16px;
        color: #333;
      }

      span {
        font-size: 12px;
        color: #999;
      }
    }
  }
}

.message-list {
  flex: 1;
  padding: 20px;
  overflow-y: auto;
  background: #f5f5f5;
}

.message-item {
  margin-bottom: 16px;

  &.user {
    text-align: right;

    .message-content {
      display: inline-block;
      max-width: 70%;
    }

    .message-bubble {
      background: #409eff;
      color: white;
    }
  }

  &.bot {
    text-align: left;

    .message-content {
      display: inline-block;
      max-width: 70%;
    }

    .message-bubble {
      background: white;
      color: #333;
      border: 1px solid #e6e6e6;
    }
  }

  .message-bubble {
    padding: 12px 16px;
    border-radius: 18px;
    word-wrap: break-word;
    line-height: 1.4;
  }

  .message-time {
    font-size: 12px;
    color: #999;
    margin-top: 4px;
  }
}

.message-input {
  border-top: 1px solid #e6e6e6;
  background: white;

  .input-toolbar {
    padding: 10px 20px 0;
    border-bottom: 1px solid #f0f0f0;
  }

  .input-area {
    padding: 16px 20px;
    display: flex;
    gap: 12px;
    align-items: flex-end;

    :deep(.el-textarea) {
      flex: 1;
    }
  }
}
</style>