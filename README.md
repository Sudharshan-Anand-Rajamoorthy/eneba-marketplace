# Eneba Marketplace Internship Assignment

The marketplace includes browsing, accounts, a cart, simulated checkout, and private order history with demonstration keys. The goal is a small, explainable digital marketplace inspired by Eneba, with a complete simulated purchase journey.

## Assignment requirements

The source is `Eneba Internship Assignment.pdf` (two pages). The assignment requires completion within seven days of receiving it and a reply to the registration email with the deliverables below.

- AI and agentic coding are strongly encouraged; save the **full conversation**, including prompts and responses, as a Markdown file, or supply a link to the AI chat. The reviewers want to understand how AI was used. You must be able to explain your code.
- Build a marketplace web application that looks and feels like eneba.com, including its colors, typography, spacing and components. Shortcuts are allowed; the intentionally vague scope must be chosen and justified. A few thoroughly implemented features are preferred over many minimal ones.
- Store: browse all marketplace products, filter them (for example by platform, region or price), sort them and search by name.
- Homepage: several different blocks, such as a banner, best sellers or deals. Each block gets its content from its own backend service or database; the frontend displays received content rather than hardcoding it.
- Search: available from anywhere in the app, matching product names and accommodating partial names and typos where possible.
- Product page: show product details and offers from several sellers so buyers can compare and choose.
- Checkout: allow buyers to put products in a cart, pay and receive their purchased digital keys. Simulated payment or a payment provider's test mode is acceptable; no real money is involved.
- Authentication: visitors can register and sign in; checkout and order history are available only to signed-in users.
- Technical choices: React frontend (TypeScript preferred), PHP or Go backend, REST or GraphQL, and any database. Architecture, data model and scope are up to the developer.
- Submission is required for evaluation: GitHub project link(s), a public URL deployed on a free-tier service, and the full agent chat history in Markdown or a link to the AI chat.

`AGENTS.md` adds the specific stack, security rules, tests and development constraints used in this plan. For this assignment, one Go service with separate database-backed homepage block queries satisfies the PDF's service-or-database wording without introducing microservices.

## Minimum scope and proposed assumptions

The smallest useful version contains a database-backed homepage, searchable and filterable catalogue, product details with multiple seller offers, persistent browser cart, registration and login, simulated checkout, and private order history with generated demonstration keys. Use realistic seeded products and offers. Support desktop and mobile layouts, loading, empty and error states.

Proposed decisions for review before implementation:

1. Use a single currency (EUR), integer cents, and one digital key per purchased unit. Keys are clearly labelled **simulated**, not redeemable game codes.
2. A guest cart lives in browser localStorage and remains there after login; checkout requires login. Each line references an offer and quantity. Cart availability and prices are refreshed from the server; nothing is reserved until checkout.
3. Payment always succeeds when the user explicitly confirms a valid order, unless validation or a server error prevents it. There is no payment provider, real charge, refund or email delivery; keys appear in the confirmation and order history.
4. Model seller offers with available stock. Checkout rejects the entire order if an offer is unavailable, has insufficient stock or has changed price since the displayed cart was refreshed; the user can refresh and retry. A single SQLite transaction creates the order, decrements stock and creates keys.
5. Search uses case-insensitive partial matching and a small bounded typo-tolerant fallback on product names. Exact matching and performance behavior will be documented and tested on the sample catalogue.
6. Use a free-tier host that can run Go and serve the frontend; availability and free-tier terms need verification at deployment. SQLite on an ephemeral filesystem can reset on restart or redeployment. The example architecture needs no external database.
7. Conversation history must be exported or linked through whatever capability is available in the user's chat environment. Do not assume it can be automatically exported; confirm the full record is accessible before submission.

These decisions form the approved project plan and are implemented for the current MVP.

## Architecture

- **Frontend:** React, TypeScript, Vite and Tailwind CSS. A shared layout holds the header and global search. Pages call a small typed API module. React Context holds authentication and cart state; localStorage keeps the token and cart across refreshes. Use a lightweight routing solution for page navigation.
- **Backend:** one Go application using Gin and a REST API. Group code by HTTP handlers, database/schema and small business logic functions. Use Go's `database/sql` with an SQLite driver; no ORM or repository framework. JWT middleware verifies protected requests. Serve the built frontend from the same app in deployment where practical.
- **Database:** local SQLite file, foreign keys enabled for every connection, repeatable schema initialization, and seed data only when the relevant tables are empty. Homepage block data and product data are read from the database, not hardcoded in React.
- **Flow:** browser -> API -> SQLite. The backend owns validation, authentication, prices, stock, order creation and key delivery. The browser displays the data and maintains a convenient, untrusted cart.

