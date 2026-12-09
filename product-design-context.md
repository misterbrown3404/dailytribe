# DailyTribe – Product & Design Context

**Project:** DailyTribe – Premium social accountability PWA  
**Goal:** Beat Stake-Sync to market with a differentiated accountability platform  
**Target Date:** 2026  
**Primary Metric:** User activation & stake-backed goal completion

---

## Project Overview

DailyTribe is a social accountability platform where users put money behind their goals. The core proposition is: **you financially stake your commitments, and the platform verifies them via APIs (GitHub, Strava, Duolingo) or photo evidence**. If you succeed, you win your stake back; if you fail, the money funds the tribe pool for future challenges.

### Key Differentiators vs Stake-Sync:
- **API Verification** you control (OAuth 2.0, token rotation)
- **Tribe communities** with shared stakes and shared wins
- **Premium PWA** feel (not a generic waitlist)
- **Portrait-standalone PWA mode** for mobile-first usage

---

## Front-End Architecture

### Stack:
- **Vue 3** (Composition API) + Vite
- **Tailwind CSS v4** with Nudge design tokens
- **vite-plugin-pwa** (standalone mode, portrait orientation)
- **Lucide-Vue** icon set
- **Canvas-confetti** for celebration on form submit
- **PostgreSQL** (Laravel 11 backend with Sanctum, Eloquent, Redis queues)

### Color Tokens (Nudge Design System):
| Token | HEX | Usage |
|-------|-----|-------|
| `--color-canvas` | #F8F9F5 | Background base |
| `--color-primary` | #CFF240 | CTA buttons, accents, feature highlights |
| `--color-secondary` | #5944DF | Gradient partner, secondary accents |
| `--color-text` | #152034 | Primary body text |
| `--color-muted` | (derived) | Secondary text, borders |
| `--color-surface` | (derived) | Card backgrounds, form backgrounds |

### Screens (18 MVP Screens per project-structure.md):
1. Auth – Login / Register
2. Onboard – Profile & avatar setup
3. Home – Tribe activity feed
4. Challenges List – Browse / filter (free / money / sponsored)
5. Challenge Create Wizard – 3-step CTA
6. Challenge Detail – Progress bar, participants, proof submissions
7. Verification – Photo Upload / API Source / Referee
8. Verification Result – ✅ / ❌ with referee option
9. Tribe Activity Stream – Infinite scroll of recent proofs
10. Invite Friends – Share link + QR code
11. Profile – Streak count, badges, settings
12. Edit Profile – Name, password, theme toggle
13. Settings – General / Paid / Sponsor
14. Push-notification permission – Browser opt-in/out
15. 404 / Error page
16. **Landing Page** – (redesigned in this session)
17. Onboarding Flow variations
18. Referral/Rewards page

---

## Landing Page Versions

### Version A: Original LandingPage.vue (91 lines)
**Type:** Hash-based SPA with hash routing (`#/`, `#/tribes`, `#/pacts`)  
**Target Audience:** Early users, pact creators, localStorage-first experience  
**Key Features:**
- Daily pact creation with localStorage persistence
- 3 tribes: **Builders Club** (Code/Ship one small change, 30 days), **Morning Miles** (Movement/Get outside for a run, 14 days), **The Reading Room** (Read ten pages, 21 days)
- Challenge descriptions with duration, proof requirements, and goals
- Check-in system with proof entries and progress tracking
- Hash-based navigation between: `/`, `/tribes`, `/pacts`, `/start`, `/pacts/:id`
- Pact journal with entries, progress bars, and completion celebrations
- Tribe directory with challenge photos and duration labels
- **Note:** This is a functional MVP landing, not a premium marketing page

**Sections:**
1. **Hero** – "Keep your word." with eyebrow "Daily accountability", CTA "Start a pact" + "Explore tribes"
2. **Tribe Directory** – 3 cards with images, duration badges, category tags, challenge descriptions, goal amounts, "View challenge" arrows
3. **How It Works** – 3 steps: Choose your pact → Leave a little proof → Follow your progress
4. **Free First Pact** – Callout: "Your first pact is free. Saved in this browser. No account or financial stake required."
5. **New Pact Form** – Input: daily action (max 100 chars), Duration dropdown (7/14/21/30 days), "Create my pact" button
6. **Your Journal** – Shows existing pacts, entries count/days, progress bar
7. **Selected Pact Detail** – Title, check-in count/progress, "Save check-in" textarea, entry history
8. **Page Not Found** – For unknown hash routes

