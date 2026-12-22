<script setup>
import { computed, ref } from 'vue'
import {
  Activity,
  ArrowRight,
  BookOpen,
  Calendar,
  Camera,
  Check,
  Code2,
  FileText,
  Globe,
  MessageCircle,
  Pause,
  ShieldCheck,
  Smartphone,
  Sparkles,
  Users,
} from '@lucide/vue'

const personas = [
  {
    id: 'builders',
    tab: 'I code',
    icon: Code2,
    tribe: 'Coders Collective',
    photo: '/photos/builders.jpg',
    alt: 'Code open on a laptop',
    goal: 'Ship one small commit every day',
    cadence: '30 check-ins',
    proofType: 'GitHub Commit',
    proofSnippet: 'fix(pwa): cache offline check-ins cleanly · verified via GitHub OAuth',
    invite: '“I’m shipping one small improvement a day for 30 days. Will you check my progress on Sunday?”',
  },
  {
    id: 'runners',
    tab: 'I run',
    icon: Activity,
    tribe: 'Morning Miles',
    photo: '/photos/runners.jpg',
    alt: 'Running shoes on outdoor steps',
    goal: 'Get outside for a morning run',
    cadence: '14 check-ins',
    proofType: 'Strava GPS',
    proofSnippet: '5.2 km river loop · 27m 40s · synced automatically from Strava',
    invite: '“Trying to get outside for 14 morning runs this month—mind asking me how Tuesday’s loop felt?”',
  },
  {
    id: 'readers',
    tab: 'I read',
    icon: BookOpen,
    tribe: 'The Reading Room',
    photo: '/photos/readers.jpg',
    alt: 'A shelf of well-worn books',
    goal: 'Read ten pages before bed',
    cadence: '21 check-ins',
    proofType: 'Photo / Note',
    proofSnippet: 'Pages 84–96 · “Small daily promises compound faster than big weekend sprints.”',
    invite: '“I’m finishing the book on my nightstand over 21 evenings. Want to swap one takeaway a week?”',
  },
  {
    id: 'polyglots',
    tab: 'I practice languages',
    icon: Globe,
    tribe: 'Polyglots',
    photo: '/photos/friend-pact.jpg',
    alt: 'Two friends practicing together',
    goal: 'Practice speaking for 15 minutes',
    cadence: '30 check-ins',
    proofType: 'Daily Note',
    proofSnippet: '15 min Spanish audio + 5 new phrases saved offline on mobile PWA',
    invite: '“Doing 15 minutes of Spanish every day for a month. Ask me to send a voice note on Friday!”',
  },
]

const selectedPersonaId = ref('builders')
const activePersona = computed(
  () => personas.find((p) => p.id === selectedPersonaId.value) || personas[0]
)

const rhythmCards = [
  {
    num: '01',
    tone: 'builders',
    icon: Calendar,
    title: 'Pick one repeatable action',
    body: 'Choose a goal you can return to on a busy weekday and set 7 to 30 check-ins. No credit card, no deposit.',
  },
  {
    num: '02',
    tone: 'runners',
    icon: ShieldCheck,
    title: 'Prove it your way',
    body: 'Connect GitHub or Strava via read-only OAuth, snap a quick photo, or jot down a sentence offline.',
  },
  {
    num: '03',
    tone: 'readers',
    icon: Users,
    title: 'Bring a friend or tribe',
    body: 'Join people working toward the same rhythm or copy a warm invitation to send someone in your corner.',
  },
  {
    num: '04',
    tone: 'polyglots',
    icon: Pause,
    title: 'Keep your streak human',
    body: 'Take a pause day when life interrupts, and never worry about API outages—technical failures never count as misses.',
  },
]

const sampleLogged = ref(true)

const comparisonRows = [
  ['Financial risk', 'Zero deposits or forfeit penalties', 'Requires locking up money or credits'],
  ['Verification', 'GitHub, Strava, photos & offline notes', 'Mostly tied to financial outcomes'],
  ['When life happens', 'Pause days & outage protection built in', 'Limited strikes before losing cash'],
  ['Mobile experience', 'Installable portrait PWA that works offline', 'Desktop/web-first trackers'],
  ['Privacy', 'Local-first storage & opt-in leaderboards', 'Public ledgers or mandatory accounts'],
]

