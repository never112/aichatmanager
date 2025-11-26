import { getChatbots, createChatbot, updateChatbot, deleteChatbot, getChatbotById } from '@/api/chatbot'

const state = {
  chatbots: [],
  currentChatbot: null,
  total: 0,
}

const mutations = {
  SET_CHATBOTS(state, chatbots) {
    state.chatbots = chatbots
  },
  SET_CURRENT_CHATBOT(state, chatbot) {
    state.currentChatbot = chatbot
  },
  SET_TOTAL(state, total) {
    state.total = total
  },
  ADD_CHATBOT(state, chatbot) {
    state.chatbots.unshift(chatbot)
  },
  UPDATE_CHATBOT(state, updatedChatbot) {
    const index = state.chatbots.findIndex(chatbot => chatbot.id === updatedChatbot.id)
    if (index !== -1) {
      state.chatbots.splice(index, 1, updatedChatbot)
    }
  },
  DELETE_CHATBOT(state, chatbotId) {
    state.chatbots = state.chatbots.filter(chatbot => chatbot.id !== chatbotId)
  },
}

const actions = {
  // 获取聊天机器人列表
  async getChatbots({ commit }, params) {
    const response = await getChatbots(params)
    commit('SET_CHATBOTS', response.data.data)
    commit('SET_TOTAL', response.data.total)
    return response
  },

  // 获取机器人详情
  async getChatbotById({ commit }, id) {
    const response = await getChatbotById(id)
    commit('SET_CURRENT_CHATBOT', response.data)
    return response
  },

  // 创建聊天机器人
  async createChatbot({ commit }, data) {
    const response = await createChatbot(data)
    commit('ADD_CHATBOT', response.data)
    return response
  },

  // 更新聊天机器人
  async updateChatbot({ commit }, { id, data }) {
    const response = await updateChatbot(id, data)
    commit('UPDATE_CHATBOT', response.data)
    return response
  },

  // 删除聊天机器人
  async deleteChatbot({ commit }, id) {
    await deleteChatbot(id)
    commit('DELETE_CHATBOT', id)
  },
}

const getters = {
  chatbots: state => state.chatbots,
  currentChatbot: state => state.currentChatbot,
  total: state => state.total,
}

export default {
  namespaced: true,
  state,
  mutations,
  actions,
  getters,
}