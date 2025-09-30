<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black bg-opacity-50"
    @click.self="close"
  >
    <div class="bg-white rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
      <div class="flex items-start gap-4 mb-4">
        <div class="flex-shrink-0">
          <svg
            class="w-12 h-12 text-blue-500"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
            />
          </svg>
        </div>
        <div class="flex-1">
          <h3 class="text-xl font-semibold text-gray-900 mb-2">
            Доступ к списку друзей
          </h3>
          <p class="text-gray-600 mb-4">
            Для работы приложения необходим доступ к вашему списку друзей ВКонтакте.
            Это позволит показывать вам отзывы от друзей и рекомендации отелей на их основе.
          </p>
          <div class="bg-blue-50 border border-blue-200 rounded-lg p-3 mb-4">
            <p class="text-sm text-blue-800">
              <strong>Что будет использоваться:</strong>
            </p>
            <ul class="text-sm text-blue-700 mt-2 space-y-1 list-disc list-inside">
              <li>Список ваших друзей</li>
              <li>Ваше имя и фотография</li>
            </ul>
          </div>
          <p class="text-xs text-gray-500">
            Мы не будем публиковать что-либо от вашего имени без вашего разрешения.
          </p>
        </div>
      </div>

      <div class="flex gap-3 justify-end">
        <button
          class="px-4 py-2 text-gray-700 bg-gray-100 hover:bg-gray-200 rounded-lg transition-colors"
          @click="close"
        >
          Отмена
        </button>
        <button
          class="px-4 py-2 bg-blue-600 text-white hover:bg-blue-700 rounded-lg transition-colors flex items-center gap-2"
          @click="confirm"
        >
          <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 24 24">
            <path d="M13.162 18.994c.609-.858 1.611-1.994 2.626-2.994a8.001 8.001 0 1 1-2.626 2.994zM12 20a8 8 0 1 0 0-16 8 8 0 0 0 0 16zm-3.354-7.646a.5.5 0 0 1 .708 0L11 13.707l3.646-3.647a.5.5 0 0 1 .708.708l-4 4a.5.5 0 0 1-.708 0l-2-2a.5.5 0 0 1 0-.708z" />
          </svg>
          Продолжить с ВКонтакте
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  isOpen: boolean
}>()

const emit = defineEmits<{
  close: []
  confirm: []
}>()

const close = () => {
  emit('close')
}

const confirm = () => {
  emit('confirm')
}
</script>