Current foundation structure:

```text
frontend/src/
  api/          typed HTTP calls and response types
  components/   shared layout, cards, filters and form elements
  context/      authentication and cart state
  pages/        route-level screens
backend/
  main.go       setup, routes and server
  handlers/     HTTP request and response handling
  db/           schema, seeding and SQL helpers
  ...           small business logic files as needed
```

## SQLite data model

Primary keys are integer IDs unless noted. Required fields, uniqueness and checks will be enforced in SQL and input validation. Timestamps are UTC. Money is integer EUR cents.

| Table | Main columns | Relationships / purpose |
| --- | --- | --- |
| `users` | `id`, `email` (unique, normalized), `password_hash`, `created_at` | One user has many orders; store bcrypt hashes only. |
| `products` | `id`, `name`, `slug` (unique), `description`, `image_url`, `platform`, `region`, `created_at` | One product has many offers. Platform and region are simple text for this scope. |
| `sellers` | `id`, `name` | One seller has many offers. Seeded seller names are demonstration data. |
| `offers` | `id`, `product_id`, `seller_id`, `price_cents`, `stock`, `active` | References product and seller; nonnegative price and stock. Each offer is independently purchasable. |
| `homepage_blocks` | `id`, `type`, `title`, `position`, `image_url`, `link_url` | Ordered banner or product-list block metadata; nullable fields depend on type. |
| `homepage_block_products` | `block_id`, `product_id`, `position` | Join table for ordered products in a block; unique block/product pair. |
| `orders` | `id`, `user_id`, `status`, `total_cents`, `created_at` | References user; records a successful simulated purchase and its total. |
| `order_items` | `id`, `order_id`, `offer_id`, `product_name`, `seller_name`, `unit_price_cents`, `quantity` | References order and offer; snapshots names and price so history remains accurate. |
| `digital_keys` | `id`, `order_item_id`, `key_value` (unique) | One generated demonstration key per unit; access only through the owning order. |

Use foreign keys and transactions; retain referenced offers rather than deleting them so history stays intact. Cart is not a database table in this MVP. Search, filters and sort use product data and available offer prices; products without available offers remain browseable but cannot be purchased.

## API overview

The endpoints in the table are implemented, together with `GET /api/health`. Handler tests use a seeded SQLite database. Authentication and the purchase journey were also checked in a local browser with an isolated test database.

`GET /api/home` returns `{ "items": [...] }`, ordered by block position; each block includes `id`, `type`, `title`, `position`, nullable `image_url` and `link_url`, and an ordered `products` array. The database supplies all block content. `GET /api/products/:id` returns `{ "product": {...}, "offers": [...] }`; offers include seller ID/name, price in cents and stock, and are sorted by price. Only active offers are returned, including active offers with zero stock so the UI can show their availability.

Product summaries include `id`, `name`, `slug`, `description`, `image_url`, `platform`, `region` and `price_cents`. The price is the lowest active in-stock offer, or `null` when unavailable. The list defaults to page 1, page size 20 and name ascending; page size is limited to 100. Platform and region are case-insensitive exact matches. Minimum and maximum price are inclusive. Search first uses a case-insensitive literal substring; if there are no matches after filters, a basic edit-distance fallback compares the full name and individual words for queries of 4–64 characters. It allows one edit, or two for queries of seven or more characters. This deliberately simple implementation loads the catalogue into memory before filtering and is suitable for the small demonstration dataset, not a large production catalogue.

## REST API

All paths start with `/api`. JSON request and response bodies use consistent typed field names, and errors use `{ "error": "human-readable message" }`. Protected endpoints require `Authorization: Bearer <token>`. Lists return an object with an `items` array; product lists also return `total`, `page` and `page_size`. Invalid input returns 400, invalid or missing authentication 401, inaccessible or missing resources 404, stale price/stock conflicts 409, and unexpected failures 500. Never return hashes or keys from public endpoints.

