<script setup>
import { computed, ref } from 'vue'
import { Flame, ShieldCheck, Trophy } from '@lucide/vue'

const props = defineProps({
  profile: {
    type: Object,
    required: true,
  },
  pacts: {
    type: Array,
    required: true,
  },
  tribes: {
    type: Array,
    required: true,
  },
})

const selectedTribe = ref('all')

const userScore = computed(() =>
  props.pacts.reduce((sum, p) => sum + (p.entries?.length || 0), 0)
)

const baseEntries = [
  { name: 'Maya Lin', handle: '@mayalin', tribe: 'builders', tribeName: 'Coders Collective', streak: 29, verified: 44 },
  { name: 'Samira K.', handle: '@samiraruns', tribe: 'runners', tribeName: 'Morning Miles', streak: 24, verified: 31 },
  { name: 'Tariq O.', handle: '@tariqdev', tribe: 'builders', tribeName: 'Coders Collective', streak: 21, verified: 28 },
  { name: 'Devon R.', handle: '@devonreads', tribe: 'readers', tribeName: 'The Reading Room', streak: 19, verified: 23 },
  { name: 'Lucas M.', handle: '@lucaslang', tribe: 'polyglots', tribeName: 'Polyglots', streak: 16, verified: 22 },
  { name: 'Elena P.', handle: '@elenamiles', tribe: 'runners', tribeName: 'Morning Miles', streak: 14, verified: 19 },
]

const ranked = computed(() => {
  const userTribeObj = props.tribes.find((t) => t.slug === props.profile.joinedTribe) || props.tribes[0]
  const you = {
    name: props.profile.name ? `${props.profile.name} (You)` : 'You',
    handle: props.profile.username ? `@${props.profile.username}` : '@you',
    tribe: userTribeObj.slug,
    tribeName: userTribeObj.name,
    streak: Math.max(userScore.value, 1),
    verified: userScore.value,
    isYou: true,
  }

  return [...baseEntries, you]
    .filter((entry) => selectedTribe.value === 'all' || entry.tribe === selectedTribe.value)
    .sort((a, b) => b.streak - a.streak || b.verified - a.verified)
})
</script>

<template>
  <section class="section app-view" aria-labelledby="lb-title">
    <nav class="app-subnav" aria-label="Workspace navigation">
      <a href="#/dashboard">Dashboard</a>
      <a href="#/verify">Verification Center</a>
      <a href="#/leaderboard" class="active">Leaderboard</a>
      <a href="#/profile">Profile &amp; Settings</a>
    </nav>

    <div class="dash-header">
      <div>
        <p class="eyebrow"><span class="dot" aria-hidden="true"></span> Community Momentum</p>
        <h1 id="lb-title">Tribe Leaderboard.</h1>
        <p class="intro">Consistency ranked by verified daily streaks—no money lost, just honest progress.</p>
      </div>
    </div>

    <div class="filter-pills" role="group" aria-label="Filter leaderboard by tribe">
      <button
        type="button"
        class="filter-pill"
        :class="{ active: selectedTribe === 'all' }"
        @click="selectedTribe = 'all'"
      >
        All Tribes
      </button>
      <button
        v-for="t in tribes"
        :key="t.slug"
        type="button"
        class="filter-pill"
        :class="{ active: selectedTribe === t.slug }"
        @click="selectedTribe = t.slug"
      >
        {{ t.name }}
      </button>
    </div>

    <div class="lb-list">
      <article
        v-for="(row, index) in ranked"
        :key="row.handle"
        class="lb-row"
        :class="{ 'is-you': row.isYou, 'top-three': index < 3 }"
      >
        <div class="lb-rank">
          <Trophy v-if="index === 0" aria-hidden="true" />
          <span v-else>#{{ index + 1 }}</span>
        </div>
        <div class="lb-user">
          <strong>{{ row.name }}</strong>
          <small>{{ row.handle }} · {{ row.tribeName }}</small>
        </div>
        <div class="lb-metrics">
          <span><Flame aria-hidden="true" /> {{ row.streak }}d streak</span>
          <span><ShieldCheck aria-hidden="true" /> {{ row.verified }} verified</span>
        </div>
      </article>
    </div>
  </section>
</template>
