import axios from 'axios'


const API_BASE = '/api'

const apiClient = axios.create({
  baseURL: API_BASE,
  headers: {
    'Content-Type': 'application/json'
  }
})


apiClient.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      const url = error.config?.url || ''
      
      
      const authRequiredUrls = [
        '/profile',
        '/my-posts',
        '/my-comments',
        '/folders',
        '/notifications',
        '/admin'
      ]

      const isAuthRequired = authRequiredUrls.some(authUrl => url.includes(authUrl))
      
      if (isAuthRequired) {
        localStorage.removeItem('token')
        localStorage.removeItem('is_admin')
      }
    }
    return Promise.reject(error)
  }
)


export const getToken = () => {
  return localStorage.getItem('token')
}


export const setToken = (token) => {
  localStorage.setItem('token', token)
}


export const removeToken = () => {
  localStorage.removeItem('token')
}


export const getIsAdmin = () => {
  return localStorage.getItem('is_admin') === 'true'
}


export const setIsAdmin = (isAdmin) => {
  localStorage.setItem('is_admin', isAdmin ? 'true' : 'false')
}


export const removeIsAdmin = () => {
  localStorage.removeItem('is_admin')
}


export const getUsername = () => {
  return localStorage.getItem('username')
}


export const setUsername = (username) => {
  localStorage.setItem('username', username)
}


export const removeUsername = () => {
  localStorage.removeItem('username')
}


const getHeadersWithAccessToken = (accessToken) => {
  const headers = {}
  if (accessToken) {
    headers['X-Access-Token'] = accessToken
  }
  return headers
}


export const register = async (data) => {
  const response = await apiClient.post('/auth/register', data)
  if (response.data.token) {
    setToken(response.data.token)
  }
  if (response.data.is_admin !== undefined) {
    setIsAdmin(response.data.is_admin)
  }
  if (response.data.login) {
    setUsername(response.data.login)
  }
  if (response.data.profile_id) {
    localStorage.setItem('profile_id', response.data.profile_id.toString())
  }
  return response.data
}


export const login = async (data) => {
  const response = await apiClient.post('/auth/login', data)
  if (response.data.token) {
    setToken(response.data.token)
  }
  if (response.data.is_admin !== undefined) {
    setIsAdmin(response.data.is_admin)
  }
  if (response.data.login) {
    setUsername(response.data.login)
  }
  if (response.data.profile_id) {
    localStorage.setItem('profile_id', response.data.profile_id.toString())
  }
  return response.data
}


export const logout = async () => {
  await apiClient.post('/auth/logout')
  removeToken()
  removeIsAdmin()
  removeUsername()
  localStorage.removeItem('profile_id')
}


export const getProfile = async (username) => {
  const response = await apiClient.get(`/users/${username}`)
  return response.data
}


export const getMyProfile = async () => {
  const response = await apiClient.get('/profile')
  return response.data
}


export const updateProfile = async (data) => {
  
  const config = {}
  if (data instanceof FormData) {
    config.headers = {
      'Content-Type': 'multipart/form-data'
    }
  }
  
  console.log('updateProfile вызван с данными:', data instanceof FormData ? 'FormData' : data)
  
  const response = await apiClient.put('/profile', data, config)
  return response.data
}


export const deleteProfile = async () => {
  const response = await apiClient.delete('/profile')
  return response.data
}


export const changePassword = async (data) => {
  const response = await apiClient.post('/profile/change-password', data)
  return response.data
}


export const getUserByUsername = async (username) => {
  const response = await apiClient.get(`/users/${username}`)
  return response.data
}


export const getPublicPosts = async (limit = 20, offset = 0) => {
  const response = await apiClient.get(`/posts?limit=${limit}&offset=${offset}`)
  return response.data
}


export const getPublicUserPosts = async (username, limit = 50, offset = 0) => {
  const response = await apiClient.get(`/p/${username}?limit=${limit}&offset=${offset}`)
  return response.data
}


export const getAllUserPosts = async (username, limit = 100, offset = 0) => {
  const response = await apiClient.get(`/users/${username}/posts?limit=${limit}&offset=${offset}`)
  return response.data
}


export const getMyPosts = async (limit = 50, offset = 0) => {
  const response = await apiClient.get(`/my-posts?limit=${limit}&offset=${offset}`)
  return response.data
}


export const getMyArchivedPosts = async (limit = 50, offset = 0) => {
  const response = await apiClient.get(`/my-posts/archived?limit=${limit}&offset=${offset}`)
  return response.data
}


