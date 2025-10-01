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
        <a
          href="https://github.com/kirillkeril"
          target="_blank"
          rel="noopener noreferrer"
          class="bg-white rounded-lg shadow-lg p-6 text-center hover:shadow-xl transition-shadow duration-200 cursor-pointer"
        >
          <img
            src="https://github.com/kirillkeril.png"
            alt="Кирилл"
            class="w-24 h-24 rounded-full mx-auto mb-4 object-cover"
          />
          <h3 class="text-xl font-semibold text-gray-900 mb-2">
            Кирилл
          </h3>
          <p class="text-blue-600 font-medium">
            Frontend
          </p>
        </a>

        <!-- Артем -->
        <a
          href="https://github.com/asp3cto"
          target="_blank"
          rel="noopener noreferrer"
          class="bg-white rounded-lg shadow-lg p-6 text-center hover:shadow-xl transition-shadow duration-200 cursor-pointer"
        >
          <img
            src="https://github.com/asp3cto.png"
            alt="Артем"
            class="w-24 h-24 rounded-full mx-auto mb-4 object-cover"
          />
          <h3 class="text-xl font-semibold text-gray-900 mb-2">
            Артем
          </h3>
          <p class="text-green-600 font-medium">
            Backend
          </p>
        </a>

        <!-- Михаил -->
        <a
          href="https://github.com/renatus-cartesius"
          target="_blank"
          rel="noopener noreferrer"
          class="bg-white rounded-lg shadow-lg p-6 text-center hover:shadow-xl transition-shadow duration-200 cursor-pointer"
        >
          <img
            src="https://github.com/renatus-cartesius.png"
            alt="Михаил"
            class="w-24 h-24 rounded-full mx-auto mb-4 object-cover"
          />
          <h3 class="text-xl font-semibold text-gray-900 mb-2">
            Михаил
          </h3>
          <p class="text-purple-600 font-medium">
            DevOps + Backend
          </p>
        </a>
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
