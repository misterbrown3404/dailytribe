<script setup>
import { computed, nextTick, onMounted, onBeforeUnmount, ref } from 'vue'
import { ArrowRight, Layers, Check, Users, Calendar, BookOpen } from '@lucide/vue'
import SiteFooter from './SiteFooter.vue'
import CheckInExample from './CheckInExample.vue'
import LandingStories from './LandingStories.vue'

const tribes = [
  {slug:'builders', name:'Builders Club', goal:'Ship one small change', days:30, proof:'A commit link and a sentence about what changed.', alt:'Code open on a laptop', desc:'Take your side project from the first sketch to something a friend can try.'},
  {slug:'runners', name:'Morning Miles', goal:'Get outside for a run', days:14, proof:'A route, a distance, or a note about the run.', alt:'Running shoes on outdoor steps', desc:'Pick a route that fits your morning and give a friend a reason to ask how it went.'},
  {slug:'readers', name:'The Reading Room', goal:'Read ten pages', days:21, proof:'A page range and one idea worth keeping.', alt:'A shelf of well-worn books', desc:'Finish the book on your bedside table and bring one good thought back each day.'},
]
const steps = [
  {icon:Calendar,title:'Make a promise.',text:'Choose one action you can repeat. Set a number of check-ins and decide what will count.'},
  {icon:Users,title:'Choose your support.',text:'Keep a journal for yourself, or send your pact to someone who’ll ask how it went.'},
  {icon:BookOpen,title:'Bring back proof.',text:'Record a few words or a link after each session. When your friend asks, you have a story to tell.'},
]
const route = () => location.hash.slice(1) || '/'
const path = ref(route())
const template = computed(() => tribes.find(t => path.value === '/tribes/'+t.slug || path.value === '/start/'+t.slug))
const creating = computed(() => path.value === '/start' || (template.value && path.value.startsWith('/start/')))
const key = 'dailytribe.pacts.v1'
const pacts = ref([]), error = ref(''), copied = ref(false)
try { const saved = JSON.parse(localStorage.getItem(key) || '[]'); if (Array.isArray(saved)) pacts.value = saved }
catch { error.value = 'Saved pacts could not be loaded on this device.' }
const pact = computed(() => pacts.value.find(p => path.value === '/pacts/'+p.id))
const goalDraft = ref('')
function startGoal() {
  if (goalDraft.value.trim()) location.hash = '/start'
}
const title = ref(''), days = ref(14), evidence = ref(''), friend = ref(''), note = ref('')
function skipNavigation() { document.getElementById('main-content')?.focus() }
function reset() {
  title.value = template.value?.goal || (path.value === '/start' ? goalDraft.value.trim() : '')
  days.value = template.value?.days || 14
  evidence.value = template.value?.proof || ''
  friend.value = ''; note.value = ''; copied.value = false
}
reset()
async function navigate() {
  path.value = route(); error.value = ''; reset()
  await nextTick(); document.querySelector('main')?.focus(); window.scrollTo(0,0)
}
onMounted(() => window.addEventListener('hashchange',navigate))
onBeforeUnmount(() => window.removeEventListener('hashchange',navigate))
function save(list) {
  try { localStorage.setItem(key,JSON.stringify(list)); pacts.value = list; error.value = ''; return true }
  catch { error.value = 'Could not save on this device. Check your browser storage settings.'; return false }
}
function create() {
  if (!title.value.trim()) { error.value = 'Write a daily action first.'; return }
  const item = {id:crypto.randomUUID(),title:title.value.trim(),days:days.value,evidence:evidence.value.trim(),friend:friend.value.trim(),tribe:template.value?.name || 'Independent pact',entries:[]}
  if (save([item,...pacts.value])) { goalDraft.value = ''; location.hash='/pacts/'+item.id }
}
const today = () => new Date().toLocaleDateString('en-CA')
function checkIn() {
  const item=pact.value
  if (!note.value.trim()) { error.value='Write a note about what you did.'; return }
  if (item.entries.length >= item.days || item.entries.some(e=>e.date===today())) return
  if(save(pacts.value.map(p=>p.id===item.id ? {...p,entries:[{date:today(),note:note.value.trim()},...p.entries]} : p))) note.value=''
}
const invitation = computed(() => pact.value ? [pact.value.friend ? 'Hey '+pact.value.friend+'!' : 'Hey!', 'My pact is to '+pact.value.title+' for '+pact.value.days+' check-ins.', pact.value.evidence && 'I’ll record: '+pact.value.evidence, 'Will you check in with me this week?'].filter(Boolean).join(' ') : '')
async function copyInvite() {
  try { await navigator.clipboard.writeText(invitation.value); copied.value=true }
  catch { error.value='Select the invitation text and copy it to share.' }
}
</script>
<template>
<a class="skip-nav" href="#main-content" @click.prevent="skipNavigation">Skip to content</a>
<header><div class="shell bar"><a class="brand" href="#/"><Layers/>DailyTribe</a><nav aria-label="Main navigation"><a href="#/guide">How it works</a><a href="#/tribes">Challenges</a><a href="#/pacts">My pacts</a></nav><a class="button dark compact" href="#/start">Make a pact <ArrowRight/></a></div></header>
<main id="main-content" tabindex="-1" class="shell" :key="path">
<section v-if="path==='/'" class="friend-hero">
  <img src="/photos/friend-pact.jpg" alt="Two runners getting ready together on an indoor track" fetchpriority="high">
  <div class="hero-shade"></div>
  <div class="hero-message"><h1>Set your goal.<br><em>Show up for it.</em></h1>
    <p>Practice guitar. Call your dad. Grow something on the balcony. Whatever matters to you, we help you turn it into a pact and keep showing up.</p>
    <form class="goal-starter" @submit.prevent="startGoal">
      <label for="first-goal">What do you want to do?</label>
      <div><input id="first-goal" v-model="goalDraft" required pattern=".*\S.*" maxlength="100" placeholder="Practice guitar for ten minutes"><button class="button lime">Set my goal <ArrowRight/></button></div>
      <p class="starter-terms">Free to start. No account needed. Saved in this browser.</p>
    </form>
  </div>
  <aside class="track-note"><small>Morning Miles · Example pact</small><strong>Run before breakfast.</strong><p><Check/> Day 4 · Two laps before work</p></aside>
