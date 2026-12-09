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
- Working tree is mid-refactor with many uncommitted changes (see below).

## Current state (git)
Last commits (newest first): `added payment create intent functionality`, `implement logout, me route and added permission`, `feat(auth): ... google login`, `feat(api): get userProfile api`, `feat(api): add login and register endpoints...`, `feat: Initial setup with Go module and basic Gin server` (6 commits total on `main`).

Uncommitted, in-progress work (large; not yet committed):
- **Merchants / Stripe Connect**: new `internal/merchant/` + `routes/private/merchant.go`, `config/cloudinary/`.
- **Orders**: new `internal/order/` (controller, model, service, expiry job) + `routes/private/order.go`; stock-reservation concurrency test in `internal/test/`.
- **Payments refactor**: old `internal/payment/payment.go` and `routes/public/payment.go` deleted, replaced by `internal/payment/{controller,services}` and `routes/private/payment.go`; new `internal/webhooks/stripe/` + `routes/public/webhook.go` (`/webhooks/stripe` now routed to `StripeWebhookHandler`).
- **Routes reorganized**: `routes/private/product_routes.go` and `routes/public/product.go` deleted in favour of `routes/private/{product,category}.go`.
- Modified: `cmd/server/main.go`, `config/db/{connection,seed}.go`, product/category controllers+services+model, user model, `go.mod/go.sum`, `.gitignore`.
- Also untracked: `.supra/` (orchestrator state, not project code).

## Recent Commits & PRs
- 2026-12-09 [`supra/i-ll-check-the-staged-diff-first-1209-1010`] docs: update ai-context.md for supra/i-ll-check-the-staged-diff-first-1209-1010 | PR #1 (open) https://github.com/sup25/gobuy/pull/1
- 2026-12-09 [`supra/i-ll-check-the-staged-diff-first-1209-1010`] I'll check the staged diff first so the message matches what changed. | status: committed
