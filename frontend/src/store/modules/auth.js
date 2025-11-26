import { login, logout, getInfo } from '@/api/auth'
import { getToken, setToken, removeToken } from '@/utils/auth'

const state = {
  token: getToken(),
  user: null,
  roles: [],
}

const mutations = {
  SET_TOKEN(state, token) {
    state.token = token
  },
  SET_USER(state, user) {
    state.user = user
  },
  SET_ROLES(state, roles) {
    state.roles = roles
  },
}

const actions = {
  // 登录
  login({ commit }, loginForm) {
    const { username, password } = loginForm
    return new Promise((resolve, reject) => {
      login({ username: username.trim(), password })
        .then(response => {
          const { data } = response
          commit('SET_TOKEN', data.token)
          commit('SET_USER', data.user)
          commit('SET_ROLES', [data.user.role])
          setToken(data.token)
          resolve()
        })
        .catch(error => {
          reject(error)
        })
    })
  },

  // 登出
  logout({ commit }) {
    return new Promise((resolve, reject) => {
      logout()
        .then(() => {
          commit('SET_TOKEN', '')
          commit('SET_USER', null)
          commit('SET_ROLES', [])
          removeToken()
          resolve()
        })
        .catch(error => {
          reject(error)
        })
    })
  },

  // 获取用户信息
  getInfo({ commit, state }) {
    return new Promise((resolve, reject) => {
      getInfo()
        .then(response => {
          const { data } = response
          const { user } = data

          commit('SET_USER', user)
          commit('SET_ROLES', [user.role])
          resolve(data)
        })
        .catch(error => {
          reject(error)
        })
    })
  },

  // 重置令牌
  resetToken({ commit }) {
    return new Promise(resolve => {
      commit('SET_TOKEN', '')
      commit('SET_USER', null)
      commit('SET_ROLES', [])
      removeToken()
      resolve()
    })
  },

  // 前端登出
  fedLogOut({ commit }) {
    return new Promise(resolve => {
      commit('SET_TOKEN', '')
      commit('SET_USER', null)
      commit('SET_ROLES', [])
      removeToken()
      resolve()
    })
  }
}

const getters = {
  token: state => state.token,
  user: state => state.user,
  username: state => state.user?.username,
  avatar: state => state.user?.avatar,
  roles: state => state.roles,
  isAuthenticated: state => !!state.token,
  isAdmin: state => state.roles.includes('admin'),
}

export default {
  namespaced: true,
  state,
  mutations,
  actions,
  getters,
}