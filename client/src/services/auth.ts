import apiClient from './api'
import type { LoginRequest, LoginResponse, UserInfo, ApiResponse } from '@/types/auth'

export function loginApi(data: LoginRequest): Promise<ApiResponse<LoginResponse>> {
  return apiClient.post('/auth/login', data).then((res) => res.data)
}

export function refreshApi(data: { refresh_token: string }): Promise<ApiResponse<LoginResponse>> {
  return apiClient.post('/auth/refresh', data).then((res) => res.data)
}

export function getProfileApi(): Promise<ApiResponse<UserInfo>> {
  return apiClient.get('/auth/profile').then((res) => res.data)
}
