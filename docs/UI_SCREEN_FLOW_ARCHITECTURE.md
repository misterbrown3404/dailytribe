# DailyTribe – UI Screen Architecture & User Flow Specification

**Project:** DailyTribe  
**Framework:** Laravel for Go (`go.laravel.com`) + Inertia v3 + React + TypeScript + Tailwind CSS v4  
**Date:** December 2026  
**Status:** In Progress (Phase 1: Complete UI Architecture & Auth Screens)

---

## Overview

This document outlines the complete screen inventory, user flow progression, and technical layout requirements for DailyTribe. DailyTribe is built as a full-stack Laravel for Go application with an Inertia + React frontend.

---

## Screen Inventory & Master User Flow

The application flow moves sequentially from guest onboarding to active goal staking and automated verification.

```
[Landing Page / Marketing]
       │
       ▼
[1. Register / Sign Up]  ───(Already have account)───►  [2. Sign In / Login]
       │                                                      │
       └───────────────────────┬──────────────────────────────┘
                               ▼
                    [3. Onboarding & Avatar Setup]
                               │
                               ▼
                    [4. Main Dashboard / Tribe Feed]
                               │
           ┌───────────────────┼───────────────────┐
           ▼                   ▼                   ▼
[5. Challenge Explorer]  [6. Create Challenge]   [7. User Profile & Streaks]
           │                   │                   │
           ▼                   ▼                   ▼
[8. Challenge Detail]  [9. Verification Portal] [10. Settings & API Keys]
```

---

## Screen Detailed Breakdown

### Phase 1: Authentication & Onboarding (Current Focus)

#### Screen 1: Sign Up / Registration (`/register` -> `resources/js/pages/Auth/Register.tsx`)
* **Purpose:** Create a new user account with initial goal preferences.
* **Why We Need It:** Captures identity, establishes user account state, and seamlessly transitions users into their first pact or tribe membership.
* **Layout & Components:**
  * Clean, focused split-layout or centered card matching DailyTribe dark/light theme options.
  * Form inputs: Full Name, Email Address, Password, and Password Confirmation.
  * Social Auth / OAuth options (GitHub for developers, Strava for athletes, Google/Apple).
  * Direct link to Sign In page for existing users.
  * Terms & Privacy agreement checkbox.

#### Screen 2: Sign In / Login (`/login` -> `resources/js/pages/Auth/Login.tsx`)
* **Purpose:** Authenticate existing users into their session.
* **Why We Need It:** Provides access to active pacts, streak stats, tribe discussions, and monetary balances.
* **Layout & Components:**
  * Email and Password input fields with real-time validation error display.
  * "Remember Me" session toggle.
  * "Forgot Password?" trigger linking to password reset request flow.
  * One-click OAuth login options.

#### Screen 3: Onboarding & Profile Setup (`/onboarding` -> `resources/js/pages/Auth/Onboarding.tsx`)
* **Purpose:** Collect avatar, time zone, primary goal interest (Coding, Running, Reading, Languages), and initial API connections.
* **Why We Need It:** Customizes the user dashboard, sets baseline streak metrics, and prompts early API connection (e.g. GitHub OAuth).

---

### Phase 2: Core Platform & Tribe Management

#### Screen 4: Main Dashboard / Tribe Activity Feed (`/dashboard` -> `resources/js/pages/Dashboard.tsx`)
* **Purpose:** The central hub displaying active pacts, daily check-in status, and real-time activity from joined tribes.
* **Why We Need It:** Provides immediate clarity on today's goals and social proof from fellow tribe members.

#### Screen 5: Challenge & Tribe Explorer (`/tribes` -> `resources/js/pages/Tribes/Index.tsx`)
* **Purpose:** Browse, search, and filter tribes by category, duration (7, 14, 30 days), proof type (GitHub, Strava, Photo), and stake amount ($0, $10, $50).
* **Why We Need It:** Encourages discovery and community joining.

#### Screen 6: Challenge Detail & Join Page (`/tribes/{slug}` -> `resources/js/pages/Tribes/Show.tsx`)
* **Purpose:** Deep dive into a specific tribe's rules, active members, pool money, and daily verification criteria.
* **Why We Need It:** Builds trust before a user commits financial stakes or daily time.

#### Screen 7: Challenge Creation Wizard (`/tribes/create` -> `resources/js/pages/Tribes/Create.tsx`)
* **Purpose:** Step-by-step form to create a custom tribe or pact with defined verification criteria, stake amounts, and duration.
* **Why We Need It:** Empowers users to launch custom accountability challenges for their own groups.

---

### Phase 3: Verification & User Settings

#### Screen 8: Daily Verification Submission Portal (`/pacts/{id}/verify` -> `resources/js/pages/Pacts/Verify.tsx`)
* **Purpose:** Submit daily proof (upload photo/screenshot, trigger immediate GitHub API sync, or input manual proof).
* **Why We Need It:** Core operational screen for fulfilling daily pact obligations.

#### Screen 9: User Profile & Streak History (`/profile` -> `resources/js/pages/Profile/Show.tsx`)
* **Purpose:** Displays user badge showcase, total stakes won/lost, active streaks, and past pact history.
* **Why We Need It:** Gamification engine to retain users long-term.

#### Screen 10: Account & Integrations Settings (`/settings` -> `resources/js/pages/Settings/Edit.tsx`)
* **Purpose:** Manage connected OAuth accounts (GitHub, Strava, Duolingo), payment methods, and email/push notification preferences.
* **Why We Need It:** Ensures security, control over data privacy, and smooth stake payouts.

---

## Implementation Log & Progress Tracking

| Screen # | Screen Name | Route | React Component Path | Status |
|---|---|---|---|---|
| 0 | Landing Page | `/` | `resources/js/pages/Welcome.tsx` | Completed |
| 1 | Sign Up / Register | `/register` | `resources/js/pages/Auth/Register.tsx` | Next (In Progress) |
| 2 | Sign In / Login | `/login` | `resources/js/pages/Auth/Login.tsx` | Next (In Progress) |
| 3 | Onboarding Flow | `/onboarding` | `resources/js/pages/Auth/Onboarding.tsx` | Planned |
| 4 | Main Dashboard | `/dashboard` | `resources/js/pages/Dashboard.tsx` | Planned |
| 5 | Tribe Explorer | `/tribes` | `resources/js/pages/Tribes/Index.tsx` | Planned |
| 6 | Tribe Detail | `/tribes/{slug}` | `resources/js/pages/Tribes/Show.tsx` | Planned |
| 7 | Create Tribe Wizard | `/tribes/create` | `resources/js/pages/Tribes/Create.tsx` | Planned |
| 8 | Daily Verification | `/pacts/{id}/verify` | `resources/js/pages/Pacts/Verify.tsx` | Planned |
| 9 | User Profile | `/profile` | `resources/js/pages/Profile/Show.tsx` | Planned |
| 10 | Integrations & Settings | `/settings` | `resources/js/pages/Settings/Edit.tsx` | Planned |

---
