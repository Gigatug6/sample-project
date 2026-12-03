<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { api, type TutorialDetail } from '../api/client'
import { renderMarkdown, substitute } from '../markdown'
import { resolveValues } from '../preferences'
import { usePreferencesStore } from '../stores/preferences'

const prefs = usePreferencesStore()
const route = useRoute()
const router = useRouter()

const tutorial = ref<TutorialDetail | null>(null)
const error = ref('')

const slug = computed(() => String(route.params.slug))
const stepNumber = computed(() => {
  const n = parseInt(String(route.params.step ?? '1'), 10)
  return Number.isFinite(n) && n >= 1 ? n : 1
})
const step = computed(() => tutorial.value?.steps.find((s) => s.position === stepNumber.value) ?? null)
// Reader preferences (cookie) or tutorial defaults, substituted into {{key}} placeholders.
const values = computed(() => resolveValues(tutorial.value?.variables ?? [], prefs.overrides))
const hasVariables = computed(() => (tutorial.value?.variables?.length ?? 0) > 0)
const html = computed(() => (step.value ? renderMarkdown(step.value.bodyMd, values.value) : ''))
const stepTitle = (title: string) => substitute(title, values.value)
const hasPrev = computed(() => stepNumber.value > 1)
const hasNext = computed(() => !!tutorial.value && stepNumber.value < tutorial.value.steps.length)

// Reload only when the tutorial changes, not on every step change.
watch(
  slug,
  async (value) => {
    tutorial.value = null
    error.value = ''
    try {
      tutorial.value = await api.get<TutorialDetail>(`/tutorials/${encodeURIComponent(value)}`)
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Could not load tutorial'
    }
  },
  { immediate: true },
)

watch([tutorial, stepNumber], () => {
  // Normalise out-of-range step numbers.
  if (tutorial.value && !step.value) router.replace(`/tutorials/${slug.value}/1`)
})

// Event delegation: handles clicks on the "Copy" buttons inside rendered code blocks.
async function onContentClick(ev: MouseEvent) {
  const btn = (ev.target as HTMLElement).closest('.copy-btn')
  if (!btn) return
  const code = btn.parentElement?.querySelector('code')?.textContent ?? ''
  try {
    await navigator.clipboard.writeText(code)
    btn.textContent = 'Copied!'
  } catch {
    btn.textContent = 'Press Ctrl+C'
  }
  setTimeout(() => (btn.textContent = 'Copy'), 1500)
}
</script>

<template>
  <p v-if="error" class="error" role="alert">{{ error }}</p>
  <p v-else-if="!tutorial" class="muted">Loading…</p>
  <div v-else class="tutorial-layout">
    <aside class="toc">
      <RouterLink to="/tutorials" class="small">← All tutorials</RouterLink>
      <h2>{{ tutorial.title }}</h2>
      <RouterLink v-if="hasVariables" to="/preferences" class="small prefs-link">⚙ Customize names, IPs and ports</RouterLink>
      <ol>
        <li v-for="s in tutorial.steps" :key="s.position">
          <RouterLink :to="`/tutorials/${tutorial.slug}/${s.position}`" :class="{ active: s.position === stepNumber }">
            {{ stepTitle(s.title) }}
          </RouterLink>
        </li>
      </ol>
    </aside>

    <article v-if="step" class="content">
      <p class="small muted">Step {{ step.position }} of {{ tutorial.steps.length }}</p>
      <h1>{{ stepTitle(step.title) }}</h1>
      <!-- eslint-disable-next-line vue/no-v-html -- sanitised with DOMPurify in renderMarkdown -->
      <div class="markdown" @click="onContentClick" v-html="html"></div>
      <nav class="pager">
        <RouterLink v-if="hasPrev" :to="`/tutorials/${tutorial.slug}/${stepNumber - 1}`" class="btn btn-ghost">← Previous</RouterLink>
        <span v-else></span>
        <RouterLink v-if="hasNext" :to="`/tutorials/${tutorial.slug}/${stepNumber + 1}`" class="btn">Next →</RouterLink>
      </nav>
    </article>
  </div>
</template>
