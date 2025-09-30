<template>
  <div class="min-h-screen bg-gray-50">
    <div class="container mx-auto px-4 py-8">
      <div class="mb-8">
        <h1 class="text-3xl font-bold text-gray-900 mb-4">
          Отели
        </h1>
        <p class="text-gray-600">
          Найдите идеальный отель для вашего путешествия.
        </p>
      </div>

      <div class="flex flex-col lg:flex-row gap-8">
        <div class="lg:w-1/4">
          <div class="bg-white rounded-lg shadow-lg p-6 sticky top-4">
            <h2 class="text-lg font-semibold text-gray-900 mb-4">
              Фильтры
            </h2>

            <div class="space-y-4">
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">
                  Локация
                </label>
                <input
                  v-model="filters.location"
                  type="text"
                  placeholder="Введите локацию"
                  class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                  @input="applyFilters"
                />
              </div>

              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">
                  Цена за ночь ($)
                </label>
                <div class="flex gap-2">
                  <input
                    v-model.number="filters.minPrice"
                    type="number"
                    placeholder="От"
                    class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                    @input="applyFilters"
                  />
                  <input
                    v-model.number="filters.maxPrice"
                    type="number"
                    placeholder="До"
                    class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                    @input="applyFilters"
                  />
                </div>
              </div>

              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">
                  Минимальный рейтинг
                </label>
                <select
                  v-model="filters.minRating"
                  class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                  @change="applyFilters"
                >
                  <option value="">
                    Любой
                  </option>
                  <option value="3">
                    3+ звезды
                  </option>
                  <option value="4">
                    4+ звезды
                  </option>
                  <option value="4.5">
                    4.5+ звезды
                  </option>
                </select>
              </div>

              <button
                class="w-full bg-gray-200 hover:bg-gray-300 text-gray-700 py-2 px-4 rounded-md transition-colors duration-200"
                @click="clearFilters"
              >
                Очистить фильтры
              </button>
            </div>
          </div>
        </div>

        <div class="lg:w-3/4">
          <!-- Рекомендации друзей -->
          <div v-if="friendsRecommendedHotels.length > 0" class="mb-8">
            <div class="flex items-center gap-3 mb-4">
              <div class="flex items-center gap-2">
                <span class="text-2xl">👥</span>
                <h2 class="text-xl font-bold text-gray-900">
                  Рекомендации друзей
                </h2>
              </div>
              <div class="h-px bg-gradient-to-r from-blue-200 to-transparent flex-1" />
            </div>
            <p class="text-gray-600 mb-4 text-sm">
              Отели с наивысшими оценками от ваших друзей и знакомых
            </p>
            <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4 mb-6">
              <HotelCard
                v-for="hotel in friendsRecommendedHotels"
                :key="hotel.id"
                :hotel="hotel"
                @review="openReviewModal"
              />
            </div>
          </div>

          <!-- Основной список отелей -->
          <div v-if="friendsRecommendedHotels.length > 0" class="mb-6">
            <div class="flex items-center gap-3 mb-4">
              <h2 class="text-xl font-bold text-gray-900">
                Все отели
              </h2>
              <div class="h-px bg-gradient-to-r from-gray-200 to-transparent flex-1" />
            </div>
          </div>

          <div v-if="loading" class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-6">
            <div
              v-for="i in 6"
              :key="i"
              class="bg-white rounded-lg shadow-lg overflow-hidden animate-pulse"
            >
              <div class="h-48 bg-gray-300" />
              <div class="p-4 space-y-3">
                <div class="h-4 bg-gray-300 rounded w-3/4" />
                <div class="h-3 bg-gray-300 rounded w-1/2" />
                <div class="h-3 bg-gray-300 rounded w-full" />
                <div class="h-8 bg-gray-300 rounded w-1/3" />
              </div>
            </div>
          </div>

          <div v-else-if="hotels.length === 0" class="text-center py-12">
            <div class="text-gray-400 text-lg mb-2">
              🏨
            </div>
            <h3 class="text-lg font-medium text-gray-900 mb-2">
              Отели не найдены
            </h3>
            <p class="text-gray-600">
              Попробуйте изменить параметры поиска
            </p>
          </div>

          <div v-else>
            <div class="flex justify-between items-center mb-6">
              <p class="text-gray-600">
                Найдено {{ hotels.length }} отелей
              </p>
              <div class="flex items-center gap-2">
                <label class="text-sm text-gray-700">Сортировка:</label>
                <select
                  v-model="sortBy"
                  class="px-3 py-1 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                  @change="applySorting"
                >
                  <option value="name">
                    По названию
                  </option>
                  <option value="rating">
                    По рейтингу
                  </option>
                  <option value="price_asc">
                    По цене (возрастание)
                  </option>
                  <option value="price_desc">
                    По цене (убывание)
                  </option>
                </select>
              </div>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-6 mb-8">
              <HotelCard
                v-for="hotel in otherHotels"
                :key="hotel.id"
                :hotel="hotel"
                @review="openReviewModal"
              />
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Модальное окно отзыва -->
    <ReviewModal
      :is-open="isReviewModalOpen"
      :hotel-id="selectedHotelForReview?.id.toString() || ''"
      :hotel-name="selectedHotelForReview?.name || ''"
      @close="closeReviewModal"
      @submit="handleReviewSubmit"
    />
  </div>
