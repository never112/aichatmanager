<template>
  <div class="user-profile">
    <el-card>
      <template #header>
        <h3>个人资料</h3>
      </template>
      <el-form :model="form" label-width="120px">
        <el-form-item label="用户名">
          <el-input v-model="form.username" disabled />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="form.email" />
        </el-form-item>
        <el-form-item label="手机号">
          <el-input v-model="form.phone" />
        </el-form-item>
        <el-form-item label="角色">
          <el-tag :type="form.role === 'admin' ? 'danger' : 'primary'">
            {{ form.role === 'admin' ? '管理员' : '用户' }}
          </el-tag>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="updateProfile">更新资料</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { useStore } from 'vuex'

export default {
  name: 'Profile',
  setup() {
    const store = useStore()
    const form = ref({
      username: '',
      email: '',
      phone: '',
      role: ''
    })

    const updateProfile = async () => {
      try {
        // TODO: 实现更新用户资料的API调用
        console.log('更新用户资料', form.value)
      } catch (error) {
        console.error('更新用户资料失败:', error)
      }
    }

    onMounted(() => {
      // 获取用户信息
      const user = store.getters['auth/user']
      if (user) {
        form.value = { ...user }
      }
    })

    return {
      form,
      updateProfile
    }
  }
}
</script>

<style scoped>
.user-profile {
  padding: 20px;
}
</style>