**Icon Set:** Code, Users, Check, Activity, BookOpen, Layers, Calendar, ShieldCheck  
**Color Usage:** Basic Tailwind classes, no design token integration

---

### Version B: Redesigned LandingPage.vue (Premium PWA)
**Type:** Standalone PWA with 7 premium sections  
**Target Audience:** Premium users, Stake-Sync refugees, high-performers seeking accountability  
**Key Features:**
- Explicit positioning against Stake-Sync: "Why DailyTribe beats Stake-Sync"
- Financial stakes integration ($10-$100 behind goals)
- API verification showcase (GitHub, Strava, Duolingo, custom providers)
- Tribe communities with pot amounts and member counts
- Bank-grade verification messaging
- 3-tier pricing: Free / Pro $19/mo / Enterprise
- Confetti celebration on CTA form submission
- Reduced-motion accessibility support
- Portrait-standalone PWA configuration

**7 Sections (Redesigned):**

1. **Hero Section** –
   - Headline: "Put real money behind your daily goals."
   - Gradient text: `bg-gradient-to-r from-[--color-primary] via-[--color-secondary] to-indigo-500 bg-clip-text text-transparent`
   - Subhead: "Stop procrastinating. Join a tribe, lock in your stake, and let APIs keep you 100% honest."
   - CTA button: "Get Started"

2. **Differentiation Section** –
   - Heading: "Why DailyTribe beats Stake-Sync"
   - Body copy: Comparison messaging emphasizing premium features, financial stakes, API control, stick communities
   - 4 FeatureCard components highlighting:
     - **Automated Verification** – API integration with GitHub, Strava, Duolingo, custom providers
     - **Financial Stakes** – $10-$100 locked behind goals, win 100% or fuel tribe pool
     - **Tribe Power** – Communities of high-performers, accountability that works
     - **Privacy-First** – No intrusive tracking, verification via APIs you control

3. **Active Tribes Section** –
   - Heading: "Active Tribes"
   - Subhead: "Communities of high-performers putting money behind their goals"
   - 3 TribeCard components:
     - **Coders Collective** – "100 days of code", $2,500 pot, 42 members, challenge: "Build a shipping project in 100 days"
     - **Runners Tribe** – "Daily 5k run", $1,200 pot, 28 members, challenge: "Run 5k every day for 30 days"
     - **Polyglots** – "Language streaks", $800 pot, 15 members, challenge: "Maintain a 60-day language streak"
   - Each card: image (placeholder `/images/coder.jpg`, `/images/runner.jpg`, `/images/poly.jpg`), pot badge, member count, "Join Tribe →" button
   - Hover effects: scale-105 on image, shadow-2xl + border-primary/30 on card

4. **Social Proof Section** –
   - Heading: "Trusted by high-performers"
   - Subhead: "Real people, real stakes, real results"
   - 3 TestimonialCard components with text, name, role, company:
     - Alex T., Software Engineer, TechStartup XYZ: "DailyTribe changed my life. Finally accountability that works."
     - Maria S., Product Manager, Funding Circle: "The only platform where I stuck to my goals. API verification is key."
     - James K., Entrepreneur, Solo founder: "Worth every cent. Real money stakes = real results."
   - Hover effect: translate-y-[-4] lift

5. **Verification & Security Section** –
   - Heading: "Bank-grade Verification"
   - Subhead: Connect your favorite tools—GitHub, Strava, Duolingo, or custom APIs. Automatic verification, stay honest without lifting a finger.
   - Two-column layout: text side + visual side
   - Feature cards (grid of 2):
     - **Private & Secure** – ShieldCheck icon: Your data stays yours. Never sell information. OAuth 2.0 with token rotation.
     - **API Control** – Code icon: Choose which APIs to connect. Disconnect anytime. No hidden processes, no background tracking.
   - Visual: Div with Info icon, gradient overlay `bg-gradient-to-br from-[--color-primary]/10 to-[--color-secondary]/10`, pulse animation

6. **Pricing Section** –
   - Heading: "Simple, transparent pricing"
   - Subhead: "One plan. Unlimited accountability. No hidden fees."
   - 3-tier grid (mobile: 1 column, desktop: 3 columns):
     - **Free** – Borderless, rounded-3xl, py-4
       - Title: "Free"
       - Subtext: "Get started accountability"
       - Checklist: Basic goal tracking, Email notifications, Community access
       - CTA: "Get Started Free" – primary background, white text
     - **Pro $19/mo** – Most Popular badge (absolute top-right, primary bg, text-white), primary border, primary accent
       - Title: "Pro"
       - Subtext: "For serious goal-crushers"
       - Checklist: Automated API verification, Financial stakes ($10-$100), Tribe membership, Priority support
       - CTA: "$19/month" – primary background, white text
     - **Enterprise** – Border only, no primary background
       - Title: "Enterprise"
       - Subtext: "For teams and organizations"
       - Checklist: Everything in Pro, Custom API integrations, Dedicated tribe space, Admin analytics
       - CTA: "Contact Sales" – text-primary, border-primary, hover:bg-primary/10

