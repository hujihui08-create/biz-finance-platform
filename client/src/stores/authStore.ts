import { create } from 'zustand'

export interface User {
  id: string
  username: string
  nickname?: string
  avatar?: string
  email?: string
  roles?: string[]
}

interface AuthState {
  user: User | null
  token: string | null
  refreshToken: string | null
  isAuthenticated: boolean
  isLoading: boolean

  login: (user: User, token: string, refreshToken?: string) => void
  logout: () => void
  setUser: (user: User | null) => void
  setToken: (token: string | null) => void
  initAuth: () => void
}

const STORAGE_KEY_TOKEN = 'biz_auth_token'
const STORAGE_KEY_REFRESH = 'biz_auth_refresh_token'
const STORAGE_KEY_USER = 'biz_auth_user'

export const useAuthStore = create<AuthState>((set) => ({
  user: null,
  token: null,
  refreshToken: null,
  isAuthenticated: false,
  isLoading: true,

  login: (user, token, refreshToken) => {
    localStorage.setItem(STORAGE_KEY_TOKEN, token)
    localStorage.setItem(STORAGE_KEY_USER, JSON.stringify(user))
    if (refreshToken) {
      localStorage.setItem(STORAGE_KEY_REFRESH, refreshToken)
    }
    set({
      user,
      token,
      refreshToken: refreshToken ?? null,
      isAuthenticated: true,
      isLoading: false,
    })
  },

  logout: () => {
    localStorage.removeItem(STORAGE_KEY_TOKEN)
    localStorage.removeItem(STORAGE_KEY_REFRESH)
    localStorage.removeItem(STORAGE_KEY_USER)
    set({
      user: null,
      token: null,
      refreshToken: null,
      isAuthenticated: false,
      isLoading: false,
    })
  },

  setUser: (user) => {
    if (user) {
      localStorage.setItem(STORAGE_KEY_USER, JSON.stringify(user))
    } else {
      localStorage.removeItem(STORAGE_KEY_USER)
    }
    set({ user })
  },

  setToken: (token) => {
    if (token) {
      localStorage.setItem(STORAGE_KEY_TOKEN, token)
    } else {
      localStorage.removeItem(STORAGE_KEY_TOKEN)
    }
    set({ token })
  },

  initAuth: () => {
    try {
      const token = localStorage.getItem(STORAGE_KEY_TOKEN)
      const refreshToken = localStorage.getItem(STORAGE_KEY_REFRESH)
      const userRaw = localStorage.getItem(STORAGE_KEY_USER)
      const user = userRaw ? (JSON.parse(userRaw) as User) : null

      if (token && user) {
        set({
          token,
          refreshToken,
          user,
          isAuthenticated: true,
          isLoading: false,
        })
      } else {
        set({ isLoading: false })
      }
    } catch {
      set({ isLoading: false })
    }
  },
}))
