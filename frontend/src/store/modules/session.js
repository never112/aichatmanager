import { getSessions, createSession, updateSession, deleteSession, getSessionById } from '@/api/session'

const state = {
  sessions: [],
  currentSession: null,
  total: 0,
}

const mutations = {
  SET_SESSIONS(state, sessions) {
    state.sessions = sessions
  },
  SET_CURRENT_SESSION(state, session) {
    state.currentSession = session
  },
  SET_TOTAL(state, total) {
    state.total = total
  },
  ADD_SESSION(state, session) {
    state.sessions.unshift(session)
  },
  UPDATE_SESSION(state, updatedSession) {
    const index = state.sessions.findIndex(session => session.id === updatedSession.id)
    if (index !== -1) {
      state.sessions.splice(index, 1, updatedSession)
    }
  },
  DELETE_SESSION(state, sessionId) {
    state.sessions = state.sessions.filter(session => session.id !== sessionId)
  },
}

const actions = {
  // 获取会话列表
  async getSessions({ commit }, params) {
    const response = await getSessions(params)
    commit('SET_SESSIONS', response.data.data)
    commit('SET_TOTAL', response.data.total)
    return response
  },

  // 获取用户会话列表
  async getUserSessions({ commit }, params) {
    const response = await getSessions('/my', params)
    commit('SET_SESSIONS', response.data.data)
    commit('SET_TOTAL', response.data.total)
    return response
  },

  // 获取会话详情
  async getSessionById({ commit }, id) {
    const response = await getSessionById(id)
    commit('SET_CURRENT_SESSION', response.data)
    return response
  },

  // 创建会话
  async createSession({ commit }, data) {
    const response = await createSession(data)
    commit('ADD_SESSION', response.data)
    return response
  },

  // 更新会话
  async updateSession({ commit }, { id, data }) {
    const response = await updateSession(id, data)
    commit('UPDATE_SESSION', response.data)
    return response
  },

  // 删除会话
  async deleteSession({ commit }, id) {
    await deleteSession(id)
    commit('DELETE_SESSION', id)
  },
}

const getters = {
  sessions: state => state.sessions,
  currentSession: state => state.currentSession,
  total: state => state.total,
}

export default {
  namespaced: true,
  state,
  mutations,
  actions,
  getters,
}