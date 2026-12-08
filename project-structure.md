# DailyTribe – Project Structure

```
dailytribe/
├── README.md                      # Overview + quick-start commands
├── project-structure.md           # This file
├── .claude/                       # (future Claude Code config)
├── config/                        # Feature flags, env profiles
├── src/
│   ├── frontend/                  # Vue 3 + Vite + PWA
│   │   ├── vite.config.ts
│   │   ├── tailwind.config.js
│   │   ├── postcss.config.js
│   │   ├── resources/
│   │   │   ├── css/
│   │   │   │   └── app.css
│   │   │   └── js/
│   │   │      └── app.js
│   │   └── index.html
│   ├── backend/                   # Laravel 11 API
│   │   ├── app/
│   │   │   └── Http/
│   │   │        └── Controllers/  (planned: Auth, Challenge, Tribe, Verification)
│   │   ├── routes/
│   │   │   └── api.php
│   │   ├── database/
│   │   │   └── migrations/         (users, tribes, challenges, stakes, verifications, tribe_members, notifications)
│   │   ├── .env
│   │   └── composer.json
│   ├── go/                        # Go microservice (prototype)
│   │   ├── go.mod
│   │   ├── proto/                 # verify.proto  (CheckAPI, VerifyPhoto)
│   │   └── service/               # (not yet – Go not installed in this env)
│   └── rust/                      # Rust OCR/photo‑processing lib (future)
├── docker/                        # Docker + Docker‑Compose configs
│   ├── api.dockerfile
│   ├── go-service.dockerfile (planned)
│   └── docker-compose.yml
├── docs/
│   ├── ROADMAP.md                 # Phase‑by‑phase roadmap (already covered)
│   └── DESIGN.md                  # Tailwind palette, typography, component library
└── tests/
     └── feature/                  (Cypress E2E tests planned)
```

## Core Tables (Postgres/SQLite)

| Table | Key Columns |
|---|---|
| `users` | id, name, email, password_hash, avatar_url, theme_preference, referral_code |
| `tribes` | id, name, description, invite_code, owner_id |
| `challenges` | id, title, type, duration_days, stake_amount, proof_method, status, creator_id, tribe_id |
| `stakes` | id, challenge_id, user_id, amount, status, proof_id |
| `verifications` | id, stake_id, type, result, external_id, ai_confidence |
| `tribe_members` | user_id, tribe_id, joined_at (PK: user_id + tribe_id) |
| `notifications` | id, user_id, type, payload, read, created_at |

## Front‑End Screens (18 unique pages)

1. **Auth** – Login / Register  
2. **Onboard** – Profile & avatar setup  
3. **Home** – Tribe activity feed  
4. **Challenges List** – Browse / filter (free / money / sponsored)  
5. **Challenge Create Wizard** – 3‑step CTA  
6. **Challenge Detail** – Progress bar, participants, proof submissions  
7. **Verification – Photo Upload** – Drag‑and‑drop, preview  
8. **Verification – API Source** – Select GitHub/Strava/Duolingo, connect OAuth  
9. **Verification Result** – ✅ / ❌ with referee option  
10. **Tribe Activity Stream** – Infinite scroll of recent proofs  
11. **Invite Friends** – Share link + QR code  
12. **Profile** – Streak count, badges, settings  
13. **Edit Profile** – Name, password, theme toggle  
14. **Settings – General** – Notifications, dark‑mode  
15. **Settings – Paid / Sponsor** – Active stakes, upgrade CTA  
16. **Push‑notification permission** – Browser opt‑in/out  
17. **404 / Error page**  

## Backend API Routes (Laravel)

```
/api/v1/auth/*          (login, register, magic‑link, verify)
/api/v1/tribes/*        (list, create, join, leave)
/api/v1/challenges/*    (list, create, show, update status)
/api/v1/stakes/*        (create, verify, settle)
/api/v1/notifications/* (list, mark‑read, push‑token upload)
/api/v1/reports/*       (export, sponsor dashboard)
```

## Security Middleware (planned)

- Sanctum cookie‑based auth + rate‑limiting per IP/user  
- CSP header (`default‑self https://*.dailytribe.local`)  
- Stripe tokens only (no raw card data stored)  
- All user inputs validated via Laravel `FormRequest` + Zod on front‑end  
- Sentry error tracking + GDPR export/delete endpoints  

## Deployment (Docker‑Compose)

```yaml
services:
  api:
    build: ./backend
    ports: ["8000:8000"]
    environment:
      - DB_CONNECTION=sqlite
      - REDIS_URL=redis://redis:6379
    depends_on:
      - redis
      - db

  go-verify:
    build: ./src/go
    ports: ["50051:50051"]  # gRPC
    environment:
      - STRIPE_SECRET=...

  redis:
    image: redis:7-alpine
    ports: ["6379:6379"]

  # Front served via CDN or `npm run preview`
```

---

**Next steps (if you have Go/Rust installed):**

1. Write `verify.proto` and generate the Go gRPC server.  
2. Implement concurrent API‑polling (GitHub, Strava, Duolingo) in the Go service.  
3. Add an OCR pipeline (Tesseract or Rust `tesseract-ocr`) for photo verification.  
4. Connect the Go `CheckAPI`/`VerifyPhoto` endpoints from Laravel via the generated PHP client.  
5. Run `docker compose up -d` and open `http://localhost:5173` – the PWA should boot, show the auth screen, and, after login, navigate through the 18 MVP screens.

If Go is not available, the **Laravel‑only** path works: replace the Go microservice with Laravel queue jobs that poll external APIs and perform simple photo‑hash checks. The UI/UX, database schema, and screen flow remain identical.