const faqs = [
  [
    'Why doesn’t DailyTribe force you to bet money?',
    'Because fear of losing cash pushes many people away before they even begin. Verified proof, visible streaks, and real friends or tribes build habits that last without financial stress.',
  ],
  [
    'What happens if GitHub or Strava goes down on my deadline?',
    'A provider outage never breaks your streak. DailyTribe marks it as “provider down” and lets you log a quick photo or note as backup.',
  ],
  [
    'Can I use DailyTribe offline on my phone?',
    'Yes. Install DailyTribe as a standalone PWA on iOS, Android, or desktop. Your pacts and notes stay saved on your device even without signal.',
  ],
  [
    'Do my friends need an account for me to share a pact?',
    'No. Every pact writes a short invitation message you can copy and text or WhatsApp directly to a friend.',
  ],
  [
    'Can I switch proof methods or leave a tribe later?',
    'Anytime. You can disconnect OAuth integrations in Settings or change your pact preferences with zero lock-in.',
  ],
]
</script>

<template>
  <section class="section app-view dt-guide" aria-labelledby="guide-title">
    <div class="dt-guide-hero">
      <div class="dt-guide-copy">
        <p class="eyebrow"><span class="dot" aria-hidden="true"></span> How DailyTribe works</p>
        <h1 id="guide-title">
          A calmer way to<br />
          <em>keep your word.</em>
        </h1>
        <p class="intro">
          Turn any daily intention into a verifiable habit—backed by GitHub commits, Strava runs, photos, or offline notes, and shared with friends or tribes instead of risky wagers.
        </p>
        <div class="dt-guide-actions">
          <a href="#/start" class="button dark">Start a pact <ArrowRight aria-hidden="true" /></a>
          <a href="#/start" class="textlink">Try a pact without an account →</a>
        </div>
      </div>

      <div class="dt-guide-visual">
        <img
          src="/photos/friend-pact.jpg"
          alt="Two runners getting ready together on an indoor track"
          class="dt-guide-photo"
        />
        <aside class="dt-guide-note">
          <small><Sparkles aria-hidden="true" /> No money on the line</small>
          <strong>Show up 14 days in a row.</strong>
          <p><Check aria-hidden="true" /> Verified proof + a friend in your corner</p>
        </aside>
      </div>
    </div>

    <section class="section dt-rhythm-section" aria-labelledby="rhythm-heading">
      <div class="section-head">
        <div>
          <p class="eyebrow">The DailyTribe rhythm</p>
          <h2 id="rhythm-heading">Four quiet steps from intention to habit.</h2>
        </div>
        <p>Simple enough for a five-minute evening reading pact, verifiable enough for daily shipping.</p>
      </div>

      <div class="dt-rhythm-grid">
        <article
          v-for="card in rhythmCards"
          :key="card.num"
          class="dt-rhythm-card"
          :class="card.tone"
        >
          <div class="dt-rhythm-top">
            <span class="dt-rhythm-icon"><component :is="card.icon" aria-hidden="true" /></span>
            <small>{{ card.num }}</small>
          </div>
          <h3>{{ card.title }}</h3>
          <p>{{ card.body }}</p>
        </article>
      </div>
    </section>

    <section class="section dt-studio-section" aria-labelledby="studio-heading">
      <div class="section-head">
        <div>
          <p class="eyebrow">Interactive preview</p>
          <h2 id="studio-heading">Pick your routine, see how it feels.</h2>
        </div>
        <p>DailyTribe adapts to how you actually work—whether that’s pushing code, running miles, or turning pages.</p>
      </div>

      <div class="dt-persona-tabs" role="tablist" aria-label="Choose habit example">
        <button
          v-for="p in personas"
          :key="p.id"
          type="button"
          role="tab"
          :aria-selected="selectedPersonaId === p.id"
          class="dt-persona-tab"
          :class="{ active: selectedPersonaId === p.id }"
          @click="selectedPersonaId = p.id"
        >
          <component :is="p.icon" aria-hidden="true" />
          <span>{{ p.tab }}</span>
        </button>
      </div>

      <Transition name="auth-swap" mode="out-in">
        <div :key="activePersona.id" class="dt-studio-card">
          <div class="dt-studio-media">
            <img :src="activePersona.photo" :alt="activePersona.alt" />
            <div class="dt-studio-badge">
              <small>{{ activePersona.tribe }}</small>
              <strong>{{ activePersona.goal }}</strong>
            </div>
          </div>

          <div class="dt-studio-body">
            <div class="card-meta">
              <small>{{ activePersona.cadence }}</small>
              <small class="proof-pill">{{ activePersona.proofType }}</small>
            </div>

            <div class="dt-proof-box">
              <div class="dt-proof-top">
                <small><ShieldCheck aria-hidden="true" /> Today’s proof</small>
                <button type="button" class="dt-mini-toggle" @click="sampleLogged = !sampleLogged">
                  {{ sampleLogged ? 'Verified ✓' : 'Tap to verify' }}
                </button>
              </div>
              <p class="dt-proof-line">{{ activePersona.proofSnippet }}</p>
              <div class="sample-progress" aria-hidden="true">
                <span v-for="n in 7" :key="n" :class="{ filled: n <= (sampleLogged ? 5 : 4) }"></span>
              </div>
              <small class="dt-streak-caption">
                {{ sampleLogged ? '5 of 7 check-ins this week · Streak safe' : '4 of 7 check-ins this week' }}
              </small>
            </div>

            <div class="dt-invite-box">
              <small><MessageCircle aria-hidden="true" /> Friend invitation generated automatically</small>
              <blockquote>{{ activePersona.invite }}</blockquote>
            </div>

            <div class="dt-studio-foot">
              <a :href="'#/start/' + activePersona.id" class="button dark">
                Start this pact <ArrowRight aria-hidden="true" />
              </a>
              <a :href="'#/tribes/' + activePersona.id" class="textlink">Explore {{ activePersona.tribe }} →</a>
            </div>
          </div>
        </div>
      </Transition>
    </section>

    <section class="section dt-compare-section" aria-labelledby="compare-heading">
      <div class="section-head">
        <div>
          <p class="eyebrow">Why DailyTribe</p>
          <h2 id="compare-heading">Built for consistency, not penalties.</h2>
        </div>
        <p>All the verification and community momentum—without turning your daily routine into a bet.</p>
      </div>

      <div class="dt-compare-table">
        <div class="dt-compare-head">
          <span>What matters</span>
          <span class="dt-col-highlight"><Sparkles aria-hidden="true" /> DailyTribe</span>
          <span>Deposit-based trackers</span>
        </div>
        <div v-for="[label, ours, theirs] in comparisonRows" :key="label" class="dt-compare-row">
          <strong>{{ label }}</strong>
          <span class="dt-col-ours"><Check aria-hidden="true" /> {{ ours }}</span>
          <span class="dt-col-theirs">{{ theirs }}</span>
        </div>
      </div>

      <div class="dt-pwa-callout">
        <div>
          <small><Smartphone aria-hidden="true" /> Installable PWA</small>
          <h3>Works right from your home screen—even offline.</h3>
          <p>Designed for calm, one-handed portrait check-ins before breakfast or before bed.</p>
        </div>
        <a href="#/verify" class="button lime">Open Verification Center <ArrowRight aria-hidden="true" /></a>
      </div>
    </section>

    <section class="section faq">
      <div>
        <p class="eyebrow">Good questions</p>
        <h2>Answers before you start.</h2>
      </div>
      <div>
        <details v-for="[q, a] in faqs" :key="q">
          <summary>{{ q }}</summary>
          <p>{{ a }}</p>
        </details>
      </div>
    </section>

    <section class="closing">
      <div>
        <p class="eyebrow">Your first check-in</p>
        <h2>Pick something worth showing up for.</h2>
        <p>Start with a free Friend Pact or join an active tribe in under a minute—zero gamble, full control.</p>
      </div>
      <div class="closing-actions">
        <a class="button" href="#/start">Start a pact <ArrowRight aria-hidden="true" /></a>
        <a class="closing-alt" href="#/tribes">Browse tribes →</a>
      </div>
    </section>
  </section>
</template>
