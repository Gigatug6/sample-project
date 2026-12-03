<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
</script>

<template>
  <section class="hero">
    <h1>Hands-on infrastructure tutorials</h1>
    <p class="muted">
      Step-by-step guides you can follow on your own machines. Start with building a real Docker Swarm cluster on
      Debian virtual machines.
    </p>
    <RouterLink to="/tutorials" class="btn">Browse tutorials</RouterLink>
    <template v-if="!auth.isLoggedIn">
      <RouterLink to="/register" class="btn btn-ghost">Create an account</RouterLink>
    </template>
  </section>
</template>
