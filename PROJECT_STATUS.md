# Project status

## Catalogue snapshot status

- The embedded deployment snapshot (`backend/db/catalogue_seed.json`) now contains **36 verified IGDB records** (22 PC, 6 PlayStation 4, 4 Nintendo Switch, 4 Xbox One) with preserved illustrative prices and two simulated demo offers each.
- The original 104 candidates are fully accounted for: **36 Verified** (active seed), **67 Needs review** (archived in `backend/catalogue-candidates-103.json`), and **1 Excluded** (`Minecraft: Java Edition`, IGDB ID `121`, archived in `backend/catalogue-excluded-121.json`).
- A fresh database initializes with **42 products** (6 original + 36 verified IGDB) and **84 offers** (12 original + 72 simulated). Repeat startup and additive import preserve existing rows, prices, stock, users, orders and digital keys.
- All 36 entries matched live IGDB v4 API metadata (`id`, `name`, `cover.image_id`, `platform`, `first_release_date`) and returned HTTP `200 OK` `image/jpeg` cover URLs.
- Backend tests (`go test -v ./...`), frontend build (`npm run build`), isolated DB restart check, and full HTTP API purchase journey passed. Live browser verification could not be executed in this environment because Chrome remote debugging (`DevToolsActivePort`) was not enabled; manual browser check is recommended before deployment.
- Homepage discovery upgraded: `/api/home` now fills **Popular games** (10), **Great deals** (10, ordered by actual calculated discount descending), and **Featured games** (10) with **30 distinct in-stock products** (zero duplicates across sections), plus an **Explore by platform** navigation row for PC, PlayStation 4, Xbox One and Nintendo Switch.

Marketplace, accounts, simulated checkout and private order history are implemented. Backend tests, frontend build and a production browser purchase journey passed on 2026-12-22. Further responsive verification remains incomplete.

## Stage 0 - Requirements and approval

- [x] Read project instructions and assignment PDF; record requirements, architecture and proposed contracts in README.
- [x] Scope, assumptions and API contract approved for foundation work.
- [ ] Confirm how the complete AI conversation will be exported or linked for submission.

## Stage 1 - Foundation (day 1)

- [x] Create Go/Gin and React/TypeScript/Vite/Tailwind/React Router project configuration, basic shell and health endpoint.
- [x] Install dependencies and run frontend production build and backend tests, including the health handler.
- [x] Verify the running servers and purchase flow in a browser.
- [x] Check the store and order page at a 390-pixel viewport; wider coverage remains incomplete.
- [x] Verify SQLite initialization, repeatable startup, preserved stock and foreign keys in Go tests.

## Stage 2 - Homepage and catalogue (days 2-3)

- [x] Implement and test database-backed homepage blocks API.
- [x] Connect homepage blocks to the frontend.
- [x] Verify homepage data in a browser.
- [x] Perform a basic mobile visual check; not every page has been checked at every size.
- [x] Implement and test catalogue API, partial and typo matching, filters, sorting and pagination.
- [x] Implement catalogue UI, global search, filters, sorting and pagination using the API.
- [x] Verify typo search, platform filtering and price sorting in the browser; backend tests also cover partial search and pagination.

## Stage 3 - Offers and cart (day 4)

- [x] Implement and test product details and seller offers API.
- [x] Implement product details and selectable seller offers UI.
- [x] Verify product and offer selection in a browser.
- [x] Implement local cart with current offer data from product-detail requests, removal and estimated totals.
- [x] Implement backend quote and verify cart interaction in a browser.

## Stage 4 - Accounts (day 5)

- [x] Implement and test registration, bcrypt password hashing, login and JWT validation.
- [x] Protect checkout and order APIs; test authentication and ownership.

## Stage 5 - Purchase journey (day 6)

- [x] Implement and test transactional simulated checkout, stock checks, server-side totals and idempotent retries.
- [x] Generate and deliver simulated keys after commit; implement private order history.
- [x] Test business logic and failure cases; verify a complete simulated purchase in a local browser.

## Stage 6 - Release and submission (day 7)

- [x] Run backend tests and frontend production build; verify key API paths and a complete browser purchase.
- [ ] Complete wider desktop/mobile and control-by-control verification.
- [x] Deploy to free-tier public URLs and verify a simulated purchase end to end; document SQLite persistence limitations.
- [ ] Provide GitHub link, public deployment URL and full AI conversation Markdown or chat link in the reply to the registration email.
- [x] Document local audit results and proposed Render/Vercel deployment steps; record remaining issues here.

