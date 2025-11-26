<template>
  <div class="dashboard-container">
    <el-row :gutter="20">
      <!-- 统计卡片 -->
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon user-icon">
              <el-icon :size="32"><User /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-number">{{ stats.totalUsers }}</div>
              <div class="stat-label">总用户数</div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon bot-icon">
              <el-icon :size="32"><UserFilled /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-number">{{ stats.totalChatbots }}</div>
              <div class="stat-label">聊天机器人</div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon session-icon">
              <el-icon :size="32"><ChatLineSquare /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-number">{{ stats.totalSessions }}</div>
              <div class="stat-label">聊天会话</div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon message-icon">
              <el-icon :size="32"><Message /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-number">{{ stats.totalMessages }}</div>
              <div class="stat-label">聊天消息</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px;">
      <!-- 图表区域 -->
      <el-col :span="16">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>消息统计趋势</span>
              <el-radio-group v-model="chartTimeRange" size="small">
                <el-radio-button label="7d">最近7天</el-radio-button>
                <el-radio-button label="30d">最近30天</el-radio-button>
              </el-radio-group>
            </div>
          </template>
          <div class="chart-container">
            <v-chart :option="messageChartOption" style="height: 300px;" />
          </div>
        </el-card>
      </el-col>

      <el-col :span="8">
        <el-card>
          <template #header>
            <span>机器人使用排行</span>
          </template>
          <div class="ranking-list">
            <div v-for="(bot, index) in topChatbots" :key="bot.id" class="ranking-item">
              <div class="ranking-number" :class="`rank-${index + 1}`">{{ index + 1 }}</div>
              <div class="ranking-info">
                <div class="ranking-name">{{ bot.name }}</div>
                <div class="ranking-desc">{{ bot.usage }} 次使用</div>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px;">
      <!-- 最近活动 -->
      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>最近聊天会话</span>
              <router-link to="/sessions">
                <el-button type="text">查看全部</el-button>
              </router-link>
            </div>
          </template>
          <div class="recent-sessions">
            <div v-for="session in recentSessions" :key="session.id" class="recent-item">
              <div class="recent-avatar">
                <el-avatar :size="40" :src="session.chatbot.avatar">
                  <el-icon><UserFilled /></el-icon>
                </el-avatar>
              </div>
              <div class="recent-content">
                <div class="recent-title">{{ session.title }}</div>
                <div class="recent-desc">
                  <el-tag size="small" type="success">{{ session.chatbot.name }}</el-tag>
                  <span class="recent-time">{{ formatTime(session.updated_at) }}</span>
                </div>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>系统状态</span>
            </div>
          </template>
          <div class="system-status">
            <div class="status-item">
              <div class="status-label">API服务</div>
              <el-tag type="success">正常</el-tag>
            </div>
            <div class="status-item">
              <div class="status-label">数据库连接</div>
              <el-tag type="success">正常</el-tag>
            </div>
            <div class="status-item">
              <div class="status-label">在线机器人</div>
              <el-tag type="success">{{ stats.activeChatbots }} 个</el-tag>
            </div>
            <div class="status-item">
              <div class="status-label">今日消息</div>
              <el-tag type="info">{{ stats.todayMessages }} 条</el-tag>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script>
import { ref, reactive, onMounted, computed } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
} from 'echarts/components'
import VChart from 'vue-echarts'
import { User, UserFilled, ChatLineSquare, Message } from '@element-plus/icons-vue'
import { formatDistanceToNow } from 'date-fns'
import { zhCN } from 'date-fns/locale'

// 注册 ECharts 组件
use([
  CanvasRenderer,
  LineChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
])

