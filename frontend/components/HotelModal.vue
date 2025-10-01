<template>
  <div class="fixed inset-0 bg-gray-600 bg-opacity-50 overflow-y-auto h-full w-full z-50">
    <div class="relative top-20 mx-auto p-5 border w-11/12 md:w-3/4 lg:w-1/2 shadow-lg rounded-md bg-white">
      <div class="mt-3">
        <!-- Заголовок модального окна -->
        <div class="flex justify-between items-center mb-4">
          <h3 class="text-lg font-medium text-gray-900">
            {{ hotel ? 'Редактировать отель' : 'Создать новый отель' }}
          </h3>
          <button class="text-gray-400 hover:text-gray-600" @click="$emit('close')">
            <svg
              class="w-6 h-6"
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

        <!-- Форма -->
        <form class="space-y-4" @submit.prevent="handleSubmit">
          <!-- Название отеля -->
          <div>
            <label for="name" class="block text-sm font-medium text-gray-700 mb-1">
              Название отеля *
            </label>
            <input
              id="name"
              v-model="formData.name"
              type="text"
              required
              maxlength="200"
              class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
              placeholder="Введите название отеля"
            />
            <div v-if="errors.name" class="text-red-500 text-xs mt-1">
              {{ errors.name }}
            </div>
          </div>

          <!-- Описание -->
          <div>
            <label for="description" class="block text-sm font-medium text-gray-700 mb-1">
              Описание *
            </label>
            <textarea
              id="description"
              v-model="formData.description"
              rows="3"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
              placeholder="Введите описание отеля"
            />
            <div v-if="errors.description" class="text-red-500 text-xs mt-1">
              {{ errors.description }}
            </div>
          </div>

          <!-- Локация -->
          <div>
            <label for="location" class="block text-sm font-medium text-gray-700 mb-1">
              Локация *
            </label>
            <input
              id="location"
              v-model="formData.location"
              type="text"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
              placeholder="Введите локацию отеля (например, Москва, Россия)"
            />
            <div v-if="errors.location" class="text-red-500 text-xs mt-1">
              {{ errors.location }}
            </div>
          </div>

          <!-- Цена за ночь -->
          <div>
            <label for="price_per_night" class="block text-sm font-medium text-gray-700 mb-1">
              Цена за ночь (₽) *
            </label>
            <input
              id="price_per_night"
              v-model.number="formData.price_per_night"
              type="number"
              min="0.01"
              step="0.01"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
              placeholder="Введите цену за ночь"
            />
            <div v-if="errors.price_per_night" class="text-red-500 text-xs mt-1">
              {{ errors.price_per_night }}
            </div>
          </div>

          <!-- Изображение отеля -->
          <div>
            <label for="image" class="block text-sm font-medium text-gray-700 mb-1">
              Изображение отеля
            </label>
            <div class="space-y-2">
              <input
                id="image"
                ref="fileInput"
                type="file"
                accept="image/*"
                class="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500"
                @change="handleFileChange"
              />
              <div v-if="selectedFile" class="text-sm text-gray-600">
                Выбран файл: {{ selectedFile.name }} ({{ formatFileSize(selectedFile.size) }})
              </div>
              <div v-if="imagePreview" class="mt-2">
                <img
                  :src="imagePreview"
                  alt="Предварительный просмотр"
                  class="w-32 h-24 object-cover rounded-md border border-gray-300"
                />
              </div>
              <div v-if="errors.image" class="text-red-500 text-xs">
                {{ errors.image }}
              </div>
            </div>
          </div>

          <!-- Кнопки действий -->
          <div class="flex justify-end space-x-3 pt-4">
            <button
              type="button"
              class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              @click="$emit('close')"
            >
              Отмена
            </button>
            <AppButton
              type="submit"
              :disabled="isSubmitting"
              class="bg-blue-600 hover:bg-blue-700"
            >
              {{ isSubmitting ? 'Сохранение...' : (hotel ? 'Обновить' : 'Создать') }}
            </AppButton>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Hotel, HotelCreateRequest } from '~/types'

interface Props {
  hotel?: Hotel | null
}

interface HotelFormData {
  name: string
  description: string
  location: string
  price_per_night: number
  image?: File
}

const props = defineProps<Props>()

const emit = defineEmits<{
  close: []
  save: [data: HotelFormData]
}>()

// Reactive state
const isSubmitting = ref(false)
const errors = ref<Record<string, string>>({})
const selectedFile = ref<File | null>(null)
const imagePreview = ref<string | null>(null)
const fileInput = ref<HTMLInputElement>()

// Инициализация данных формы
const formData = ref<HotelFormData>({
  name: props.hotel?.name || '',
  description: props.hotel?.description || '',
  location: props.hotel?.location || '',
  price_per_night: props.hotel?.price_per_night || 0,
})

// Валидация формы
const validateForm = (): boolean => {
  errors.value = {}

  if (!formData.value.name.trim()) {
    errors.value.name = 'Название отеля обязательно'
  }

  if (!formData.value.description.trim()) {
    errors.value.description = 'Описание обязательно'
  }

  if (!formData.value.location.trim()) {
    errors.value.location = 'Локация обязательна'
  }

  if (formData.value.price_per_night <= 0) {
    errors.value.price_per_night = 'Цена должна быть больше 0'
  }

  return Object.keys(errors.value).length === 0
}

// Обработка выбора файла
const handleFileChange = (event: Event) => {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]

  if (file) {
    // Валидация файла
    const maxSize = 5 * 1024 * 1024 // 5MB
    const allowedTypes = ['image/jpeg', 'image/png', 'image/webp']

    if (!allowedTypes.includes(file.type)) {
      errors.value.image = 'Разрешены только файлы JPEG, PNG и WebP'
      return
    }

    if (file.size > maxSize) {
      errors.value.image = 'Размер файла не должен превышать 5MB'
      return
    }

    selectedFile.value = file
    formData.value.image = file
    delete errors.value.image

    // Создание превью
    const reader = new FileReader()
    reader.onload = (e) => {
      imagePreview.value = e.target?.result as string
    }
    reader.readAsDataURL(file)
  }
  else {
    selectedFile.value = null
    formData.value.image = undefined
    imagePreview.value = null
  }
}

// Форматирование размера файла
const formatFileSize = (bytes: number): string => {
  if (bytes === 0) return '0 Bytes'
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// Обработчик отправки формы
const handleSubmit = async () => {
  if (!validateForm()) {
    return
  }

  try {
    isSubmitting.value = true

    // Подготавливаем данные для отправки (убираем пустые строки)
    const dataToSend: HotelCreateRequest = {
      name: formData.value.name.trim(),
      description: formData.value.description.trim(),
      location: formData.value.location.trim(),
      price_per_night: formData.value.price_per_night,
      image: formData.value.image,
    }

    emit('save', dataToSend)
  }
  catch (error) {
    console.error('Error submitting form:', error)
  }
  finally {
    isSubmitting.value = false
  }
}

// Закрытие модального окна при клике на Escape
onMounted(() => {
  const handleEscape = (event: KeyboardEvent) => {
    if (event.key === 'Escape') {
      emit('close')
    }
  }

  document.addEventListener('keydown', handleEscape)

  onUnmounted(() => {
    document.removeEventListener('keydown', handleEscape)
  })
})
</script>
