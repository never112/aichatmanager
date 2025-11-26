<template>
  <div class="chatbot-detail">
    <el-card>
      <template #header>
        <h3>机器人详情</h3>
      </template>
      <el-form :model="form" label-width="120px">
        <el-form-item label="机器人名称">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item label="API Key">
          <el-input v-model="form.apiKey" type="password" show-password />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.status" active-text="启用" inactive-text="禁用" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="saveChatbot">保存</el-button>
          <el-button @click="goBack">返回</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'

export default {
  name: 'ChatbotDetail',
  setup() {
    const route = useRoute()
    const router = useRouter()
    const form = ref({
      name: '',
      description: '',
      apiKey: '',
      status: true
    })

    const saveChatbot = async () => {
      try {
        // TODO: 实现保存聊天机器人的API调用
        console.log('保存聊天机器人', form.value)
      } catch (error) {
        console.error('保存聊天机器人失败:', error)
      }
    }

    const goBack = () => {
      router.push('/chatbots')
    }

    onMounted(() => {
      const id = route.params.id
      if (id) {
        // TODO: 根据ID获取聊天机器人详情
        console.log('获取机器人详情', id)
      }
    })

    return {
      form,
      saveChatbot,
      goBack
    }
  }
}
</script>

<style scoped>
.chatbot-detail {
  padding: 20px;
}
</style>