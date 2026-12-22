<script setup>
import { computed, nextTick, onMounted, onBeforeUnmount, ref } from 'vue'
import {
  Activity,
  ArrowRight,
  BookOpen,
  Calendar,
  Camera,
  Check,
  Code2,
  FileText,
  Layers,
  Search,
  ShieldCheck,
  Smartphone,
  Users,
} from '@lucide/vue'
import SiteFooter from './SiteFooter.vue'
import CheckInExample from './CheckInExample.vue'
import MissionSection from './MissionSection.vue'
import AuthView from './AuthView.vue'
import LandingStories from './LandingStories.vue'
import LegalView from './LegalView.vue'
import HowItWorksView from './HowItWorksView.vue'
import OrganizationsView from './OrganizationsView.vue'

const tribes = [
  {
    slug: 'builders',
    name: 'Coders Collective',
    goal: 'Ship one small change',
    days: 30,
    members: 42,
    proofMethod: 'GitHub Commit',
    photo: '/photos/builders.jpg',
    proof: 'Paste a commit link or write down what shipped.',
    alt: 'Code open on a laptop',
    desc: 'Take your side project from the first sketch to something real with daily GitHub check-ins.',
  },
  {
    slug: 'runners',
    name: 'Morning Miles',
    goal: 'Get outside for a run',
    days: 14,
    members: 28,
    proofMethod: 'Strava GPS',
    photo: '/photos/runners.jpg',
    proof: 'Log your route and distance, or paste a link to your activity.',
    alt: 'Running shoes on outdoor steps',
    desc: 'Pick a route that fits your morning and keep a record of your runs.',
  },
  {
    slug: 'readers',
    name: 'The Reading Room',
    goal: 'Read ten pages',
    days: 21,
    members: 15,
    proofMethod: 'Photo / Note',
    photo: '/photos/readers.jpg',
    proof: 'Write your page range and one idea worth keeping.',
    alt: 'A shelf of well-worn books',
    desc: 'Finish the book on your bedside table and share one honest takeaway with your tribe.',
  },
  {
    slug: 'polyglots',
    name: 'Polyglots',
    goal: 'Practice 15 minutes daily',
    days: 30,
    members: 19,
    proofMethod: 'Daily Note',
    photo: '/photos/friend-pact.jpg',
    proof: 'Record 3 new phrases, a flashcard milestone, or a short conversation takeaway.',
    alt: 'Two people practicing together',
    desc: 'Keep your language streak alive with fellow learners—zero streak anxiety or penalties.',
  },
]

const steps = [
  {
    icon: Calendar,
    title: 'Set your pact.',
    text: 'Choose an action and a number of check-ins. Make it small enough to repeat on a busy day.',
  },
  {
    icon: ShieldCheck,
    title: 'Record a check-in.',
    text: 'Write what you did or paste a link to your work. Your entries stay together in this browser.',
  },
  {
    icon: Users,
    title: 'Bring a friend along.',
    text: 'Copy your invitation and send it to someone you trust. Pick a time to talk about how it went.',
  },
]

const vReveal = {
  mounted(el, binding) {
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      el.classList.add('is-visible')
      return
    }
    el.classList.add('reveal')
    if (binding.value) {
      el.style.setProperty('--reveal-delay', `${binding.value}ms`)
    }
    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            el.classList.add('is-visible')
            observer.unobserve(el)
          }
        }
      },
      { threshold: 0.12, rootMargin: '0px 0px -32px 0px' }
    )
    observer.observe(el)
    el._revealObserver = observer
  },
  unmounted(el) {
    el._revealObserver?.disconnect()
  },
}

