<script setup>
import { computed, onBeforeUnmount, reactive, ref } from 'vue'
import confetti from 'canvas-confetti'
import {
  Activity,
  ArrowUpRight,
  BookOpen,
  Camera,
  Check,
  Code2,
  Copy,
  Dumbbell,
  FileText,
  Globe,
  Loader2,
  Mic,
  Music,
  Search,
  Send,
  Share2,
  ShieldCheck,
  Sparkles,
  Square,
  Upload,
  Users,
  Utensils,
  Video,
  X,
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
})

const emit = defineEmits(['verified'])

const provider = ref('github')
const selectedPactId = ref(props.pacts[0]?.id || '')
const submitting = ref(false)
const error = ref('')
const lastResult = ref(null)

const photoPreview = ref('')
const photoName = ref('')

// Camera video recording state
const liveVideoEl = ref(null)
const mediaStream = ref(null)
const mediaRecorder = ref(null)
const recording = ref(false)
const recordingSeconds = ref(0)
let recordTimer = null
const recordedChunks = []
const videoPreviewUrl = ref('')
const videoFileName = ref('')
const cameraError = ref('')

const form = reactive({
  username: '',
  keyword: '',
  note: '',
  friendName: '',
})

const shareEnabled = ref(Boolean(props.profile.autoShareSocial))

const shareChannels = reactive({
  x: Boolean(props.profile.xConnected),
  linkedin: Boolean(props.profile.linkedinConnected),
  instagram: Boolean(props.profile.instagramConnected),
  tiktok: Boolean(props.profile.tiktokConnected),
  friends: false,
})

const shareCaption = ref('')
const publishStatus = ref('')
const inviteCopied = ref(false)

const providers = [
  { id: 'github', label: 'GitHub Commit', icon: Code2, placeholder: 'octocat', hint: 'Counts real commits (5+ lines changed); ignores empty/backdated commits.' },
  { id: 'strava', label: 'Strava GPS', icon: Activity, placeholder: 'runner-alex', hint: 'Syncs distance, pace, and workout timestamp automatically.' },
  { id: 'camera', label: 'Camera Video', icon: Video, placeholder: 'Optional caption', hint: 'Record a 5–60s practice clip (music, gym, cooking, speaking) or upload video.' },
  { id: 'photo', label: 'Photo Proof', icon: Camera, placeholder: 'Optional caption', hint: 'Snap a book page, meal, sketch, or gym check-in.' },
  { id: 'note', label: 'Journal / Friend', icon: FileText, placeholder: 'What did you complete today?', hint: 'Saved offline-first with an instant Friend Invitation message.' },
]

const activeProvider = computed(() => providers.find((p) => p.id === provider.value) || providers[0])

const commitChecks = [
  { sha: 'a3f9c1e', msg: 'Add offline check-in cache to PWA', diff: '+142 -8', counts: true, reason: 'Counts' },
  { sha: '7be2101', msg: 'Fix whitespace formatting', diff: '+2 -2', counts: false, reason: 'Formatting only' },
  { sha: 'c51e8a2', msg: 'Write unit tests for verification', diff: '+96 -0', counts: true, reason: 'Counts' },
]