export const createPost = async (formData) => {
  const response = await apiClient.post('/posts', formData, {
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
  return response.data
}


export const getPostByLink = async (link) => {
  const response = await apiClient.get(`/posts/${link}`)
  return response.data
}


export const getPostByUsernameAndLink = async (username, link) => {
  const response = await apiClient.get(`/p/${username}/${link}`)
  return response.data
}


export const updatePost = async (link, formData, accessToken = null) => {
  const response = await apiClient.put(`/posts/${link}`, formData, {
    headers: {
      'Content-Type': 'multipart/form-data',
      ...getHeadersWithAccessToken(accessToken)
    }
  })
  return response.data
}


export const deletePost = async (link, accessToken = null) => {
  const response = await apiClient.delete(`/posts/${link}`, {
    headers: getHeadersWithAccessToken(accessToken)
  })
  return response.data
}


export const archivePost = async (link, accessToken = null) => {
  const response = await apiClient.post(`/posts/${link}/archive`, {}, {
    headers: getHeadersWithAccessToken(accessToken)
  })
  return response.data
}


export const activatePost = async (link, lifePeriod) => {
  const response = await apiClient.post(`/posts/${link}/activate`, {
    life_period: lifePeriod
  })
  return response.data
}


export const deletePostPermanently = async (link) => {
  const response = await apiClient.delete(`/posts/${link}/permanent`)
  return response.data
}


export const regeneratePostToken = async (link) => {
  const response = await apiClient.post(`/posts/${link}/regenerate-token`)
  return response.data
}


export const getComments = async (link) => {
  const response = await apiClient.get(`/posts/${link}/comments`)
  return response.data
}


export const createComment = async (link, data) => {
  const headers = {}
  if (data instanceof FormData) {
    headers['Content-Type'] = 'multipart/form-data'
  }
  
  const response = await apiClient.post(`/posts/${link}/comments`, data, { headers })
  return response.data
}


export const updateComment = async (commentId, data, accessToken = null) => {
  const headers = { ...getHeadersWithAccessToken(accessToken) }
  if (data instanceof FormData) {
    headers['Content-Type'] = 'multipart/form-data'
  }
  
  const response = await apiClient.put(`/comments/${commentId}`, data, { headers })
  return response.data
}


export const deleteComment = async (commentId, accessToken = null) => {
  const response = await apiClient.delete(`/comments/${commentId}`, {
    headers: getHeadersWithAccessToken(accessToken)
  })
  return response.data
}


export const getMyComments = async (limit = 50, offset = 0) => {
  const response = await apiClient.get(`/my-comments?limit=${limit}&offset=${offset}`)
  return response.data
}


export const getFolders = async () => {
  const response = await apiClient.get('/folders')
  return response.data
}


export const createFolder = async (data) => {
  const response = await apiClient.post('/folders', data)
  return response.data
}


export const getPrivateFolderPosts = async (folderName) => {
  const response = await apiClient.get(`/folders/p/${encodeURIComponent(folderName)}`)
  return response.data
}


export const getFolderByUserAndName = async (username, folderName) => {
  const response = await apiClient.get(`/folders/${username}/${encodeURIComponent(folderName)}`)
  return response.data
}


export const updateFolder = async (folderId, data) => {
  const response = await apiClient.put(`/folders/manage/${folderId}`, data)
  return response.data
}


export const deleteFolder = async (folderId) => {
  const response = await apiClient.delete(`/folders/manage/${folderId}`)
  return response.data
}


export const addPostToFolder = async (folderId, postId) => {
  const response = await apiClient.post(`/folders/manage/${folderId}/posts/${postId}`)
  return response.data
}


export const removePostFromFolder = async (folderId, postId) => {
  const response = await apiClient.delete(`/folders/manage/${folderId}/posts/${postId}`)
  return response.data
}


export const getNotifications = async (limit = 50, offset = 0) => {
  const response = await apiClient.get(`/notifications?limit=${limit}&offset=${offset}`)
  return response.data
}


export const getUnreadCount = async () => {
  const response = await apiClient.get('/notifications/unread-count')
  return response.data
}


export const markNotificationAsRead = async (notificationId) => {
  const response = await apiClient.put(`/notifications/${notificationId}/read`)
  return response.data
}


export const markAllNotificationsAsRead = async () => {
  const response = await apiClient.put('/notifications/read-all')
  return response.data
}


export const deleteNotification = async (notificationId) => {
  const response = await apiClient.delete(`/notifications/${notificationId}`)
  return response.data
}


export const adminGetAllUsers = async (limit = 100, offset = 0) => {
  const response = await apiClient.get(`/admin/users?limit=${limit}&offset=${offset}`)
  return response.data
}


export const adminDeleteUser = async (userId) => {
  const response = await apiClient.delete(`/admin/users/${userId}`)
  return response.data
}


export const adminGetAllPosts = async (limit = 100, offset = 0) => {
  const response = await apiClient.get(`/admin/posts?limit=${limit}&offset=${offset}`)
  return response.data
}


export const adminDeletePost = async (postId) => {
  const response = await apiClient.delete(`/admin/posts/${postId}`)
  return response.data
}


export const adminDeleteComment = async (commentId) => {
  const response = await apiClient.delete(`/admin/comments/${commentId}`)
  return response.data
}

export default {
  register,
  login,
  logout,
  getToken,
  setToken,
  removeToken,
  getIsAdmin,
  setIsAdmin,
  removeIsAdmin,

  getProfile,
  getMyProfile,
  updateProfile,
  deleteProfile,
  changePassword,
  getUserByUsername,
 
  getPublicPosts,
  getPublicUserPosts,
  getAllUserPosts,
  getMyPosts,
  getMyArchivedPosts,
  createPost,
  getPostByLink,
  getPostByUsernameAndLink,
  updatePost,
  deletePost,
  archivePost,
  activatePost,
  deletePostPermanently,
  regeneratePostToken,

  getComments,
  createComment,
  updateComment,
  deleteComment,
  getMyComments,
  
  getFolders,
  createFolder,
  getPrivateFolderPosts,
  getFolderByUserAndName,
  updateFolder,
  deleteFolder,
  addPostToFolder,
  removePostFromFolder,
  
  getNotifications,
  getUnreadCount,
  markNotificationAsRead,
  markAllNotificationsAsRead,
  deleteNotification,

  adminGetAllUsers,
  adminDeleteUser,
  adminGetAllPosts,
  adminDeletePost,
  adminDeleteComment
}