</section>
<section v-if="path==='/' || path==='/guide'" class="section">
  <p class="eyebrow">How DailyTribe helps</p><component :is="path==='/'?'h2':'h1'">Give your goal a routine.</component>
  <div class="steps"><article v-for="step in steps" :key="step.title"><component :is="step.icon"/><h3>{{step.title}}</h3><p>{{step.text}}</p></article></div>
  <a v-if="path==='/guide'" class="button dark" href="#/start">Write your pact <ArrowRight/></a>
</section>
<CheckInExample v-if="path==='/'"/>
<section v-if="path==='/' || path==='/tribes'" class="section"><div class="section-head"><div><p class="eyebrow">Challenge library</p><component :is="path==='/'?'h2':'h1'">Pick a place to start.</component></div><p>Need an idea? Try one of these examples, or write a goal that fits your life.</p></div>
<div class="cards"><a v-for="t in tribes" :key="t.slug" class="card" :class="t.slug" :href="'#/tribes/'+t.slug"><img class="challenge-photo" :src="'/photos/'+t.slug+'.jpg'" :alt="t.alt" loading="lazy"><small>{{t.days}} check-ins</small><h3>{{t.name}}</h3><p class="challenge-desc">{{t.desc}}</p><span class="card-bottom">{{t.goal}} <ArrowRight/></span></a></div></section>
<LandingStories v-if="path==='/'"/>
<section v-else-if="template && !creating" class="section narrow"><a class="textlink" href="#/tribes">← Challenges</a><h1>{{template.name}}</h1><p class="intro">{{template.desc}}</p><img class="detail-photo" :src="'/photos/'+template.slug+'.jpg'" :alt="template.alt"><div class="panel"><small>{{template.days}} check-ins</small><h3>{{template.goal}}</h3><p>{{template.proof}}</p><a class="button dark" :href="'#/start/'+template.slug">Use this challenge <ArrowRight/></a></div></section>
<section v-else-if="creating" class="section narrow"><p class="eyebrow">Your pact</p><h1>Make it yours.</h1><p class="intro">Describe one action you can come back to. A few minutes of practice or one small task counts.</p><form class="panel" @submit.prevent="create"><label>What will you do?<input v-model="title" required maxlength="100" placeholder="Practice guitar for ten minutes"></label><label>How many check-ins?<select v-model.number="days"><option v-for="d in [7,14,21,30]" :key="d" :value="d">{{d}}</option></select></label><label>What counts as proof? (optional)<input v-model="evidence" maxlength="180" placeholder="A note about what I practiced"></label><label>Who’s in your corner? (optional)<input v-model="friend" maxlength="60" placeholder="A friend’s first name"></label><p>Your pact stays in this browser. You choose when to send an invitation.</p><button class="button dark">Create my pact <ArrowRight/></button></form></section>
<section v-else-if="path==='/pacts'" class="section narrow"><p class="eyebrow">Your journal</p><h1>My pacts.</h1><p class="intro">{{pacts.length?'Open a pact to add a check-in or copy your invitation.':'Your first pact starts with a single promise.'}}</p><a v-for="p in pacts" :key="p.id" class="row" :href="'#/pacts/'+p.id"><strong>{{p.title}}</strong><span>{{p.entries.length}} / {{p.days}} →</span></a><a class="button dark" href="#/start">Make a pact <ArrowRight/></a></section>
<section v-else-if="pact" class="section narrow"><a class="textlink" href="#/pacts">← My pacts</a><p class="eyebrow">{{pact.tribe}}</p><h1>{{pact.title}}</h1><p class="intro">{{pact.entries.length}} of {{pact.days}} check-ins complete</p><progress :value="pact.entries.length" :max="pact.days" aria-label="Pact progress"></progress><form v-if="pact.entries.length<pact.days && !pact.entries.some(e=>e.date===today())" class="panel" @submit.prevent="checkIn"><label>What did you do today?<textarea required maxlength="600" v-model="note" :placeholder="pact.evidence || 'Leave a note or a link.'"></textarea></label><button class="button dark">Save check-in <Check/></button></form><p v-else class="callout">{{pact.entries.length>=pact.days?'Pact complete. You kept your word.':'Today’s check-in is saved.'}}</p><article v-for="e in pact.entries" :key="e.date" class="entry"><small>{{e.date}}</small><p>{{e.note}}</p></article><aside class="panel"><h3>Bring a friend in.</h3><p>{{invitation}}</p><button class="button dark" @click="copyInvite">{{copied?'Invitation copied':'Copy invitation'}}</button></aside></section>
<section v-else-if="!['/guide','/tribes'].includes(path)" class="section"><h1>Page unavailable.</h1><a href="#/">Return home →</a></section>
<p role="alert" v-if="error">{{error}}</p></main><SiteFooter/>
</template>
