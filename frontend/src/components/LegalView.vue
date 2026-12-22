<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  ArrowRight,
  CheckCircle2,
  Download,
  EyeOff,
  FileText,
  Lock,
  Scale,
  ShieldCheck,
  Smartphone,
  Sparkles,
  WifiOff,
} from '@lucide/vue'

const props = defineProps({
  page: {
    type: String,
    required: true,
    validator: (v) => ['privacy', 'terms'].includes(v),
  },
})

const privacyDoc = {
  eyebrow: 'Privacy Policy · Effective Dec 9, 2026',
  titleLead: 'Your routine,',
  titleEm: 'your data.',
  summary: 'What DailyTribe stores, why verification needs it, and how you keep full control from day one.',
  highlights: [
    {
      tone: 'hl-lime',
      icon: Smartphone,
      title: 'Local-first by default',
      body: 'Pacts, check-ins, and preferences stay on your device so the PWA works offline.',
    },
    {
      tone: 'hl-sage',
      icon: Lock,
      title: 'Read-only OAuth',
      body: 'GitHub and Strava connect strictly to verify progress—we never post for you.',
    },
    {
      tone: 'hl-lavender',
      icon: EyeOff,
      title: 'Zero data selling',
      body: 'No ad trackers, no data brokers, and no immutable public blockchain trails.',
    },
    {
      tone: 'hl-peach',
      icon: Download,
      title: 'Export & delete anytime',
      body: 'Download all records as JSON or wipe local and account data whenever you choose.',
    },
  ],
  sections: [
    {
      id: 'priv-scope',
      title: 'Scope & Local-First Design',
      paragraphs: [
        'This Privacy Policy explains how DailyTribe handles information across our web application and installable PWA. Unlike platforms built on public blockchain ledgers or mandatory deposit accounts, DailyTribe is designed to minimize what ever leaves your device.',
        'By default, your pacts, check-in notes, joined tribes, and verification previews are stored in your browser (localStorage) so you can log habits offline. Clearing site data removes that local storage.',
      ],
    },
    {
      id: 'priv-collect',
      title: 'Information You Provide',
      paragraphs: [
        'If you optionally create an account or complete onboarding, we process only what is needed for your workspace: your display name, handle, email address, hashed password, bio, and timezone.',
        'When you invite a friend to a pact or post in a tribe activity stream, only the message or check-in note you choose to share is included.',
      ],
    },
    {
      id: 'priv-oauth',
      title: 'Connected Verification Providers',
      paragraphs: [
        'When you link GitHub, Strava, or Google, DailyTribe requests minimal read-only verification scopes (such as public commit metadata or workout summaries). We never request write access to publish commits, posts, or messages on your behalf.',
        'You can connect or revoke any provider at any time from Integrations & Privacy in Settings.',
      ],
    },
    {
      id: 'priv-photos',
      title: 'Photo Proof & Device Media',
      paragraphs: [
        'Photos selected for proof check-ins are processed for verification and stored with your own check-in record. We never run background camera/location tracking and never use uploaded proof photos to train third-party advertising models.',
      ],
    },
    {
      id: 'priv-visibility',
      title: 'Leaderboards & Public Visibility',
      paragraphs: [
        'You control whether your verified streak appears on public tribe leaderboards via Settings. By default, leaderboard sharing is opt-in so your daily routine stays private until you choose to share it.',
      ],
    },
    {
      id: 'priv-sharing',
      title: 'Who We Share Data With',
      paragraphs: [
        'We do not sell personal data. Information is shared only with third-party verification APIs you explicitly connect (to check your activity), infrastructure providers hosting the service under strict confidentiality, or authorities if legally required.',
      ],
    },
    {
      id: 'priv-retention',
      title: 'Retention & Complete Deletion',
      paragraphs: [
        'Because DailyTribe does not record transfers on immutable public blockchains, nothing you store is permanently trapped on a public ledger. You can export your pacts and proofs as JSON in Settings or delete your account and local records completely.',
      ],
    },
    {
      id: 'priv-security',
      title: 'Security & Storage',
      paragraphs: [
        'Account passwords are stored using modern one-way hashing, OAuth tokens are protected and rotatable, and essential cookies/browser storage are used strictly for session state and offline PWA caching.',
      ],
    },
    {
      id: 'priv-contact',
      title: 'Updates & Contact',
      paragraphs: [
        'Effective December 9, 2026. If we make material updates to this policy, we will post a clear notice in the app before changes take effect. Questions can be sent via our GitHub project repository or Settings support.',
      ],
    },
  ],
}

