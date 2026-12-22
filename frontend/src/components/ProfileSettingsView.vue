<script setup>
import { computed, reactive, ref } from 'vue'
import {
  Activity,
  Award,
  Bell,
  Check,
  Code2,
  Download,
  Share2,
  ShieldCheck,
  SlidersHorizontal,
  Sparkles,
  User,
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
  verifications: {
    type: Array,
    required: true,
  },
  initialTab: {
    type: String,
    default: 'profile',
  },
})

const emit = defineEmits(['save-profile'])

const tab = ref(props.initialTab)
const savedBanner = ref('')

const draft = reactive({
  name: props.profile.name || 'DailyTribe Member',
  username: props.profile.username || 'challenger',
  bio: props.profile.bio || 'Building calm, verifiable daily habits.',
  timezone: props.profile.timezone || 'UTC',
  githubConnected: Boolean(props.profile.githubConnected),
  stravaConnected: Boolean(props.profile.stravaConnected),
  googleConnected: Boolean(props.profile.googleConnected),
  xConnected: Boolean(props.profile.xConnected),
  linkedinConnected: Boolean(props.profile.linkedinConnected),
  instagramConnected: Boolean(props.profile.instagramConnected),
  tiktokConnected: Boolean(props.profile.tiktokConnected),
  autoShareSocial: Boolean(props.profile.autoShareSocial),
  dailyReminder: props.profile.dailyReminder ?? true,
  publicProfile: props.profile.publicProfile ?? false,
})

const totalEntries = computed(() =>
  props.pacts.reduce((sum, p) => sum + (p.entries?.length || 0), 0)
)

const anySocialConnected = computed(
  () =>
    draft.xConnected ||
    draft.linkedinConnected ||
    draft.instagramConnected ||
    draft.tiktokConnected
)

const badges = computed(() => [
  { name: 'First Pact', unlocked: props.pacts.length >= 1, desc: 'Created your first daily pact' },
  { name: 'Proof Keeper', unlocked: props.verifications.length >= 1, desc: 'Logged a verified proof check-in' },
  { name: '7-Day Momentum', unlocked: totalEntries.value >= 7, desc: 'Completed 7 total check-ins' },
  { name: 'Connected Builder', unlocked: draft.githubConnected || draft.stravaConnected || anySocialConnected.value, desc: 'Linked a verification or social account' },
])

function saveChanges() {
  emit('save-profile', { ...draft })
  savedBanner.value = 'Profile and preferences saved on this device.'
  setTimeout(() => {
    savedBanner.value = ''
  }, 3000)
}