const route = () => {
  if (location.hash) {
    const hashPath = location.hash.slice(1)
    return hashPath.startsWith('/') ? hashPath : '/' + hashPath
  }
  return location.pathname && location.pathname !== '/' ? location.pathname : '/'
}
const path = ref(route())
const authMode = computed(() => path.value === '/login' ? 'login' : (path.value === '/register' ? 'register' : ''))
const mobileMenuOpen = ref(false)
function closeMobileMenu() { mobileMenuOpen.value = false }
function toggleMobileMenu() { mobileMenuOpen.value = !mobileMenuOpen.value }
function handleMobileEscape(event) { if (event.key === 'Escape') closeMobileMenu() }
const profileKey = 'dailytribe.profile.v1'
const joinedKey = 'dailytribe.tribes.v1'
const key = 'dailytribe.pacts.v1'

const joinedSlugs = ref(['builders'])
try {
  const savedJoined = JSON.parse(localStorage.getItem(joinedKey) || 'null')
  if (Array.isArray(savedJoined)) joinedSlugs.value = savedJoined
} catch {}


const pacts = ref([]), error = ref(''), copied = ref(false)
try { const saved = JSON.parse(localStorage.getItem(key) || '[]'); if (Array.isArray(saved)) pacts.value = saved }
catch { error.value = 'Saved pacts could not be loaded on this device.' }

const template = computed(() => tribes.find((t) => path.value === '/tribes/' + t.slug || path.value === '/start/' + t.slug))
const creating = computed(() => path.value === '/start' || (template.value && path.value.startsWith('/start/')))
const pact = computed(() => pacts.value.find((p) => path.value === '/pacts/' + p.id))

const tribeSearch = ref('')
const tribeFilter = ref('All')
const filteredTribes = computed(() =>
  tribes.filter((t) => {
    const matchesFilter = tribeFilter.value === 'All' || t.proofMethod === tribeFilter.value
    const q = tribeSearch.value.trim().toLowerCase()
    const matchesSearch =
      !q ||
      t.name.toLowerCase().includes(q) ||
      t.goal.toLowerCase().includes(q) ||
      t.desc.toLowerCase().includes(q)
    return matchesFilter && matchesSearch
  })
)

function toggleTribeMembership(slug) {
  if (joinedSlugs.value.includes(slug)) {
    joinedSlugs.value = joinedSlugs.value.filter((s) => s !== slug)
  } else {
    joinedSlugs.value = [...joinedSlugs.value, slug]
  }
  try { localStorage.setItem(joinedKey, JSON.stringify(joinedSlugs.value)) } catch {}
}

const title = ref(''), days = ref(14), evidence = ref(''), friend = ref(''), proofMethod = ref('Daily Note'), note = ref('')
function skipNavigation() { document.getElementById('main-content')?.focus() }
function reset() {
  title.value = template.value?.goal || ''
  days.value = template.value?.days || 14
  evidence.value = template.value?.proof || ''
  proofMethod.value = template.value?.proofMethod || 'Daily Note'
  friend.value = ''; note.value = ''; copied.value = false
}
function enforceAuthGuard() {
  return false
}

