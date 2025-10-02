<template>
  <div class="min-h-screen bg-gradient-to-br from-blue-50 to-purple-50">
    <div class="container mx-auto px-4 py-16">
      <div class="text-center">
        <h1 class="text-5xl font-bold text-gray-900 mb-6">
          Островок
        </h1>
        <p class="text-xl text-gray-600 mb-4">
          Платформа бронирования отелей с рекомендациями друзей
        </p>
        <p class="text-lg text-gray-500 mb-12 max-w-2xl mx-auto">
          Найдите идеальный отель на основе рекомендаций друзей и честных отзывов
        </p>

        <div class="grid grid-cols-1 md:grid-cols-3 gap-8 max-w-6xl mx-auto mb-12">
          <div class="bg-white p-8 rounded-xl shadow-lg hover:shadow-xl transition-shadow">
            <div class="text-4xl mb-4">
              🏨
            </div>
            <h3 class="text-xl font-semibold mb-3">
              Качественные отели
            </h3>
            <p class="text-gray-600">
              Тщательно отобранные отели с проверенным качеством сервиса
            </p>
          </div>

          <div class="bg-white p-8 rounded-xl shadow-lg hover:shadow-xl transition-shadow">
            <div class="text-4xl mb-4">
              👥
            </div>
            <h3 class="text-xl font-semibold mb-3">
              Рекомендации друзей
            </h3>
            <p class="text-gray-600">
              Узнайте мнение друзей об отелях и делитесь своими впечатлениями
            </p>
          </div>

          <div class="bg-white p-8 rounded-xl shadow-lg hover:shadow-xl transition-shadow">
            <div class="text-4xl mb-4">
              ⭐
            </div>
            <h3 class="text-xl font-semibold mb-3">
              Честные отзывы
            </h3>
            <p class="text-gray-600">
              Реальные отзывы от проверенных гостей и ваших друзей
            </p>
          </div>
        </div>

<!--        <div class="flex justify-center">-->
<!--          <NuxtLink-->
<!--            to="/hotels"-->
<!--            class="inline-block bg-blue-600 text-white px-8 py-4 rounded-lg hover:bg-blue-700 transition-colors font-semibold text-lg"-->
<!--          >-->
<!--            Найти отель-->
<!--          </NuxtLink>-->
<!--        </div>-->
        <div class="flex justify-center items-center space-x-2">
          <VKLoginWidget
              :show-alternative-login="true"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
// Page meta
definePageMeta({
  title: 'Home',
  middleware: 'auth', // Применяем middleware для перенаправления авторизованных пользователей
})

// SEO
useSeoMeta({
  title: 'Островок - Бронирование отелей с рекомендациями друзей',
  ogTitle: 'Островок - Бронирование отелей',
  description: 'Найдите идеальный отель на основе рекомендаций друзей и честных отзывов. Узнайте мнение близких о отелях.',
  ogDescription: 'Платформа бронирования отелей с рекомендациями друзей',
})
</script>