export default {
  name: 'Dashboard',
  components: {
    VChart,
    User,
    UserFilled,
    ChatLineSquare,
    Message
  },
  setup() {
    const chartTimeRange = ref('7d')

    const stats = reactive({
      totalUsers: 0,
      totalChatbots: 0,
      totalSessions: 0,
      totalMessages: 0,
      activeChatbots: 0,
      todayMessages: 0
    })

    const recentSessions = ref([])
    const topChatbots = ref([])

    const messageChartOption = computed(() => ({
      title: {
        text: '每日消息数量',
        textStyle: {
          fontSize: 14,
          fontWeight: 'normal'
        }
      },
      tooltip: {
        trigger: 'axis'
      },
      legend: {
        data: ['用户消息', '机器人消息']
      },
      grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true
      },
      xAxis: {
        type: 'category',
        boundaryGap: false,
        data: ['周一', '周二', '周三', '周四', '周五', '周六', '周日']
      },
      yAxis: {
        type: 'value'
      },
      series: [
        {
          name: '用户消息',
          type: 'line',
          smooth: true,
          data: [120, 132, 101, 134, 90, 230, 210],
          itemStyle: {
            color: '#409EFF'
          }
        },
        {
          name: '机器人消息',
          type: 'line',
          smooth: true,
          data: [100, 120, 90, 120, 80, 200, 190],
          itemStyle: {
            color: '#67C23A'
          }
        }
      ]
    }))

    const formatTime = (time) => {
      return formatDistanceToNow(new Date(time), {
        addSuffix: true,
        locale: zhCN
      })
    }

    const loadDashboardData = async () => {
      try {
        // 模拟数据
        stats.totalUsers = 100
        stats.totalChatbots = 15
        stats.totalSessions = 500
        stats.totalMessages = 2500
        stats.activeChatbots = 12
        stats.todayMessages = 45

        recentSessions.value = [
          {
            id: 1,
            title: '关于AI技术的讨论',
            chatbot: { name: '技术助手', avatar: '' },
            updated_at: new Date(Date.now() - 1000 * 60 * 30)
          },
          {
            id: 2,
            title: '产品咨询',
            chatbot: { name: '客服机器人', avatar: '' },
            updated_at: new Date(Date.now() - 1000 * 60 * 60 * 2)
          },
          {
            id: 3,
            title: '学习计划制定',
            chatbot: { name: '学习助手', avatar: '' },
            updated_at: new Date(Date.now() - 1000 * 60 * 60 * 24)
          }
        ]

        topChatbots.value = [
          { id: 1, name: '技术助手', usage: 850 },
          { id: 2, name: '客服机器人', usage: 620 },
          { id: 3, name: '学习助手', usage: 480 },
          { id: 4, name: '健康顾问', usage: 320 },
          { id: 5, name: '写作助手', usage: 280 }
        ]
      } catch (error) {
        console.error('加载仪表盘数据失败:', error)
      }
    }

    onMounted(() => {
      loadDashboardData()
    })

    return {
      chartTimeRange,
      stats,
      recentSessions,
      topChatbots,
      messageChartOption,
      formatTime
    }
  }
}
</script>

<style lang="scss" scoped>
.dashboard-container {
  padding: 20px;
}

.stat-card {
  .stat-content {
    display: flex;
    align-items: center;

    .stat-icon {
      width: 60px;
      height: 60px;
      border-radius: 12px;
      display: flex;
      align-items: center;
      justify-content: center;
      margin-right: 16px;

      &.user-icon {
        background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
        color: white;
      }

      &.bot-icon {
        background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
        color: white;
      }

      &.session-icon {
        background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
        color: white;
      }

      &.message-icon {
        background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
        color: white;
      }
    }

    .stat-info {
      flex: 1;

      .stat-number {
        font-size: 28px;
        font-weight: bold;
        color: #333;
        line-height: 1;
      }

      .stat-label {
        font-size: 14px;
        color: #999;
        margin-top: 4px;
      }
    }
  }
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.chart-container {
  width: 100%;
  height: 300px;
}

.ranking-list {
  .ranking-item {
    display: flex;
    align-items: center;
    padding: 12px 0;
    border-bottom: 1px solid #f0f0f0;

    &:last-child {
      border-bottom: none;
    }

    .ranking-number {
      width: 24px;
      height: 24px;
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      font-size: 12px;
      font-weight: bold;
      margin-right: 12px;

      &.rank-1 {
        background: #ffd700;
        color: white;
      }

      &.rank-2 {
        background: #c0c0c0;
        color: white;
      }

      &.rank-3 {
        background: #cd7f32;
        color: white;
      }

      &:not(.rank-1):not(.rank-2):not(.rank-3) {
        background: #f0f0f0;
        color: #999;
      }
    }

    .ranking-info {
      flex: 1;

      .ranking-name {
        font-size: 14px;
        color: #333;
        margin-bottom: 4px;
      }

      .ranking-desc {
        font-size: 12px;
        color: #999;
      }
    }
  }
}

.recent-sessions {
  .recent-item {
    display: flex;
    align-items: center;
    padding: 12px 0;
    border-bottom: 1px solid #f0f0f0;

    &:last-child {
      border-bottom: none;
    }

    .recent-avatar {
      margin-right: 12px;
    }

    .recent-content {
      flex: 1;

      .recent-title {
        font-size: 14px;
        color: #333;
        margin-bottom: 4px;
      }

      .recent-desc {
        font-size: 12px;
        color: #999;
        display: flex;
        align-items: center;
        gap: 8px;
      }
    }
  }
}

.system-status {
  .status-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 0;
    border-bottom: 1px solid #f0f0f0;

    &:last-child {
      border-bottom: none;
    }

    .status-label {
      font-size: 14px;
      color: #333;
    }
  }
}
</style>