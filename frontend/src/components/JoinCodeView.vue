<script setup>
import { computed, ref } from 'vue'
import confetti from 'canvas-confetti'
import {
  ArrowRight,
  Check,
  KeyRound,
  Lock,
  ShieldCheck,
  Sparkles,
  Users,
} from '@lucide/vue'

const props = defineProps({
  joinedSlugs: {
    type: Array,
    required: true,
  },
})

const emit = defineEmits(['join-tribe'])

const catalog = [
  {
    code: 'BUILD30',
    slug: 'builders',
    name: 'Coders Collective',
    org: 'DailyTribe Open',
    visibility: 'Public Tribe',
    goal: 'Ship one small change',
    days: 30,
    members: 42,
    proof: 'GitHub Commit',
  },
  {
    code: 'MILES14',
    slug: 'runners',
    name: 'Morning Miles',
    org: 'DailyTribe Open',
    visibility: 'Public Tribe',
    goal: 'Get outside for a run',
    days: 14,
    members: 28,
    proof: 'Strava GPS',
  },
  {
    code: 'READ21',
    slug: 'readers',
    name: 'The Reading Room',
    org: 'DailyTribe Open',
    visibility: 'Public Tribe',
    goal: 'Read ten pages',
    days: 21,
    members: 15,
    proof: 'Photo / Note',
  },
  {
    code: 'ACME14',
    slug: 'acme-sprint',
    name: '14-Day Ship & Docs Sprint',
    org: 'Acme Engineering',
    visibility: 'Private Team Cohort',
    goal: 'Ship one PR review or small refactor daily',
    days: 14,
    members: 64,
    proof: 'GitHub Commit',
  },
  {
    code: 'CAMPUS21',
    slug: 'campus-dev',
    name: '21-Day Fall Builder Cohort',
    org: 'Campus Dev Club',
    visibility: 'Members Only',
    goal: 'Complete one daily coding session',
    days: 21,
    members: 148,
    proof: 'GitHub + Notes',
  },
]

const codeInput = ref('ACME14')
const joinedCohort = ref(null)
const error = ref('')

const normalized = computed(() => codeInput.value.trim().toUpperCase())
const matched = computed(() => catalog.find((c) => c.code === normalized.value) || null)
const alreadyJoined = computed(
  () => Boolean(matched.value && props.joinedSlugs.includes(matched.value.slug))
)

function pickCode(code) {
  codeInput.value = code
  error.value = ''
  joinedCohort.value = null
}

function joinWithCode() {
  error.value = ''
  if (!matched.value) {
    error.value = 'No cohort matched that code. Try BUILD30, MILES14, READ21, ACME14, or CAMPUS21.'
    return
  }

  emit('join-tribe', matched.value.slug)
  joinedCohort.value = matched.value

  if (!window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    confetti({
      particleCount: 60,
      spread: 70,
      origin: { y: 0.65 },
      colors: ['#d9f36b', '#142a22', '#7261bc', '#f5c5ab'],
    })
  }
}
</script>

<template>
  <section class="section app-view join-shell" aria-labelledby="join-title">
    <div class="join-grid">
      <div class="join-card">
        <p class="eyebrow"><span class="dot" aria-hidden="true"></span> Invite Access</p>
        <h1 id="join-title">Join with a code.</h1>
        <p class="intro">
          Enter the code shared by a friend, campus club, or engineering team to preview and join their cohort—zero deposit required.
        </p>

        <form class="join-form" @submit.prevent="joinWithCode">
          <label for="invite-code-input">Invite Code</label>
          <div class="input-wrap">
            <KeyRound class="field-icon" aria-hidden="true" />
            <input
              id="invite-code-input"
              v-model="codeInput"
              type="text"
              maxlength="16"
              placeholder="e.g. ACME14"
              class="join-input"
            />
          </div>

          <div class="join-quick-codes" aria-label="Try a sample invite code">
            <small>Try a sample:</small>
            <button
              v-for="item in catalog"
              :key="item.code"
              type="button"
              class="filter-pill"
              :class="{ active: normalized === item.code }"
              @click="pickCode(item.code)"
            >
              {{ item.code }}
            </button>
          </div>

          <Transition name="fade-slide">
            <div v-if="error" class="auth-banner error" role="alert">
              <span>{{ error }}</span>
            </div>
          </Transition>

          <Transition name="fade-slide">
            <div v-if="joinedCohort" class="auth-banner success" role="status">
              <Check aria-hidden="true" />
              <div>
                <strong>Joined {{ joinedCohort.name }}!</strong>
                <p>Added to your local workspace on this device.</p>
                <a href="#/dashboard" class="textlink">Open your dashboard →</a>
              </div>
            </div>
          </Transition>

          <button type="submit" class="button dark auth-submit">
            <Check v-if="alreadyJoined" aria-hidden="true" />
            <span>{{ alreadyJoined ? 'Already Joined (Open Confirmation)' : 'Join Cohort' }}</span>
            <ArrowRight aria-hidden="true" />
          </button>
        </form>

        <p class="auth-guest">
          Organizing a cohort?
          <a href="#/organizations" class="inline-link">See DailyTribe for Organizations →</a>
        </p>
      </div>

      <aside class="join-preview-col" aria-label="Matched cohort preview">
        <Transition name="auth-swap" mode="out-in">
          <div v-if="matched" :key="matched.code" class="join-preview-card">
            <div class="join-preview-top">
              <span class="auth-pill"><Sparkles aria-hidden="true" /> {{ matched.org }}</span>
              <span class="join-vis-badge"><Lock aria-hidden="true" /> {{ matched.visibility }}</span>
            </div>
            <h2>{{ matched.name }}</h2>
            <p class="join-goal">{{ matched.goal }}</p>

            <dl class="rule-table">
              <div><dt>Duration</dt><dd>{{ matched.days }} check-ins</dd></div>
              <div><dt>Verification</dt><dd>{{ matched.proof }}</dd></div>
              <div><dt>Active members</dt><dd><Users aria-hidden="true" /> {{ matched.members }}</dd></div>
              <div><dt>Deposit</dt><dd>$0 — Zero financial gamble</dd></div>
            </dl>

            <p class="join-privacy-note">
              <ShieldCheck aria-hidden="true" /> Only the check-ins you choose to share are visible to this cohort.
            </p>
          </div>

          <div v-else key="empty" class="join-preview-empty">
            <KeyRound aria-hidden="true" />
            <h2>Waiting for a valid code</h2>
            <p>Type an invite code or tap one of the sample pills to inspect its rules before joining.</p>
          </div>
        </Transition>
      </aside>
    </div>
  </section>
</template>
