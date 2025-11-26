import request from '@/utils/request'

// 获取消息列表
export function getMessages(params) {
  return request({
    url: '/messages',
    method: 'get',
    params
  })
}

// 获取消息详情
export function getMessageById(id) {
  return request({
    url: `/messages/${id}`,
    method: 'get'
  })
}

// 创建消息
export function createMessage(data) {
  return request({
    url: '/messages',
    method: 'post',
    data
  })
}

// 标记消息为已读
export function markAsRead(id) {
  return request({
    url: `/messages/${id}/read`,
    method: 'put'
  })
}

// 获取未读消息数量
export function getUnreadCount() {
  return request({
    url: '/messages/unread/count',
    method: 'get'
  })
}