<template>
  <div class="statistics">
    <div class="stats-overview">
      <el-row :gutter="20">
        <el-col :span="6">
          <el-card class="stat-card">
            <div class="stat-item">
              <div class="stat-value">{{ overview.totalUsers }}</div>
              <div class="stat-label">总用户数</div>
            </div>
          </el-card>
        </el-col>
        <el-col :span="6">
          <el-card class="stat-card">
            <div class="stat-item">
              <div class="stat-value">{{ overview.totalChatbots }}</div>
              <div class="stat-label">聊天机器人</div>
            </div>
          </el-card>
        </el-col>
        <el-col :span="6">
          <el-card class="stat-card">
            <div class="stat-item">
              <div class="stat-value">{{ overview.totalSessions }}</div>
              <div class="stat-label">总会话数</div>
            </div>
          </el-card>
        </el-col>
        <el-col :span="6">
          <el-card class="stat-card">
            <div class="stat-item">
              <div class="stat-value">{{ overview.totalMessages }}</div>
              <div class="stat-label">总消息数</div>
            </div>
          </el-card>
        </el-col>
      </el-row>
    </div>

    <div class="charts">
      <el-row :gutter="20">
        <el-col :span="12">
          <el-card>
            <template #header>
              <h3>消息趋势</h3>
            </template>
            <div ref="messageChart" style="height: 300px;"></div>
          </el-card>
        </el-col>
        <el-col :span="12">
          <el-card>
            <template #header>
              <h3>机器人使用排行</h3>
            </template>
            <div ref="robotChart" style="height: 300px;"></div>
          </el-card>
        </el-col>
      </el-row>
    </div>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import * as echarts from 'echarts'

export default {
  name: 'Statistics',
  setup() {
    const messageChart = ref(null)
    const robotChart = ref(null)
    const overview = ref({
      totalUsers: 0,
      totalChatbots: 0,
      totalSessions: 0,
      totalMessages: 0
    })

    const initMessageChart = () => {
      const chart = echarts.init(messageChart.value)
      const option = {
        title: {
          text: '近7天消息统计'
        },
        tooltip: {
          trigger: 'axis'
        },
        xAxis: {
          type: 'category',
          data: ['周一', '周二', '周三', '周四', '周五', '周六', '周日']
        },
        yAxis: {
          type: 'value'
        },
        series: [{
          data: [120, 200, 150, 80, 70, 110, 130],
          type: 'line',
          smooth: true
        }]
      }
      chart.setOption(option)
    }

    const initRobotChart = () => {
      const chart = echarts.init(robotChart.value)
      const option = {
        title: {
          text: '机器人使用次数'
        },
        tooltip: {
          trigger: 'item'
        },
        series: [{
          type: 'pie',
          radius: '50%',
          data: [
            { value: 1048, name: '客服机器人' },
            { value: 735, name: '问答机器人' },
            { value: 580, name: '翻译机器人' },
            { value: 484, name: '编程助手' }
          ]
        }]
      }
      chart.setOption(option)
    }

    const loadOverviewData = async () => {
      try {
        // TODO: 实现获取统计概览数据的API调用
        console.log('加载统计概览数据')
        overview.value = {
          totalUsers: 100,
          totalChatbots: 8,
          totalSessions: 1250,
          totalMessages: 8450
        }
      } catch (error) {
        console.error('加载统计概览数据失败:', error)
      }
    }

    onMounted(() => {
      loadOverviewData()
      setTimeout(() => {
        initMessageChart()
        initRobotChart()
      }, 100)
    })

    return {
      messageChart,
      robotChart,
      overview
    }
  }
}
</script>

<style scoped>
.statistics {
  padding: 20px;
}

.stats-overview {
  margin-bottom: 20px;
}

.stat-card {
  text-align: center;
}

.stat-item {
  padding: 20px 0;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #409eff;
  margin-bottom: 8px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.charts {
  margin-top: 20px;
}
</style>