const termsDoc = {
  eyebrow: 'Terms & Conditions · Effective Dec 9, 2026',
  titleLead: 'Fair rules,',
  titleEm: 'zero gamble.',
  summary: 'Clear promises for how DailyTribe works: no risky deposits, outage protection, and authentic proof.',
  highlights: [
    {
      tone: 'hl-lime',
      icon: Scale,
      title: 'Zero financial gamble',
      body: 'No forced deposits, virtual credits, crypto wallets, or 60% forfeit cuts.',
    },
    {
      tone: 'hl-sage',
      icon: WifiOff,
      title: 'Outages never penalize you',
      body: 'If GitHub or Strava goes down, that check-in is marked “provider down”—never a fail.',
    },
    {
      tone: 'hl-lavender',
      icon: CheckCircle2,
      title: 'Authentic proof only',
      body: 'Empty commits, bot scripts, and fake screenshots are barred from tribes and rankings.',
    },
    {
      tone: 'hl-peach',
      icon: Sparkles,
      title: 'You own your journal',
      body: 'Export your pacts and notes anytime with no lock-in or withdrawal fees.',
    },
  ],
  sections: [
    {
      id: 'terms-about',
      title: 'Agreement to These Terms',
      paragraphs: [
        'These Terms & Conditions govern your use of the DailyTribe web app and PWA. By creating an account or keeping pacts on DailyTribe, you agree to these terms and our Privacy Policy.',
      ],
    },
    {
      id: 'terms-model',
      title: 'Zero Mandatory Stakes Model',
      paragraphs: [
        'Unlike deposit-based commitment platforms, DailyTribe does not require credit purchases, passkey crypto wallets, or financial wagers to create pacts, join tribes, or verify goals.',
        'Core habit tracking and Friend Pacts are free. If optional Pro or Team tiers are offered in the future, pricing and billing terms are shown clearly before you subscribe—never as surprise forfeit fees.',
      ],
    },
    {
      id: 'terms-accounts',
      title: 'Accounts & Fair Participation',
      paragraphs: [
        'You are responsible for keeping your password secure. To keep tribe leaderboards fair, each person may maintain one primary account per tribe leaderboard and may not use duplicate accounts to farm streaks or badges.',
      ],
    },
    {
      id: 'terms-outages',
      title: 'Verification & Provider Outage Fairness',
      paragraphs: [
        'A third-party technical failure is never treated as your failure. If an integrated verification provider (such as GitHub or Strava) experiences an outage or rate limit, DailyTribe records the check as “provider down” and preserves your streak.',
      ],
    },
    {
      id: 'terms-conduct',
      title: 'Authentic Proof & Prohibited Conduct',
      paragraphs: [
        'You agree not to fake, copy, or automate meaningless activity (such as scripted empty commits) to pass verification, harass tribe members, or interfere with DailyTribe’s APIs and security.',
        'Accounts engaging in automated spam or abusive behavior may be removed from public tribe leaderboards or suspended.',
      ],
    },
    {
      id: 'terms-content',
      title: 'Your Content & Ownership',
      paragraphs: [
        'You retain full ownership of the goals, journal notes, and proof photos you create in DailyTribe. You grant us only the limited permission needed to display your check-ins back to you and to tribes you explicitly join.',
      ],
    },
    {
      id: 'terms-integrations',
      title: 'Third-Party Integrations',
      paragraphs: [
        'Integrations with GitHub, Strava, and Google are subject to those providers’ own terms and availability. DailyTribe is not liable for changes or downtime in external provider APIs.',
      ],
    },
    {
      id: 'terms-liability',
      title: 'Service Availability & Liability',
      paragraphs: [
        'DailyTribe is provided “as is” for personal productivity and community accountability. Because local-first data resides on your device unless synced, please export backups before clearing browser storage.',
      ],
    },
    {
      id: 'terms-changes',
      title: 'Changes & Contact',
      paragraphs: [
        'Effective December 9, 2026. We will notify active users before material updates take effect, and updated terms never retroactively alter active pacts you already started.',
      ],
    },
  ],
}

const currentDoc = computed(() => (props.page === 'privacy' ? privacyDoc : termsDoc))
const activeSectionId = ref(currentDoc.value.sections[0].id)

const activeIndex = computed(() => {
  const idx = currentDoc.value.sections.findIndex((s) => s.id === activeSectionId.value)
  return idx >= 0 ? idx : 0
})

const progressWidth = computed(() => {
  const total = currentDoc.value.sections.length
  return `${Math.round(((activeIndex.value + 1) / total) * 100)}%`
})

let observer = null

function setupObserver() {
  observer?.disconnect()
  const ids = currentDoc.value.sections.map((s) => s.id)
  observer = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) {
          activeSectionId.value = entry.target.id
        }
      }
    },
    { rootMargin: '-20% 0px -60% 0px', threshold: 0.05 }
  )
  for (const id of ids) {
    const el = document.getElementById(id)
    if (el) observer.observe(el)
  }
}

function jumpTo(id) {
  activeSectionId.value = id
  const el = document.getElementById(id)
  if (el) {
    const behavior = window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth'
    el.scrollIntoView({ behavior, block: 'start' })
  }
}

