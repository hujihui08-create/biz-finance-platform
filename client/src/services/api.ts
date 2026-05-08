import axios, { AxiosError } from 'axios'
import type { InternalAxiosRequestConfig } from 'axios'
import { message } from 'antd'
import { useAuthStore } from '@/stores/authStore'
import { getToken, setToken, setRefreshToken, removeToken, removeRefreshToken, getRefreshToken, removeItem, USER_KEY } from '@/utils/storage'
import type { ApiResponse } from '@/types/auth'

const apiClient = axios.create({
  baseURL: '/api/v1',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
})

apiClient.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = getToken()
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error)
)

let isRefreshing = false
let pendingRequests: Array<(token: string) => void> = []

apiClient.interceptors.response.use(
  (response) => response,
  async (error: AxiosError<ApiResponse>) => {
    const { response } = error
    if (!response) {
      message.error('网络连接失败，请检查网络')
      return Promise.reject(error)
    }

    const { status, config } = response

    if (status !== 401 || config?.url === '/auth/refresh') {
      const errorMsg = response.data?.message || '请求失败'
      if (status !== 401) {
        message.error(errorMsg)
      }
      return Promise.reject(error)
    }

    const refreshToken = getRefreshToken()
    if (!refreshToken) {
      useAuthStore.getState().logout()
      window.location.href = '/login'
      return Promise.reject(error)
    }

    if (!isRefreshing) {
      isRefreshing = true

      try {
        const refreshResponse = await axios.post('/api/v1/auth/refresh', {
          refresh_token: refreshToken,
        })

        const { token: newToken, refresh_token: newRefreshToken } = refreshResponse.data.data

        setToken(newToken)
        if (newRefreshToken) {
          setRefreshToken(newRefreshToken)
        }

        pendingRequests.forEach((cb) => cb(newToken))
        pendingRequests = []

        if (config) {
          config.headers.Authorization = `Bearer ${newToken}`
          return apiClient(config)
        }
        return Promise.reject(error)
      } catch {
        removeToken()
        removeRefreshToken()
        removeItem(USER_KEY)
        window.location.href = '/login'
        return Promise.reject(error)
      } finally {
        isRefreshing = false
      }
    } else {
      return new Promise((resolve) => {
        pendingRequests.push((token: string) => {
          if (config) {
            config.headers.Authorization = `Bearer ${token}`
            resolve(apiClient(config))
          }
        })
      })
    }
  }
)

export default apiClient