| Method and path | Purpose |
| --- | --- |
| `GET /home` | Return ordered database-driven blocks, each with its type, metadata and associated product summaries. |
| `GET /products?q=&platform=&region=&min_price=&max_price=&sort=&page=&page_size=` | Browse, search, filter and sort. Prices are integer cents; sort options: `name_asc`, `price_asc`, `price_desc`. Price means lowest active in-stock offer; products without one are excluded only for price filters/sorts. Unknown sort or invalid bounds return 400. |
| `GET /products/:id` | Product details and active seller offers, including stock and current price; no keys. |
| `POST /auth/register` | Accept email and password; validate, hash and create account; return user and JWT. |
| `POST /auth/login` | Accept email and password; verify and return user and JWT. |
| `GET /auth/me` | Protected: return current user's public profile for session restoration. |
| `POST /cart/quote` | Public: accept `{ "items": [{ "offer_id": 1, "quantity": 1 }] }`; return current offer details, prices, stock and total, or 409 if any item is unavailable. This does not reserve stock. |
| `POST /checkout` | Protected: accept items with `offer_id`, `quantity`, and the `unit_price_cents` last shown in the quote; validate everything, reprice on the server and atomically create a successful simulated order. Return the new order including its keys only after commit. |
| `GET /orders` | Protected: list the signed-in user's orders and summary data. |
| `GET /orders/:id` | Protected: return one of the signed-in user's orders, items and keys. |

Reject empty carts, duplicate offer IDs, nonpositive or excessive quantities, missing offers and arithmetic overflow; set practical request and page-size limits. Server responses are authoritative. Duplicate checkout submissions need protection: send an `Idempotency-Key` header with checkout and persist a unique per-user key associated with the resulting order, so retrying the same request returns the same order. Add `idempotency_key` and a request fingerprint to `orders` with a unique `(user_id, idempotency_key)` constraint; reject reuse with different items. The frontend stores the pending request and its key per user in localStorage before submission and reuses them after an uncertain failure. A successful response removes purchased quantities from the cart. Definitive validation or conflict errors allow a fresh quote and a new attempt.

## Pages and components

- `/`: homepage with backend-supplied banner and product blocks.
- `/store`: all products, global search results, platform/region/price filters and sorting.
- `/products/:id`: details and seller offer comparison; choose an offer and add it to the cart.
- `/cart`: quantities, removal, refreshed quote, stock and price messages, checkout action.
- `/register` and `/login`: account forms; return to checkout when appropriate.
- `/checkout`: protected confirmation with server quote and simulated payment action.
- `/orders` and `/orders/:id`: protected history and order details with keys; the confirmation links to the new order.

Reusable components: header and search bar, navigation/layout, product card and grid, homepage block, filter/sort controls, seller offer row, cart line, price display, form field, feedback/loading/empty states, and protected-route wrapper. Backend protection remains mandatory even if the UI hides a page.

## Authentication

Registration validates and normalizes email, applies a reasonable password policy, hashes the password using bcrypt and stores only the hash. Login checks the hash and returns a signed, expiring JWT. The browser stores it in localStorage as requested in `AGENTS.md`, sends it in the Bearer header, and calls `/auth/me` to restore the session. Tokens expire after 24 hours; logout removes the local token, rather than revoking an already issued token on the server. The signing secret comes from backend environment configuration, never frontend code. The backend checks signature, expiry and user identity on every protected request. LocalStorage tokens are accessible to injected scripts, so avoid unsafe HTML and treat XSS prevention as important. Access to an order always checks its `user_id` against the authenticated user.

## Cart, checkout and digital keys

1. A visitor selects an individual seller offer and quantity. The browser saves only offer IDs and quantities in the cart.
2. The cart displays current offer data from product-detail requests. At checkout the browser requests a fresh server quote. The server reads current offers and prices, validates quantities and calculates totals. A quote is informational, not a reservation.
3. Checkout redirects guests to sign in or register, preserving the cart. The buyer reviews the current quote and confirms simulated payment.
4. The backend authenticates the user, checks the idempotency key and validates all items. Inside one SQLite transaction it checks current prices and stock, calculates totals from the database, creates the successful order and item snapshots, decreases stock and generates one unique demonstration key per unit. Any error rolls back the entire transaction. Handle concurrent purchases with conditional stock updates and database locking/retry behavior appropriate to SQLite.
5. Only after a successful commit does the API return the order and keys. The UI clears the cart after a confirmed response and shows the order. A lost response can be retried with the same idempotency key. Order history retrieves keys only for the owner.

