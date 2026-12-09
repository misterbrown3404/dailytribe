<script setup>
import { Users } from '@lucide/vue'

defineProps({
  tribe: {
    type: Object,
    required: true,
  },
})
</script>

<template>
  <div class="rounded-3xl overflow-hidden bg-[var(--color-surface)] border border-[var(--color-border)] group:hover:border-[var(--color-primary)]/20 group:hover:shadow-2xl transition-all duration-300">
    <div class="h-48 overflow-hidden relative">
      <img :src="tribe.image" :alt="tribe.name" class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-700" />
      <div class="absolute top-4 right-4 bg-[var(--color-surface)]/80 backdrop-blur-md px-3 py-1 rounded-full text-xs font-bold text-[var(--color-primary)] border border-[var(--color-primary)]/30">
        Pot: {{ tribe.pot }}
      </div>
    </div>
    <div class="p-8 space-y-4">
      <h3 class="text-2xl font-bold text-[var(--color-text)]">{{ tribe.name }}</h3>
      <p class="text-[var(--color-muted)] text-base">{{ tribe.goal }}</p>
      <div class="flex items-center justify-between text-sm text-[var(--color-muted)] pt-2 border-t border-[var(--color-border)]">
        <span class="flex items-center gap-2"><Users class="w-3.5 h-3.5 fill-current" /> {{ tribe.members }} members</span>
        <button class="text-[var(--color-primary)] font-bold hover:underline">Join Tribe →</button>
      </div>
    </div>
  </div>
</template>