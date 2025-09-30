<template>
  <div class="bg-white rounded-lg shadow-lg overflow-hidden hover:shadow-xl transition-shadow duration-300">
    <div class="relative">
      <img
        :src="apiBase + hotel.image_url"
        :alt="hotel.name"
        class="w-full h-48 object-cover"
      />
    </div>

    <div class="p-4">
      <div class="flex justify-between items-start mb-2">
        <h3 class="text-lg font-semibold text-gray-900 line-clamp-2">
          {{ hotel.name }}
        </h3>
        <div class="flex flex-col items-end ml-2">
          <div class="flex items-center">
            <span class="text-yellow-400 mr-1">★</span>
            <span class="text-sm font-medium text-gray-700">{{ hotel.overall_rating.toFixed(1) }}</span>
          </div>
          <div v-if="hotel.friends_rating" class="flex items-center mt-1">
            <span class="text-blue-500 mr-1">👥</span>
            <span class="text-xs font-medium text-blue-600">{{ hotel.friends_rating.toFixed(1) }}</span>
          </div>
        </div>
      </div>

      <p class="text-sm text-gray-600 mb-2">
        {{ hotel.location }}
      </p>

      <p class="text-sm text-gray-600 mb-3 line-clamp-2">
        {{ hotel.description }}
      </p>

      <div
        v-if="hotel.friends_rating && hotel.friends_rating > 4.0"
        class="mb-3 p-2 bg-blue-50 rounded-lg border border-blue-200"
      >
        <div class="flex items-start gap-2">
          <div class="text-blue-500 mt-0.5">
            👥
          </div>
          <div class="flex-1">
            <p class="text-xs font-medium text-blue-700 mb-1">
              Рекомендации друзей
            </p>
            <p class="text-xs text-blue-600">
              Рейтинг от друзей: {{ hotel.friends_rating.toFixed(1) }}/5
            </p>
          </div>
        </div>
      </div>

      <div class="flex justify-between items-center">
        <div>
          <span class="text-lg font-bold text-gray-900">
            ${{ formatPrice(hotel.price_per_night) }}
          </span>
          <span class="text-sm text-gray-500">/ ночь</span>
        </div>
      </div>
      <div>
        <div class="flex gap-2">
          <button
            class="bg-green-600 hover:bg-green-700 text-white px-3 py-2 rounded-lg text-xs font-medium transition-colors duration-200"
            @click="$emit('review', hotel)"
          >
            Я тут был
          </button>
          <NuxtLink
            :to="`/hotels/${hotel.id}`"
            class="inline-block bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-lg text-sm font-medium transition-colors duration-200 text-center"
          >
            Подробнее
          </NuxtLink>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Hotel } from '~/types'

const apiBase = useRuntimeConfig().public.apiBase

interface Props {
  hotel: Hotel
}

defineProps<Props>()

defineEmits<{
  review: [hotel: Hotel]
}>()

const formatPrice = (price: number): string => {
  return new Intl.NumberFormat('ru-RU').format(price)
}
</script>

<style scoped>
.line-clamp-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
