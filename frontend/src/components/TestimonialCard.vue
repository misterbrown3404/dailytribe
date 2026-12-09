<script setup>
defineProps({
  testimonial: {
    type: Object,
    required: true,
  },
})
</script>

<template>
  <div class="p-6 rounded-3xl bg-[--color-canvas] border border-[--color-border]">
    <div class="flex items-center gap-4 mb-4">
      <div class="w-10 h-10 rounded-xl bg-[--color-primary]/10 flex items-center justify-center flex-shrink-0">
        <svg class="w-5 h-5 text-[--color-primary]" viewBox="0 0 24 24" fill="none" stroke-width="2" stroke="currentColor"><path d="M17 2h1a8 8 0 0 1 0 16h-1"/><path d="M21 2a8 8 0 0 0 0 16h-1"/><path d="M4.22 4.44a8 8 0 1 1 11.31 11.31"/><path d="M8 2a8 8 0 1 0 16 0 8 8 0 0 0-16 0"/><path d="M21 21a8 8 0 0 1-8.3-.7L9 30H1a8 8 0 0 1-8-8V3"/></svg>
      </div>
      <blockquote>
        <p class="text-[--color-text] leading-relaxed">{{ testimonial.text }}</p>
        <cite class="text-[--color-muted] text-sm font-medium">— {{ testimonial.name }}</cite>
      </blockquote>
    </div>
  </div>
</template>