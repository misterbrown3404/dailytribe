<script setup>
import { ArrowRight } from '@lucide/vue'

const questions = [
  ['Can I set any goal?', 'Yes. Write an action in your own words, then choose 7, 14, 21, or 30 check-ins. A challenge template is optional.'],
  ['Where is my journal saved?', 'Entries stay in this browser on this device. Clearing site data removes them. Sharing an invitation sends only the text you copy.'],
  ['What happens if I miss a day?', 'Your earlier entries stay in the journal. Come back when you can and record your next step.'],
  ['Is a check-in independently verified?', 'A journal check-in records your own account of what happened. You can include a link or discuss your progress with a friend.'],
]
</script>
<template>
<section class="section personas-section" aria-labelledby="week-heading">
  <div class="section-head"><div><p class="eyebrow">Illustrative first week</p><h2 id="week-heading">Getting back to the piano.</h2></div><p>The pact is ten minutes at the keys. Here’s how one ordinary week could look.</p></div>
  <div class="personas-grid">
    <article class="persona-card"><small>Monday · First check-in</small><h3>One hand at a time.</h3><p>Played the first four bars slowly with my left hand. Wrote down the fingering that worked.</p></article>
    <article class="persona-card"><small>Wednesday · Missed practice</small><h3>A late shift.</h3><p>The keyboard stayed closed. Monday’s entry was still there when I came back.</p></article>
    <article class="persona-card"><small>Friday · Back at the keys</small><h3>Picked up at bar five.</h3><p>Read Monday’s note, set a ten-minute timer, and played the phrase with both hands.</p></article>
  </div>
</section>
<section class="section support-story">
  <div><p class="eyebrow">Accountability with a friend</p><h2>Give them a question to ask.</h2>
    <p class="intro">When you create a pact, DailyTribe writes an invitation you can copy, edit in a message, and send yourself. Agree on a time to catch up, in whatever way works for you.</p></div>
  <figure class="friend-letter"><figcaption>Example invitation</figcaption><blockquote>“I’m trying to ship one small feature every morning for 14 days. Will you ask me on Sunday how the streak is going?”</blockquote></figure>
</section>

<section class="section faq"><div><p class="eyebrow">Before you begin</p><h2>Good questions.</h2></div>
  <div><details v-for="[q,a] in questions" :key="q"><summary>{{ q }}</summary><p>{{ a }}</p></details></div>
</section>

<section class="closing"><div><p class="eyebrow">Your first check-in</p><h2>What will you make time for?</h2><p>Start with one action you want to repeat. Your first check-in can be a single sentence.</p></div>
<div class="closing-actions"><a class="button" href="#/start">Start a pact <ArrowRight/></a></div></section>
</template>
