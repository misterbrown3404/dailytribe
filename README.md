# DailyTribe

**Accountability PWA** – Put money (or fun stakes) behind your goals, verified by APIs, photos, or friends. Free‑first "Friend Pact" model, viral invite growth, optional paid‑stake upgrades.

## Quick start
```bash
# 1. Copy env
cp .env.example .env

# 2. Generate keys
php artisan key:generate
# (also runs: docker compose up -d)

# 3. Install deps
composer install
npm install

# 4. Migrate & seed
php artisan migrate --seed

# 5. Start dev servers
#   - PHP:  php artisan serve   (http://localhost:8000)
#   - Vite:  npm run dev        (http://localhost:5173)
#   - Go/Rust services start via docker-compose
```

## Stack
- **Frontend:** Vue 3 + Vite + PWA (Tailwind, Heroicons)
- **Backend:** Laravel 11 (Sanctum, Cashier, Horizon)
- **Verification:** Go microservice (gRPC, concurrent API polling, OCR)
- **DB:** Postgres + Redis (Queues & leaderboard)
- **Deploy:** Docker + Fly.io / Cloud Run

## Screens (MVP)
1. Auth (login/register)
2. Onboard (profile/avatar)
3. Home feed (tribe activity)
4. Challenge list & detail
5. Create challenge wizard
6. Verification (photo / API / referee)
7. Tribe activity stream
8. Invite friends (QR/code)
9. Profile & settings
10. 404 page

## Roadmap
See `docs/ROADMAP.md` for phase‑by‑phase details.
