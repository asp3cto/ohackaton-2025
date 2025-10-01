import { apiCall } from '~/utils/api'
import type { AuthResponse } from '~/types'

export interface User {
  isAdmin: boolean
  name: string
  avatar?: string
  vkId?: number
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const isLoggedIn = computed(() => !!user.value)
  const runtimeConfig = useRuntimeConfig()

  // Инициализация состояния из localStorage
  const initAuth = () => {
    if (import.meta.client) {
      const savedUser = localStorage.getItem('user')
      if (savedUser) {
        try {
          user.value = JSON.parse(savedUser)
        }
        catch (error) {
          console.error('Error parsing saved user data:', error)
          localStorage.removeItem('user')
        }
      }
    }
  }

  // Установка пользователя
  const setUser = (userData: User) => {
    user.value = userData
    if (import.meta.client) {
      localStorage.setItem('user', JSON.stringify(userData))
    }
    navigateTo('/hotels')
  }

  // Выход
  const logout = async () => {
    try {
      // Вызываем API logout
      await apiCall(`${runtimeConfig.public.apiBase}/api/v1/auth/logout`, {
        method: 'POST',
      })
    }
    catch (error) {
      console.error('Logout error:', error)
    }
    finally {
      // В любом случае очищаем локальное состояние
      clearUser()
    }
  }

  // Очистка пользователя (используется при logout и 401 ошибках)
  const clearUser = () => {
    user.value = null
    if (import.meta.client) {
      localStorage.removeItem('user')
      navigateTo('/')
    }
  }

  // Обработка кода авторизации от VK ID
  const handleVKAuthCode = async (code: string, deviceId: string, state: string, codeVerifier: string, clientId: string, redirectUri: string) => {
    try {
      const url = `${runtimeConfig.public.apiBase}/api/v1/auth/login`
      const res = await apiCall<AuthResponse>(url, {
        method: 'POST',
        body: {
          code,
          device_id: deviceId,
          state,
          code_verifier: codeVerifier,
          redirect_uri: redirectUri,
          client_id: clientId,
        },
      })

      setUser({
        vkId: res.id,
        name: `${res.first_name} ${res.last_name}`,
        isAdmin: res.is_admin,
        avatar: res.avatar_url,
      })
      return user
    }
    catch (error) {
      console.error('VK Auth error:', error)
      throw error
    }
  }

  // Проверка авторизации через бэкенд
  const checkAuth = async () => {
    try {
      const url = `${runtimeConfig.public.apiBase}/api/v1/auth/me`
      const res = await apiCall<AuthResponse>(url, {
        method: 'GET',
      })

      setUser({
        vkId: res.id,
        name: `${res.first_name} ${res.last_name}`,
        isAdmin: res.is_admin,
        avatar: res.avatar_url,
      })
      return user
    }
    catch (error) {
      console.error('Auth check error:', error)
      // Если не авторизован, просто игнорируем ошибку
      return null
    }
  }

  return {
    user: readonly(user),
    isLoggedIn,
    initAuth,
    setUser,
    logout,
    clearUser,
    handleVKAuthCode,
    checkAuth,
  }
})