Generate keys on the backend using Go's cryptographically secure random source, format them for easy reading, and enforce database uniqueness with a retry on collision. They are simulated identifiers, not real product licenses. Never expose them before successful order creation or through catalogue, quote or other users' endpoints.

## Integration risks and verification

- **Contract mismatch:** agree on names, shapes, cents and error codes before parallel frontend/backend work; verify API responses against TypeScript types.
- **Stock, price and duplicate orders:** cart data is stale by nature; use transactional checks, conditional stock updates and idempotent retry. Verify simultaneous checkout and rollback cases.
- **Authentication and ownership:** test expired/invalid JWTs, missing tokens and another user's order ID; validate on the backend, not just React.
- **Search and filters:** check combined filters, casing, partial/typo queries, zero results and price sorting for products without available offers.
- **Deployment:** verify the chosen free service supports the Go executable, persistent runtime configuration and public access. SQLite may reset on ephemeral storage; automatic seed restores sample catalogue but not users or orders. Configure frontend routing fallback and API paths, and test the public URL.
- **User experience:** check narrow and wide layouts, slow/error/empty states and the full purchase journey, including retry after a lost response. Avoid accidentally logging tokens, passwords or keys.
- **Submission:** retain the complete AI conversation and verify the link or export, repository and public deployment before replying to the registration email.

## Local setup

Prerequisites: Go 1.23 or newer and Node.js 20.19+ or 22.12+ with npm. Internet access is needed to download dependencies. The pure-Go SQLite driver does not require a C compiler.

1. In `backend`, download Go dependencies with `go mod download`. Set `JWT_SECRET` to a private, randomly generated secret of at least 32 bytes before running `go run .`. For example in PowerShell, generate a secret locally with `$env:JWT_SECRET = [Convert]::ToBase64String([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))`. Keep the same secret across server restarts if existing tokens should remain valid. The server listens on port 8080 by default; `PORT` changes the port and `DATABASE_PATH` changes the SQLite file path (default `marketplace.db`). The schema initializes automatically, and the sample catalogue is inserted when the products table is empty.
2. In `frontend`, run `npm install`, then `npm run dev`. Open the URL printed by Vite. Its development proxy forwards `/api` requests to `http://localhost:8080`.
3. Run `go test ./...` from `backend` and `npm run build` from `frontend`. Both passed in this workspace. With both servers running, the purchase journey was checked in a browser using a separate test database.

Do not commit the SQLite database or secrets. The server refuses to start without a JWT secret of at least 32 bytes. Use HTTPS for any deployed application.

## Deployment: Render backend and Vercel frontend

The production frontend is https://eneba-marketplace-three-sepia.vercel.app and the Render backend is https://eneba-marketplace-api-vd7m.onrender.com. Vercel forwards `/api` requests to Render with the same prefix; the browser therefore uses one origin. Both services and the simulated purchase flow were verified on 2026-12-22. Availability and free-tier filesystem persistence remain subject to the hosting services.

### 1. Render backend

1. In Render, create a **Web Service**, connect the GitHub repository, choose Go and set the root directory to `backend`.
2. Use build command `go build -o app .` and start command `./app`. Set the health check path to `/api/health`. Render's native Go runtime follows the latest stable Go 1.x version; this project declares Go 1.23 in `go.mod`. Render supplies `PORT`; the server listens on `0.0.0.0` at that port. If no `PORT` is set locally, it defaults to `8080`. Select a free instance if available.
3. Set `JWT_SECRET` to a unique, randomly generated secret of at least 32 bytes in Render's environment settings. Do not put it in Git, Vercel variables or frontend code. Set `GIN_MODE=release`. Optionally set `CORS_ALLOWED_ORIGIN` to the exact frontend origin, such as `https://your-project.vercel.app`, with no path or trailing slash. Leave it unset when all browser requests use the same-origin Vercel proxy. Optionally set `DATABASE_PATH` to an absolute writable path such as `/tmp/marketplace.db`; otherwise the server uses `marketplace.db` in its working directory.
4. Deploy and check `https://eneba-marketplace-api-vd7m.onrender.com/api/health`. Existing tokens issued before the account-binding security fix must be replaced by logging in again.

### 2. Vercel frontend

1. `frontend/vercel.json` forwards `/api/:path*` to `https://eneba-marketplace-api-vd7m.onrender.com/api/:path*` and falls back to `index.html` for client-side routes. If the Render service hostname changes, update the rewrite before redeploying.

