<template>
  <div class="min-h-screen bg-gray-50">
    <AppHeader />

    <main>
      <slot />
    </main>

    <footer class="bg-white border-t">
      <div class="max-w-7xl mx-auto py-6 px-4 sm:px-6 lg:px-8">
        <p class="text-center text-sm text-gray-500">
          © 2025 О! Хакатон.
        </p>
      </div>
    </footer>
  </div>
</template>
