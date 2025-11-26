import { createRouter, createWebHistory } from 'vue-router'
import store from '@/store'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/auth/Login.vue'),
    meta: { requiresAuth: false }
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('@/views/auth/Register.vue'),
    meta: { requiresAuth: false }
  },
  {
    path: '/',
    name: 'Layout',
    component: () => import('@/layout/index.vue'),
    redirect: '/dashboard',
    meta: { requiresAuth: true },
    children: [
      {
        path: '/dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: { title: '仪表盘' }
      },
      {
        path: '/profile',
        name: 'Profile',
        component: () => import('@/views/user/Profile.vue'),
        meta: { title: '个人资料' }
      },
      {
        path: '/chatbots',
        name: 'Chatbots',
        component: () => import('@/views/chatbot/index.vue'),
        meta: { title: '聊天机器人' }
      },
      {
        path: '/chatbot/:id',
        name: 'ChatbotDetail',
        component: () => import('@/views/chatbot/Detail.vue'),
        meta: { title: '机器人详情' }
      },
      {
        path: '/sessions',
        name: 'Sessions',
        component: () => import('@/views/session/index.vue'),
        meta: { title: '聊天会话' }
      },
      {
        path: '/chat/:sessionId',
        name: 'Chat',
        component: () => import('@/views/chat/index.vue'),
        meta: { title: '聊天' }
      },
      {
        path: '/messages',
        name: 'Messages',
        component: () => import('@/views/message/index.vue'),
        meta: { title: '聊天记录' }
      },
      {
        path: '/statistics',
        name: 'Statistics',
        component: () => import('@/views/statistics/index.vue'),
        meta: { title: '统计分析' }
      },
      // 管理员路由
      {
        path: '/admin/users',
        name: 'AdminUsers',
        component: () => import('@/views/admin/users/index.vue'),
        meta: { title: '用户管理', requiresAdmin: true }
      },
      {
        path: '/admin/logs',
        name: 'AdminLogs',
        component: () => import('@/views/admin/logs/index.vue'),
        meta: { title: '使用日志', requiresAdmin: true }
      },
      {
        path: '/admin/config',
        name: 'AdminConfig',
        component: () => import('@/views/admin/config/index.vue'),
        meta: { title: '系统配置', requiresAdmin: true }
      }
    ]
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/error/404.vue')
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  const isAuthenticated = store.getters['auth/isAuthenticated']
  const isAdmin = store.getters['auth/isAdmin']

  if (to.meta.requiresAuth !== false && !isAuthenticated) {
    next('/login')
    return
  }

  if (to.meta.requiresAdmin && !isAdmin) {
    next('/dashboard')
    return
  }

  if ((to.path === '/login' || to.path === '/register') && isAuthenticated) {
    next('/dashboard')
    return
  }

  next()
})

export default router