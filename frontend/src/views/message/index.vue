<template>
  <div class="messages">
    <el-card>
      <template #header>
        <div class="card-header">
          <h3>聊天记录</h3>
          <div class="filter-controls">
            <el-select v-model="filters.robotId" placeholder="选择机器人" clearable>
              <el-option label="全部机器人" value="" />
              <!-- TODO: 动态获取机器人列表 -->
            </el-select>
            <el-date-picker
              v-model="filters.dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
            />
            <el-button type="primary" @click="loadMessages">查询</el-button>
          </div>
        </div>
      </template>
      <el-table :data="messages" style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="robotName" label="聊天机器人" width="120" />
        <el-table-column prop="userMessage" label="用户消息" />
        <el-table-column prop="botResponse" label="机器人回复" />
        <el-table-column prop="createdAt" label="时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.createdAt) }}
          </template>
        </el-table-column>
        <el-table-column prop="read" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.read ? 'success' : 'warning'">
              {{ row.read ? '已读' : '未读' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150">
          <template #default="{ row }">
            <el-button
              v-if="!row.read"
              type="primary"
              size="small"
              @click="markAsRead(row)"
            >
              标记已读
            </el-button>
            <el-button type="danger" size="small" @click="deleteMessage(row)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.size"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadMessages"
          @current-change="loadMessages"
        />
      </div>
    </el-card>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { format } from 'date-fns'
import { useStore } from 'vuex'
import { zhCN } from 'date-fns/locale'

export default {
  name: 'Messages',
  setup() {
    const store = useStore()
    const messages = ref([])
    const filters = ref({
      robotId: '',
      dateRange: null
    })
    const pagination = ref({
      page: 1,
      size: 20,
      total: 0
    })

    const loadMessages = async () => {
      try {
        // TODO: 实现获取聊天记录的API调用
        console.log('加载聊天记录', filters.value, pagination.value)
        const params = {
          page: pagination.page,
          page_size: pagination.pageSize,
        }
       
        
         messages.value = [
           {
             id: 1,
             robotName: '测试机器人',
             userMessage: '你好',
             botResponse: '您好！有什么可以帮助您的吗？',
             createdAt: new Date(),
             read: false
           },
           {
             id: 1,
             robotName: '客服机器人',
             userMessage: '你好',
             botResponse: '您好！有什么可以帮助您的吗？',
             createdAt: new Date(),
             read: false
           },
           {
             id: 1,
             robotName: '业务咨询机器人',
             userMessage: '你好',
             botResponse: '您好！对那个业务感兴趣',
             createdAt: new Date(),
             read: false
           },
           {
             id: 1,
             robotName: '推广机器人',
             userMessage: '你好',
             botResponse: '您好！您想推广的是哪个产品',
             createdAt: new Date(),
             read: false
           },{
             id: 1,
             robotName: '运维机器人人',
             userMessage: '你好',
             botResponse: '您好！请说出异常问题？',
             createdAt: new Date(),
             read: false
           }

          ]



        // ]
        pagination.value.total = 1
      } catch (error) {
        console.error('加载聊天记录失败:', error)
      }
    }

    const markAsRead = async (message) => {
      try {
        // TODO: 实现标记已读的API调用
        console.log('标记已读', message.id)
        message.read = true
      } catch (error) {
        console.error('标记已读失败:', error)
      }
    }

    const deleteMessage = async (message) => {
      try {
        // TODO: 实现删除消息的API调用
        console.log('删除消息', message.id)
      } catch (error) {
        console.error('删除消息失败:', error)
      }
    }

    const formatDate = (date) => {
      return format(new Date(date), 'yyyy-MM-dd HH:mm:ss', { locale: zhCN })
    }

    onMounted(() => {
      loadMessages()
    })

    return {
      messages,
      filters,
      pagination,
      loadMessages,
      markAsRead,
      deleteMessage,
      formatDate
    }
  }
}
</script>

<style scoped>
.messages {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-controls {
  display: flex;
  gap: 12px;
}

.pagination {
  margin-top: 20px;
  text-align: right;
}
</style>