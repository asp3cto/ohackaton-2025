<template>
  <div>
    <button
      class="flex items-center"
      @click="showModal = true"
    >
      <img src="/OneTapButton.svg" alt="Войти с VK ID" />
    </button>

    <VKConsentModal
      :is-open="showModal"
      @close="showModal = false"
      @confirm="redirectToVKAuth"
    />
  </div>
</template>

<script setup lang="ts">
import * as VKID from '@vkid/sdk'

const showModal = ref(false)
const authStore = useAuthStore()
const config = useRuntimeConfig()

// Генерация PKCE параметров
function generateCodeVerifier(): string {
  const array = new Uint8Array(64)
  crypto.getRandomValues(array)
  return Array.from(array, byte => ('0' + byte.toString(16)).slice(-2)).join('')
    .replace(/[^a-zA-Z0-9_-]/g, '')
    .substring(0, 128)
}

async function generateCodeChallenge(verifier: string): Promise<string> {
  const encoder = new TextEncoder()
  const data = encoder.encode(verifier)
  const hash = await crypto.subtle.digest('SHA-256', data)
  return btoa(String.fromCharCode(...new Uint8Array(hash)))
    .replace(/\+/g, '-')
    .replace(/\//g, '_')
    .replace(/=+$/, '')
}

function generateState(): string {
  return Math.random().toString(36).substring(2, 15) + Math.random().toString(36).substring(2, 15)
}

const redirectToVKAuth = async () => {
  showModal.value = false

  try {
    // Генерируем PKCE параметры
    const codeVerifier = generateCodeVerifier()
    const codeChallenge = await generateCodeChallenge(codeVerifier)
    const state = generateState()

    // Сохраняем code_verifier и state в sessionStorage для последующего использования
    if (import.meta.client) {
      sessionStorage.setItem('vk_code_verifier', codeVerifier)
      sessionStorage.setItem('vk_state', state)
    }

    // Инициализация VK ID SDK
    VKID.Config.init({
      app: Number(config.public.vkAppId),
      redirectUrl: `${window.location.origin}`,
      state,
      codeChallenge,
      responseMode: VKID.ConfigResponseMode.Callback,
      scope: 'vkid.personal_info friends', // Запрашиваем доступ к личной информации и друзьям
    })

    // Вызов метода авторизации
    const res = await VKID.Auth.login()
    // @ts-expect-error res is known type
    await authStore.handleVKAuthCode(res.code, res.device_id, res.state, codeVerifier, config.public.vkAppId, window.location.origin)
  }
  catch (error) {
    console.error('VK Auth initialization error:', error)
  }
}
</script>
