export const useAppStore = defineStore('app', () => {
  const isLoading = ref(false)
  const user = ref<User | null>(null)

  const setLoading = (loading: boolean) => {
    isLoading.value = loading
  }

  const setUser = (userData: User | null) => {
    user.value = userData
  }

  return {
    isLoading: readonly(isLoading),
    user: readonly(user),
    setLoading,
    setUser,
  }
})

interface User {
  id: string
  name: string
  email: string
}
