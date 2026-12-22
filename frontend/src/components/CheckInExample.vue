<script setup>
import { ref } from 'vue'
import { Check, Scissors, RotateCcw } from '@lucide/vue'

const logged = ref(false)
</script>

<template>
  <section class="section check-in-example" aria-labelledby="example-title">
    <div>
      <p class="eyebrow">Inside a daily pact</p>
      <h2 id="example-title">What counts as showing up?</h2>
      <p class="intro">Say you want to mend the clothes you already own. Your pact could be ten minutes with a needle and thread. One evening, sewing a single button back on is enough.</p>
      <p class="example-instruction">Try logging that small win. This example runs here on the page and leaves your journal untouched.</p>
    </div>
    <div class="sample-sheet" v-motion :initial="{ opacity: 0, y: 26 }" :visibleOnce="{ opacity: 1, y: 0 }" :transition="{ type: 'spring', stiffness: 90, damping: 20 }">
      <div class="sample-top"><small>Example journal</small><Scissors aria-hidden="true"/></div>
      <h3>Ten minutes of mending</h3>
      <div class="sample-progress" aria-hidden="true"><span v-for="n in 7" :key="n" :class="{filled:n <= (logged ? 3 : 2)}"></span></div>
      <p class="sample-count" role="status" :class="{ logged }">{{ logged ? '3 of 7 check-ins · Check-in recorded' : '2 of 7 check-ins' }}</p>
      <div class="sample-entry"><small>Today’s note</small><p>“Sewed the loose button back on my green shirt. I can wear it tomorrow.”</p></div>
      <button type="button" class="button dark" @click="logged = !logged">
        <component :is="logged ? RotateCcw : Check" aria-hidden="true"/>
        {{ logged ? 'Reset example' : 'Try a check-in' }}
      </button>
    </div>
  </section>
</template>
