<template>
  <div class="layout-container">
    <el-container>
      <el-aside :width="sidebarWidth" class="sidebar">
        <div class="logo-container">
          <h2 v-if="!sidebarCollapsed">AI聊天管理</h2>
          <h2 v-else>AI</h2>
        </div>

        <el-menu
          :default-active="activeMenu"
          :collapse="sidebarCollapsed"
          router
          background-color="#304156"
          text-color="#bfcbd9"
          active-text-color="#409EFF"
        >
          <el-menu-item index="/dashboard">
            <el-icon><DataAnalysis /></el-icon>
            <template #title>仪表盘</template>
          </el-menu-item>

          <el-menu-item index="/chatbots">
            <el-icon><Robot /></el-icon>
            <template #title>聊天机器人</template>
          </el-menu-item>

          <el-menu-item index="/sessions">
            <el-icon><ChatLineSquare /></el-icon>
            <template #title>聊天会话</template>
          </el-menu-item>

          <el-menu-item index="/messages">
            <el-icon><Message /></el-icon>
            <template #title>聊天记录</template>
            <el-badge v-if="unreadCount > 0" :value="unreadCount" class="message-badge" />
          </el-menu-item>

          <el-menu-item index="/statistics">
            <el-icon><Histogram /></el-icon>
            <template #title>统计分析</template>
          </el-menu-item>

          <el-sub-menu index="admin" v-if="isAdmin">
            <template #title>
              <el-icon><Setting /></el-icon>
              <span>系统管理</span>
            </template>
            <el-menu-item index="/admin/users">用户管理</el-menu-item>
            <el-menu-item index="/admin/logs">使用日志</el-menu-item>
            <el-menu-item index="/admin/config">系统配置</el-menu-item>
          </el-sub-menu>
        </el-menu>
      </el-aside>

      <el-container>
        <el-header class="header">
          <div class="header-left">
            <el-button type="text" @click="toggleSidebar">
              <el-icon :size="20">
                <Expand v-if="sidebarCollapsed" />
                <Fold v-else />
              </el-icon>
            </el-button>

            <el-breadcrumb separator="/">
              <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
              <el-breadcrumb-item v-for="item in breadcrumbs" :key="item.path" :to="{ path: item.path }">
                {{ item.title }}
              </el-breadcrumb-item>
            </el-breadcrumb>
          </div>

          <div class="header-right">
            <el-badge :value="unreadCount" :hidden="unreadCount === 0" class="notification-badge">
              <el-button type="text" @click="$router.push('/messages')">
                <el-icon :size="18"><Bell /></el-icon>
              </el-button>
            </el-badge>

            <el-dropdown @command="handleCommand">
              <div class="user-info">
                <el-avatar :size="32" :src="userAvatar">
                  <el-icon><User /></el-icon>
                </el-avatar>
                <span class="username">{{ username }}</span>
                <el-icon><ArrowDown /></el-icon>
              </div>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="profile">个人资料</el-dropdown-item>
                  <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </el-header>

        <el-main class="main-content">
          <router-view />
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<script>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useStore } from 'vuex'

export default {
  name: 'Layout',
  setup() {
    const route = useRoute()
    const router = useRouter()
    const store = useStore()

    const sidebarCollapsed = computed(() => store.state.sidebarCollapsed)
    const activeMenu = computed(() => route.path)
    const unreadCount = computed(() => store.getters['message/unreadCount'])
    const isAdmin = computed(() => store.getters['auth/isAdmin'])
    const username = computed(() => store.getters['auth/username'])
    const userAvatar = computed(() => store.getters['auth/avatar'])

    const sidebarWidth = computed(() => sidebarCollapsed.value ? '64px' : '260px')

    const breadcrumbs = computed(() => {
      const matched = route.matched.filter(item => item.meta && item.meta.title)
      return matched.map(item => ({
        path: item.path,
        title: item.meta.title
      }))
    })

    const toggleSidebar = () => {
      store.dispatch('toggleSidebar')
    }

    const handleCommand = (command) => {
      switch (command) {
        case 'profile':
          router.push('/profile')
          break
        case 'logout':
          store.dispatch('auth/logout').then(() => {
            router.push('/login')
          })
          break
      }
    }

    return {
      sidebarCollapsed,
      sidebarWidth,
      activeMenu,
      unreadCount,
      isAdmin,
      username,
      userAvatar,
      breadcrumbs,
      toggleSidebar,
      handleCommand
    }
  },
  mounted() {
    // 获取未读消息数量
    this.$store.dispatch('message/getUnreadCount')
  }
}
</script>

<style lang="scss" scoped>
.layout-container {
  height: 100vh;
  overflow: hidden;
}

.sidebar {
  background-color: #304156;
  transition: width 0.3s;

  .logo-container {
    height: 60px;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: #2b2f3a;
    color: white;

    h2 {
      margin: 0;
      font-size: 18px;
    }
  }
}

.header {
  background-color: white;
  border-bottom: 1px solid #e6e6e6;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;

  .header-left {
    display: flex;
    align-items: center;
    gap: 20px;
  }

  .header-right {
    display: flex;
    align-items: center;
    gap: 20px;

    .user-info {
      display: flex;
      align-items: center;
      gap: 8px;
      cursor: pointer;

      .username {
        font-size: 14px;
        color: #333;
      }
    }
  }
}

.main-content {
  background-color: #f5f5f5;
  padding: 0;
  overflow-y: auto;
}

.message-badge {
  margin-left: auto;
}

.notification-badge {
  margin-right: 20px;
}

:deep(.el-menu) {
  border-right: none;
}

:deep(.el-menu-item) {
  position: relative;

  .el-badge {
    position: absolute;
    right: 20px;
    top: 50%;
    transform: translateY(-50%);
  }
}
</style>