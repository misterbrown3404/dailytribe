<script setup>
import { computed, reactive, ref, watch } from 'vue'
import { Camera, Check, Flame, Plus, Send, Sparkles, X } from '@lucide/vue'

const props = defineProps({
  open: {
    type: Boolean,
    default: false,
  },
  pacts: {
    type: Array,
    default: () => [],
  },
  profile: {
    type: Object,
    default: () => ({}),
  },
})

const emit = defineEmits(['close', 'publish'])

const proofModes = [
  'Daily Note',
  'Camera Photo',
  'GitHub Commit',
  'Strava Activity',
]

const draft = reactive({
  pactId: '',
  provider: 'Daily Note',
  summary: '',
  shareX: false,
  shareLinkedin: false,
  shareInstagram: false,
  shareTiktok: false,
  photoDataUrl: '',
})

const posted = ref(false)
const fileInput = ref(null)

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      posted.value = false
      draft.pactId = props.pacts[0]?.id || ''
      draft.provider = props.pacts[0]?.proofMethod || 'Daily Note'
      draft.summary = ''
      draft.photoDataUrl = ''
      draft.shareX = Boolean(props.profile?.autoShareSocial && props.profile?.xConnected)
      draft.shareLinkedin = Boolean(props.profile?.autoShareSocial && props.profile?.linkedinConnected)
      draft.shareInstagram = Boolean(props.profile?.autoShareSocial && props.profile?.instagramConnected)
      draft.shareTiktok = Boolean(props.profile?.autoShareSocial && props.profile?.tiktokConnected)
    }
  }
)

const selectedPact = computed(() =>
  props.pacts.find((p) => p.id === draft.pactId) || null
)

function pickPhoto(event) {
  const file = event.target.files?.[0]
  if (!file || !file.type.startsWith('image/')) return
  const reader = new FileReader()
  reader.onload = () => {
    draft.photoDataUrl = String(reader.result || '')
    draft.provider = 'Camera Photo'
  }
  reader.readAsDataURL(file)
}

function submitPost() {
  if (!draft.summary.trim()) return

  const targets = [
    draft.shareX && 'X',
    draft.shareLinkedin && 'LinkedIn',
    draft.shareInstagram && 'Instagram',
    draft.shareTiktok && 'TikTok',
  ].filter(Boolean)

  emit('publish', {
    id: crypto.randomUUID(),
    pactId: draft.pactId || null,
    provider: draft.provider,
    summary: draft.summary.trim(),
    date: new Date().toLocaleDateString('en-CA'),
    photoDataUrl: draft.photoDataUrl,
    shareTargets: targets,
  })

  posted.value = true
  setTimeout(() => {
    emit('close')
  }, 680)
}

function goToRoute(hash) {
  emit('close')
  location.hash = hash
}
</script>

<template>
  <Transition name="sheet-fade">
    <div
      v-if="open"
      class="post-modal-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="composer-title"
      @click.self="emit('close')"
    >
      <div class="post-modal-sheet">
        <div class="post-modal-handle" aria-hidden="true"></div>

        <div class="post-modal-head">
          <div>
            <p class="eyebrow"><span class="dot" aria-hidden="true"></span> New check-in post</p>
            <h2 id="composer-title">Share today’s progress</h2>
          </div>
          <button type="button" class="post-close-btn" aria-label="Close composer" @click="emit('close')">
            <X aria-hidden="true" />
          </button>
        </div>

        <div v-if="posted" class="post-success-state">
          <div class="post-success-icon"><Check aria-hidden="true" /></div>
          <h3>Post published!</h3>
          <p>Your check-in has been added to your streak and verification log.</p>
        </div>

        <form v-else class="post-modal-form" @submit.prevent="submitPost">
          <div class="post-form-row">
            <label class="ob-field-label">
              Pact / Goal
              <select v-model="draft.pactId">
                <option v-if="pacts.length === 0" value="">General daily update</option>
                <option v-for="p in pacts" :key="p.id" :value="p.id">
                  {{ p.title }} ({{ p.entries.length }}/{{ p.days }})
                </option>
              </select>
            </label>

            <label class="ob-field-label">
              Proof format
              <select v-model="draft.provider">
                <option v-for="mode in proofModes" :key="mode" :value="mode">
                  {{ mode }}
                </option>
              </select>
            </label>
          </div>

          <label class="ob-field-label">
            What did you ship or practice today?
            <textarea
              v-model="draft.summary"
              required
              maxlength="320"
              rows="3"
              :placeholder="selectedPact ? `Progress on ${selectedPact.title}...` : 'Shipped a feature, completed a 5k run, or read 20 pages...'"
            ></textarea>
          </label>

          <div class="post-attach-bar">
            <input
              ref="fileInput"
              type="file"
              accept="image/*"
              capture="environment"
              class="sr-only"
              @change="pickPhoto"
            />
            <button type="button" class="social-btn compact-btn" @click="fileInput?.click()">
              <Camera aria-hidden="true" /> {{ draft.photoDataUrl ? 'Replace photo' : 'Snap / attach photo' }}
            </button>
            <button type="button" class="social-btn compact-btn" @click="goToRoute('/verify')">
              <Sparkles aria-hidden="true" /> Video / API Studio
            </button>
            <button type="button" class="social-btn compact-btn" @click="goToRoute('/start')">
              <Plus aria-hidden="true" /> New pact
            </button>
          </div>

          <div v-if="draft.photoDataUrl" class="post-photo-preview">
            <img :src="draft.photoDataUrl" alt="Attached habit proof preview" />
            <button type="button" class="post-remove-photo" @click="draft.photoDataUrl = ''">Remove</button>
          </div>

          <div class="post-share-row">
            <span class="sub-label"><Flame aria-hidden="true" /> Cross-post draft (optional):</span>
            <div class="post-share-pills">
              <button
                type="button"
                class="filter-pill"
                :class="{ active: draft.shareX }"
                @click="draft.shareX = !draft.shareX"
              >
                X
              </button>
              <button
                type="button"
                class="filter-pill"
                :class="{ active: draft.shareLinkedin }"
                @click="draft.shareLinkedin = !draft.shareLinkedin"
              >
                LinkedIn
              </button>
              <button
                type="button"
                class="filter-pill"
                :class="{ active: draft.shareInstagram }"
                @click="draft.shareInstagram = !draft.shareInstagram"
              >
                Instagram
              </button>
              <button
                type="button"
                class="filter-pill"
                :class="{ active: draft.shareTiktok }"
                @click="draft.shareTiktok = !draft.shareTiktok"
              >
                TikTok
              </button>
            </div>
          </div>

          <div class="post-modal-foot">
            <button type="button" class="nav-signout" @click="emit('close')">Cancel</button>
            <button type="submit" class="button lime">
              <Send aria-hidden="true" /> Publish post
            </button>
          </div>
        </form>
      </div>
    </div>
  </Transition>
</template>
