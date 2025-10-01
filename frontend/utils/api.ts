let $api: ReturnType<typeof $fetch.create> | null = null

const getApiInstance = () => {
  if (!$api) {
    const config = useRuntimeConfig()
    $api = $fetch.create({
      credentials: 'include',
      baseURL: config.public.apiBase + '/api/v1',
      onRequest({ options }) {
        // Add authentication headers if needed
        const token = useCookie('auth-token')
        if (token.value) {
          options.headers = new Headers({
            ...Object.fromEntries((options.headers as Headers)?.entries?.() || []),
            Authorization: `Bearer ${token.value}`,
          })
        }
      },
      onResponseError({ response }) {
        // Handle global error responses
        if (response.status === 401) {
          // Очищаем пользователя при получении 401 ошибки
          const authStore = useAuthStore()
          authStore.clearUser()
        }
      },
    })
  }
  return $api
}

export const apiCall = async <T>(
  url: string,
  options?: Parameters<typeof $fetch>[1],
) => {
  const api = getApiInstance()
  return await api<T>(url, options)
}
