<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { api, type TutorialSummary, type TutorialVariable } from '../api/client'
import { isValid, resolveValues, typeHints } from '../preferences'
import { useAuthStore } from '../stores/auth'
import { usePreferencesStore } from '../stores/preferences'

const prefs = usePreferencesStore()
const auth = useAuthStore()

const variables = ref<TutorialVariable[]>([])
const loading = ref(true)
const error = ref('')
// What the reader is typing, per key (may be invalid, so it is kept apart from the cookie).
const draft = reactive<Record<string, string>>({})

onMounted(async () => {
  try {
    const list = await api.get<TutorialSummary[]>('/tutorials')
    // The same key can be declared by several tutorials (shared lab): first definition wins.
    const byKey = new Map<string, TutorialVariable>()
    for (const t of list) for (const v of t.variables ?? []) if (!byKey.has(v.key)) byKey.set(v.key, v)
    variables.value = [...byKey.values()]
    Object.assign(draft, resolveValues(variables.value, prefs.overrides))
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Could not load preferences'
  } finally {
    loading.value = false
  }
})

// The account's values can arrive after the page is shown (sync at login): refresh the fields.
watch(
  () => prefs.overrides,
  () => Object.assign(draft, resolveValues(variables.value, prefs.overrides)),
)

const groups = computed(() => {
  const map = new Map<string, TutorialVariable[]>()
  for (const v of variables.value) map.set(v.group, [...(map.get(v.group) ?? []), v])
  return [...map.entries()]
})

const invalid = (v: TutorialVariable) => !isValid(v.type, draft[v.key] ?? '')
const customised = (v: TutorialVariable) => v.key in prefs.overrides

function onInput(v: TutorialVariable) {
  const value = (draft[v.key] ?? '').trim()
  draft[v.key] = value
  if (!isValid(v.type, value)) return // not saved until valid
  // Storing a value equal to the default would be noise: drop the override instead.
  if (value === v.default) prefs.reset(v.key)
  else prefs.set(v.key, value)
}

function resetOne(v: TutorialVariable) {
  prefs.reset(v.key)
  draft[v.key] = v.default
}

function resetAll() {
  prefs.resetAll()
  for (const v of variables.value) draft[v.key] = v.default
}
</script>

<template>
  <h1>Preferences</h1>
  <p class="muted">
    Tutorials use these values in their commands (host names, IP addresses, ports, ...). Set them to match your own
    environment and every command you copy will already be correct.
  </p>
  <p v-if="auth.isLoggedIn" class="muted small" role="status">
    Saved <strong>on your account</strong> (and in a cookie in this browser), so they follow you on any device.
    <span v-if="prefs.status === 'saving'">Saving…</span>
    <span v-else-if="prefs.status === 'saved'">All changes saved.</span>
    <span v-else-if="prefs.status === 'error'" class="error">Could not save to your account: {{ prefs.error }}</span>
  </p>
  <p v-else class="muted small">
    Saved in a cookie in <strong>this browser only</strong>; no account is needed.
    <RouterLink to="/login?redirect=/preferences">Log in</RouterLink> to also keep them on your account. Do not put
    secrets here.
  </p>

  <p v-if="loading" class="muted">Loading…</p>
  <p v-else-if="error" class="error" role="alert">{{ error }}</p>
  <p v-else-if="!variables.length" class="muted">No tutorial has customisable values yet.</p>

  <template v-else>
    <form class="prefs" @submit.prevent>
      <fieldset v-for="[group, items] in groups" :key="group" class="card">
        <legend>{{ group }}</legend>
        <div v-for="v in items" :key="v.key" class="pref-row">
          <label :for="`pref-${v.key}`">
            {{ v.label }}
            <span v-if="v.description" class="small muted">{{ v.description }}</span>
          </label>
          <input
            :id="`pref-${v.key}`"
            v-model="draft[v.key]"
            :class="{ invalid: invalid(v) }"
            :aria-invalid="invalid(v)"
            :placeholder="v.default"
            autocomplete="off"
            spellcheck="false"
            @input="onInput(v)"
          />
          <button type="button" class="btn btn-ghost small" :disabled="!customised(v)" @click="resetOne(v)">
            Reset
          </button>
          <p v-if="invalid(v)" class="error small pref-error" role="alert">Expected {{ typeHints[v.type] }}.</p>
        </div>
      </fieldset>
    </form>
    <button type="button" class="btn btn-ghost" @click="resetAll">Reset all to defaults</button>
  </template>
</template>