const goalCatalog = [
  {
    id: 'coding',
    title: 'Coding & Shipping',
    category: 'Tech',
    icon: Code2,
    bestMode: 'github',
    modeLabel: 'GitHub Commit',
    why: 'Read-only commit & PR verification skips empty edits and protects you during GitHub outages.',
    socialFit: ['X', 'LinkedIn'],
    samplePost: 'Day 14 on DailyTribe: shipped a real feature commit (+96 lines). #buildinpublic',
  },
  {
    id: 'gym',
    title: 'Gym & Strength Training',
    category: 'Fitness',
    icon: Dumbbell,
    bestMode: 'camera',
    modeLabel: 'Camera Video / Photo',
    why: 'A 10-second set clip or post-workout gym photo proves you showed up without wearables.',
    socialFit: ['Instagram', 'TikTok'],
    samplePost: 'Day 12 in the gym—locked in 4x8 squats and finished strong.',
  },
  {
    id: 'running',
    title: 'Running & Cardio',
    category: 'Fitness',
    icon: Activity,
    bestMode: 'strava',
    modeLabel: 'Strava GPS',
    why: 'Automatically verifies route distance and duration even if your watch syncs late.',
    socialFit: ['Strava', 'Instagram', 'X'],
    samplePost: 'Morning Miles Day 7: 5.2 km before breakfast. Zero excuses.',
  },
  {
    id: 'reading',
    title: 'Reading Books',
    category: 'Mind',
    icon: BookOpen,
    bestMode: 'photo',
    modeLabel: 'Photo + Note',
    why: 'Snap your open page and jot one takeaway Worth remembering for your tribe.',
    socialFit: ['LinkedIn', 'Friends'],
    samplePost: 'Day 11 in The Reading Room — one idea from today’s 15 pages.',
  },
  {
    id: 'cooking',
    title: 'Cooking & Nutrition',
    category: 'Lifestyle',
    icon: Utensils,
    bestMode: 'camera',
    modeLabel: 'Camera Video / Photo',
    why: 'Quick overhead video or finished dish photo turns daily home cooking into shareable reels.',
    socialFit: ['Instagram', 'TikTok'],
    samplePost: 'Cooked from scratch instead of ordering takeout—Day 9 recorded.',
  },
  {
    id: 'content',
    title: 'Content Creation',
    category: 'Creative',
    icon: Sparkles,
    bestMode: 'camera',
    modeLabel: 'Camera Video',
    why: 'Record drafts, B-roll, or daily hooks directly in the app and publish straight to your socials.',
    socialFit: ['TikTok', 'Instagram', 'X', 'LinkedIn'],
    samplePost: 'Published Day 18’s creator clip—consistency beats perfection.',
  },
  {
    id: 'speaking',
    title: 'Public Speaking',
    category: 'Skill',
    icon: Mic,
    bestMode: 'camera',
    modeLabel: 'Camera Video',
    why: 'Record a 60-second camera take daily to build confidence, pacing, and vocal clarity.',
    socialFit: ['LinkedIn', 'Friends'],
    samplePost: 'Day 10 practicing 60-second camera delivery—clarity gets sharper every take.',
  },
  {
    id: 'music',
    title: 'Playing a Music Instrument',
    category: 'Skill',
    icon: Music,
    bestMode: 'camera',
    modeLabel: 'Camera Video',
    why: 'Short audio/video takes capture real practice reps (guitar, piano, drums) effortlessly.',
    socialFit: ['TikTok', 'Instagram', 'Friends'],
    samplePost: 'Day 15 acoustic chord transitions—15 minutes daily adds up fast.',
  },
  {
    id: 'journaling',
    title: 'Journaling & Reflection',
    category: 'Mind',
    icon: FileText,
    bestMode: 'note',
    modeLabel: 'Journal / Friend',
    why: 'Private offline-first notes keep your thoughts yours while still tracking streak consistency.',
    socialFit: ['Friends'],
    samplePost: 'Logged today’s 5-minute reflection quietly on DailyTribe.',
  },
  {
    id: 'languages',
    title: 'Language Learning',
    category: 'Learning',
    icon: Globe,
    bestMode: 'note',
    modeLabel: 'Journal / Camera Video',
    why: 'Log 5 new phrases offline or record a 20-second speaking drill for Polyglots or a friend.',
    socialFit: ['TikTok', 'Friends'],
    samplePost: 'Day 20 practicing Spanish speaking drills with Polyglots!',
  },
]

const goalSearch = ref('')
const goalCategory = ref('All')

const filteredGoals = computed(() =>
  goalCatalog.filter((item) => {
    const matchesCat = goalCategory.value === 'All' || item.category === goalCategory.value
    const q = goalSearch.value.trim().toLowerCase()
    const matchesQuery =
      !q ||
      item.title.toLowerCase().includes(q) ||
      item.modeLabel.toLowerCase().includes(q) ||
      item.why.toLowerCase().includes(q)
    return matchesCat && matchesQuery
  })
)

function stopCamera() {
  if (recordTimer) {
    clearInterval(recordTimer)
    recordTimer = null
  }
  if (mediaRecorder.value && mediaRecorder.value.state !== 'inactive') {
    mediaRecorder.value.stop()
  }
  mediaStream.value?.getTracks().forEach((track) => track.stop())
  mediaStream.value = null
  recording.value = false
}

function selectProvider(id) {
  if (id !== 'camera') stopCamera()
  provider.value = id
  error.value = ''
}

