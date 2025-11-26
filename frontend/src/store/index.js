import { createStore } from 'vuex'
import auth from './modules/auth'
import chatbot from './modules/chatbot'
import session from './modules/session'
import message from './modules/message'
import user from './modules/user'

export default createStore({
  state: {
    sidebarCollapsed: false,
  },
  getters: {
    sidebarCollapsed: state => state.sidebarCollapsed,
  },
  mutations: {
    TOGGLE_SIDEBAR(state) {
      state.sidebarCollapsed = !state.sidebarCollapsed
    },
  },
  actions: {
    toggleSidebar({ commit }) {
      commit('TOGGLE_SIDEBAR')
    },
  },
  modules: {
    auth,
    chatbot,
    session,
    message,
    user,
  },
})