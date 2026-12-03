<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const router = useRouter()

const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function submit() {
  error.value = ''
  loading.value = true
  try {
    await auth.register(email.value, password.value)
    router.push('/tutorials')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Registration failed'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <form class="card form" @submit.prevent="submit">
    <h1>Create an account</h1>
    <label>Email <input v-model="email" type="email" autocomplete="email" required /></label>
    <label>
      Password
      <input v-model="password" type="password" autocomplete="new-password" minlength="8" maxlength="72" required />
    </label>
    <p class="muted small">8 to 72 characters.</p>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <button class="btn" :disabled="loading">{{ loading ? 'Creating…' : 'Sign up' }}</button>
    <p class="muted">Already registered? <RouterLink to="/login">Log in</RouterLink></p>
  </form>
</template>
