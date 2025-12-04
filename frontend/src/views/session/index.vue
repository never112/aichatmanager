<template>
  <div class="sessions">
    <el-card>
      <template #header>
        <div class="card-header">
          <h3>聊天会话</h3>
          <el-button type="primary" @click="createSession">新建会话</el-button>
        </div>
      </template>
      <el-table :data="sessions" v-loading="loading" style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="title" label="会话标题" />
        <el-table-column label="聊天机器人">
          <template #default="{ row }">
            {{ row.chatbot?.name || '未知机器人' }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'">
              {{ row.status === 'active' ? '活跃' : '已关闭' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button type="primary" size="small" @click="enterChat(row)">
              进入聊天
            </el-button>
            <el-button type="danger" size="small" @click="deleteSession(row)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-container" v-if="total > 0">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useStore } from 'vuex'
import { ElMessage, ElMessageBox } from 'element-plus'
import { format } from 'date-fns'
import { zhCN } from 'date-fns/locale'

export default {
  name: 'Sessions',
  setup() {
    const router = useRouter()
    const store = useStore()
    const sessions = ref([])
    const loading = ref(false)
    const total = ref(0)
    const currentPage = ref(1)
    const pageSize = ref(10)

    const loadSessions = async () => {
      loading.value = true
      try {
        const response = await store.dispatch('session/getUserSessions', {
          page: currentPage.value,
          page_size: pageSize.value
        })
        sessions.value = response.data || []
        total.value = response.total || 0
      } catch (error) {
        ElMessage.error('获取会话列表失败')
        console.error('获取会话列表失败:', error)
      } finally {
        loading.value = false
      }
    }

    const createSession = async () => {
      try {
        // 先获取可用的聊天机器人
        const chatbotsResponse = await store.dispatch('chatbot/getActiveChatbots')
        if (chatbotsResponse.data.data.length === 0) {
          ElMessage.warning('没有可用的聊天机器人')
          return
        }

        // 使用第一个机器人创建会话
        const chatbot = chatbotsResponse.data.data[0]
        const user = store.getters['auth/user']

        const response = await store.dispatch('session/createSession', {
          title: '新的对话',
          chatbot_id: chatbot.id,
          user_id: user.id
        })

        ElMessage.success('会话创建成功')
        await loadSessions() // 重新加载列表
      } catch (error) {
        ElMessage.error('创建会话失败')
        console.error('创建会话失败:', error)
      }
    }

    const enterChat = (session) => {
      router.push(`/chat/${session.id}`)
    }

    const deleteSession = async (session) => {
      try {
        await ElMessageBox.confirm(
          `确定要删除会话 "${session.title}" 吗？此操作不可恢复。`,
          '确认删除',
          {
            confirmButtonText: '删除',
            cancelButtonText: '取消',
            type: 'warning',
          }
        )

        await store.dispatch('session/deleteSession', session.id)
        ElMessage.success('会话删除成功')
        await loadSessions() // 重新加载列表
      } catch (error) {
        if (error !== 'cancel') {
          ElMessage.error('删除会话失败')
          console.error('删除会话失败:', error)
        }
      }
    }

    const formatDate = (date) => {
      return format(new Date(date), 'yyyy-MM-dd HH:mm:ss', { locale: zhCN })
    }

    const handleSizeChange = (newSize) => {
      pageSize.value = newSize
      currentPage.value = 1
      loadSessions()
    }

    const handleCurrentChange = (newPage) => {
      currentPage.value = newPage
      loadSessions()
    }

    onMounted(() => {
      loadSessions()
    })

    return {
      sessions,
      loading,
      total,
      currentPage,
      pageSize,
      createSession,
      enterChat,
      deleteSession,
      formatDate,
      handleSizeChange,
      handleCurrentChange
    }
  }
}
</script>

<style scoped>
.sessions {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.pagination-container {
  display: flex;
  justify-content: flex-end;
  margin-top: 20px;
}
</style>