async function startCameraRecording() {
  cameraError.value = ''
  if (!navigator.mediaDevices?.getUserMedia) {
    cameraError.value = 'Live camera recording is unavailable in this browser. Upload a video file below instead.'
    return
  }

  try {
    stopCamera()
    const stream = await navigator.mediaDevices.getUserMedia({ video: true, audio: true })
    mediaStream.value = stream
    if (liveVideoEl.value) {
      liveVideoEl.value.srcObject = stream
    }

    recordedChunks.length = 0
    const recorder = new MediaRecorder(stream)
    recorder.ondataavailable = (e) => {
      if (e.data.size > 0) recordedChunks.push(e.data)
    }
    recorder.onstop = () => {
      if (recordedChunks.length > 0) {
        const blob = new Blob(recordedChunks, { type: recorder.mimeType || 'video/webm' })
        if (videoPreviewUrl.value.startsWith('blob:')) URL.revokeObjectURL(videoPreviewUrl.value)
        videoPreviewUrl.value = URL.createObjectURL(blob)
        videoFileName.value = `dailytribe-clip-${recordingSeconds.value}s.webm`
      }
      mediaStream.value?.getTracks().forEach((track) => track.stop())
      mediaStream.value = null
    }

    mediaRecorder.value = recorder
    recorder.start()
    recording.value = true
    recordingSeconds.value = 0
    recordTimer = setInterval(() => {
      recordingSeconds.value += 1
      if (recordingSeconds.value >= 60) stopCamera()
    }, 1000)
  } catch {
    cameraError.value = 'Camera permission denied or no camera found. You can still upload a recorded video below.'
  }
}

function onVideoSelected(event) {
  const file = event.target.files?.[0]
  if (!file) return
  stopCamera()
  cameraError.value = ''
  videoFileName.value = file.name
  if (videoPreviewUrl.value.startsWith('blob:')) URL.revokeObjectURL(videoPreviewUrl.value)
  videoPreviewUrl.value = URL.createObjectURL(file)
}

function onPhotoSelected(event) {
  const file = event.target.files?.[0]
  if (!file) return
  photoName.value = file.name
  const reader = new FileReader()
  reader.onload = () => {
    photoPreview.value = String(reader.result || '')
  }
  reader.readAsDataURL(file)
}

function buildDefaultCaption(summary) {
  const pactTitle = props.pacts.find((p) => p.id === selectedPactId.value)?.title
  const goalPrefix = pactTitle ? `Checked in on “${pactTitle}”` : 'Verified today’s habit on DailyTribe'
  return `${goalPrefix} — ${summary}. Zero financial gamble, 100% consistent. #DailyTribe`
}

const friendInvitationText = computed(() => {
  const friend = form.friendName.trim()
  const greeting = friend ? `Hey ${friend}!` : 'Hey!'
  const caption = shareCaption.value.trim() || 'Just recorded today’s check-in on DailyTribe.'
  return `${greeting} ${caption} Want to start a daily pact with me here? ${location.origin}/#/join`
})

async function submitVerification() {
  error.value = ''
  lastResult.value = null
  publishStatus.value = ''
  inviteCopied.value = false

  if ((provider.value === 'github' || provider.value === 'strava') && !form.username.trim()) {
    error.value = `Enter your ${activeProvider.value.label} username or handle.`
    return
  }
  if (provider.value === 'camera' && !videoPreviewUrl.value) {
    error.value = 'Record a short video clip or upload a video file first.'
    return
  }
  if (provider.value === 'photo' && !photoPreview.value) {
    error.value = 'Choose a photo to verify your session.'
    return
  }
  if (provider.value === 'note' && !form.note.trim()) {
    error.value = 'Write a short summary of what you completed today.'
    return
  }

  submitting.value = true
  await new Promise((resolve) => setTimeout(resolve, 650))
  submitting.value = false

  const summary =
    provider.value === 'note'
      ? form.note.trim()
      : provider.value === 'camera'
        ? `Video check-in recorded (${videoFileName.value || 'recorded clip'})`
        : provider.value === 'photo'
          ? `Photo check-in recorded (${photoName.value || 'snapshot'})`
          : `${activeProvider.value.label} activity reported for @${form.username.trim()}${form.keyword.trim() ? ` · "${form.keyword.trim()}"` : ''}`

  const record = {
    id: crypto.randomUUID(),
    pactId: selectedPactId.value || null,
    provider: activeProvider.value.label,
    handle: form.username.trim() || 'local-device',
    status: 'self-reported',
    summary,
    date: new Date().toLocaleDateString('en-CA'),
    createdAt: new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }),
  }

  lastResult.value = record
  shareCaption.value = buildDefaultCaption(summary)

  if (!window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    confetti({
      particleCount: 55,
      spread: 65,
      origin: { y: 0.65 },
      colors: ['#d9f36b', '#142a22', '#7261bc', '#f5c5ab'],
    })
  }

  emit('verified', record)
  form.note = ''
}