2. Import the repository into Vercel with root directory `frontend`, select the Vite preset, build command `npm run build`, and output directory `dist`. Deploy the project. The API rewrite must appear before the SPA rewrite; otherwise frontend routes or API calls can fail. The frontend currently makes relative `/api` requests, so setting backend CORS alone does not connect it to Render. The local Vite proxy is for development only. If the frontend is later configured to call Render directly, set `CORS_ALLOWED_ORIGIN` to its exact HTTPS origin; CORS does not replace authentication. No wildcard origins or cross-origin cookies are enabled.
3. On the Vercel URL, test the homepage, search, product, account creation, cart, simulated payment and order history. Refresh a deep link such as `/store` and verify `/api/health` through the Vercel URL. Confirm protected API requests reach Render without caching private responses. Only describe deployment as successful after these checks pass.

### 3. SQLite demonstration storage

Render free services have an ephemeral filesystem and cannot attach a persistent disk. A spin-down, restart or redeploy can remove **all users, orders and keys**, not only the seeded catalogue. On the next startup an empty database is initialized and sample catalogue data is recreated. Free services can also take time to wake up. This is acceptable only for a short demonstration; do not promise permanent key delivery or use real purchases. A paid Render instance with a persistent disk mounted at a suitable path and `DATABASE_PATH` inside it is an optional paid alternative; it is not required by this assignment. Keep a single service instance for this simple SQLite design.

