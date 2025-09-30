<template>
  <div class="min-h-screen bg-gray-50">
    <div class="max-w-7xl mx-auto py-6 px-4 sm:px-6 lg:px-8">
      <div class="bg-white shadow rounded-lg">
        <div class="px-4 py-5 sm:p-6">
          <div class="flex justify-between items-center mb-6">
            <h1 class="text-2xl font-bold text-gray-900">
              Управление отелями
            </h1>
            <AppButton class="bg-blue-600 hover:bg-blue-700" @click="openCreateModal">
              Добавить отель
            </AppButton>
          </div>

          <!-- Список отелей -->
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
                      Название
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Описание
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Локация
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Цена за ночь
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Рейтинги
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Действия
                    </th>
                  </tr>
                </thead>
                <tbody class="bg-white divide-y divide-gray-200">
                  <tr v-for="hotel in hotels" :key="hotel.id">
                    <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                      {{ hotel.name }}
                    </td>
                    <td class="px-6 py-4 text-sm text-gray-500 max-w-xs truncate">
                      {{ hotel.description }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      {{ hotel.location }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      ${{ hotel.price_per_night }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      <div class="space-y-1">
                        <div>Общий: {{ hotel.overall_rating }}/5</div>
                        <div>Друзья: {{ hotel.friends_rating }}/5</div>
                      </div>
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm font-medium space-x-2">
                      <button
                        class="text-blue-600 hover:text-blue-900"
                        @click="openReviewsModal(hotel)"
                      >
                        Просмотреть отзывы
                      </button>
                      <button
                        class="text-red-600 hover:text-red-900"
                        @click="handleDeleteHotel(hotel.id)"
                      >
                        Удалить
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div v-if="hotels.length === 0" class="text-center py-8">
              <div class="text-gray-500">
                Отели не найдены
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Модальное окно создания/редактирования отеля -->
    <HotelModal
      v-if="isModalOpen"
      :hotel="selectedHotel"
      @close="closeModal"
      @save="handleSaveHotel"
    />

    <!-- Модальное окно просмотра отзывов -->
    <HotelReviewsModal
      v-if="isReviewsModalOpen"
      :hotel="selectedHotelForReviews"
      @close="closeReviewsModal"
    />
  </div>
</template>

<script setup lang="ts">
import type { Hotel, HotelCreateRequest } from '~/types'

interface HotelFormData {
  name: string
  description: string
  location: string
  price_per_night: number
  image?: File
}

// Composables
const { getHotels, createHotel, deleteHotel, uploadHotelImage, handleApiError } = useHotelsApi()

// Reactive state
const hotels = ref<Hotel[]>([])
const loading = ref(true)
const error = ref<string | null>(null)
const isModalOpen = ref(false)
const selectedHotel = ref<Hotel | null>(null)
const isReviewsModalOpen = ref(false)
const selectedHotelForReviews = ref<Hotel | null>(null)

// Lifecycle
onMounted(() => {
  loadHotels()
})

// Methods
const loadHotels = async () => {
  try {
    loading.value = true
    error.value = null

    hotels.value = await getHotels()
  }
  catch (err) {
    error.value = handleApiError(err)
    console.error('Error loading hotels:', err)
  }
  finally {
    loading.value = false
  }
}

const openCreateModal = () => {
  selectedHotel.value = null
  isModalOpen.value = true
}

const closeModal = () => {
  isModalOpen.value = false
  selectedHotel.value = null
}

const handleSaveHotel = async (hotelData: HotelFormData) => {
  try {
    if (selectedHotel.value) {
      // Редактирование пока не поддерживается в API
      error.value = 'Редактирование отелей пока не поддерживается'
      return
    }
    else {
      // Создание нового отеля
      const hotelCreateRequest: HotelCreateRequest = {
        name: hotelData.name,
        description: hotelData.description,
        location: hotelData.location,
        price_per_night: hotelData.price_per_night,
      }

      const createResponse = await createHotel(hotelCreateRequest)

      // Если есть изображение, загружаем его
      console.log('UPLOADING IMAGE', hotelData.image, createResponse.id)
      if (hotelData.image && createResponse.id) {
        try {
          await uploadHotelImage(createResponse.id, hotelData.image)
        }
        catch (imageError) {
          console.error('Error uploading image:', imageError)
          // Не прерываем процесс, если загрузка изображения не удалась
          error.value = 'Отель создан, но изображение не удалось загрузить'
        }
      }

      // Перезагружаем список отелей чтобы получить полную информацию о новом отеле
      await loadHotels()
    }

    closeModal()
  }
  catch (err) {
    error.value = handleApiError(err)
    console.error('Error saving hotel:', err)
  }
}

const handleDeleteHotel = async (hotelId: number) => {
  if (!confirm('Вы уверены, что хотите удалить этот отель?')) {
    return
  }

  try {
    await deleteHotel(hotelId)

    // Удаляем отель из локального списка
    hotels.value = hotels.value.filter(h => h.id !== hotelId)
  }
  catch (err) {
    error.value = handleApiError(err)
    console.error('Error deleting hotel:', err)
  }
}

const openReviewsModal = (hotel: Hotel) => {
  selectedHotelForReviews.value = hotel
  isReviewsModalOpen.value = true
}

const closeReviewsModal = () => {
  isReviewsModalOpen.value = false
  selectedHotelForReviews.value = null
}

// SEO
definePageMeta({
  title: 'Управление отелями',
})
</script>
