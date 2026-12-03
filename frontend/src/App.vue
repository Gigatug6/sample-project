<script setup lang="ts">
import { RouterLink, RouterView, useRouter } from 'vue-router'
import { watch } from 'vue'
import { useAuthStore } from './stores/auth'
import { usePreferencesStore } from './stores/preferences'

const auth = useAuthStore()
const prefs = usePreferencesStore()
const router = useRouter()

// When a user is known (page load with a valid session, login, sign-up),
// merge the preferences cookie with the ones saved on the account.
watch(
  () => auth.user?.id,
  (id) => {
    if (id) void prefs.sync()
  },
  { immediate: true },
)

async function logout() {
  await auth.logout()
  router.push({ name: 'home' })
}
</script>

<template>
  <header class="topbar">
    <RouterLink to="/" class="brand">Tech Tutorials</RouterLink>
    <nav>
      <RouterLink to="/tutorials">Tutorials</RouterLink>
      <RouterLink to="/preferences">Preferences</RouterLink>
      <template v-if="auth.isLoggedIn">
        <span class="muted user">{{ auth.user?.email }}</span>
        <button class="btn btn-ghost" @click="logout">Log out</button>
      </template>
      <template v-else>
        <RouterLink to="/login">Log in</RouterLink>
        <RouterLink to="/register" class="btn">Sign up</RouterLink>
      </template>
    </nav>
  </header>
  <main class="container">
    <RouterView />
  </main>
</template>
