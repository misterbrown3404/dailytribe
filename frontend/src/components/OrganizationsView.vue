<script setup>
import { computed, ref } from 'vue'
import {
  ArrowRight,
  BarChart3,
  Briefcase,
  Building2,
  Check,
  GraduationCap,
  KeyRound,
  Megaphone,
  Pin,
  ShieldCheck,
  Sparkles,
  Users,
} from '@lucide/vue'

const audiences = [
  {
    tone: 'builders',
    icon: Users,
    who: 'Developer Communities',
    example: 'Run a 30-day open-source or side-project shipping sprint with automatic GitHub commit checks and zero crypto friction.',
    tags: ['GitHub OAuth', 'Zero Stake'],
  },
  {
    tone: 'readers',
    icon: GraduationCap,
    who: 'Universities & Campus Clubs',
    example: 'Host private study, reading, or coding cohorts for students—complete with invite codes and one-click CSV grading exports.',
    tags: ['Private Codes', 'CSV Export'],
  },
  {
    tone: 'polyglots',
    icon: Briefcase,
    who: 'Engineering & Product Teams',
    example: 'Keep internal engineering training, writing sprints, or wellness weeks accountable without putting employee wages at risk.',
    tags: ['Team Dashboard', 'Offline PWA'],
  },
  {
    tone: 'runners',
    icon: Megaphone,
    who: 'Brands & Community Sponsors',
    example: 'Reward verified finishers of a city 10K or creative sprint with swag or prizes—without forcing participants to deposit cash.',
    tags: ['Strava & Photo', 'Sponsor Rewards'],
  },
]

const cohorts = [
  {
    id: 'acme',
    tab: 'Acme Engineering',
    title: '14-Day Ship & Docs Sprint',
    visibility: 'Private Team',
    code: 'ACME14',
    members: 64,
    completion: 89,
    onTrack: 57,
    needsNudge: 7,
    proof: 'GitHub Commit',
    announcement: 'Pinned: Day 9 check-in is open—ship one PR review or small refactor before 6 PM local time.',
    leaders: [
      { name: 'Priya N.', streak: 14, status: 'On track' },
      { name: 'Marcus T.', streak: 13, status: 'On track' },
      { name: 'Hannah L.', streak: 12, status: 'On track' },
    ],
  },
  {
    id: 'campus',
    tab: 'Campus Dev Club',
    title: '21-Day Fall Builder Cohort',
    visibility: 'Members Only',
    code: 'CAMPUS21',
    members: 148,
    completion: 84,
    onTrack: 124,
    needsNudge: 24,
    proof: 'GitHub + Notes',
    announcement: 'Pinned: Demo Night is Friday! Keep your commit streak green to qualify for club merch.',
    leaders: [
      { name: 'Tunde A.', streak: 21, status: 'On track' },
      { name: 'Chloe W.', streak: 20, status: 'On track' },
      { name: 'Kenji S.', streak: 19, status: 'On track' },
    ],
  },
  {
    id: 'cityrun',
    tab: 'Stride Athletics',
    title: 'City 10K Morning Prep',
    visibility: 'Sponsored Public',
    code: 'STRIDE10K',
    members: 312,
    completion: 91,
    onTrack: 284,
    needsNudge: 28,
    proof: 'Strava GPS',
    announcement: 'Pinned: All verified finishers unlock the weekend hydration kit—zero entry deposit required.',
    leaders: [
      { name: 'Samira K.', streak: 28, status: 'On track' },
      { name: 'Lucas M.', streak: 27, status: 'On track' },
      { name: 'Nora B.', streak: 26, status: 'On track' },
    ],
  },
]

const activeCohortId = ref('acme')
const activeCohort = computed(
  () => cohorts.find((c) => c.id === activeCohortId.value) || cohorts[0]
)

const capabilities = [
  ['Cohort templates', 'Launch a 7, 14, 21, or 30-day sprint in under a minute with preset verification rules.'],
  ['Private invite codes', 'Keep challenges restricted to your campus, Slack workspace, or club via #/join codes.'],
  ['Zero-risk rewards', 'Sponsor finisher perks, swag, or prize pools without requiring member deposits.'],
  ['Progress & nudge signals', 'Spot who is on track and who missed a check-in without intrusive tracking.'],
  ['Pinned announcements', 'Keep weekly milestones and demo-day notes visible at the top of your tribe.'],
  ['Read-only verification', 'Verify via GitHub, Strava, photos, or offline notes—with provider outage protection.'],
  ['Moderation & fairness', 'Review flagged entries and keep public cohort leaderboards authentic.'],
  ['Instant CSV / JSON export', 'Download verified finisher records for grades, stipends, or sponsor rewards.'],
]

