<script setup>
defineProps({
  feature: {
    type: Object,
    required: true,
  },
})
</script>

<template>
  <div class="p-6 rounded-3xl bg-[var(--color-surface)] border border-[var(--color-border)] hover:border-[var(--color-primary)]/30 hover:shadow-xl transition-all duration-300">
    <div class="w-12 h-12 bg-[var(--color-primary)]/5 border border-[var(--color-primary)]/10 rounded-xl flex items-center justify-center mb-4">
      <component :is="feature.icon" class="w-6 h-6 fill-current" />
    </div>
    <h3 class="text-xl font-bold text-[var(--color-text)] mb-2">{{ feature.title }}</h3>
    <p class="text-[var(--color-muted)] text-base leading-relaxed">{{ feature.desc }}</p>
  </div>
</template>