## Known issues and open decisions

- Cart prices are estimates; checkout requests a fresh quote and checks prices and stock again before ordering. JWT logout removes the local token but does not revoke already issued tokens.
- Seeded products currently have no image URLs, so cards show a fallback graphic.
- The local purchase journey was verified in the browser after running Go and Vite outside the network sandbox. Deployment and broader responsive verification remain incomplete.
- Fixed a token identity issue that could let old tokens identify a different user after database reset and ID reuse; existing tokens require signing in again.
- Search and filtering currently scan the small catalogue in memory; this is not designed for a large production dataset.
- Only the store and order detail have been visually checked at a 390-pixel viewport; the entire UI has not been exhaustively audited.
- Render free-tier SQLite storage is ephemeral; deployments, restarts or spin-down can erase accounts, orders and keys.
- The full conversation export or durable share-link method needs confirmation.

## Next task

Complete the assignment submission, provide the full chat record, and verify remaining responsive layouts.

## Render backend preparation

- Backend accepts `PORT`, `DATABASE_PATH`, `JWT_SECRET` and optional exact `CORS_ALLOWED_ORIGIN`; Render and Vercel settings are documented in README.
- Backend tests and frontend build passed; Linux/amd64 cross-compilation succeeded. A local Windows process check verified the configured listener, custom SQLite path, seed/restart behavior, and CORS preflight. Linux runtime startup and a live deployment have not been tested. The frontend still uses relative `/api` URLs and requires the documented Vercel rewrite.

## Deployment status (2026-12-22)

- GitHub repository: https://github.com/Sudharshan-Anand-Rajamoorthy/eneba-marketplace
- Render service `eneba-marketplace-api`: https://eneba-marketplace-api-vd7m.onrender.com. The service runs on the free tier; `/api/health` returned OK after deployment.
- Vercel project `eneba-marketplace`: https://eneba-marketplace-three-sepia.vercel.app. The frontend is deployed and the `/api` rewrite reaches Render.
- Render environment variable names configured: `JWT_SECRET`, `GIN_MODE`, `CORS_ALLOWED_ORIGIN`; `PORT` is supplied by Render. No `DATABASE_PATH` override was set.
- Production checks passed for homepage, typo search, platform filter, price sorting, product details and seller offers, registration, login, protected checkout, simulated payment, fake key delivery, order history and cross-user order denial. CORS preflight allow/reject and unauthenticated API rejection were verified over HTTP.
- Free-tier SQLite is ephemeral: accounts, orders and keys can be lost when the service restarts, redeploys or spins down. Test buyer accounts and an order may exist until the next reset.

## IGDB integration (local changes)

- Backend reads IGDB credentials and provides cached search, detail, genre and discovery endpoints; frontend displays separate catalogue-only games with attribution and local product fallback.
- OAuth and catalogue handlers have mock-server tests. Real local Twitch authentication, search, pagination, metadata, discovery and the browser purchase journey were verified using an isolated local database. Render credentials and production deployment of these changes remain unverified. No checkout or seller-offer code was changed.
- Local database cache is ephemeral on free Render; it is not a permanent source of game data. No automatic mapping connects IGDB games to local offers.

## Marketplace presentation changes (local)

- Homepage displays database-backed marketplace products rather than IGDB-only discovery listings. Product cards and details optionally use exact-title IGDB artwork and descriptions, with local fallbacks.
- Sample reference prices enable illustrative discounts; seller prices and checkout calculations remain unchanged. The login and registration pages use a standalone Eneba-inspired layout and preserve password authentication.
- The marketplace still has six seeded products and two homepage product blocks. IGDB artwork depends on configured credentials, an exact title match and provider availability; not every product is guaranteed a cover. Sample reference prices are illustrative. Changes require deployment and live verification.

Catalogue data review: **36 verified** (active deployment seed `backend/db/catalogue_seed.json`), **67 need review** (archived in `backend/catalogue-candidates-103.json`), **1 excluded** from future seeding due to overlap (`backend/catalogue-excluded-121.json`). Existing imported rows in older databases are preserved. See `CATALOGUE_QA_REPORT.md`.

Platform normalization: deployed migration and unsupported-platform exclusion. Steam launcher is retained separately.

Search now supports word-by-word typo matching, punctuation/spacing variants, and exact numeric tokens; backend tests and frontend build passed locally.

Google sign-in now binds new accounts to Google subject IDs and rejects existing unbound email collisions. Legacy Google accounts without a subject cannot sign in through Google automatically; email verification and account recovery/linking remain unimplemented.
