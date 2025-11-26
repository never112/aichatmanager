<template>
  <div class="not-found">
    <div class="container">
      <div class="error-content">
        <div class="error-code">404</div>
        <div class="error-message">页面未找到</div>
        <div class="error-description">
          抱歉，您访问的页面不存在或已被移除。
        </div>
        <div class="error-actions">
          <el-button type="primary" @click="goHome">
            <el-icon><HomeFilled /></el-icon>
            返回首页
          </el-button>
          <el-button @click="goBack">
            <el-icon><ArrowLeft /></el-icon>
            返回上页
          </el-button>
        </div>
      </div>
      <div class="error-image">
        <img src="/images/404.svg" alt="404" onerror="this.style.display='none'" />
        <div class="fallback-icon">🤖</div>
      </div>
    </div>
  </div>
</template>

<script>
import { useRouter } from 'vue-router'
import { HomeFilled, ArrowLeft } from '@element-plus/icons-vue'

export default {
  name: 'NotFound',
  setup() {
    const router = useRouter()

    const goHome = () => {
      router.push('/dashboard')
    }

    const goBack = () => {
      router.go(-1)
    }

    return {
      goHome,
      goBack,
      HomeFilled,
      ArrowLeft
    }
  }
}
</script>

<style scoped>
.not-found {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.container {
  display: flex;
  align-items: center;
  gap: 60px;
  max-width: 1000px;
  padding: 40px;
}

.error-content {
  flex: 1;
  color: white;
  text-align: center;
}

.error-code {
  font-size: 120px;
  font-weight: bold;
  margin-bottom: 20px;
  text-shadow: 2px 2px 4px rgba(0, 0, 0, 0.3);
}

.error-message {
  font-size: 32px;
  font-weight: 600;
  margin-bottom: 16px;
}

.error-description {
  font-size: 18px;
  margin-bottom: 40px;
  opacity: 0.9;
}

.error-actions {
  display: flex;
  gap: 16px;
  justify-content: center;
}

.error-actions .el-button {
  padding: 12px 24px;
  font-size: 16px;
}

.error-image {
  flex: 1;
  text-align: center;
}

.error-image img {
  max-width: 100%;
  height: auto;
  max-height: 300px;
}

.fallback-icon {
  font-size: 120px;
  display: none;
}

@media (max-width: 768px) {
  .container {
    flex-direction: column;
    gap: 40px;
    padding: 20px;
  }

  .error-code {
    font-size: 80px;
  }

  .error-message {
    font-size: 24px;
  }

  .error-description {
    font-size: 16px;
  }

  .error-actions {
    flex-direction: column;
    width: 200px;
    margin: 0 auto;
  }
}

.error-image img[style*="display: none"] + .fallback-icon {
  display: block;
}
</style>