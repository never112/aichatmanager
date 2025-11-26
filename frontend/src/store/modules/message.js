import { getMessages, createMessage, getMessageById, markAsRead, getUnreadCount } from '@/api/message'

const state = {
  messages: [],
  currentMessages: [],
  total: 0,
  unreadCount: 0,
}

const mutations = {
  SET_MESSAGES(state, messages) {
    state.messages = messages
  },
  SET_CURRENT_MESSAGES(state, messages) {
    state.currentMessages = messages
  },
  SET_TOTAL(state, total) {
    state.total = total
  },
  SET_UNREAD_COUNT(state, count) {
    state.unreadCount = count
  },
  ADD_MESSAGE(state, message) {
    state.currentMessages.push(message)
  },
  UPDATE_MESSAGE(state, updatedMessage) {
    const index = state.currentMessages.findIndex(message => message.id === updatedMessage.id)
    if (index !== -1) {
      state.currentMessages.splice(index, 1, updatedMessage)
    }
  },
}

const actions = {
  // 获取消息列表
  async getMessages({ commit }, params) {
    const response = await getMessages(params)
    commit('SET_MESSAGES', response.data.data)
    commit('SET_TOTAL', response.data.total)
    return response
  },

  // 获取会话消息
  async getSessionMessages({ commit }, sessionId) {
    const response = await getMessages({ session_id: sessionId })
    commit('SET_CURRENT_MESSAGES', response.data.data)
    return response
  },

  // 获取消息详情
  async getMessageById({ commit }, id) {
    const response = await getMessageById(id)
    return response
  },

  // 创建消息
  async createMessage({ commit }, data) {
    const response = await createMessage(data)
    commit('ADD_MESSAGE', response.data)
    return response
  },

  // 标记消息为已读
  async markAsRead({ commit }, id) {
    await markAsRead(id)
  },

  // 获取未读消息数量
  async getUnreadCount({ commit }) {
    const response = await getUnreadCount()
    commit('SET_UNREAD_COUNT', response.data.unread_count)
    return response
  },
}

const getters = {
  messages: state => state.messages,
  currentMessages: state => state.currentMessages,
  total: state => state.total,
  unreadCount: state => state.unreadCount,
}

export default {
  namespaced: true,
  state,
  mutations,
  actions,
  getters,
}