# gobuy — project context

## Purpose
Go REST API backend for a multi-merchant e-commerce marketplace ("gobuy-server"). Handles auth (email/password + Google), users, products/categories (Cloudinary images), bookmarks/cart, orders with stock reservation + expiry, Stripe payments and Stripe Connect merchant onboarding. A frontend lives in the sibling repo `C:\Users\ASUS\Desktop\CODE\gobuyclient` (CORS allows localhost:3000/5173).

## Stack
- Go 1.25, module `github.com/sup25/gobuy`
- Gin (+ gin-contrib/cors), MongoDB (`mongo-driver` v1), JWT (`golang-jwt/v5`), bcrypt (`x/crypto`), validator/v10
- Stripe (`stripe-go/v76`, incl. Connect), Cloudinary, gomail (SMTP), godotenv
- Tests: testify. Hot reload: air (`.air.toml`, Windows paths)

## Layout
- `cmd/server/main.go` — entrypoint: CORS, health routes (`/`, `/ping`), seeds admin/manager, creates indexes, starts order-expiry job, sets `stripe.Key`, registers routes, listens on **:8080**
- `config/db` — Mongo connection (`db.Client`, `db.OpenCollection`), `seed.go`, `indexes.go`; `config/cloudinary`
- `internal/<domain>/{controller(s),service(s),model(s)}` — domains: `auth`, `user`, `product` (+ `product/category`), `merchant`, `order` (+ `job/expiry.go`), `payment`, `permissions` (RBAC), `webhooks/stripe`
- `internal/test/order_test.go` — concurrency/stock test against a real Mongo
- `routes/public` (auth, webhook) and `routes/private` (user, product, category, merchant, order, payment); all under `/api/v1`
- `pkg/middleware` (authenticate, check_permission), `pkg/utils` (jwt, errorhandler, validation, slug, google, cloudinary, mail)

## Routes (all `/api/v1`)
- Public: `POST /auth/{register,login,refresh,verify-email,resend-verification-email,forgot-password,reset-password,google-login,logout}`, `POST /webhooks/stripe`
- Private (JWT): `GET /user/me`, `POST /user/change-password`; `/products` (CRUD, `sign-upload`, bookmark, cart); `/categories` CRUD; `/merchant/{connect,onboard,status}`; `POST /orders`; `POST /payment/create-intent`

## Commands
- Dev (hot reload): `air` (builds `.\cmd\server` to `tmp\main.exe`)
- Run: `go run ./cmd/server`
- Build: `go build -o tmp/main.exe ./cmd/server`
- Test: `go test ./...` (order test needs a live MongoDB + `.env`)
- Lint/format: no config; use `go vet ./...` and `gofmt -l .`

## Config (env, loaded from `.env` via godotenv — never print/commit it)
`MONGODB_URI, DATABASE_NAME, ENV, SECRET_KEY, APP_BASE_URL, GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET, SMTP_HOST/USER/PASS/FROM, CLOUDINARY_URL, STRIPE_SECRET_KEY, STRIPE_WEBHOOK_SECRET, STRIPE_RETURN_URL, STRIPE_REFRESH_URL`.
`config/db` init() searches `.env`, `../../.env`, `../../../.env` so tests work from nested dirs.

## Conventions
- Layering: controller (Gin handler factory taking `*mongo.Client`) -> service -> Mongo collections. Route files wire `XController(client)`.
- Errors go through the central handler in `pkg/utils/errorhandler.go` for consistent responses.
- Auth: `authenticate` middleware then `check_permission` middleware; permissions are strings like `product:create` in `internal/permissions`, mapped from roles (system admin, merchant admin, manager, staff, customer) in `checker.go`, with per-user custom permissions limited to what the role allows.
- Commit style: conventional-ish (`feat(api): ...`).

## Gotchas
- `/webhooks/stripe` is routed to `stripeHandler.StripeWebhookHandler` in `routes/public/webhook.go` (no auth; requests are verified by the Stripe signature).
- `internal/test/order_test.go` hardcodes a product ID and hits the real DB configured in `.env`; don't run it against production data.
- Server seeds an admin/manager on every startup and runs a background goroutine (every 1 min) that releases expired pending orders' stock.
- Paths in `.air.toml` are Windows-style (`tmp\main.exe`).

## Implemented features
All of the following are committed on `main`:
- Merchants / Stripe Connect (`internal/merchant/`, `routes/private/merchant.go`), Cloudinary config (`config/cloudinary/`).
- Orders with stock reservation and expiry job (`internal/order/`, `routes/private/order.go`), plus the stock-reservation concurrency test.
- Payments (`internal/payment/{controller,services}`, `routes/private/payment.go`) and Stripe webhooks (`internal/webhooks/stripe/`, `routes/public/webhook.go`).
- Product/category routes consolidated into `routes/private/{product,category}.go`.

## Current state (git)
- Branch `main`, working tree clean, in sync with `origin/main` at `fe6b50b` (merge of PR #1). Other local branches: `backup-branch`, and `supra/i-ll-check-the-staged-diff-first-1209-1010` (already merged).
- Verify with `git status -sb` in this repo before relying on it; this section is a snapshot.

## Frontend sibling (`gobuyclient`) and backend coverage
- `gobuyclient` (Next.js, `C:\Users\ASUS\Desktop\CODE\gobuyclient`) now has an auth route group (`app/(auth)/login`, `app/(auth)/register`) and a `/test` Bright Futures children's-care landing page built from Figma (`app/test/`, `components/test/*`).
- No backend endpoints exist yet for the landing page. Candidates to add here: a referral form endpoint, newsletter signup, and a contact endpoint for the "Get in Touch" CTA.

## Recent Commits & PRs
- 2026-12-09 [`supra/docs-refresh-ai-context-md-with--1209-1232`] docs: refresh ai-context.md with latest project state | PR #2 (open) https://github.com/sup25/gobuy/pull/2
- 2026-12-09 [`main`] merge: PR #1 merged as `fe6b50b` | status: merged
- 2026-12-09 [`supra/i-ll-check-the-staged-diff-first-1209-1010`] PR #1 — https://github.com/sup25/gobuy/pull/1 | status: merged
- 2026-12-09 [`supra/i-ll-check-the-staged-diff-first-1209-1010`] c29cc0c docs: record PR #1 in ai-context.md | status: committed
- 2026-12-09 [`supra/i-ll-check-the-staged-diff-first-1209-1010`] 926e17b docs: update ai-context.md for supra/i-ll-check-the-staged-diff-first-1209-1010 | status: committed
- 2026-12-09 [`supra/i-ll-check-the-staged-diff-first-1209-1010`] 4883b24 I'll check the staged diff first so the message matches what changed. | status: committed
