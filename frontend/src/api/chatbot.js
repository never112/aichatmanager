import request from '@/utils/request'

// 获取聊天机器人列表
export function getChatbots(params) {
  return request({
    url: '/chatbots',
    method: 'get',
    params
  })
}

// 获取活跃的聊天机器人列表
export function getActiveChatbots() {
  return request({
    url: '/chatbots/active',
    method: 'get'
  })
}

// 获取聊天机器人详情
export function getChatbotById(id) {
  return request({
    url: `/chatbots/${id}`,
    method: 'get'
  })
}

// 创建聊天机器人
export function createChatbot(data) {
  return request({
    url: '/chatbots',
    method: 'post',
    data
  })
}

// 更新聊天机器人
export function updateChatbot(id, data) {
  return request({
    url: `/chatbots/${id}`,
    method: 'put',
    data
  })
}

// 删除聊天机器人
export function deleteChatbot(id) {
  return request({
    url: `/chatbots/${id}`,
    method: 'delete'
  })
}