const tiers = [
  {
    name: 'Community',
    price: 'Free',
    note: 'For open tribes & hobby clubs',
    featured: false,
    items: [
      'Public interest-based tribes',
      'GitHub, Strava, photo & note proof',
      'Opt-in leaderboards',
      'Installable offline PWA',
    ],
    cta: 'Start free',
    href: '#/start',
  },
  {
    name: 'Team & Campus',
    price: 'Team plan',
    note: 'For engineering teams, clubs & schools',
    featured: true,
    items: [
      'Everything in Community',
      'Private invite-code cohorts (#/join)',
      'Organizer dashboard & analytics',
      'CSV / JSON export & moderation',
    ],
    cta: 'Try interactive join flow',
    href: '#/join',
  },
  {
    name: 'Sponsored Cohort',
    price: 'Per campaign',
    note: 'For brands & developer ecosystems',
    featured: false,
    items: [
      'Featured placement in Tribe Explorer',
      'Custom verification workflows',
      'Reward finisher pools without deposits',
      'Verified campaign reporting',
    ],
    cta: 'Create a challenge',
    href: '#/start',
  },
]

const faqs = [
  [
    'Do our employees or students have to stake money?',
    'No. DailyTribe is built for zero-gamble accountability. Teams and campuses get verified GitHub, Strava, photo, and journal check-ins without deposits, credit purchases, or crypto wallets.',
  ],
  [
    'Can we keep challenges private to our organization?',
    'Yes. Private cohorts stay hidden from the public directory and are joined strictly via invite codes on the Join with Code screen.',
  ],
  [
    'Can brands or employers still sponsor rewards?',
    'Yes—sponsors can reward verified finishers with perks, swag, or prize pools without forcing participants to put their own money at risk.',
  ],
  [
    'How do organizers export results for prizes or grades?',
    'Organizers can export verified streak counts and completion logs cleanly in CSV or JSON format.',
  ],
]
</script>

