<template>
  <div class="bg-white rounded-xl shadow-lg p-6">
    <div class="flex justify-between items-center mb-6">
      <h2 class="text-2xl font-bold text-gray-900">
        Отзывы
      </h2>
      <div class="flex gap-2">
        <button
          class="px-4 py-2 rounded-lg text-sm font-medium transition-colors duration-200"
          :class="filter === 'all'
            ? 'bg-blue-600 text-white'
            : 'bg-gray-100 text-gray-700 hover:bg-gray-200'"
          @click="setFilter('all')"
        >
          Все отзывы
        </button>
        <button
          class="px-4 py-2 rounded-lg text-sm font-medium transition-colors duration-200"
          :class="filter === 'friends'
            ? 'bg-blue-600 text-white'
            : 'bg-gray-100 text-gray-700 hover:bg-gray-200'"
          @click="setFilter('friends')"
        >
          👥 Друзья
        </button>
      </div>
    </div>

    <div v-if="loading" class="space-y-4">
      <div
        v-for="i in 3"
        :key="i"
        class="animate-pulse border-b border-gray-200 pb-4"
      >
        <div class="flex gap-4">
          <div class="w-12 h-12 bg-gray-300 rounded-full" />
          <div class="flex-1">
            <div class="h-4 bg-gray-300 rounded w-1/4 mb-2" />
            <div class="h-3 bg-gray-300 rounded w-1/6 mb-3" />
            <div class="h-4 bg-gray-300 rounded w-full mb-2" />
            <div class="h-4 bg-gray-300 rounded w-3/4" />
          </div>
        </div>
      </div>
    </div>

    <div v-else-if="filteredReviews.length === 0" class="text-center py-8">
      <div class="text-gray-400 text-4xl mb-3">
        💬
      </div>
      <h3 class="text-lg font-medium text-gray-900 mb-2">
        {{ filter === 'friends' ? 'Нет отзывов от друзей' : 'Нет отзывов' }}
      </h3>
      <p class="text-gray-600">
        {{
          filter === 'friends'
            ? 'Пока ваши друзья не оставили отзывов об этом отеле'
            : 'Станьте первым, кто оставит отзыв об этом отеле'
        }}
      </p>
    </div>

    <div v-else class="space-y-6">
      <div
        v-for="review in filteredReviews"
        :key="review.id"
        class="border-b border-gray-200 pb-6 last:border-b-0 last:pb-0 cursor-pointer"
        @click="() => goToVK(review)"
      >
        <!-- Отзыв с текстом -->
        <div class="flex gap-4">
          <!-- Аватар пользователя -->
          <div class="flex-shrink-0">
            <img
              v-if="review.user.avatar_url && review.user.avatar_url !== 'coming soon'"
              :src="review.user.avatar_url"
              :alt="`${review.user.first_name} ${review.user.last_name}`"
              class="w-12 h-12 rounded-full object-cover"
            />
            <div
              v-else
              class="w-12 h-12 rounded-full bg-gray-300 flex items-center justify-center text-gray-600 font-medium"
            >
              {{ review.user.first_name.charAt(0).toUpperCase() }}
            </div>
          </div>

          <div class="flex-1">
            <!-- Заголовок отзыва -->
            <div class="flex items-center gap-2 mb-2">
              <h4 class="font-semibold text-gray-900">
                {{ review.user.first_name }} {{ review.user.last_name }}
              </h4>
              <div v-if="review.user.is_friend" class="flex items-center gap-1">
                <span class="text-blue-500 text-sm">👥</span>
                <span class="text-xs text-blue-600 font-medium">Друг</span>
              </div>
            </div>

            <!-- Рейтинг и дата -->
            <div class="flex items-center gap-4 mb-3">
              <div class="flex items-center gap-1">
                <span
                  v-for="star in 5"
                  :key="star"
                  class="text-sm"
                  :class="star <= review.rating ? 'text-yellow-400' : 'text-gray-300'"
                >
                  ★
                </span>
                <span class="text-sm text-gray-600 ml-1">{{ review.rating }}/5</span>
              </div>
              <div class="text-sm text-gray-500">
                {{ formatDate(review.created_at) }}
              </div>
            </div>

            <!-- Текст отзыва -->
            <p class="text-gray-700 leading-relaxed mb-3">
              {{ review.review_text }}
            </p>
          </div>
        </div>
      </div>

      <!-- Кнопка "Показать еще" -->
      <div v-if="hasMore" class="text-center pt-4">
        <button
          class="px-6 py-2 bg-gray-100 hover:bg-gray-200 text-gray-700 rounded-lg transition-colors duration-200"
          @click="$emit('loadMore')"
        >
          Показать еще отзывы
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { RatingResponse } from '~/types'

interface Props {
  hotelId: string
  reviews: RatingResponse[]
  loading?: boolean
  hasMore?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  loading: false,
  hasMore: false,
})

const _emit = defineEmits<{
  loadMore: []
}>()

const goToVK = (review: RatingResponse) => {
  if (review.user.is_friend) window.open(`https://vk.com/id${review.user.vk_id}`, '_blank')
}

const filter = ref<'all' | 'friends'>('all')

const filteredReviews = computed(() => {
  // Фильтруем забаненные отзывы
  const filtered = props.reviews.filter(review => !review.is_banned)

  if (filter.value === 'friends') {
    return filtered.filter(review => review.user.is_friend)
  }
  return filtered
})

const setFilter = (newFilter: 'all' | 'friends') => {
  filter.value = newFilter
}

const formatDate = (dateString: string): string => {
  const date = new Date(dateString)
  return date.toLocaleDateString('ru-RU', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  })
}
</script>
