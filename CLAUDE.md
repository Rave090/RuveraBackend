# RuveraAi — Backend Context

## What Is Ruvera?

Ruvera is an AI-powered skincare mobile app (React Native / Expo). Users scan their skin on-device using a TFLite model. The device never sends images to the backend — it sends only anonymized skin parameter structs. The backend stores those params, generates product recommendations, and connects users with vendors selling skincare products.

There are three roles. Only **User** and **Vendor** are in scope right now.

---

## Roles

### User (role: `"user"`)
A regular person using the app to understand their skin and buy products.

**They can:**
- Register, login, manage their own profile
- Run skin analyses on-device and submit anonymized params to the backend
- View their skin analysis history and recommendations
- Browse the product catalog
- View vendor profiles and their products

### Vendor (role: `"vendor"`)
A skincare brand or seller listing products on the platform.

**They can:**
- Register, login, manage their own vendor profile (shop name, description, contact)
- Create, update, and soft-delete their own products
- View their own product listings

### Dermatologist (role: `"dermatologist"`)
⛔ Out of scope for now. Role exists in the auth system but no endpoints are built for it yet.

---

## Core Modules & What They Do

### Auth
Handles registration, login, JWT access tokens (15 min), opaque refresh tokens (30 days), and token rotation on refresh. Refresh tokens are revoked on logout and rotated on every refresh call.

### User Profile
Each registered user has a profile. Vendors are also users — the `users` table holds everyone. The `role` column determines what they can do.

Fields: `id`, `email`, `display_name`, `role`, `avatar_url`, `password_hash`, `created_at`, `updated_at`.

### Vendor Profile
Vendors have an extended profile stored in a separate `vendor_profiles` table (one-to-one with `users`). Created automatically or on first `PATCH /vendors/me`.

Fields: `user_id` (FK → users), `shop_name`, `description`, `contact_email`, `contact_phone`, `created_at`, `updated_at`.

### Product Catalog
Vendors list skincare products. Products belong to a vendor. Users browse them.

Fields: `id`, `vendor_id` (FK → users), `name`, `description`, `price`, `currency`, `category`, `image_url`, `in_stock`, `deleted_at` (soft delete), `created_at`, `updated_at`.

Categories (enum): `cleanser`, `moisturizer`, `serum`, `sunscreen`, `toner`, `treatment`, `other`.

### Skin Analysis
The mobile app runs ML on-device and sends a structured skin params payload — no images ever. The backend stores the params and returns product recommendations based on them.

Skin params payload shape (what the app sends):
```json
{
  "oiliness": 0.72,
  "hydration": 0.41,
  "sensitivity": 0.55,
  "acneScore": 0.3,
  "pigmentation": 0.2,
  "wrinkleScore": 0.1,
  "skinTone": "medium"
}
```

Fields stored: `id`, `user_id`, `oiliness`, `hydration`, `sensitivity`, `acne_score`, `pigmentation`, `wrinkle_score`, `skin_tone`, `created_at`.

Recommendations are derived at query time by matching skin params against product categories — no separate ML on the backend.

---

## Data Model (Entity Relationships)

```
users
  └── vendor_profiles     (1:1, vendor role only)
  └── skin_analyses       (1:many, user role only)

products
  └── vendor_id → users   (many:1)
```

---

## Business Rules

| Rule | Detail |
|---|---|
| No face images on server | `POST /skin/analysis` must reject any payload not matching the typed skin params struct |
| Vendors own their products | A vendor can only update or delete their own products (check `vendor_id == authenticated user id`) |
| Soft deletes only | Products use `deleted_at`. Users use `deleted_at`. Nothing is hard-deleted |
| Role enforcement | Role middleware on every protected route — vendors cannot call user-only routes and vice versa |
| Token rotation | Every `/auth/refresh` call issues a new refresh token and immediately revokes the old one |
| Rate limiting | Auth endpoints: 5 req/s per IP, burst 10 |

---

## API Conventions

- Base URL: `https://api.ruvera.com/api/v1`
- Auth: `Authorization: Bearer <accessToken>` on all protected routes
- All responses are flat JSON — no `{ data: ... }` envelope
- Errors always follow this shape:
```json
{
  "code": "SNAKE_CASE_ERROR_KEY",
  "message": "Human readable message",
  "statusCode": 400,
  "details": { "field": "reason" }
}
```
- Lists return:
```json
{
  "items": [...],
  "total": 100,
  "page": 1,
  "limit": 20
}
```
- Soft-deleted records are never returned in any list or GET response
- `id` format: `{prefix}_{8 random hex bytes}` e.g. `usr_a1b2c3d4e5f6g7h8`

---

## Current Backend Status

| Module | Status |
|---|---|
| Auth (signup, login, refresh, logout) | ✅ Complete |
| User profile (GET/PATCH/DELETE me) | 🔲 Not started |
| Vendor profile (GET/PATCH me, GET :id) | 🔲 Not started |
| Product catalog (CRUD + list) | 🔲 Not started |
| Skin analysis (submit + history) | 🔲 Not started |
| Recommendations (derived from skin params) | 🔲 Not started |
| Pagination (`pkg/pagination`) | 🔲 Not started |
| Graceful shutdown | 🔲 Not started |
| Dockerfile | 🔲 Not started |

---

## Tech Stack

| Concern | Choice |
|---|---|
| Language | Go 1.23 |
| Framework | Gin |
| Database | PostgreSQL 16 |
| DB driver | pgx/v5 |
| Auth | JWT HS256 via `golang-jwt/jwt/v5` |
| Migrations | golang-migrate (SQL files in `/migrations`) |
| Password | bcrypt via `golang.org/x/crypto` |
| Config | `.env` via `godotenv`, loaded into typed `Config` struct |

## Architecture Pattern

```
Handler → Service → Repository → PostgreSQL
```

- `internal/domain/{module}/` — entity structs + repository & service interfaces (no deps)
- `internal/service/` — implements domain service interfaces (business logic only)
- `internal/repository/postgres/` — implements domain repository interfaces (SQL only)
- `internal/handler/{module}/` — Gin handlers (HTTP binding, call service, write response)
- `pkg/` — zero-dependency shared utilities (`apierror`, `response`, `jwt`, `hash`, `uid`)

Call chain is strict. Handlers never touch the DB. Services never touch Gin. Repos never contain business logic.