<template>
  <section class="section app-view org-shell" aria-labelledby="org-title">
    <header class="legal-banner org-banner">
      <div class="legal-banner-top">
        <span class="legal-eyebrow"><i aria-hidden="true"></i> DailyTribe for Organizations</span>
        <a href="#/join" class="guide-pill-cta"><KeyRound aria-hidden="true" /> Have an invite code? Join →</a>
      </div>

      <div class="org-hero-grid">
        <div>
          <h1 id="org-title" class="legal-display">
            Challenges for your<br />
            <em>team or campus.</em>
          </h1>
          <p class="legal-summary org-summary">
            Give your community, engineering team, or student club a goal worth finishing—verified via GitHub, Strava, photos, and notes with zero financial gamble.
          </p>
          <div class="guide-hero-actions org-hero-actions">
            <a href="#/start" class="button lime">Start a pact <ArrowRight aria-hidden="true" /></a>
            <a href="#/join" class="closing-alt">Join with a code →</a>
          </div>
        </div>

        <aside class="org-float-card" aria-label="Organization cohort preview">
          <div class="org-float-head">
            <span class="auth-pill"><Building2 aria-hidden="true" /> Campus Dev Club</span>
            <small>Zero deposits</small>
          </div>
          <strong>21-Day Fall Builder Cohort</strong>
          <div class="org-float-metrics">
            <div><span>148</span><small>Active</small></div>
            <div><span>84%</span><small>Completion</small></div>
            <div><span>GitHub</span><small>Verified</small></div>
          </div>
        </aside>
      </div>
    </header>

    <section class="section" aria-labelledby="who-heading">
      <div class="section-head">
        <div>
          <p class="eyebrow">Built for groups</p>
          <h2 id="who-heading">Who runs cohorts on DailyTribe.</h2>
        </div>
        <p>No wallets, no 18+ crypto barriers—just clear goals and verified momentum for every member.</p>
      </div>

      <div class="org-audience-grid">
        <article
          v-for="item in audiences"
          :key="item.who"
          class="org-audience-card"
          :class="item.tone"
        >
          <div class="dt-rhythm-top">
            <span class="dt-rhythm-icon"><component :is="item.icon" aria-hidden="true" /></span>
          </div>
          <h3>{{ item.who }}</h3>
          <p>{{ item.example }}</p>
          <div class="org-tags">
            <span v-for="tag in item.tags" :key="tag" class="proof-pill">{{ tag }}</span>
          </div>
        </article>
      </div>
    </section>

    <section class="section org-console-section" aria-labelledby="console-heading">
      <div class="section-head">
        <div>
          <p class="eyebrow">Interactive organizer preview</p>
          <h2 id="console-heading">See your cohort pulse at a glance.</h2>
        </div>
        <p>Switch between sample organizations to preview completion tracking, invite codes, and CSV export.</p>
      </div>

      <div class="dt-persona-tabs" role="tablist" aria-label="Sample organizations">
        <button
          v-for="c in cohorts"
          :key="c.id"
          type="button"
          role="tab"
          :aria-selected="activeCohortId === c.id"
          class="dt-persona-tab"
          :class="{ active: activeCohortId === c.id }"
          @click="activeCohortId = c.id"
        >
          <BarChart3 aria-hidden="true" />
          <span>{{ c.tab }}</span>
        </button>
      </div>

      <Transition name="auth-swap" mode="out-in">
        <div :key="activeCohort.id" class="org-console-card">
          <div class="org-console-top">
            <div>
              <div class="card-meta">
                <small>{{ activeCohort.visibility }}</small>
                <small class="proof-pill">{{ activeCohort.proof }}</small>
              </div>
              <h3>{{ activeCohort.title }}</h3>
            </div>
          </div>

          <div class="org-kpi-row">
            <div class="org-kpi">
              <small>Active Members</small>
              <strong>{{ activeCohort.members }}</strong>
            </div>
            <div class="org-kpi">
              <small>On Track Today</small>
              <strong>{{ activeCohort.onTrack }}</strong>
            </div>
            <div class="org-kpi">
              <small>Needs a Nudge</small>
              <strong>{{ activeCohort.needsNudge }}</strong>
            </div>
            <div class="org-kpi">
              <small>Completion Rate</small>
              <strong>{{ activeCohort.completion }}%</strong>
            </div>
          </div>

          <div class="org-progress-wrap">
            <div class="org-progress-bar" aria-hidden="true">
              <span :style="{ width: `${activeCohort.completion}%` }"></span>
            </div>
          </div>

          <div class="org-console-bottom">
            <div class="org-pin-box">
              <Pin aria-hidden="true" />
              <p>{{ activeCohort.announcement }}</p>
            </div>

            <div class="org-mini-leaders">
              <div v-for="(leader, idx) in activeCohort.leaders" :key="leader.name" class="org-leader-row">
                <span>#{{ idx + 1 }} <strong>{{ leader.name }}</strong></span>
                <small>{{ leader.streak }}d streak · {{ leader.status }}</small>
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </section>

    <section class="section" aria-labelledby="cap-heading">
      <div class="org-cap-grid">
        <div>
          <p class="eyebrow">Organizer toolkit</p>
          <h2 id="cap-heading">Everything you need to run a cohort.</h2>
          <p class="intro">Your organization gets clean member visibility, private invite codes, and automated verification—without managing deposits or disputes over money.</p>
        </div>
        <ul class="org-cap-list">
          <li v-for="[title, desc] in capabilities" :key="title" class="org-cap-item">
            <span class="org-cap-check"><Check aria-hidden="true" /></span>
            <div>
              <h3>{{ title }}</h3>
              <p>{{ desc }}</p>
            </div>
          </li>
        </ul>
      </div>
    </section>

    <section class="section" aria-labelledby="tiers-heading">
      <div class="section-head">
        <div>
          <p class="eyebrow">Simple plans</p>
          <h2 id="tiers-heading">Start free with your community.</h2>
        </div>
        <p>Launch a public tribe today, or upgrade when you want private cohorts, analytics, and exports.</p>
      </div>

      <div class="org-tiers-grid">
        <article
          v-for="tier in tiers"
          :key="tier.name"
          class="org-tier-card"
          :class="{ featured: tier.featured }"
        >
          <div class="org-tier-top">
            <small>{{ tier.note }}</small>
            <span v-if="tier.featured" class="auth-pill"><Sparkles aria-hidden="true" /> Popular</span>
          </div>
          <h3>{{ tier.name }}</h3>
          <div class="org-tier-price">{{ tier.price }}</div>
          <ul class="org-tier-items">
            <li v-for="item in tier.items" :key="item">
              <Check aria-hidden="true" /> <span>{{ item }}</span>
            </li>
          </ul>
          <a :href="tier.href" class="button" :class="tier.featured ? 'lime' : 'dark'">
            {{ tier.cta }} <ArrowRight aria-hidden="true" />
          </a>
        </article>
      </div>
    </section>

    <section class="section faq">
      <div>
        <p class="eyebrow">Organizer FAQ</p>
        <h2>Questions from team &amp; club leads.</h2>
      </div>
      <div>
        <details v-for="[q, a] in faqs" :key="q">
          <summary>{{ q }}</summary>
          <p>{{ a }}</p>
        </details>
      </div>
    </section>

    <aside class="legal-cta-banner">
      <div>
        <p class="eyebrow">Ready to launch</p>
        <h2>Give your team or campus a streak to finish.</h2>
        <p>Try joining a sample cohort with an invite code, or create a free DailyTribe account.</p>
      </div>
      <div class="legal-cta-actions">
        <a href="#/join" class="button lime">Join with Invite Code <ArrowRight aria-hidden="true" /></a>
        <a href="#/start" class="closing-alt">Start a pact →</a>
      </div>
    </aside>
  </section>
</template>
