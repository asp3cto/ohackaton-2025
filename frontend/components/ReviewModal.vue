<template>
  <Teleport to="body">
    <div
      v-if="isOpen"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black bg-opacity-50"
      @click="closeModal"
    >
      <div
        class="bg-white rounded-xl shadow-2xl max-w-md w-full max-h-[90vh] overflow-y-auto"
        @click.stop
      >
        <div class="p-6">
          <div class="flex justify-between items-center mb-6">
            <h2 class="text-xl font-bold text-gray-900">
              Оставить отзыв
            </h2>
            <button
              class="text-gray-400 hover:text-gray-600 transition-colors"
              @click="closeModal"
            >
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

          <form @submit.prevent="submitReview">
            <div class="mb-6">
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Как вы оцениваете этот отель?
              </label>
              <div class="flex gap-1">
                <button
                  v-for="star in 5"
                  :key="star"
                  type="button"
                  class="text-2xl transition-colors focus:outline-none"
                  :class="star <= rating ? 'text-yellow-400' : 'text-gray-300'"
                  @click="setRating(star)"
                >
                  ★
                </button>
              </div>
              <p class="text-sm text-gray-500 mt-1">
                {{ ratingText }}
              </p>
            </div>

            <div class="mb-6">
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Расскажите о вашем опыте
              </label>
              <textarea
                v-model="comment"
                rows="4"
                class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 resize-none"
                placeholder="Поделитесь впечатлениями, что понравилось, что можно улучшить..."
                required
              />
            </div>

<!--            <div class="mb-6">-->
<!--              <label class="block text-sm font-medium text-gray-700 mb-2">-->
<!--                Что понравилось? (необязательно)-->
<!--              </label>-->
<!--              <div class="flex flex-wrap gap-2 mb-2">-->
<!--                <span-->
<!--                  v-for="pro in pros"-->
<!--                  :key="pro"-->
<!--                  class="inline-flex items-center px-2 py-1 bg-green-100 text-green-800 text-xs rounded-full"-->
<!--                >-->
<!--                  {{ pro }}-->
<!--                  <button-->
<!--                    type="button"-->
<!--                    class="ml-1 text-green-600 hover:text-green-800"-->
<!--                    @click="removePro(pro)"-->
<!--                  >-->
<!--                    ×-->
<!--                  </button>-->
<!--                </span>-->
<!--              </div>-->
<!--              <input-->
<!--                v-model="newPro"-->
<!--                type="text"-->
<!--                class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"-->
<!--                placeholder="Например: чистота, персонал, завтрак..."-->
<!--                @keyup.enter="addPro"-->
<!--              />-->
<!--            </div>-->

<!--            <div class="mb-6">-->
<!--              <label class="block text-sm font-medium text-gray-700 mb-2">-->
<!--                Что не понравилось? (необязательно)-->
<!--              </label>-->
<!--              <div class="flex flex-wrap gap-2 mb-2">-->
<!--                <span-->
<!--                  v-for="con in cons"-->
<!--                  :key="con"-->
<!--                  class="inline-flex items-center px-2 py-1 bg-red-100 text-red-800 text-xs rounded-full"-->
<!--                >-->
<!--                  {{ con }}-->
<!--                  <button-->
<!--                    type="button"-->
<!--                    class="ml-1 text-red-600 hover:text-red-800"-->
<!--                    @click="removeCon(con)"-->
<!--                  >-->
<!--                    ×-->
<!--                  </button>-->
<!--                </span>-->
<!--              </div>-->
<!--              <input-->
<!--                v-model="newCon"-->
<!--                type="text"-->
<!--                class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"-->
<!--                placeholder="Например: шум, Wi-Fi, парковка..."-->
<!--                @keyup.enter="addCon"-->
<!--              />-->
<!--            </div>-->

            <div class="flex justify-end gap-3">
              <button
                type="button"
                class="px-4 py-2 text-gray-700 bg-gray-200 hover:bg-gray-300 rounded-lg transition-colors"
                @click="closeModal"
              >
                Отмена
              </button>
              <button
                type="submit"
                :class="[
                  'px-4 py-2 text-white rounded-lg transition-colors',
                  !rating || !comment.trim() || isSubmitting
                    ? 'bg-gray-400 cursor-not-allowed'
                    : 'bg-blue-600 hover:bg-blue-700'
                ]"
                :disabled="!rating || !comment.trim() || isSubmitting"
              >
                {{ isSubmitting ? 'Отправка...' : 'Опубликовать отзыв' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import type { NewReviewData } from '~/types'

interface Props {
  isOpen: boolean
  hotelId: string
  hotelName: string
}

const props = defineProps<Props>()

const emit = defineEmits<{
  close: []
  submit: [reviewData: NewReviewData]
}>()

const rating = ref(0)
const comment = ref('')
const pros = ref<string[]>([])
const cons = ref<string[]>([])
const newPro = ref('')
const newCon = ref('')
const isSubmitting = ref(false)

const ratingText = computed(() => {
  const texts = ['', 'Ужасно', 'Плохо', 'Нормально', 'Хорошо', 'Отлично']
  return texts[rating.value] || ''
})

const setRating = (star: number) => {
  rating.value = star
}

const addPro = () => {
  if (newPro.value.trim() && !pros.value.includes(newPro.value.trim())) {
    pros.value.push(newPro.value.trim())
    newPro.value = ''
  }
}

const removePro = (pro: string) => {
  pros.value = pros.value.filter(p => p !== pro)
}

const addCon = () => {
  if (newCon.value.trim() && !cons.value.includes(newCon.value.trim())) {
    cons.value.push(newCon.value.trim())
    newCon.value = ''
  }
}

const removeCon = (con: string) => {
  cons.value = cons.value.filter(c => c !== con)
}

const closeModal = () => {
  emit('close')
  resetForm()
}

const resetForm = () => {
  rating.value = 0
  comment.value = ''
  pros.value = []
  cons.value = []
  newPro.value = ''
  newCon.value = ''
  isSubmitting.value = false
}

const submitReview = async () => {
  if (!rating.value || !comment.value.trim()) return

  isSubmitting.value = true

  try {
    const reviewData: NewReviewData = {
      hotel_id: Number(props.hotelId),
      rating: rating.value,
      review_text: comment.value.trim(),
    }

    emit('submit', reviewData)
    closeModal()
  }
  catch (error) {
    console.error('Error submitting review:', error)
  }
  finally {
    isSubmitting.value = false
  }
}

watch(() => props.isOpen, (isOpen) => {
  if (!isOpen) {
    resetForm()
  }
})
</script>
