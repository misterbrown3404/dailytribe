<script setup>
import { Compass, Home, Plus, ShieldCheck, User } from '@lucide/vue'

defineProps({
  path: {
    type: String,
    required: true,
  },
  avatarUrl: {
    type: String,
    default: '',
  },
  avatarInitial: {
    type: String,
    default: 'M',
  },
})

const emit = defineEmits(['open-composer'])
</script>

<template>
  <nav class="bottom-nav" aria-label="App bottom navigation">
    <a
      href="#/dashboard"
      class="bottom-nav-item"
      :class="{ active: path === '/dashboard' }"
    >
      <Home aria-hidden="true" />
      <span>Home</span>
    </a>

    <a
      href="#/tribes"
      class="bottom-nav-item"
      :class="{ active: path.startsWith('/tribes') }"
    >
      <Compass aria-hidden="true" />
      <span>Explore</span>
    </a>

    <button
      type="button"
      class="bottom-nav-fab"
      aria-label="Create a post or check-in"
      @click="emit('open-composer')"
    >
      <span class="fab-circle">
        <Plus aria-hidden="true" />
      </span>
      <span class="fab-label">Post</span>
    </button>

    <a
      href="#/verify"
      class="bottom-nav-item"
      :class="{ active: path === '/verify' || path === '/verification' }"
    >
      <ShieldCheck aria-hidden="true" />
      <span>Verify</span>
    </a>

    <a
      href="#/profile"
      class="bottom-nav-item"
      :class="{ active: path === '/profile' || path === '/settings' }"
    >
      <span v-if="avatarUrl" class="bottom-nav-avatar" aria-hidden="true">
        <img :src="avatarUrl" alt="" />
      </span>
      <User v-else aria-hidden="true" />
      <span>Profile</span>
    </a>
  </nav>
</template>