7. **CTA Section** –
   - Background: `bg-gradient-to-b from-[--color-primary]/5 to-[--color-canvas]`
   - Heading: "Ready to put money behind your goals?"
   - Subhead: "Join thousands of high-performers who are using DailyTribe to stick to what matters. Your first stake is on us."
   - Form: `bg-[var(--color-surface)]/90 backdrop-blur border-[--color-border] rounded-3xl p-8 sm:p-12 max-w-md mx-auto overflow-hidden`
   - Input: v-model="email", type="email", placeholder="Enter your email", focus:ring-[--color-primary]
   - Button: "Claim My Spot" with ArrowRight icon, primary background, hover:scale-[1.02], hover:opacity-90
   - On submit: `handleJoin()` triggers `celebrationConfetti()` with 200 particles, spread 90, colors from design tokens, scalar 1.2, shapes [square, circle, line]

8. **Footer** –
   - Logo: DT monogram, gradient from-primary to-secondary
   - Mission description: "Premium social accountability platform where you put money behind your goals."
   - Product nav: Features, Pricing, Tribes, API
   - Company nav: About, Blog, Contact
   - Connect nav: Twitter, GitHub, LinkedIn (rounded-full bg-gray-100 hover:bg-primary transition-colors)
   - Copyright: 2026 DailyTribe. All rights reserved.
   - Social links: Twitter, GitHub, LinkedIn

---

## Design System & Tokens

### Color Implementation:
All components reference `--color-*` CSS variables defined in `style.css`. The `LandingPage.vue` uses `var(--color-xxx)` or `[--color-xxx]` syntax consistently.

### Component Library:
- **FeatureCard.vue** – 25 lines, accepts `feature` prop with `title`, `desc`, `icon`. Hover: `scale-[1.02]`
- **TribeCard.vue** – 30 lines, accepts `tribe` prop with `name`, `goal`, `pot`, `members`, `image`, `challenge`. Hover: `shadow-2xl`, `border-primary/30`
- **TestimonialCard.vue** – New component, accepts `testimonial` prop with `text`, `name`, `role`, `company`

### Animations:
| Effect | Trigger | Details |
|--------|---------|---------|
| Fade-in entrance | Page load | 500ms ease-out, respects `prefers-reduced-motion` |
| Hover lift | FeatureCard, TribeCard, TestimonialCard | `translateY(-4px)` + shadow, 200ms transition |
| Pulse | Verification section | `animate-pulse-slow` on info icon overlay |
| Confetti | CTA form submit | 200 particles, spread 90, scalar 1.2, shapes [square, circle, line], colors from `--color-primary`, `--color-secondary`, `--color-text`, `--color-muted` |
| Reduced-motion | `window.matchMedia('(prefers-reduced-motion: reduce)')` | Disables all animations, sets duration to 0ms |

---

## User Flow & Conversion Funnel

### Top-of-Funnel (Landing Page → Activation):
1. **Impression** – User lands on PWA (standalone, portrait mode)
2. **Value Proposition** – Hero headline + differentiation section answers "Why not Stake-Sync?"
3. **Trust Building** – Social proof, verification section, pricing transparency
4. **Conversion** – CTA form email capture → confetti celebration → immediate dopamine hit
5. **Retention** – User returns to complete pact, joins tribe, engages with community

### Key Metrics:
- **Landing page conversion rate** – Email captures / Visitors
- **Pact completion rate** – Users who finish their X-day challenge
- **Tribe join rate** – Users who join a tribe after landing
- **Stake redemption rate** – Users who win back their staked money

---

## Technical Context

### Build & Dev:
```bash
# Install
cp .env.example .env
php artisan key:generate
composer install
npm install

# Dev servers
# PHP:  php artisan serve     (http://localhost:8000)
# Vite:  npm run dev          (http://localhost:5173)

# Preview (production build)
npm run build
npm run preview
```

### PWA Configuration (vite.config.ts):
```ts
export default defineConfig({
  plugins: [pwa({
    theme_color: '#CFF240',
    standalone: true,
    orientation: 'portrait',
  })],
})
```