References: [Render Go deployment](https://render.com/docs/deploy-go-nethttp), [Render free service limits](https://render.com/docs/free), [Render persistent disks](https://render.com/docs/disks), [Vercel Vite SPA routing](https://vercel.com/docs/frameworks/frontend/vite), and [Vercel rewrites](https://vercel.com/docs/routing/rewrites).

## Audit results and remaining work

Backend tests and the frontend production build passed. A local browser test covered a typo search, choosing an offer, cart, registration, quote, simulated purchase, key delivery and order history; login and a second purchase were repeated after the token-binding fix. Product counts, an order, key count and changed stock persisted across a local backend restart. API handler tests cover invalid credentials, price/stock errors, retries and cross-user order access. The store and order detail were visually checked at a 390-pixel viewport, but not every page or control was exhaustively tested at every size.

The account-binding fix invalidates earlier JWTs: sign in again after updating. A token is tied to both the account ID and its salted password hash, so an old token cannot become valid for another account when an ephemeral database reuses an ID. The local code review found no production secret embedded in the frontend or source; test credentials are test-only. This is not a comprehensive security audit.

Remaining limitations: the Render and Vercel deployments were verified on 2026-12-22 but may require rechecking after redeployment; the complete chat export or share link must be provided for submission; free Render storage is ephemeral; product image URLs are empty so cards use fallback art and the appearance is less faithful to Eneba; filter controls and search are basic; large catalogues are loaded into memory; logout removes the local token without revoking an already issued JWT; and mobile/desktop testing is not exhaustive. Fake keys cannot redeem real games and no real payment is made.

## Seven-day plan

| Day | Target and verification |
| --- | --- |
| 1 | Confirm scope and contracts; initialize projects, SQLite schema and seed data; run both apps and smoke-test database startup. |
| 2 | Implement backend-driven homepage and catalogue with responsive shared layout; verify homepage and product APIs and build frontend. |
| 3 | Add global search, partial/typo matching, filters and sorting; test representative combinations and empty results. |
| 4 | Add product details, multiple seller offers and local cart with server quote; verify availability and pricing. |
| 5 | Add registration, login and JWT middleware; test validation, authentication and route protection. |
| 6 | Complete transactional simulated checkout, generated keys and private order history; test pricing, stock, ownership, rollback and retry; manually complete a purchase. |
| 7 | Fix critical defects, run backend tests and production build, verify mobile/desktop and public deployment, finish README and collect all submission deliverables including the full chat record. |

Time is limited: protect time on days 6-7 for integration and deployment, and simplify visual polish or sample data rather than omit the purchase journey.


## IGDB catalogue

### Local catalogue snapshot

`backend/db/catalogue_seed.json` is embedded into the Go executable. On startup the backend adds missing products using their IGDB IDs and assigns the fixed demo offers in the snapshot; it does not contact IGDB during this import. Existing products and offers are never updated by this importer. Metadata is stored separately in `catalogue_metadata`; the demo reference prices, sellers, prices and stock are illustrative and are not real inventory or historical market data. Before upgrading an existing database, create and verify a SQLite backup. The full post-exclusion candidate archive is preserved in `backend/catalogue-candidates-103.json`, the excluded overlapping Minecraft Java entry (IGDB ID `121`) is preserved in `backend/catalogue-excluded-121.json`, and the embedded deployment snapshot currently contains **36 verified IGDB records** (plus the 6 original seeded products = 42 products and 84 offers on a fresh database).

The import uses a transaction and skips invalid entries, name collisions and products already present. The snapshot is curated data and should be reviewed before changing it; the code does not currently provide a separate metadata refresh command. SQLite data on free Render remains ephemeral.

The Go backend reads `IGDB_CLIENT_ID` and `IGDB_CLIENT_SECRET`, exchanges them for a Twitch app token, and keeps the token server-side. The existing Render variables can be reused; no frontend credentials are needed. Do not commit credentials. For local development, copy `backend/.env.example` to `backend/.env` and add your values privately. Start the backend from the `backend` directory: it reads those two settings from `.env` at startup. Existing environment variables take precedence, including on Render. The private `.env` file is ignored by Git; restart the backend after changing it.

`GET /api/games` supports `q`, `page`, `section` (`popular`, `upcoming`, `recent`) and `genre`; `GET /api/games/:id` returns game details and `GET /api/game-genres` returns categories. The backend caches valid provider responses in SQLite for six hours and can serve stale cache when IGDB fails; uncached failures return 503. Requests are serialized with a minimum 300 ms interval per backend process. Search and discovery use IGDB data and are credited in the UI. IGDB supplies images but does not grant third-party rights to all artwork; review rights before public use.

The local marketplace and its seller offers remain separate and available if IGDB fails. IGDB entries are catalogue-only and cannot be purchased; there is no automatic name-based matching to local products. Render's existing IGDB variables need no changes. Its free filesystem is ephemeral, so the cache can reset on restart or redeployment. The implementation uses the non-commercial API; commercial use may require a separate IGDB partnership.

Verification: local credentials successfully authenticated with Twitch and returned real IGDB search, detail, genre and discovery results. Local browser verification covered catalogue covers and a simulated purchase through order history. Automated tests also exercise mocked provider failures and caching. These changes have not been deployed or verified with Render's credentials.

## Marketplace metadata and discounts

The homepage and store list SQLite marketplace products and their seller offers. For an exact normalized title match, the frontend requests IGDB metadata through the existing backend proxy and uses its cover and summary as optional enrichment. A product image stored in SQLite takes precedence; if IGDB is unavailable or no exact match exists, the product remains purchasable with its local description and fallback artwork. Metadata is cached by the backend and no provider credentials are exposed to the browser. The older IGDB endpoints and routes remain available for compatibility but are no longer linked from the main navigation or homepage.

The seeded products have illustrative reference prices in cents. Cards calculate their displayed percentage from the lowest available seller offer and that reference price; these are sample comparisons, not verified historical prices. Checkout continues to use the current seller offer price. Existing databases receive the optional column on startup without resetting products or orders.

Catalogue review: of 104 original IGDB candidates, **36 are verified** and included in `backend/db/catalogue_seed.json` (cross-checked against the live IGDB v4 API and HTTP 200 image/jpeg cover responses), **67 remain `Needs review`** in `backend/catalogue-candidates-103.json`, and **1 overlapping Minecraft Java-only entry (IGDB ID 121)** is excluded in `backend/catalogue-excluded-121.json`. Existing imported rows in older databases are preserved. See `CATALOGUE_QA_REPORT.md`.

Platform migration: startup normalizes Steam and PC (Microsoft Windows) to PC and Xbox to Xbox One, retaining Steam in the launcher field. Unsupported platform records remain in SQLite but are excluded from marketplace browsing and checkout. Back up existing SQLite data before upgrading; test migrations against a copy first.

Google sign-in is bound to the Google subject ID, not automatically linked by email. A Google sign-in that collides with an existing password account (or a legacy account without a stored Google subject) is rejected; there is no automatic account linking or recovery flow. Password registrations do not verify email addresses, so users can register an address they do not own. Do not rely on email ownership for password accounts until email verification and a safe linking/recovery flow are implemented.
