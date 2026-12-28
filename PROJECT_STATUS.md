# Project status

## Implemented

- Database-backed homepage, product catalogue, search with partial and typo matching, filters and sorting.
- Product pages with seller offers, browser cart, email/password authentication and optional Google sign-in.
- Protected simulated checkout, server-calculated prices and stock checks, order history and simulated key delivery.
- An additive embedded catalogue snapshot of 36 reviewed IGDB records plus six original products on a fresh database. Existing records are preserved; see [catalogue QA](CATALOGUE_QA_REPORT.md).
- React frontend deployed on Vercel and Go/SQLite backend on Render. A live API simulated purchase was verified on 2026-12-23; this does not establish that every browser interaction or current deployment works.

## Local review fixes

- Separated relevance and alphabetical sorting, recalculated discounts per seller, and moved banner promotions and curated search suggestions to SQLite.
- Protected requests now handle session expiry consistently. The cart checks the 50-offer limit and blocks checkout on missing or insufficient stock.
- Go tests, the production build and local API checks passed. Chromium checks used a temporary SQLite database, desktop and mobile layouts, and a mobile purchase with re-login, checkout retry and key retrieval. These changes have not been deployed.

## Remaining and limitations

- Reconcile [AI_CHAT_HISTORY.md](AI_CHAT_HISTORY.md) with the original conversation or provide a complete share link for submission.
- Verify the deployed purchase journey and desktop/mobile layouts before submission; no automated frontend browser test suite is configured.
- Render free-tier SQLite storage is ephemeral and can lose users, orders and keys. All payment, inventory, reference prices and keys are simulated.
- Search and filtering use in-memory processing appropriate for this small demo. Some metadata or artwork may be unavailable; IGDB is optional.
- Legacy Google accounts without a bound Google subject cannot sign in via Google automatically; account recovery/linking is not implemented.

## Next task

Complete submission verification and provide the repository, public demo, CV and complete AI conversation history.
