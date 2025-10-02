<template>
  <header class="bg-white shadow-sm border-b border-gray-200">
    <div class="container mx-auto px-4 py-4">
      <div class="flex justify-between items-center">
        <!-- Логотип -->
        <NuxtLink to="/" class="flex items-center">
          <img src="/logo.svg" alt="Островок" />
        </NuxtLink>

        <!-- Навигация -->
        <nav class="hidden md:flex items-center space-x-6">
          <NuxtLink
            v-if="authStore.isLoggedIn && isAdmin"
            to="/hotels"
            class="text-gray-700 hover:text-blue-600 font-medium transition-colors"
          >
            Отели
          </NuxtLink>
          <NuxtLink
            v-if="authStore.isLoggedIn"
            to="/about"
            class="text-gray-700 hover:text-blue-600 font-medium transition-colors"
          >
            О нас
          </NuxtLink>
          <!-- Кнопка администрирования (только для админов) -->
          <NuxtLink
            v-if="authStore.isLoggedIn && isAdmin"
            to="/admin/hotels"
            class="text-gray-700 hover:text-blue-600 font-medium transition-colors flex items-center space-x-1"
          >
            <svg
              class="w-4 h-4"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"
              />
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"
              />
            </svg>
            <span>Админ</span>
          </NuxtLink>
          <a
            v-if="authStore.isLoggedIn && isAdmin"
            href="/metrics/d/cezs1odr6c6wwc/hotel-recommendations-api"
            target="_blank"
            class="text-gray-700 hover:text-blue-600 font-medium transition-colors flex items-center space-x-1"
          >
            <svg
              class="w-4 h-4"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"
              />
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"
              />
            </svg>
            <span>Grafana</span>
          </a>
        </nav>

        <!-- Пользователь или кнопка входа -->
        <div class="flex items-center space-x-4">
          <div v-if="authStore.isLoggedIn" class="flex items-center space-x-3">
            <!-- Аватар и имя пользователя -->
            <div class="flex items-center space-x-2">
              <img
                v-if="authStore.user?.avatar"
                :src="authStore.user.avatar"
                :alt="authStore.user.name"
                class="w-8 h-8 rounded-full object-cover"
              />
              <div
                v-else
                class="w-8 h-8 rounded-full bg-blue-500 flex items-center justify-center text-white text-sm font-medium"
              >
                {{ authStore.user?.name?.charAt(0).toUpperCase() }}
              </div>
              <span class="text-sm font-medium text-gray-700">
                {{ authStore.user?.name }}
              </span>
            </div>

            <!-- Кнопка выхода -->
            <button
              class="text-sm text-gray-500 hover:text-red-600 transition-colors"
              @click="logout"
            >
              Выйти
            </button>
          </div>

<!--          <div v-else class="flex items-center space-x-2">-->
<!--            <VKLoginWidget-->
<!--              :show-alternative-login="true"-->
<!--            />-->
<!--          </div>-->
        </div>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
const authStore = useAuthStore()

const isAdmin = computed(() => {
  return authStore.user?.isAdmin ?? false
})

onMounted(() => {
  authStore.initAuth()
})

const logout = () => {
  authStore.logout()
}
</script>