function exportLocalData() {
  const payload = JSON.stringify(
    { profile: draft, pacts: props.pacts, verifications: props.verifications },
    null,
    2
  )
  const blob = new Blob([payload], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'dailytribe-export.json'
  a.click()
  URL.revokeObjectURL(url)
}
</script>

<template>
  <section class="section narrow app-view" aria-labelledby="profile-title">
    <nav class="app-subnav" aria-label="Workspace navigation">
      <a href="#/dashboard">Dashboard</a>
      <a href="#/verify">Verification Center</a>
      <a href="#/leaderboard">Leaderboard</a>
      <a href="#/profile" class="active">Profile &amp; Settings</a>
    </nav>

    <div class="profile-hero-card">
      <div class="avatar-badge">
        <img v-if="profile.avatarUrl" :src="profile.avatarUrl" alt="Profile picture" class="avatar-img" />
        <template v-else>{{ (draft.name || 'D').slice(0, 1).toUpperCase() }}</template>
      </div>
      <div>
        <p class="eyebrow"><span class="dot" aria-hidden="true"></span> @{{ draft.username }}</p>
        <h1 id="profile-title">{{ draft.name }}</h1>
        <p class="intro">{{ draft.bio }}</p>
      </div>
    </div>

    <div class="auth-tabs profile-tabs" role="tablist">
      <button type="button" role="tab" :aria-selected="tab === 'profile'" class="auth-tab" :class="{ active: tab === 'profile' }" @click="tab = 'profile'">
        <User aria-hidden="true" /> Profile &amp; Badges
      </button>
      <button type="button" role="tab" :aria-selected="tab === 'settings'" class="auth-tab" :class="{ active: tab === 'settings' }" @click="tab = 'settings'">
        <SlidersHorizontal aria-hidden="true" /> Integrations &amp; Social
      </button>
    </div>

    <Transition name="fade-slide">
      <div v-if="savedBanner" class="auth-banner success" role="status">
        <Check aria-hidden="true" />
        <span>{{ savedBanner }}</span>
      </div>
    </Transition>

    <Transition name="auth-swap" mode="out-in">
      <div v-if="tab === 'profile'" key="profile-tab" class="profile-stack">
        <div class="badge-grid">
          <article v-for="b in badges" :key="b.name" class="badge-card" :class="{ unlocked: b.unlocked }">
            <Award aria-hidden="true" />
            <strong>{{ b.name }}</strong>
            <small>{{ b.desc }}</small>
          </article>
        </div>

        <form class="panel" @submit.prevent="saveChanges">
          <label>Display Name <input v-model="draft.name" maxlength="50" required /></label>
          <label>Username <input v-model="draft.username" maxlength="40" required /></label>
          <label>Bio <textarea v-model="draft.bio" maxlength="200"></textarea></label>
          <button type="submit" class="button dark">Save Profile</button>
        </form>
      </div>

      <div v-else key="settings-tab" class="profile-stack">
        <div class="panel">
          <h3>Read-Only Verification Sources</h3>
          <p>Verify habits automatically—DailyTribe never pushes code or alters your workouts.</p>

          <div class="integration-row">
            <div><Code2 aria-hidden="true" /> <strong>GitHub</strong><small>Read-only commit &amp; PR checks</small></div>
            <button type="button" class="button compact" :class="draft.githubConnected ? 'lime' : 'dark'" @click="draft.githubConnected = !draft.githubConnected; saveChanges()">
              {{ draft.githubConnected ? 'Connected' : 'Connect' }}
            </button>
          </div>

          <div class="integration-row">
            <div><Activity aria-hidden="true" /> <strong>Strava</strong><small>Read-only run &amp; workout sync</small></div>
            <button type="button" class="button compact" :class="draft.stravaConnected ? 'lime' : 'dark'" @click="draft.stravaConnected = !draft.stravaConnected; saveChanges()">
              {{ draft.stravaConnected ? 'Connected' : 'Connect' }}
            </button>
          </div>

          <div class="integration-row">
            <div><ShieldCheck aria-hidden="true" /> <strong>Google Account</strong><small>Single sign-on</small></div>
            <button type="button" class="button compact" :class="draft.googleConnected ? 'lime' : 'dark'" @click="draft.googleConnected = !draft.googleConnected; saveChanges()">
              {{ draft.googleConnected ? 'Connected' : 'Connect' }}
            </button>
          </div>
        </div>

        <div class="panel">
          <h3><Share2 aria-hidden="true" /> Social Visibility Accounts</h3>
          <p>Connect your social handles so verified wins can publish or generate drafts to grow your visibility.</p>

          <div class="integration-row">
            <div><strong>X (Twitter)</strong><small>Share #buildinpublic &amp; coding streaks</small></div>
            <button type="button" class="button compact" :class="draft.xConnected ? 'lime' : 'dark'" @click="draft.xConnected = !draft.xConnected; saveChanges()">
              {{ draft.xConnected ? 'Connected' : 'Connect' }}
            </button>
          </div>

          <div class="integration-row">
            <div><strong>LinkedIn</strong><small>Share milestones, reading &amp; speaking growth</small></div>
            <button type="button" class="button compact" :class="draft.linkedinConnected ? 'lime' : 'dark'" @click="draft.linkedinConnected = !draft.linkedinConnected; saveChanges()">
              {{ draft.linkedinConnected ? 'Connected' : 'Connect' }}
            </button>
          </div>

          <div class="integration-row">
            <div><strong>Instagram</strong><small>Share gym, running, cooking &amp; photo reels</small></div>
            <button type="button" class="button compact" :class="draft.instagramConnected ? 'lime' : 'dark'" @click="draft.instagramConnected = !draft.instagramConnected; saveChanges()">
              {{ draft.instagramConnected ? 'Connected' : 'Connect' }}
            </button>
          </div>

          <div class="integration-row">
            <div><strong>TikTok</strong><small>Publish camera recordings (music, cooking, gym, speaking)</small></div>
            <button type="button" class="button compact" :class="draft.tiktokConnected ? 'lime' : 'dark'" @click="draft.tiktokConnected = !draft.tiktokConnected; saveChanges()">
              {{ draft.tiktokConnected ? 'Connected' : 'Connect' }}
            </button>
          </div>

          <label class="auth-checkbox">
            <input v-model="draft.autoShareSocial" type="checkbox" @change="saveChanges" />
            <span><Sparkles aria-hidden="true" /> Auto-share verified check-ins (off = review draft before posting)</span>
          </label>
        </div>

        <div class="panel">
          <h3>Notifications &amp; Privacy</h3>
          <label class="auth-checkbox">
            <input v-model="draft.dailyReminder" type="checkbox" @change="saveChanges" />
            <span><Bell aria-hidden="true" /> Daily check-in reminder notification</span>
          </label>
          <label class="auth-checkbox">
            <input v-model="draft.publicProfile" type="checkbox" @change="saveChanges" />
            <span>Show my verified streak on public tribe leaderboards</span>
          </label>
          <button type="button" class="social-btn" @click="exportLocalData">
            <Download aria-hidden="true" /> Export my pacts &amp; proofs (JSON)
          </button>
        </div>
      </div>
    </Transition>
  </section>
</template>