reset()
enforceAuthGuard()
async function navigate() {
  path.value = route()
  closeMobileMenu()
  if (enforceAuthGuard()) return
  error.value = ''
  reset()
  await nextTick()
  document.querySelector('main')?.focus()
  window.scrollTo(0, 0)
}
onMounted(() => {
  window.addEventListener('hashchange', navigate)
  window.addEventListener('popstate', navigate)
  window.addEventListener('keydown', handleMobileEscape)
})
onBeforeUnmount(() => {
  window.removeEventListener('hashchange', navigate)
  window.removeEventListener('popstate', navigate)
  window.removeEventListener('keydown', handleMobileEscape)
})
function save(list) {
  try { localStorage.setItem(key, JSON.stringify(list)); pacts.value = list; error.value = ''; return true }
  catch { error.value = 'Could not save on this device. Check your browser storage settings.'; return false }
}
function create() {
  if (!title.value.trim()) { error.value = 'Write a daily action first.'; return }
  const item = {
    id: crypto.randomUUID(),
    title: title.value.trim(),
    days: days.value,
    proofMethod: proofMethod.value,
    evidence: evidence.value.trim(),
    friend: friend.value.trim(),
    tribe: template.value?.name || 'Independent pact',
    entries: [],
  }
  if (save([item, ...pacts.value])) location.hash = '/pacts/' + item.id
}
const today = () => new Date().toLocaleDateString('en-CA')
function checkIn() {
  const item = pact.value
  if (!note.value.trim()) { error.value = 'Write a note about what you did.'; return }
  if (item.entries.length >= item.days || item.entries.some((e) => e.date === today())) return
  if (save(pacts.value.map((p) => p.id === item.id ? { ...p, entries: [{ date: today(), note: note.value.trim() }, ...p.entries] } : p))) note.value = ''
}
const invitation = computed(() => pact.value ? [pact.value.friend ? 'Hey ' + pact.value.friend + '!' : 'Hey!', 'My pact is to ' + pact.value.title + ' for ' + pact.value.days + ' check-ins.', pact.value.evidence && 'I’ll record: ' + pact.value.evidence, 'Will you check in with me this week?'].filter(Boolean).join(' ') : '')
async function copyInvite() {
  try { await navigator.clipboard.writeText(invitation.value); copied.value = true }
  catch { error.value = 'Select the invitation text and copy it to share.' }
}

const knownRoutes = new Set([
  '/',
  '/login',
  '/register',
  '/guide',
  '/tribes',
  '/pacts',
  '/privacy',
  '/terms',
  '/organizations',
])
</script>
<template>
<a class="skip-nav" href="#main-content" @click.prevent="skipNavigation">Skip to content</a>
<header>
  <div class="shell bar">
    <a class="brand" href="#/"><Layers/>DailyTribe</a>

    <button class="mobile-menu-toggle" type="button" :aria-expanded="mobileMenuOpen" aria-controls="site-navigation" @click="toggleMobileMenu">
      <span class="menu-icon" :class="{ open: mobileMenuOpen }" aria-hidden="true"><i></i><i></i><i></i></span>
      <span class="menu-label">Menu</span>
    </button>

    <nav id="site-navigation" :class="{ 'mobile-open': mobileMenuOpen }" aria-label="Main navigation">
      <a href="#/guide" :class="{ active: path==='/guide' }">How it works</a>
      <a href="#/tribes" :class="{ active: path.startsWith('/tribes') }">Challenges</a>
      <a href="#/organizations" :class="{ active: path==='/organizations' }">Organizations</a>
    </nav>

    <div class="header-actions" :class="{ 'mobile-open': mobileMenuOpen }"><a class="nav-utility" href="#/login">Log in</a><a class="button dark compact" href="#/register">Get started <ArrowRight/></a></div>
  </div>
</header>
<main id="main-content" tabindex="-1" class="shell" :key="path">
<section v-if="path==='/'" class="friend-hero">
  <img src="/photos/friend-pact.jpg" alt="Two runners getting ready together on an indoor track" fetchpriority="high">
  <div class="hero-shade"></div>
  <div class="hero-message" v-motion :initial="{ opacity: 0, y: 28 }" :enter="{ opacity: 1, y: 0 }" :transition="{ type: 'spring', stiffness: 82, damping: 19 }">
    <p class="eyebrow"><i aria-hidden="true"></i> Your personal pact</p>
    <h1>Set your goal.<br><em>Show up for it.</em></h1>
    <p>Whatever matters to you, give it a place in your day. Set the promise, keep the record, and bring a friend along if you like.</p>
    <div class="hero-actions"><a class="hero-link" href="#/guide">See how it works <span aria-hidden="true">↗</span></a></div>
    <div class="hero-trust"><span><Check aria-hidden="true"/> Free to start</span><span><Check aria-hidden="true"/> No money at risk</span><span><Check aria-hidden="true"/> Your journal stays yours</span></div>
  </div>
  <aside class="track-note"><small>Example journal · Family time</small><strong>Call my sister on Sundays.</strong><p><Check/> Called after lunch and planned our next visit.</p></aside>
