<template>
  <div class="min-h-screen bg-gray-50">
    <div class="max-w-7xl mx-auto py-6 px-4 sm:px-6 lg:px-8">
      <div class="bg-white shadow rounded-lg">
        <div class="px-4 py-5 sm:p-6">
          <div class="flex justify-between items-center mb-6">
            <h1 class="text-2xl font-bold text-gray-900">
              Управление отзывами
            </h1>
          </div>

          <!-- Список отзывов -->
          <div v-if="loading" class="text-center py-8">
            <div class="text-gray-500">
              Загрузка...
            </div>
          </div>

          <div v-else-if="error" class="text-center py-8">
            <div class="text-red-500">
              {{ error }}
            </div>
          </div>

          <div v-else>
            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-gray-200">
                <thead class="bg-gray-50">
                  <tr>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      ID
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Пользователь
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Отель
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Рейтинг
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Текст отзыва
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Дата
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Статус
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Действия
                    </th>
                  </tr>
                </thead>
                <tbody class="bg-white divide-y divide-gray-200">
                  <tr v-for="review in reviews" :key="review.id" :class="{ 'bg-red-50': review.is_banned }">
                    <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                      {{ review.id }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      <div class="flex items-center gap-2">
                        <img
                          v-if="review.user.avatar_url && review.user.avatar_url !== 'coming soon'"
                          :src="review.user.avatar_url"
                          :alt="`${review.user.first_name} ${review.user.last_name}`"
                          class="w-8 h-8 rounded-full object-cover"
                        />
                        <div
                          v-else
                          class="w-8 h-8 rounded-full bg-gray-300 flex items-center justify-center text-gray-600 text-xs font-medium"
                        >
                          {{ review.user.first_name.charAt(0).toUpperCase() }}
                        </div>
                        <span>{{ review.user.first_name }} {{ review.user.last_name }}</span>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      <NuxtLink
                        :to="`/hotels/${review.hotel_id}`"
                        class="text-blue-600 hover:text-blue-800 underline"
                      >
                        Отель #{{ review.hotel_id }}
                      </NuxtLink>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      <div class="flex items-center gap-1">
                        <span class="text-yellow-400">★</span>
                        <span>{{ review.rating }}/5</span>
                      </div>
                    </td>
                    <td class="px-6 py-4 text-sm text-gray-500 max-w-xs truncate">
                      {{ review.review_text }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      {{ formatDate(review.created_at) }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm">
                      <span
                        class="px-2 py-1 rounded-full text-xs font-medium"
                        :class="review.is_banned
                          ? 'bg-red-100 text-red-800'
                          : 'bg-green-100 text-green-800'"
                      >
                        {{ review.is_banned ? 'Забанен' : 'Активен' }}
                      </span>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm font-medium space-x-2">
                      <button
                        v-if="!review.is_banned"
                        class="text-red-600 hover:text-red-900"
                        @click="handleBanReview(review.id)"
                      >
                        Забанить
                      </button>
                      <button
                        v-else
                        class="text-green-600 hover:text-green-900"
                        @click="handleUnbanReview(review.id)"
                      >
                        Разбанить
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div v-if="reviews.length === 0" class="text-center py-8">
              <div class="text-gray-500">
                Отзывы не найдены
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { RatingResponse } from '~/types'

// Composables
const { getAllRatings, banRating, unbanRating, handleApiError } = useReviewsApi()

// Reactive state
const reviews = ref<RatingResponse[]>([])
const loading = ref(true)
const error = ref<string | null>(null)

// Lifecycle
onMounted(() => {
  loadReviews()
})

// Methods
const loadReviews = async () => {
  try {
    loading.value = true
    error.value = null

    reviews.value = await getAllRatings()
  }
  catch (err) {
    error.value = handleApiError(err)
    console.error('Error loading reviews:', err)
  }
  finally {
    loading.value = false
  }
}

const handleBanReview = async (reviewId: number) => {
  if (!confirm('Вы уверены, что хотите забанить этот отзыв?')) {
    return
  }

  try {
    await banRating(reviewId)

    // Обновляем статус отзыва в локальном списке
    const review = reviews.value.find(r => r.id === reviewId)
    if (review) {
      review.is_banned = true
    }
  }
  catch (err) {
    error.value = handleApiError(err)
    console.error('Error banning review:', err)
  }
}

const handleUnbanReview = async (reviewId: number) => {
  if (!confirm('Вы уверены, что хотите разбанить этот отзыв?')) {
    return
  }

  try {
    await unbanRating(reviewId)

    // Обновляем статус отзыва в локальном списке
    const review = reviews.value.find(r => r.id === reviewId)
    if (review) {
      review.is_banned = false
    }
  }
  catch (err) {
    error.value = handleApiError(err)
    console.error('Error unbanning review:', err)
  }
}

const formatDate = (dateString: string): string => {
  const date = new Date(dateString)
  return date.toLocaleDateString('ru-RU', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

// SEO
definePageMeta({
  title: 'Управление отзывами',
})
</script>