</template>

<script setup lang="ts">
import type { Hotel, NewReviewData } from '~/types'
import { useHotelsApi } from '~/composables/useHotelsApi'
import { useAuthStore } from '~/stores/auth'

useSeoMeta({
  title: 'Отели - Поиск и бронирование',
  description: 'Найдите и забронируйте лучшие отели.',
})

const { getHotels, handleApiError } = useHotelsApi()

const hotels = ref<Hotel[]>([])
const loading = ref(true)
const error = ref<string | null>(null)
const authStore = useAuthStore()

const filters = ref({
  location: '',
  minPrice: undefined as number | undefined,
  maxPrice: undefined as number | undefined,
  minRating: undefined as number | undefined,
})

const sortBy = ref('name')
const isReviewModalOpen = ref(false)
const selectedHotelForReview = ref<Hotel | null>(null)

const loadHotels = async () => {
  loading.value = true
  error.value = null

  try {
    authStore.initAuth()
    const hotelsData = await getHotels()
    hotels.value = sortHotels(hotelsData)
  }
  catch (err) {
    error.value = handleApiError(err)
    console.error('Error loading hotels:', err)
  }
  finally {
    loading.value = false
  }
}

const sortHotels = (hotelsToSort: Hotel[]): Hotel[] => {
  if (!hotelsToSort) {
    return hotelsToSort
  }
  const sorted = [...hotelsToSort]

  switch (sortBy.value) {
    case 'rating':
      return sorted.sort((a, b) => b.overall_rating - a.overall_rating)
    case 'price_asc':
      return sorted.sort((a, b) => a.price_per_night - b.price_per_night)
    case 'price_desc':
      return sorted.sort((a, b) => b.price_per_night - a.price_per_night)
    case 'name':
    default:
      return sorted.sort((a, b) => a.name.localeCompare(b.name, 'ru'))
  }
}

const applyFilters = useDebounceFn(() => {
  loadHotels()
}, 500)

const applySorting = () => {
  hotels.value = sortHotels(hotels.value)
}

const clearFilters = () => {
  filters.value = {
    location: '',
    minPrice: undefined,
    maxPrice: undefined,
    minRating: undefined,
  }
  loadHotels()
}

const openReviewModal = (hotel: Hotel) => {
  selectedHotelForReview.value = hotel
  isReviewModalOpen.value = true
}

const closeReviewModal = () => {
  isReviewModalOpen.value = false
  selectedHotelForReview.value = null
}

const handleReviewSubmit = async (reviewData: NewReviewData) => {
  try {
    // Здесь будет отправка отзыва на сервер
    console.log('Submitting review:', reviewData)
    // Можно добавить уведомление об успешной отправке
    // В реальном приложении здесь будет API-вызов
  }
  catch (error) {
    console.error('Error submitting review:', error)
  }
}

// Вычисляемые свойства для разделения отелей
const friendsRecommendedHotels = computed(() => {
  return hotels.value
    .filter(hotel => hotel.friends_rating && hotel.friends_rating >= 4.5)
    .sort((a, b) => b.friends_rating - a.friends_rating)
    .slice(0, 5)
})

const otherHotels = computed(() => {
  const recommendedIds = friendsRecommendedHotels.value.map(h => h.id)
  return hotels.value.filter(hotel => !recommendedIds.includes(hotel.id))
})

onMounted(() => {
  loadHotels()
})
</script>
