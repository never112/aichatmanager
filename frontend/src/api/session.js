import request from '@/utils/request'

// 获取会话列表
export function getSessions(url, params) {
  return request({
    url: url || '/sessions',
    method: 'get',
    params
  })
}

// 获取会话详情
export function getSessionById(id) {
  return request({
    url: `/sessions/${id}`,
    method: 'get'
  })
}

// 获取会话及其消息
export function getSessionWithMessages(id, params) {
  return request({
    url: `/sessions/${id}/messages`,
    method: 'get',
    params
  })
}

// 创建会话
export function createSession(data) {
  return request({
    url: '/sessions',
    method: 'post',
    data
  })
}

// 更新会话
export function updateSession(id, data) {
  return request({
    url: `/sessions/${id}`,
    method: 'put',
    data
  })
}

// 删除会话
export function deleteSession(id) {
  return request({
    url: `/sessions/${id}`,
    method: 'delete'
  })
}

// 标记会话消息为已读
export function markSessionAsRead(id) {
  return request({
    url: `/sessions/${id}/read`,
    method: 'put'
  })
}