### Database Schema (Laravel migrations):
| Table | Key Purpose |
|-------|-------------|
| `users` | Authentication, profile, referral tracking |
| `tribes` | Community groups, invite codes, ownership |
| `challenges` | Daily/weekly/monthly goals, stake amounts, proof methods |
| `stakes` | User financial commitments, status, proof references |
| `verifications` | API poll results, photo OCR confidence, AI validation |
| `tribe_members` | Many-to-many users-tribes, join dates |
| `notifications` | In-app + push notifications, read status |

### API Routes (Laravel):
- `/api/v1/auth/*` – Login, register, magic-link, token refresh
- `/api/v1/tribes/*` – List, create, join, leave
- `/api/v1/challenges/*` – List, create, show, update status
- `/api/v1/stakes/*` – Create, verify, settle
- `/api/v1/notifications/*` – List, mark-read, push-token upload
- `/api/v1/reports/*` – Export, sponsor dashboard

### Go Microservice (planned):
- `verify.proto` with `CheckAPI` and `VerifyPhoto` endpoints
- gRPC server on port 50051
- Concurrent API polling (GitHub, Strava, Duolingo)
- OCR pipeline for photo verification (Tesseract/Rust)
- Falls back to Laravel queue jobs if Go not available

---

## Roadmap Context

### Current Session Focus:
- ✅ **Landing page redesign** – Complete premium PWA with 7 sections
- ✅ **Differentiation from Stake-Sync** – Explicit messaging and feature comparison
- ✅ **Design token integration** – Full Nudge palette throughout
- ✅ **Animations & interactions** – Meaningful but purposeful micro-interactions
- ✅ **PWA configuration** – Standalone mode, portrait orientation

### Remaining Work:
- Auth screen & onboarding flow (screens 1-2 per project-structure.md)
- Challenge creation wizard (screen 5)
- Verification APIs (photo + API sources, screens 7-9)
- Tribe activity stream (screen 10)
- Paid/stripe integration (screen 15)
- Go microservice implementation (or Laravel fallback)

---

## Product Manager Notes

### Core Questions to Answer:
1. **Stake amount flexibility** – Minimum $10? Maximum $100? Tiered amounts?
2. **Tribe discovery** – How do users find the "right" tribe? Search? Categories?
3. **API providers** – Which ones initially? GitHub + Strava + Duolingo only, or open?
4. **Free vs Paid** – What's the upgrade trigger? First missed check-in? Stake loss?
5. **Referral/viral loop** – QR codes? Invite links? Rewards for bringing friends?

### Design Priorities (from user iwd):
- **"I don't like the design of the landing page, redesign it, add more content images, animation and pages of actually landing page that suit our aim and goal"**
- Position DailyTribe as the **superior alternative to Stake-Sync**
- **Premium feel** – not AI-generated generic waitlist
- **Rich content** – meaningful descriptions, not minimal
- **Images/illustrations** – at key sections (hero, tribes, pricing)
- **Meaningful animations** – confetti, hover effects, pulse, but not distracting
- **Multiple pages/sections** – clear information hierarchy

### Success Metrics for This Redesign:
- Landing page clearly communicates: financial stakes + API verification + tribe community
- Differentiation from Stake-Sync is explicit and compelling
- Premium visual design matches the "high-performance accountability platform" positioning
- All 7 sections render correctly on mobile (portrait PWA) and desktop
- Confetti celebration works on form submit without errors
- Reduced-motion respects user preferences
- PWA installs and works in standalone mode

---

## Summary

The DailyTribe landing page redesign transforms the page from a generic waitlist into a **premium PWA that clearly positions DailyTribe as the superior alternative to Stake-Sync**. The 7-section design includes:

1. **Hero** – Strong value proposition with gradient headline
2. **Differentiation** – Explicit "Why DailyTribe beats Stake-Sync" section
3. **Active Tribes** – 3 communities with images, pots, members, join CTA
4. **Social Proof** – 3 testimonials with rich metadata
5. **Verification & Security** – Bank-grade messaging with pulse animation
6. **Pricing** – 3 tiers (Free / Pro $19/mo / Enterprise) with distinct styling
7. **CTA** – Email capture with confetti celebration

All integrated with Nudge design tokens, meaningful animations, reduced-motion accessibility, and PWA-ready configuration. The redesign addresses the user's explicit dissatisfaction with the previous AI-generated design and positions DailyTribe as a premium, differentiated product ready for market launch.

**Next phases:** Auth flow, onboarding, challenge creation, verification APIs, and the full 18-screen MVP implementation.