onMounted(async () => {
  await nextTick()
  setupObserver()
})

watch(
  () => props.page,
  async () => {
    activeSectionId.value = currentDoc.value.sections[0].id
    await nextTick()
    setupObserver()
  }
)

onBeforeUnmount(() => {
  observer?.disconnect()
})
</script>

<template>
  <section class="section app-view legal-shell" aria-labelledby="legal-title">
    <Transition name="auth-swap" mode="out-in">
      <div :key="page" class="legal-doc-wrap">
        <header class="legal-banner">
          <div class="legal-banner-top">
            <div class="legal-pill-nav" role="navigation" aria-label="Legal documents">
              <a href="#/privacy" class="legal-pill-link" :class="{ active: page === 'privacy' }">
                <ShieldCheck aria-hidden="true" /> Privacy Policy
              </a>
              <a href="#/terms" class="legal-pill-link" :class="{ active: page === 'terms' }">
                <FileText aria-hidden="true" /> Terms &amp; Conditions
              </a>
            </div>
            <span class="legal-eyebrow"><i aria-hidden="true"></i> {{ currentDoc.eyebrow }}</span>
          </div>

          <div class="legal-title-row">
            <h1 id="legal-title" class="legal-display">
              {{ currentDoc.titleLead }}<br />
              <em>{{ currentDoc.titleEm }}</em>
            </h1>
            <p class="legal-summary">{{ currentDoc.summary }}</p>
          </div>

          <ul class="legal-highlights">
            <li
              v-for="(item, idx) in currentDoc.highlights"
              :key="item.title"
              class="legal-highlight-card"
              :class="item.tone"
              :style="{ '--hl-delay': `${idx * 55}ms` }"
            >
              <div class="hl-top">
                <span class="hl-icon"><component :is="item.icon" aria-hidden="true" /></span>
                <span class="hl-num">{{ String(idx + 1).padStart(2, '0') }}</span>
              </div>
              <h2>{{ item.title }}</h2>
              <p>{{ item.body }}</p>
            </li>
          </ul>
        </header>

        <div class="legal-body-grid">
          <nav class="legal-toc" aria-label="Table of contents">
            <label class="legal-toc-mobile">
              <span>Jump to section</span>
              <select :value="activeSectionId" @change="jumpTo($event.target.value)">
                <option v-for="(sec, i) in currentDoc.sections" :key="sec.id" :value="sec.id">
                  {{ i + 1 }}. {{ sec.title }}
                </option>
              </select>
            </label>

            <div class="legal-toc-card">
              <div class="toc-head">
                <span>Handbook Sections</span>
                <small>{{ activeIndex + 1 }} of {{ currentDoc.sections.length }}</small>
              </div>
              <div class="toc-progress" aria-hidden="true">
                <span :style="{ width: progressWidth }"></span>
              </div>
              <ol class="toc-list">
                <li v-for="(sec, i) in currentDoc.sections" :key="sec.id">
                  <button
                    type="button"
                    class="toc-link"
                    :class="{ active: activeSectionId === sec.id }"
                    @click="jumpTo(sec.id)"
                  >
                    <span class="toc-idx">{{ String(i + 1).padStart(2, '0') }}</span>
                    <span>{{ sec.title }}</span>
                  </button>
                </li>
              </ol>
            </div>
          </nav>

          <div class="legal-article">
            <div class="legal-sheet">
              <section
                v-for="(sec, idx) in currentDoc.sections"
                :id="sec.id"
                :key="sec.id"
                class="legal-section"
              >
                <div class="legal-sec-head">
                  <small>{{ String(idx + 1).padStart(2, '0') }}</small>
                  <h2>{{ sec.title }}</h2>
                </div>
                <div class="legal-sec-copy">
                  <p v-for="(para, pIdx) in sec.paragraphs" :key="pIdx">{{ para }}</p>
                </div>
              </section>
            </div>

            <aside class="legal-cta-banner">
              <div>
                <p class="eyebrow">Companion document</p>
                <h2>{{ page === 'privacy' ? 'Read our Terms & Conditions' : 'Read our Privacy Policy' }}</h2>
                <p>
                  {{
                    page === 'privacy'
                      ? 'See how zero-gamble pacts, provider outage protection, and authentic proof rules work.'
                      : 'See what stays on your device, how read-only OAuth works, and how to export your data.'
                  }}
                </p>
              </div>
              <div class="legal-cta-actions">
                <a :href="page === 'privacy' ? '#/terms' : '#/privacy'" class="button lime">
                  {{ page === 'privacy' ? 'Terms & Conditions' : 'Privacy Policy' }}
                  <ArrowRight aria-hidden="true" />
                </a>
                <a href="#/" class="closing-alt">Back to DailyTribe →</a>
              </div>
            </aside>
          </div>
        </div>
      </div>
    </Transition>
  </section>
</template>
