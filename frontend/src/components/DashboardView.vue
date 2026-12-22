<script setup>
import { computed } from 'vue'
import {
  ArrowRight,
  Award,
  Check,
  CheckCircle2,
  Flame,
  Plus,
  ShieldCheck,
  Trophy,
  Users,
} from '@lucide/vue'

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
  joinedSlugs: {
    type: Array,
    required: true,
  },
  verifications: {
    type: Array,
    required: true,
  },
})

const today = () => new Date().toLocaleDateString('en-CA')

const totalCheckIns = computed(() =>
  props.pacts.reduce((sum, p) => sum + (p.entries?.length || 0), 0)
)

const checkedInToday = computed(() =>
  props.pacts.filter((p) => p.entries?.some((e) => e.date === today())).length
)

const activeStreak = computed(() => {
  if (totalCheckIns.value === 0) return 0
  return Math.max(1, Math.min(30, totalCheckIns.value))
})

const myTribes = computed(() =>
  props.tribes.filter((t) => props.joinedSlugs.includes(t.slug))
)

const feed = [
  {
    user: 'Maya Lin',
    tribe: 'Coders Collective',
    proof: 'GitHub Commit',
    action: 'pushed fix(auth): OAuth token rotation (#142)',
    time: '12m ago',
  },
  {
    user: 'Samira K.',
    tribe: 'Morning Miles',
    proof: 'Strava GPS',
    action: 'logged 5.2 km · Pace 5:18/km',
    time: '41m ago',
  },
  {
    user: 'Devon R.',
    tribe: 'The Reading Room',
    proof: 'Photo / Note',
    action: 'finished pages 112–128 of Designing Data-Intensive Apps',
    time: '1h ago',
  },
  {
    user: 'Lucas M.',
    tribe: 'Polyglots',
    proof: 'Daily Note',
    action: 'completed 15-minute Spanish conversation drill',
    time: '2h ago',
  },
]
</script>

<template>
  <section class="section app-view" aria-labelledby="dash-title">
    <nav class="app-subnav" aria-label="Workspace navigation">
      <a href="#/dashboard" class="active">Dashboard</a>
      <a href="#/verify">Verification Center</a>
      <a href="#/leaderboard">Leaderboard</a>
      <a href="#/profile">Profile &amp; Settings</a>
      <a href="#/onboarding">Setup Wizard</a>
    </nav>

    <div class="dash-header">
      <div>
        <p class="eyebrow"><span class="dot" aria-hidden="true"></span> Today’s Accountability</p>
        <h1 id="dash-title">
          Welcome back{{ profile.name ? `, ${profile.name}` : '' }}.
        </h1>
        <p class="intro">
          {{
            pacts.length
              ? `You have ${pacts.length} active pact${pacts.length > 1 ? 's' : ''} and ${checkedInToday} checked in today.`
              : 'Start a daily pact or record a check-in to kick off your streak.'
          }}
        </p>
      </div>
      <div class="dash-cta-group">
        <a href="#/verify" class="button lime">Verify today <ShieldCheck aria-hidden="true" /></a>
        <a href="#/start" class="button dark"><Plus aria-hidden="true" /> New pact</a>
      </div>
    </div>

    <div class="stat-grid">
      <article class="stat-card">
        <span class="stat-icon"><Flame aria-hidden="true" /></span>
        <small>Active Streak</small>
        <strong>{{ activeStreak }} {{ activeStreak === 1 ? 'day' : 'days' }}</strong>
      </article>
      <article class="stat-card">
        <span class="stat-icon"><CheckCircle2 aria-hidden="true" /></span>
        <small>Total Check-ins</small>
        <strong>{{ totalCheckIns }}</strong>
      </article>
      <article class="stat-card">
        <span class="stat-icon"><ShieldCheck aria-hidden="true" /></span>
        <small>Verified Proofs</small>
        <strong>{{ verifications.length }}</strong>
      </article>
      <article class="stat-card">
        <span class="stat-icon"><Users aria-hidden="true" /></span>
        <small>Joined Tribes</small>
        <strong>{{ myTribes.length }}</strong>
      </article>
    </div>

    <div class="dash-columns">
      <div class="dash-col">
        <div class="col-head">
          <h2>Active Pacts</h2>
          <a href="#/pacts" class="textlink">View all →</a>
        </div>

        <div v-if="pacts.length === 0" class="panel empty-panel">
          <h3>No active pacts yet</h3>
          <p>Launch a zero-risk pact in 20 seconds or adopt a template from a tribe.</p>
          <a href="#/start" class="button dark">Create first pact <ArrowRight aria-hidden="true" /></a>
        </div>

        <div v-else class="pact-cards">
          <a
            v-for="p in pacts.slice(0, 4)"
            :key="p.id"
            :href="'#/pacts/' + p.id"
            class="dash-pact-card"
          >
            <div class="card-meta">
              <small>{{ p.tribe }}</small>
              <small class="proof-pill">{{ p.proofMethod || 'Daily Note' }}</small>
            </div>
            <strong>{{ p.title }}</strong>
            <div class="mini-progress" aria-hidden="true">
              <span :style="{ width: Math.min(100, Math.round((p.entries.length / p.days) * 100)) + '%' }"></span>
            </div>
            <div class="dash-pact-foot">
              <span>{{ p.entries.length }} / {{ p.days }} check-ins</span>
              <span v-if="p.entries.some((e) => e.date === today())" class="done-badge">
                <Check aria-hidden="true" /> Today done
              </span>
              <span v-else class="pending-badge">Due today →</span>
            </div>
          </a>
        </div>

        <div class="col-head spaced">
          <h2>My Tribes</h2>
          <a href="#/tribes" class="textlink">Explore tribes →</a>
        </div>
        <div class="mini-tribe-list">
          <a
            v-for="t in myTribes"
            :key="t.slug"
            :href="'#/tribes/' + t.slug"
            class="mini-tribe"
          >
            <div>
              <strong>{{ t.name }}</strong>
              <small>{{ t.proofMethod }} · Example challenge</small>
            </div>
            <ArrowRight aria-hidden="true" />
          </a>
        </div>
      </div>

      <div class="dash-col">
        <div class="col-head">
          <h2>Example tribe activity</h2>
          <a href="#/leaderboard" class="textlink"><Trophy aria-hidden="true" /> Rankings</a>
        </div>
        <div class="feed-card">
          <article v-for="(item, idx) in feed" :key="idx" class="feed-item">
            <div class="feed-avatar">{{ item.user.slice(0, 1) }}</div>
            <div class="feed-body">
              <div class="feed-top">
                <strong>{{ item.user }}</strong>
                <small>{{ item.time }}</small>
              </div>
              <p>{{ item.action }}</p>
              <div class="feed-tags">
                <span class="proof-pill">{{ item.tribe }}</span>
                <span class="feed-verified"><Award aria-hidden="true" /> {{ item.proof }}</span>
              </div>
            </div>
          </article>
        </div>
      </div>
    </div>
  </section>
</template>
