<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { api, type TutorialSummary } from '../api/client'

const tutorials = ref<TutorialSummary[]>([])
const error = ref('')
const loading = ref(true)

onMounted(async () => {
  try {
    tutorials.value = await api.get<TutorialSummary[]>('/tutorials')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Could not load tutorials'
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <h1>Tutorials</h1>
  <p v-if="loading" class="muted">Loading…</p>
  <p v-else-if="error" class="error" role="alert">{{ error }}</p>
  <p v-else-if="!tutorials.length" class="muted">No tutorials yet.</p>
  <div class="grid">
    <RouterLink v-for="t in tutorials" :key="t.slug" :to="`/tutorials/${t.slug}/1`" class="card tutorial-card">
      <span class="tag">{{ t.category }}</span>
      <h2>{{ t.title }}</h2>
      <p class="muted">{{ t.summary }}</p>
      <span class="small muted">{{ t.stepCount }} steps</span>
    </RouterLink>
  </div>
</template>
