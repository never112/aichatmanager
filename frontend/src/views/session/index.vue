<template>
  <div class="sessions">
    <el-card>
      <template #header>
        <div class="card-header">
          <h3>聊天会话</h3>
          <el-button type="primary" @click="createSession">新建会话</el-button>
        </div>
      </template>
      <el-table :data="sessions" style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="title" label="会话标题" />
        <el-table-column prop="robotName" label="聊天机器人" />
        <el-table-column prop="createdAt" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.createdAt) }}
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
    </el-card>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { format } from 'date-fns'
import { zhCN } from 'date-fns/locale'

export default {
  name: 'Sessions',
  setup() {
    const router = useRouter()
    const sessions = ref([])

    const createSession = () => {
      // TODO: 实现创建会话的逻辑
      console.log('创建新会话')
    }

    const enterChat = (session) => {
      router.push(`/chat/${session.id}`)
    }

    const deleteSession = async (session) => {
      try {
        // TODO: 实现删除会话的API调用
        console.log('删除会话', session.id)
      } catch (error) {
        console.error('删除会话失败:', error)
      }
    }

    const formatDate = (date) => {
      return format(new Date(date), 'yyyy-MM-dd HH:mm:ss', { locale: zhCN })
    }

    onMounted(() => {
      // TODO: 获取会话列表数据
      sessions.value = [
        {
          id: 1,
          title: '测试会话',
          robotName: '测试机器人',
          createdAt: new Date(),
          status: 'active'
        }
      ]
    })

    return {
      sessions,
      createSession,
      enterChat,
      deleteSession,
      formatDate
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
</style>