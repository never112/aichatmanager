import { updateProfile, changePassword } from '@/api/user'

const state = {
  profile: null,
}

const mutations = {
  SET_PROFILE(state, profile) {
    state.profile = profile
  },
}

const actions = {
  // 更新个人资料
  async updateProfile({ commit }, data) {
    const response = await updateProfile(data)
    commit('SET_PROFILE', response.data)
    return response
  },

  // 修改密码
  async changePassword({ commit }, data) {
    const response = await changePassword(data)
    return response
  },
}

const getters = {
  profile: state => state.profile,
}

export default {
  namespaced: true,
  state,
  mutations,
  actions,
  getters,
}