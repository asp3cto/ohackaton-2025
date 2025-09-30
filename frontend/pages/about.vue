<template>
  <div class="min-h-screen bg-gray-50">
    <div class="max-w-4xl mx-auto py-12 px-4 sm:px-6 lg:px-8">
      <div class="text-center mb-12">
        <h1 class="text-4xl font-bold text-gray-900 mb-4">
          О команде
        </h1>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-3 gap-8">
        <!-- Кирилл -->
        <div class="bg-white rounded-lg shadow-lg p-6 text-center">
          <div class="w-24 h-24 bg-blue-500 rounded-full flex items-center justify-center text-white text-2xl font-bold mx-auto mb-4">
            К
          </div>
          <h3 class="text-xl font-semibold text-gray-900 mb-2">
            Кирилл
          </h3>
          <p class="text-blue-600 font-medium">
            Frontend
          </p>
        </div>

        <!-- Артем -->
        <div class="bg-white rounded-lg shadow-lg p-6 text-center">
          <div class="w-24 h-24 bg-green-500 rounded-full flex items-center justify-center text-white text-2xl font-bold mx-auto mb-4">
            А
          </div>
          <h3 class="text-xl font-semibold text-gray-900 mb-2">
            Артем
          </h3>
          <p class="text-green-600 font-medium">
            Backend
          </p>
        </div>

        <!-- Михаил -->
        <div class="bg-white rounded-lg shadow-lg p-6 text-center">
          <div class="w-24 h-24 bg-purple-500 rounded-full flex items-center justify-center text-white text-2xl font-bold mx-auto mb-4">
            М
          </div>
          <h3 class="text-xl font-semibold text-gray-900 mb-2">
            Михаил
          </h3>
          <p class="text-purple-600 font-medium">
            DevOps + Backend
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
// Page meta
definePageMeta({
  title: 'About',
})

// SEO
useSeoMeta({
  title: 'About - Gofer Kupil Goban',
  ogTitle: 'About - Gofer Kupil Goban',
  description: 'Learn more about Gofer Kupil Goban application',
  ogDescription: 'Learn more about Gofer Kupil Goban application',
})
</script>
