<template>
  <div class="fixed inset-0 bg-gray-600 bg-opacity-50 overflow-y-auto h-full w-full z-50" @click.self="$emit('close')">
    <div class="relative top-20 mx-auto p-5 border w-full max-w-4xl shadow-lg rounded-md bg-white">
      <div class="flex justify-between items-center mb-4">
        <h3 class="text-xl font-bold text-gray-900">
          Отзывы для "{{ hotel?.name }}"
        </h3>
        <button
          class="text-gray-400 hover:text-gray-600"
          @click="$emit('close')"
        >
          <svg
            class="h-6 w-6"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M6 18L18 6M6 6l12 12"
            />
          </svg>
        </button>
      </div>

      <div v-if="loading" class="text-center py-8">
        <div class="text-gray-500">
          Загрузка отзывов...
        </div>
      </div>

      <div v-else-if="error" class="text-center py-8">
        <div class="text-red-500">
          {{ error }}
        </div>
      </div>

      <div v-else>
        <div v-if="reviews.length === 0" class="text-center py-8">
          <div class="text-gray-500">
            Отзывов для этого отеля пока нет
          </div>
        </div>

        <div v-else class="space-y-4 max-h-96 overflow-y-auto">
          <div
            v-for="review in reviews"
            :key="review.id"
            class="border rounded-lg p-4"
            :class="{ 'bg-red-50 border-red-200': review.is_banned, 'bg-white': !review.is_banned }"
          >
            <div class="flex justify-between items-start mb-2">
              <div class="flex items-center gap-2">
                <img
                  v-if="review.user.avatar_url && review.user.avatar_url !== 'coming soon'"
                  :src="review.user.avatar_url"
                  :alt="`${review.user.first_name} ${review.user.last_name}`"
                  class="w-10 h-10 rounded-full object-cover"
                />
                <div
                  v-else
                  class="w-10 h-10 rounded-full bg-gray-300 flex items-center justify-center text-gray-600 font-medium"
                >
                  {{ review.user.first_name.charAt(0).toUpperCase() }}
                </div>
                <div>
                  <div class="font-semibold text-gray-900">
                    {{ review.user.first_name }} {{ review.user.last_name }}
                  </div>
                  <div class="text-xs text-gray-500">
                    {{ formatDate(review.created_at) }}
                  </div>
                </div>
              </div>

              <div class="flex items-center gap-2">
                <span
                  class="px-2 py-1 rounded-full text-xs font-medium"
                  :class="review.is_banned
                    ? 'bg-red-100 text-red-800'
                    : 'bg-green-100 text-green-800'"
                >
                  {{ review.is_banned ? 'Забанен' : 'Активен' }}
                </span>
              </div>
            </div>

            <div class="flex items-center gap-1 mb-2">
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

            <p class="text-gray-700 mb-3">
              {{ review.review_text }}
            </p>

            <div class="flex gap-2">
              <button
                v-if="!review.is_banned"
                class="px-3 py-1 text-sm bg-red-600 hover:bg-red-700 text-white rounded"
                @click="handleBanReview(review.id)"
              >
                Забанить
              </button>
              <button
                v-else
                class="px-3 py-1 text-sm bg-green-600 hover:bg-green-700 text-white rounded"
                @click="handleUnbanReview(review.id)"
              >
                Разбанить
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Hotel, RatingResponse } from '~/types'

interface Props {
  hotel: Hotel | null
}

const props = defineProps<Props>()

defineEmits<{
  close: []
}>()

// Composables
const { getAllHotelRatings } = useHotelsApi()
const { banRating, unbanRating, handleApiError } = useReviewsApi()

// Reactive state
const reviews = ref<RatingResponse[]>([])
const loading = ref(true)
const error = ref<string | null>(null)

// Lifecycle
onMounted(() => {
  if (props.hotel) {
    loadReviews()
  }
})

// Methods
const loadReviews = async () => {
  if (!props.hotel) return

  try {
    loading.value = true
    error.value = null

    reviews.value = await getAllHotelRatings(props.hotel.id)
    console.log(reviews.value)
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
</script>
