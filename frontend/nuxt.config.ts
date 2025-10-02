// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  devtools: { enabled: true },

  // TypeScript configuration
  typescript: {
    typeCheck: true,
  },

  // CSS framework
  css: ['~/assets/css/main.css'],

  // Modules
  modules: [
    '@nuxtjs/tailwindcss',
    '@pinia/nuxt',
  ],

  // App configuration
  app: {
    head: {
      title: 'Островок',
      meta: [
        { charset: 'utf-8' },
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
        { name: 'description', content: 'Платформа бронирования отелей с рекомендациями друзей' },
      ],
      script: [
        {
          src: 'https://unpkg.com/@vkid/sdk@<3.0.0/dist-sdk/umd/index.js',
          defer: true,
        },
      ],
    },
  },
  compatibilityDate: '2025-09-29',

  // Runtime config
  runtimeConfig: {
    // Private keys (only available on server-side)
    apiSecret: '',

    // Public keys (exposed to client-side)
    public: {
      apiBase: process.env.API_BASE || 'http://localhost',
      vkAppId: process.env.VK_APP_ID || '54185562',
    },
  },

  // Build configuration
  nitro: {
    experimental: {
      wasm: true,
    },
  },
})
