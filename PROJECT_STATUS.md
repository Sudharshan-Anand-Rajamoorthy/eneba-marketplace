# Project status

Marketplace, accounts, simulated checkout and private order history are implemented. Backend tests, frontend build and a local browser purchase journey pass. Deployment and further responsive verification remain incomplete.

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
- [ ] Deploy to a free-tier public URL and verify end to end; document SQLite persistence limitations.
- [ ] Provide GitHub link, public deployment URL and full AI conversation Markdown or chat link in the reply to the registration email.
- [x] Document local audit results and proposed Render/Vercel deployment steps; record remaining issues here.

## Known issues and open decisions

- Cart prices are estimates; checkout requests a fresh quote and checks prices and stock again before ordering. JWT logout removes the local token but does not revoke already issued tokens.
- Seeded products currently have no image URLs, so cards show a fallback graphic.
- The local purchase journey was verified in the browser after running Go and Vite outside the network sandbox. Deployment and broader responsive verification remain incomplete.
- Fixed a token identity issue that could let old tokens identify a different user after database reset and ID reuse; existing tokens require signing in again.
- Search and filtering currently scan the small catalogue in memory; this is not designed for a large production dataset.
- Only the store and order detail have been visually checked at a 390-pixel viewport; the entire UI has not been exhaustively audited.
- Render free-tier SQLite storage is ephemeral; actual Render deployment and Linux runtime startup remain unverified.
- The full conversation export or durable share-link method needs confirmation.

## Next task

Prepare the GitHub repository and full chat record, deploy to Render/Vercel using README instructions, and verify the live app and remaining responsive layouts.

## Render backend preparation

- Backend accepts `PORT`, `DATABASE_PATH`, `JWT_SECRET` and optional exact `CORS_ALLOWED_ORIGIN`; Render and Vercel settings are documented in README.
- Backend tests and frontend build passed; Linux/amd64 cross-compilation succeeded. A local Windows process check verified the configured listener, custom SQLite path, seed/restart behavior, and CORS preflight. Linux runtime startup and a live deployment have not been tested. The frontend still uses relative `/api` URLs and requires the documented Vercel rewrite.

## Deployment in progress

- GitHub repository: https://github.com/Sudharshan-Anand-Rajamoorthy/eneba-marketplace
- Existing Render service: `eneba-marketplace-api` (`https://eneba-marketplace-api-vd7m.onrender.com`), free tier; a deployment was started after configuring `JWT_SECRET` and `GIN_MODE`. Live status and endpoint health are not yet verified.
- The Vercel API rewrite is configured for the Render hostname; no frontend deployment or production URL has yet been verified.
- Free-tier SQLite is ephemeral: accounts, orders and keys can be lost when the service restarts, redeploys or spins down.
