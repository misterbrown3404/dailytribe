<script setup>
import { ArrowRight } from '@lucide/vue'

const questions = [
  ['Can I create my own challenge?', 'Yes. Write your goal on the homepage, choose Set my goal, and pick 7, 14, 21, or 30 days. You can also adapt any challenge in the tribe directory.'],
  ['Can my friend see my journal?', 'Your journal stays on this device. Copy the invitation from your pact and send it yourself. In-app friend reviews and shared tribe activity are planned.'],
  ['What counts as proof?', 'Write a short note about what you did. For a coding pact, include a commit link. For a reading pact, try a page range and an idea you want to keep. You decide what makes the entry meaningful.'],
  ['What happens if I miss a day?', 'Your earlier entries stay in your journal. Open the pact when you return and record that day’s action. The finish line is the number of check-ins you chose.'],
  ['Who can see my entries?', 'Pacts and check-ins are stored in this browser on this device. Clearing site data removes them. Sharing the site sends a link to DailyTribe’s homepage.'],
  ['Do I have to pay or put money down?', 'Creating a pact and keeping a daily journal are free. You can begin without an account, a card, or a deposit.'],
]
</script>
<template>
<section class="section support-story">
  <div><p class="eyebrow">Accountability with a friend</p><h2>Give them a question to ask.</h2>
    <p class="intro">When you create a pact, DailyTribe writes an invitation you can copy, edit in a message, and send yourself. Agree on a time to catch up. Your check-in notes stay in your browser.</p></div>
  <figure class="friend-letter"><figcaption>Example invitation</figcaption><blockquote>“I’m trying to learn the song Mum used to play. Will you ask me on Sunday how the first verse went?”</blockquote></figure>
</section>
<section class="section faq"><div><p class="eyebrow">Before you begin</p><h2>Good questions.</h2></div>
  <div><details v-for="[q,a] in questions" :key="q"><summary>{{ q }}</summary><p>{{ a }}</p></details></div>
</section>
<section class="closing"><div><p class="eyebrow">Your first check-in</p><h2>What matters to you?</h2><p>Start with something you want to do again tomorrow. Choose your own goal and give today’s effort a place in your journal.</p></div>
<a class="button" href="#/start">Set my own goal <ArrowRight/></a></section>
</template>