</section>

<CheckInExample v-if="path==='/'"/>

<MissionSection v-if="path==='/'"/>

<section v-if="path==='/'" v-reveal class="section">
  <p class="eyebrow">How DailyTribe works</p><h2>From a promise to a routine.</h2>
  <div class="steps"><article v-for="(step, i) in steps" :key="step.title" v-reveal="i * 80"><component :is="step.icon"/><h3>{{step.title}}</h3><p>{{step.text}}</p></article></div>
</section>

<section v-if="path==='/' || path==='/tribes'" v-reveal class="section">
  <div class="section-head">
    <div><p class="eyebrow">Example challenges</p><component :is="path==='/'?'h2':'h1'">Borrow a starting point.</component></div>
    <p>Choose a template and adapt the action to your life.</p>
  </div>

  <div v-if="path==='/tribes'" class="explorer-toolbar">
    <div class="input-wrap search-box">
      <Search class="field-icon" aria-hidden="true" />
      <input v-model="tribeSearch" type="search" placeholder="Search tribes by goal or keyword..." aria-label="Search tribes" />
    </div>
    <div class="filter-pills" role="group" aria-label="Filter tribes by proof method">
      <button
        v-for="pill in ['All', 'GitHub Commit', 'Strava GPS', 'Photo / Note', 'Daily Note']"
        :key="pill"
        type="button"
        class="filter-pill"
        :class="{ active: tribeFilter === pill }"
        @click="tribeFilter = pill"
      >
        {{ pill }}
      </button>
    </div>
  </div>

  <div class="cards" :class="{ 'four-up': path === '/tribes' }">
    <a
      v-for="(t, i) in (path === '/' ? tribes.slice(0, 3) : filteredTribes)"
      :key="t.slug"
      v-reveal="i * 80"
      class="card"
      :class="t.slug"
      :href="'#/tribes/'+t.slug"
    >
      <img class="challenge-photo" :src="t.photo" :alt="t.alt" loading="lazy">
      <div class="card-meta"><small>{{t.days}} check-ins</small><small class="proof-pill">{{t.proofMethod}}</small></div>
      <h3>{{t.name}}</h3>
      <p class="challenge-desc">{{t.desc}}</p>
      <span class="card-bottom"><span>{{t.goal}}</span> <ArrowRight/></span>
    </a>
  </div>
  <p v-if="path==='/tribes' && filteredTribes.length === 0" class="muted-empty">No tribes match your filter yet.</p>
</section>

<LandingStories v-if="path==='/'"/>

<section v-else-if="template && !creating" class="section narrow">
  <a class="textlink" href="#/tribes">← Challenges</a>
  <h1>{{template.name}}</h1>
  <p class="intro">{{template.desc}}</p>
  <img class="detail-photo" :src="template.photo" :alt="template.alt">
  <div class="panel">
    <div class="card-meta"><small>{{template.days}} check-ins · Example challenge</small><small class="proof-pill">{{template.proofMethod}}</small></div>
    <h3>{{template.goal}}</h3>
    <p>{{template.proof}}</p>
    <div class="detail-actions">
      <a class="button dark" :href="'#/start/'+template.slug">Use this challenge <ArrowRight/></a>
      <button type="button" class="social-btn" @click="toggleTribeMembership(template.slug)">
        <Check v-if="joinedSlugs.includes(template.slug)" aria-hidden="true" />
        {{ joinedSlugs.includes(template.slug) ? 'Saved on this device' : 'Save challenge' }}
      </button>
    </div>
  </div>
</section>

