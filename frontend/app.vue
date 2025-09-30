<template>
  <div>
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
  </div>
</template>

<script setup lang="ts">
// Инициализируем auth store при запуске приложения
const authStore = useAuthStore()

onMounted(() => {
  authStore.initAuth()
})
</script>
