<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()

const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function submit() {
  error.value = ''
  loading.value = true
  try {
    await auth.login(email.value, password.value)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/tutorials'
    // Only allow in-app redirects.
    router.push(redirect.startsWith('/') && !redirect.startsWith('//') ? redirect : '/tutorials')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Login failed'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <form class="card form" @submit.prevent="submit">
    <h1>Log in</h1>
    <label>Email <input v-model="email" type="email" autocomplete="email" required /></label>
    <label>Password <input v-model="password" type="password" autocomplete="current-password" required /></label>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <button class="btn" :disabled="loading">{{ loading ? 'Signing in…' : 'Log in' }}</button>
    <p class="muted">No account yet? <RouterLink to="/register">Sign up</RouterLink></p>
  </form>
</template>