<section v-else-if="creating" class="section narrow">
  <p class="eyebrow">Your pact</p>
  <h1>Make it yours.</h1>
  <p class="intro">Describe one action you can come back to. Choose what you want to record at your next check-in.</p>
  <form class="panel" @submit.prevent="create">
    <label>What will you do?<input v-model="title" required maxlength="100" placeholder="Ship one commit or practice for ten minutes"></label>
    <label>How many check-ins?<select v-model.number="days"><option v-for="d in [7,14,21,30]" :key="d" :value="d">{{d}}</option></select></label>
    <label>Proof method
      <select v-model="proofMethod">
        <option value="GitHub Commit">GitHub Commit</option>
        <option value="Strava GPS">Strava GPS</option>
        <option value="Photo / Note">Photo / Note</option>
        <option value="Daily Note">Daily Note</option>
      </select>
    </label>
    <label>What counts as proof? (optional)<input v-model="evidence" maxlength="180" placeholder="GitHub commit, Strava run, photo, or short note"></label>
    <label>Who’s in your corner? (optional)<input v-model="friend" maxlength="60" placeholder="A friend’s first name"></label>
    <p>Saved locally on this device so it works offline. No account needed.</p>
    <button class="button dark">Create my pact <ArrowRight/></button>
  </form>
</section>

<section v-else-if="path==='/pacts'" class="section narrow">
  <div class="dash-header">
    <div>
      <p class="eyebrow">Your journal</p>
      <h1>My pacts.</h1>
      <p class="intro">{{pacts.length?'Open a pact to add a check-in or copy your invitation.':'Your first pact starts with a single promise.'}}</p>
    </div>
    <a class="textlink" href="#/start">Start another pact →</a>
  </div>
  <a v-for="p in pacts" :key="p.id" class="row" :href="'#/pacts/'+p.id">
    <div><strong>{{p.title}}</strong> <small class="proof-pill">{{p.proofMethod || 'Daily Note'}}</small></div>
    <span>{{p.entries.length}} / {{p.days}} →</span>
  </a>
  <div class="detail-actions">
    <a class="button dark" href="#/start">Make a pact <ArrowRight/></a>
    <a class="social-btn" href="#/verify">Open Verification Center</a>
  </div>
</section>

<section v-else-if="pact" class="section narrow">
  <a class="textlink" href="#/pacts">← My pacts</a>
  <p class="eyebrow">{{pact.tribe}} · {{pact.proofMethod || 'Daily Note'}}</p>
  <h1>{{pact.title}}</h1>
  <p class="intro">{{pact.entries.length}} of {{pact.days}} check-ins complete</p>
  <progress :value="pact.entries.length" :max="pact.days" aria-label="Pact progress"></progress>
  <form v-if="pact.entries.length<pact.days && !pact.entries.some(e=>e.date===today())" class="panel" @submit.prevent="checkIn">
    <label>What did you do today?<textarea required maxlength="600" v-model="note" :placeholder="pact.evidence || 'Leave a note or a link.'"></textarea></label>
    <div class="detail-actions">
      <button class="button dark">Save check-in <Check/></button>
      <a class="social-btn" href="#/verify">Use GitHub / Strava / Photo</a>
    </div>
  </form>
  <p v-else class="callout">{{pact.entries.length>=pact.days?'Pact complete. You kept your word.':'Today’s check-in is saved.'}}</p>
  <article v-for="e in pact.entries" :key="e.date" class="entry"><small>{{e.date}}</small><p>{{e.note}}</p></article>
  <aside class="panel"><h3>Bring a friend in.</h3><p>{{invitation}}</p><button class="button dark" @click="copyInvite">{{copied?'Invitation copied':'Copy invitation'}}</button></aside>
</section>

<AuthView v-else-if="authMode" :mode="authMode" @authenticated="() => { location.hash = '/start' }" />

<LegalView v-else-if="path==='/privacy' || path==='/terms'" :page="path==='/privacy' ? 'privacy' : 'terms'" />
<HowItWorksView v-else-if="path==='/guide'" />
<OrganizationsView v-else-if="path==='/organizations'" />
<section v-else-if="!knownRoutes.has(path)" class="section"><h1>Page unavailable.</h1><a href="#/">Return home →</a></section>
<p role="alert" v-if="error">{{error}}</p></main><SiteFooter/>
</template>