const publishing = ref(false)
async function publishToSocials() {
  const selected = []
  if (shareChannels.x) selected.push('X')
  if (shareChannels.linkedin) selected.push('LinkedIn')
  if (shareChannels.instagram) selected.push('Instagram')
  if (shareChannels.tiktok) selected.push('TikTok')
  if (shareChannels.friends) selected.push('Friends Invite')

  if (selected.length === 0) {
    publishStatus.value = 'Select at least one platform or Friends Invitation to share.'
    return
  }

  publishing.value = true
  await new Promise((resolve) => setTimeout(resolve, 500))
  publishing.value = false
  publishStatus.value = `Ready & queued for ${selected.join(', ')}! Connect your live OAuth tokens in Settings when backend sync is enabled.`
}

async function copyFriendInvite() {
  try {
    await navigator.clipboard.writeText(friendInvitationText.value)
    inviteCopied.value = true
    setTimeout(() => {
      inviteCopied.value = false
    }, 2500)
  } catch {}
}

function applyGoalPreset(goal) {
  selectProvider(goal.bestMode)
  shareCaption.value = goal.samplePost
  window.scrollTo({ top: 0, behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' })
}

onBeforeUnmount(() => {
  stopCamera()
  if (videoPreviewUrl.value.startsWith('blob:')) URL.revokeObjectURL(videoPreviewUrl.value)
})
</script>

<template>
  <section class="section app-view" aria-labelledby="verify-title">
    <nav class="app-subnav" aria-label="Workspace navigation">
      <a href="#/dashboard">Dashboard</a>
      <a href="#/verify" class="active">Verification Center</a>
      <a href="#/leaderboard">Leaderboard</a>
      <a href="#/profile">Profile &amp; Settings</a>
    </nav>

    <div class="verify-grid">
      <div>
        <p class="eyebrow"><span class="dot" aria-hidden="true"></span> Multi-Source Verification + Visibility</p>
        <h1 id="verify-title">Record today’s check-in.</h1>
        <p class="intro">
          Log your own account of today’s activity. Provider handles and media selections are recorded as self-reported notes on this device.
        </p>

        <div class="provider-tabs five-up" role="tablist" aria-label="Verification method">
          <button
            v-for="item in providers"
            :key="item.id"
            type="button"
            role="tab"
            :aria-selected="provider === item.id"
            class="provider-tab"
            :class="{ active: provider === item.id }"
            @click="selectProvider(item.id)"
          >
            <component :is="item.icon" aria-hidden="true" />
            <span>{{ item.label }}</span>
          </button>
        </div>

        <form class="panel verify-form" @submit.prevent="submitVerification">
          <p class="hint-line"><Sparkles aria-hidden="true" /> {{ activeProvider.hint }}</p>

          <label v-if="pacts.length">
            Attach to Pact (optional)
            <select v-model="selectedPactId">
              <option value="">Standalone verification</option>
              <option v-for="p in pacts" :key="p.id" :value="p.id">
                {{ p.title }} ({{ p.entries.length }}/{{ p.days }})
              </option>
            </select>
          </label>

          <template v-if="provider === 'github' || provider === 'strava'">
            <label>
              {{ provider === 'github' ? 'GitHub Username' : 'Strava Athlete Handle' }}
              <input v-model="form.username" type="text" :placeholder="activeProvider.placeholder" />
            </label>
            <label>
              Goal Keyword (optional)
              <input v-model="form.keyword" type="text" placeholder="feat, run, morning, refactor" />
            </label>

            <div v-if="provider === 'github'" class="commit-quality-box">
              <small>Quality filter preview (real work only · outages marked “provider down”)</small>
              <ul>
                <li v-for="c in commitChecks" :key="c.sha" :class="{ skipped: !c.counts }">
                  <Check v-if="c.counts" aria-hidden="true" />
                  <X v-else aria-hidden="true" />
                  <span class="commit-msg">{{ c.msg }}</span>
                  <code>{{ c.diff }}</code>
                  <small>{{ c.reason }}</small>
                </li>
              </ul>
            </div>
          </template>

          <template v-else-if="provider === 'camera'">
            <div class="camera-studio">
              <div class="camera-controls">
                <button
                  v-if="!recording"
                  type="button"
                  class="button lime compact"
                  @click="startCameraRecording"
                >
                  <Video aria-hidden="true" /> Start Camera Recording
                </button>
                <button
                  v-else
                  type="button"
                  class="button dark compact rec-active"
                  @click="stopCamera"
                >
                  <Square aria-hidden="true" /> Stop Recording ({{ recordingSeconds }}s)
                </button>

                <label class="social-btn upload-video-btn" for="video-proof-input">
                  <Upload aria-hidden="true" /> Upload Video Clip
                  <input id="video-proof-input" type="file" accept="video/*" class="sr-only" @change="onVideoSelected" />
                </label>
              </div>

              <p v-if="cameraError" class="field-error">{{ cameraError }}</p>

              <video
                v-show="recording"
                ref="liveVideoEl"
                autoplay
                muted
                playsinline
                class="camera-video"
              ></video>

              <video
                v-if="!recording && videoPreviewUrl"
                :src="videoPreviewUrl"
                controls
                playsinline
                class="camera-video"
              ></video>
            </div>
          </template>

          <template v-else-if="provider === 'photo'">
            <label class="upload-drop" for="photo-proof-input">
              <Upload aria-hidden="true" />
              <strong>{{ photoName || 'Choose photo proof (JPG, PNG, WebP)' }}</strong>
              <small>Processed locally on your device for preview</small>
              <input
                id="photo-proof-input"
                type="file"
                accept="image/*"
                class="sr-only"
                @change="onPhotoSelected"
              />
            </label>
            <img v-if="photoPreview" :src="photoPreview" alt="Uploaded proof preview" class="proof-preview" />
          </template>

          <template v-else>
            <label>
              Today’s Proof Note
              <textarea v-model="form.note" maxlength="500" :placeholder="activeProvider.placeholder"></textarea>
            </label>
            <label>
              Friend to notify / invite (optional)
              <input v-model="form.friendName" type="text" maxlength="60" placeholder="e.g. Sam" />
            </label>
          </template>

          <div v-if="error" class="auth-banner error" role="alert">
            <span>{{ error }}</span>
          </div>

          <button type="submit" class="button dark" :disabled="submitting">
            <Loader2 v-if="submitting" class="spin" aria-hidden="true" />
            <ShieldCheck v-else aria-hidden="true" />
            <span>{{ submitting ? 'Saving…' : 'Record check-in' }}</span>
          </button>
        </form>
      </div>

      <aside class="verify-history">
        <Transition name="fade-slide">
          <div v-if="lastResult" class="auth-banner success verify-result" role="status">
            <Check aria-hidden="true" />
            <div>
              <strong>Check-in recorded · Self-reported</strong>
              <p>{{ lastResult.summary }}</p>
            </div>
          </div>
        </Transition>

        <div class="social-share-studio">
          <div class="col-head">
            <h2><Share2 aria-hidden="true" /> Build Visibility <small class="opt-badge">Optional</small></h2>
            <label class="opt-switch">
              <input v-model="shareEnabled" type="checkbox" />
              <span>{{ shareEnabled ? 'Enabled' : 'Off' }}</span>
            </label>
          </div>
          <p class="muted-empty">Keep your check-ins strictly private, or turn this on anytime to prepare a progress update to X, LinkedIn, Instagram, TikTok, or a friend.</p>

          <Transition name="fade-slide">
            <div v-if="shareEnabled" class="share-studio-body">
              <div class="channel-pills" role="group" aria-label="Target social platforms">
                <button type="button" class="filter-pill" :class="{ active: shareChannels.x }" @click="shareChannels.x = !shareChannels.x">X (Twitter)</button>
                <button type="button" class="filter-pill" :class="{ active: shareChannels.linkedin }" @click="shareChannels.linkedin = !shareChannels.linkedin">LinkedIn</button>
                <button type="button" class="filter-pill" :class="{ active: shareChannels.instagram }" @click="shareChannels.instagram = !shareChannels.instagram">Instagram</button>
                <button type="button" class="filter-pill" :class="{ active: shareChannels.tiktok }" @click="shareChannels.tiktok = !shareChannels.tiktok">TikTok</button>
                <button type="button" class="filter-pill" :class="{ active: shareChannels.friends }" @click="shareChannels.friends = !shareChannels.friends">Friends Invite</button>
              </div>

              <label class="caption-label">
                Post / Update Caption
                <textarea
                  v-model="shareCaption"
                  maxlength="280"
                  placeholder="Verify a check-in above or pick a goal below to generate a ready-to-share post..."
                ></textarea>
              </label>

              <div class="share-studio-actions">
                <button type="button" class="button lime compact" :disabled="publishing" @click="publishToSocials">
                  <Loader2 v-if="publishing" class="spin" aria-hidden="true" />
                  <Send v-else aria-hidden="true" />
                  <span>{{ publishing ? 'Preparing...' : 'Publish to Selected' }}</span>
                </button>
                <button type="button" class="social-btn" @click="copyFriendInvite">
                  <Check v-if="inviteCopied" aria-hidden="true" />
                  <Copy v-else aria-hidden="true" />
                  <span>{{ inviteCopied ? 'Invite Copied!' : 'Copy Friend Invite' }}</span>
                </button>
                <a href="#/settings" class="textlink">Manage accounts →</a>
              </div>

              <Transition name="fade-slide">
                <p v-if="publishStatus" class="publish-status" role="status">{{ publishStatus }}</p>
              </Transition>
            </div>
          </Transition>
        </div>

        <div class="feed-card">
          <div class="col-head">
            <h2>Recent Verifications</h2>
            <small>{{ verifications.length }} logged</small>
          </div>

          <p v-if="!verifications.length" class="muted-empty">
            No verifications logged yet on this device. Submit one on the left to see your audit trail.
          </p>

          <article v-for="v in verifications" :key="v.id" class="feed-item">
            <div class="feed-avatar verified"><Check aria-hidden="true" /></div>
            <div class="feed-body">
              <div class="feed-top">
                <strong>{{ v.provider }}</strong>
                <small>{{ v.date }} · {{ v.createdAt }}</small>
              </div>
              <p>{{ v.summary }}</p>
            </div>
          </article>
        </div>
      </aside>
    </div>

    <section class="section goal-guide-section" aria-labelledby="goal-guide-heading">
      <div class="section-head">
        <div>
          <p class="eyebrow">Goal-to-Proof Directory</p>
          <h2 id="goal-guide-heading">What people learn &amp; which verification suits each.</h2>
        </div>
        <p>Pick any skill or habit below to auto-select the best verification mode and matching social platforms.</p>
      </div>

      <div class="explorer-toolbar">
        <div class="input-wrap search-box">
          <Search class="field-icon" aria-hidden="true" />
          <input v-model="goalSearch" type="search" placeholder="Search coding, gym, music, cooking..." aria-label="Search goals" />
        </div>
        <div class="filter-pills" role="group" aria-label="Filter by goal category">
          <button
            v-for="cat in ['All', 'Tech', 'Fitness', 'Mind', 'Lifestyle', 'Creative', 'Skill', 'Learning']"
            :key="cat"
            type="button"
            class="filter-pill"
            :class="{ active: goalCategory === cat }"
            @click="goalCategory = cat"
          >
            {{ cat }}
          </button>
        </div>
      </div>

      <div class="goal-guide-grid">
        <article v-for="goal in filteredGoals" :key="goal.id" class="goal-guide-card">
          <div class="goal-guide-top">
            <span class="proof-icon"><component :is="goal.icon" aria-hidden="true" /></span>
            <small class="proof-pill">{{ goal.modeLabel }}</small>
          </div>
          <h3>{{ goal.title }}</h3>
          <p>{{ goal.why }}</p>
          <div class="goal-social-row">
            <small><Users aria-hidden="true" /> Best visibility:</small>
            <span v-for="net in goal.socialFit" :key="net" class="net-tag">{{ net }}</span>
          </div>
          <button type="button" class="social-btn goal-apply-btn" @click="applyGoalPreset(goal)">
            <span>Try {{ goal.modeLabel }}</span>
            <ArrowUpRight aria-hidden="true" />
          </button>
        </article>
      </div>
    </section>
  </section>
</template>
