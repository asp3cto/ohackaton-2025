<template>
  <div class="min-h-screen bg-gray-50">
    <div v-if="loading" class="container mx-auto px-4 py-8">
      <div class="animate-pulse">
        <div class="h-96 bg-gray-300 rounded-lg mb-6" />
        <div class="h-8 bg-gray-300 rounded w-1/3 mb-4" />
        <div class="h-4 bg-gray-300 rounded w-2/3 mb-8" />
      </div>
    </div>

    <div v-else-if="hotel" class="container mx-auto px-4 py-8">
      <!-- Главное изображение с саммари отзывов друзей -->
      <div class="relative mb-8">
        <img
          :src="apiBase + hotel.image_url"
          :alt="hotel.name"
          class="w-full h-96 object-cover rounded-xl shadow-lg"
        />

        <!-- Облако с саммари отзывов друзей -->
        <div
          v-if="hotel.friends_rating && hotel.friends_rating > 0"
          class="absolute top-4 right-4 max-w-xs"
        >
          <div class="bg-white rounded-2xl shadow-lg p-4 border-2 border-blue-200 relative">
            <div class="flex items-start gap-2 mb-2">
              <span class="text-blue-500 text-lg">👥</span>
              <span class="text-sm font-semibold text-blue-700">
                Рейтинг друзей
              </span>
            </div>
            <div
              class="flex items-center gap-1 mt-2"
            >
              <span class="text-yellow-400">★</span>
              <span class="text-sm font-bold text-gray-900">{{ hotel.friends_rating.toFixed(1) }}</span>
            </div>
            <div v-if="summarization" class="text-sm text-gray-700 leading-relaxed mt-3 italic">
              "{{ summarization }}"
            </div>
            <div v-else-if="summaryLoading" class="text-sm text-gray-700 leading-relaxed mt-3 italic">
              Анализируем отзывы друзей...
            </div>
            <div v-else class="text-sm text-gray-700 leading-relaxed mt-3 italic">
              Что-то пошло не так :(
            </div>
            <!-- Хвостик облака -->
            <div
              class="absolute -bottom-2 left-6 w-4 h-4 bg-white border-r-2 border-b-2 border-blue-200 transform rotate-45"
            />
          </div>
        </div>

        <!-- Кнопка "Я тут был" -->
        <button
          class="absolute bottom-4 right-4 bg-green-600 hover:bg-green-700 text-white px-6 py-3 rounded-lg font-medium shadow-lg transition-colors duration-200"
          @click="openReviewModal"
        >
          ✋ Я тут был
        </button>
      </div>

      <!-- Основная информация об отеле -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div class="lg:col-span-2">
          <!-- Заголовок и рейтинги -->
          <div class="bg-white rounded-xl shadow-lg p-6 mb-6">
            <div class="flex justify-between items-start mb-4">
              <div>
                <h1 class="text-3xl font-bold text-gray-900 mb-2">
                  {{ hotel.name }}
                </h1>
                <p class="text-gray-600">
                  {{ hotel.location }}
                </p>
              </div>
              <div class="text-right">
                <div class="flex items-center gap-1 mb-1">
                  <span class="text-yellow-400 text-lg">★</span>
                  <span class="text-lg font-bold text-gray-900">{{ hotel.overall_rating.toFixed(1) }}</span>
                </div>
                <div v-if="hotel.friends_rating" class="flex items-center gap-1">
                  <span class="text-blue-500">👥</span>
                  <span class="text-sm font-semibold text-blue-600">{{ hotel.friends_rating.toFixed(1) }}</span>
                  <span class="text-xs text-gray-500">(друзья)</span>
                </div>
              </div>
            </div>

            <p class="text-gray-700 leading-relaxed mb-4">
              {{ hotel.description }}
            </p>
          </div>

          <!-- Блок отзывов -->
          <ReviewsSection
            :hotel-id="hotel.id.toString()"
            :reviews="reviews"
            :loading="reviewsLoading"
            @load-more="loadMoreReviews"
          />
        </div>

        <!-- Боковая панель с ценой и бронированием -->
        <div class="lg:col-span-1">
          <div class="bg-white rounded-xl shadow-lg p-6 sticky top-4">
            <div class="text-center mb-6">
              <div class="text-3xl font-bold text-gray-900 mb-1">
                {{ formatPrice(hotel.price_per_night) }}₽
              </div>
              <div class="text-gray-500">
                за ночь
              </div>
            </div>

            <button
              class="w-full bg-green-600 hover:bg-green-700 text-white py-2 px-4 rounded-lg font-medium transition-colors duration-200"
              @click="openReviewModal"
            >
              ✋ Оставить отзыв
            </button>

            <!-- Дополнительная информация -->
            <div class="mt-6 pt-6 border-t border-gray-200">
              <div class="space-y-3">
                <div class="flex justify-between text-sm">
                  <span class="text-gray-600">Общий рейтинг:</span>
                  <span class="font-medium">{{ hotel.overall_rating.toFixed(1) }}</span>
                </div>
                <div v-if="hotel.friends_rating > 0" class="flex justify-between text-sm">
                  <span class="text-gray-600">Рейтинг друзей:</span>
                  <span class="font-medium text-blue-600">{{ hotel.friends_rating.toFixed(1) }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-else class="container mx-auto px-4 py-16 text-center">
      <div class="text-gray-400 text-6xl mb-4">
        🏨
      </div>
      <h1 class="text-2xl font-bold text-gray-900 mb-2">
        Отель не найден
      </h1>
      <p class="text-gray-600 mb-6">
        К сожалению, отель с таким ID не существует
      </p>
      <NuxtLink
        to="/hotels"
        class="inline-block bg-blue-600 hover:bg-blue-700 text-white px-6 py-3 rounded-lg font-medium transition-colors duration-200"
      >
        ← К списку отелей
      </NuxtLink>
    </div>

    <!-- Модальное окно отзыва -->
    <ReviewModal
      :is-open="isReviewModalOpen"
      :hotel-id="hotel?.id.toString() || ''"
      :hotel-name="hotel?.name || ''"
      @close="closeReviewModal"
      @submit="handleReviewSubmit"
    />
  </div>
</template>

<script setup lang="ts">
import type { Hotel, NewReviewData, RatingResponse } from '~/types'
import { useHotelsApi } from '~/composables/useHotelsApi'

const route = useRoute()
const hotelId = computed(() => Number(route.params.id))

const apiBase = useRuntimeConfig().public.apiBase

const hotel = ref<Hotel | null>(null)
const reviews = ref<RatingResponse[]>([])
const summarization = ref<string | undefined>(undefined)
const loading = ref(true)
const summaryLoading = ref(true)
const reviewsLoading = ref(false)
const isReviewModalOpen = ref(false)
const hotelsApi = useHotelsApi()

// SEO
useSeoMeta({
  title: () => hotel.value ? `${hotel.value.name} - Бронирование отеля` : 'Отель - Островок',
  description: () => hotel.value ? hotel.value.description : 'Подробная информация об отеле',
})

const loadHotel = async () => {
  if (!hotelId.value) return

  try {
    loading.value = true

    // Загружаем отель, отзывы и саммаризацию параллельно
    hotel.value = await hotelsApi.getHotel(hotelId.value)
  }
  catch (error) {
    console.error('Error loading hotel:', error)
  }
  finally {
    loading.value = false
  }
}

const loadReviews = async () => {
  if (!hotelId.value) return

  try {
    reviewsLoading.value = true

    // Загружаем отзывы и саммаризацию параллельно
    reviews.value = await hotelsApi.getHotelRatings(hotelId.value)
  }
  catch (error) {
    console.error('Error loading reviews:', error)
  }
  finally {
    reviewsLoading.value = false
  }

  try {
    const summaryResponse = await hotelsApi.getHotelRatingsSummary(hotelId.value)
    if (summaryResponse != null) {
      summarization.value = summaryResponse.summary
    }
  }
  catch (error) {
    console.error('Error loading reviews:', error)
  }
  finally {
    summaryLoading.value = false
  }
}

const loadMoreReviews = async () => {
  // Функция для подгрузки дополнительных отзывов
  console.log('Loading more reviews...')
}

const openReviewModal = () => {
  isReviewModalOpen.value = true
}

const closeReviewModal = () => {
  isReviewModalOpen.value = false
}

const handleReviewSubmit = async (reviewData: NewReviewData) => {
  try {
    await hotelsApi.createRating(reviewData)
    // После успешной отправки обновляем список отзывов
    await loadReviews()
  }
  catch (error) {
    console.error('Error submitting review:', error)
  }
}

const formatPrice = (price: number): string => {
  return new Intl.NumberFormat('ru-RU').format(price)
}

// Следим за изменением ID отеля в маршруте
watch(hotelId, (newId) => {
  if (newId) {
    loadHotel()
    loadReviews()
  }
}, { immediate: true })
</script>
