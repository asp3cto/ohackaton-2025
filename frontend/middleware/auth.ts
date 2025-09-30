export default defineNuxtRouteMiddleware((to) => {
  const authStore = useAuthStore()

  // Инициализируем auth store если еще не инициализирован
  if (import.meta.client && !authStore.user) {
    authStore.initAuth()
  }

  // Если пользователь авторизован и пытается попасть на главную страницу,
  // перенаправляем на страницу отелей
  if (authStore.isLoggedIn && to.path === '/') {
    return navigateTo('/hotels')
  }
})
