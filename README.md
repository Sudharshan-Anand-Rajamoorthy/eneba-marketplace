# Gamespace marketplace

An Eneba-inspired internship assignment built with React, TypeScript, Vite, Tailwind CSS, Go, Gin and SQLite. Buyers can search and filter games, compare seller offers, register, and complete a simulated checkout to view demonstration keys in order history.

- [Live demo](https://eneba-marketplace-three-sepia.vercel.app/)
- [Repository](https://github.com/Sudharshan-Anand-Rajamoorthy/eneba-marketplace)
- **Demo only:** sellers, reference prices, discounts, stock, payments and keys are simulated. No real money is charged and keys cannot redeem games.

## Demonstration walkthrough

1. Open a homepage collection. Search for `Bloodborne PS4`, then try `cyberpnk 207`. Search for `the` to compare relevance with alphabetical sorting.
2. Open All games. Select **Sandbox** to find Minecraft, then clear filters. Search for `Hades 2` and switch sellers to compare prices and simulated discounts.
3. Add an offer, open the cart and continue to checkout. Register with a test email and a password of at least eight characters. Review the seller, quantity and total before confirming simulated payment.
4. Open **My orders** and select the paid order to retrieve the same demonstration key. If a submission was interrupted, check order history and the saved checkout summary before retrying.

## Run locally

Requires Go 1.23+ and Node.js 20.19+ or 22.12+. Start both terminals in the repository root. These commands work with Windows PowerShell 5.1 and PowerShell 7. Use `npm.cmd` on Windows if script execution is restricted. On macOS or Linux use `npm`.

In terminal one, generate a session secret and start Go. To reuse an existing secret, skip generation and set `JWT_SECRET` privately in the process environment.

```powershell
cd backend
go mod download
$bytes = New-Object byte[] 32
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
try { $rng.GetBytes($bytes) } finally { $rng.Dispose() }
$env:JWT_SECRET = [Convert]::ToBase64String($bytes)
go run .
```

Keep the same JWT secret across restarts if existing sessions should remain valid. In a second terminal, start the frontend:

```powershell
cd frontend
npm.cmd ci
npm.cmd run dev
```

Open the Vite URL. Its proxy forwards `/api` to the backend on port 8080. The backend creates its SQLite database and seeds sample data on startup. Keep local databases and credentials out of Git.

## Configuration

| Variable | Purpose |
| --- | --- |
| `JWT_SECRET` | Required backend secret of at least 32 bytes. |
| `PORT` | Backend port; defaults to 8080. |
| `DATABASE_PATH` | SQLite file path; defaults to `marketplace.db` in the backend working directory. |
| `CORS_ALLOWED_ORIGIN` | Optional exact frontend origin for direct cross-origin access. |
| `IGDB_CLIENT_ID`, `IGDB_CLIENT_SECRET` | Optional server-side IGDB credentials for metadata; see `backend/.env.example`. Existing environment variables take precedence. |
| `GOOGLE_CLIENT_ID` | Optional backend Google sign-in client ID. |
| `VITE_GOOGLE_CLIENT_ID` | Optional public frontend Google client ID; must match the backend configuration. |

Set backend variables in the same terminal before `go run .`, for example `$env:DATABASE_PATH = "demo.db"` for a separate demo file. Only the two IGDB settings are read from `backend/.env`. For optional IGDB access, copy `backend/.env.example` to that file only if it does not exist, and replace the placeholders privately. Set `GOOGLE_CLIENT_ID` in the Go process and `VITE_GOOGLE_CLIENT_ID` in `frontend/.env.local` before starting or building Vite. Restart the affected application after configuration changes.

Password login works independently of IGDB and Google sign-in. Never put secrets in frontend variables or commit a real `.env` file.

## Tests

```powershell
cd backend
go test ./...
cd ../frontend
npm.cmd ci
npm.cmd run build
```

The backend suite includes an isolated SQLite purchase journey and tests for authentication, checkout, search and imports. The frontend build type-checks and bundles the app. For optional browser regression checks, install Python Playwright and its Chromium browser in a test environment (`python -m pip install playwright`, then `python -m playwright install chromium`). From the repository root after the frontend build, run `python tests/checkout_browser.py`. It serves the built UI inside Chromium and uses a temporary Go process and SQLite file. External requests are blocked. No hosting credentials are needed.

## Architecture and data

The React client communicates through typed API modules. React Context stores authentication and cart state; a bearer JWT and cart are kept in localStorage. The Go service validates requests and uses SQLite directly through `database/sql`, without an ORM. Homepage blocks and products come from the backend.

SQLite holds users, products, seller offers, homepage blocks, orders and simulated keys. The embedded catalogue snapshot adds missing products on startup without overwriting existing offers or orders; on a fresh database it supplies 36 reviewed IGDB records in addition to the six original products. [Catalogue QA](CATALOGUE_QA_REPORT.md) records the review and limitations. IGDB metadata is optional and cached; product data and offers remain available if it is unavailable. Artwork rights should be reviewed before any use beyond the assignment.

The cart accepts up to 50 distinct offers and 100 units per offer, subject to stock. The cart blocks checkout until availability is confirmed. A 401 on a protected request clears the rejected session and returns the buyer to login. Signing back into the same account restores the requested page and any pending checkout, including its original retry key.

Checkout requires browser storage and Web Locks on HTTPS or localhost. Tabs in the same browser profile share cart changes and a checkout lock. A retry reuses the saved request key. If the cart changes, review order history before explicitly discarding the old attempt. Discarding cannot reverse a payment. A legacy attempt without saved names uses the quote API to recover labels where available.

At checkout, the backend validates the signed-in user and offer availability, checks quoted prices, calculates the total and atomically creates the order and keys. Keys are accessible only to the order owner. Checkout retries use an idempotency key. Discounts on the product page use the selected seller's price. Reference prices and discounts are illustrative, not verified historical prices.

## API overview

All paths have the `/api` prefix. `GET /home` returns homepage blocks, platform tiles and promotional copy. `GET /trending-searches` returns curated demo suggestions in display order. SQLite seeds both promotional copy and suggestions additively on startup. These suggestions do not measure visitor activity.

`GET /products` supports search, filters, sorting and pagination. Searches default to `sort=relevance`. Browsing defaults to `sort=name_asc`, which also orders searches alphabetically when selected. Both support `price_asc` and `price_desc`. PS4 and PlayStation 4 work alone or with a title. Two or more digits can match part of a four-digit title number. Sequel numbers remain exact, including supported Roman equivalents. Categories use complete, case-insensitive genre labels from `GET /filters`. `GET /products/:id` returns product and seller offers; and `GET /filters` returns filter values. `POST /auth/register`, `/auth/login`, and optionally `/auth/google` authenticate users. `POST /cart/quote` retrieves current prices and stock. `POST /checkout`, `GET /auth/me`, `GET /orders`, and `GET /orders/:id` require a bearer token. IGDB discovery endpoints remain available separately for metadata.

## Deployment

The frontend is hosted on Vercel with root `frontend`, build command `npm run build`, and output directory `dist`. `frontend/vercel.json` forwards `/api` to the Render backend and provides SPA routing. The Go service uses Render root `backend`, build command `go build -o app .`, start command `./app`, and health check `/api/health`. Configure the backend secret and any optional credentials in the hosting dashboard, and keep the Google client IDs consistent if enabled.

**Storage limitation:** the free-tier Render filesystem is ephemeral. A restart, spin-down or redeployment can erase users, orders and keys; sample products are restored on an empty database. This is a demonstration, not permanent storage. Confirm current host limits before deploying.
