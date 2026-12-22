# Project: Eneba Marketplace Internship Assignment 2027

## 1. Project Objective

Build a functional digital marketplace inspired by [Eneba](https://www.eneba.com/) within the strict seven-day internship assignment deadline.

Follow all requirements in the provided assignment PDF.

The application must support:

- Homepage with backend-driven content blocks.
- Product catalogue.
- Product filtering and sorting.
- Global product search.
- Partial and typo-tolerant search.
- Product detail pages.
- Multiple seller offers per product.
- Shopping cart.
- User registration and login.
- Protected checkout.
- Simulated payment.
- Digital key generation and delivery.
- Order history.
- Consistent Eneba-inspired design.
- Responsive desktop and mobile layouts.

Prioritise a complete, working purchase journey over unnecessary additional features.

A smaller number of thoroughly implemented features is preferable to many incomplete features.

---

## 2. Technology Stack

### Frontend

- React
- TypeScript
- Vite
- Tailwind CSS

### Backend

- Go
- Gin
- REST API

### Database

- SQLite.
- Use a simple database access approach.
- Avoid introducing an ORM unless genuinely necessary.
- Use database migrations or a simple repeatable schema initialisation mechanism.

### Authentication

- JWT authentication.
- Send JWT through the Authorization Bearer header.
- Store the token in localStorage for this MVP.
- Hash passwords using bcrypt.
- Validate authentication on protected backend endpoints.

### Testing

- Backend tests for critical business logic.
- API verification for important endpoints.
- Manual or automated end-to-end verification of the complete purchase journey.
- Basic responsive UI verification.

---

## 3. Architecture: Keep It Simple

Use a straightforward monolithic architecture.

### Frontend

- Use reusable React components.
- Separate API communication from UI components.
- Use React state and Context where appropriate.
- Avoid Redux unless a genuine requirement arises.
- Keep components understandable and maintainable.

### Backend

- Keep handlers, database operations and business logic clearly organised.
- Avoid excessive abstraction layers.
- Avoid unnecessary interfaces, factories, dependency injection and repository patterns.
- Keep the implementation understandable to a beginner.

### Database

- Use SQLite locally and for the demonstration deployment.
- Automatically initialise the schema and seed sample products/offers when necessary.
- Ensure seeding is repeatable and does not create duplicates.
- Preserve existing records when expanding the catalogue.
- Do not introduce an external database solely to achieve permanent storage.
- Document that deployed data may reset if the hosting platform uses ephemeral filesystem storage.

### Avoid Introducing

- Microservices.
- Kubernetes.
- Docker unless required for deployment.
- Complex state management.
- Unnecessary frameworks.
- Unnecessary dependencies.
- Unnecessary architectural abstractions.

Prefer the simplest implementation that reliably satisfies the assignment.

---

## 4. Development and Code Quality Rules

- Inspect existing files before modifying them.
- Understand the current implementation before making changes.
- Preserve working functionality.
- Avoid duplicate components, endpoints and business logic.
- Follow the approved API contracts.
- Use TypeScript types for API data.
- Validate all backend inputs.
- Never store plaintext passwords.
- Never expose secrets in frontend code.
- Never trust frontend prices or order totals.
- Recalculate order totals on the backend.
- Verify offer availability before checkout.
- Never reveal a digital key before successful order creation.
- Protect checkout and order history on the backend.
- Users must only access their own orders and keys.
- Homepage content must come from backend APIs.
- Do not hardcode homepage product content.
- Use realistic sample products and seller offers.
- Keep the code simple and explainable.

### Data Protection

Before modifying existing database records or database structure:

- Understand the impact of the change.
- Back up important local data when appropriate.
- Use a separate test database for potentially destructive operations.
- Never modify production data during local testing.
- Never reset existing customer data without explicit approval.
- Preserve existing prices, offers, stock, orders and digital keys unless the developer explicitly requests otherwise.

### External APIs and Credentials

- Keep API credentials on the backend.
- Never commit `.env` files containing actual secrets.
- Maintain `.env.example` with placeholder values.
- Handle external API failures gracefully.
- Avoid unnecessary repeated API requests.
- Use local caching when appropriate.
- Never make the application dependent on an external API for normal startup if local cached data is available.

---

## 5. Implementation Workflow

### 5.1 Understand the Task

Before implementing a substantial task:

1. Inspect relevant existing files.
2. Understand the current implementation.
3. Identify affected files and dependencies.
4. Identify potential risks.
5. Briefly explain the intended implementation approach.

Do not spend excessive time producing lengthy plans.

**Important: Inspection and planning are preparation, not completion.**

Unless the developer explicitly requests planning or analysis only, continue to implementation after understanding the task.

### 5.2 Implement the Requested Task

- Complete the requested functionality rather than stopping after analysis.
- Work in manageable, logically connected stages.
- Complete each stage before moving to the next.
- Preserve existing working functionality.
- Avoid unrelated refactoring.
- Avoid unnecessary scope expansion.
- Follow the developer's stated acceptance criteria.

Do not stop after:

- Inspecting files.
- Producing a plan.
- Identifying affected components.
- Making an isolated preliminary change.
- Updating documentation without implementing the requested functionality.
- Completing only the first batch of a multi-batch task.

For larger tasks:

1. Divide the work into measurable batches.
2. Track completed and remaining work.
3. Continue through all feasible batches.
4. Verify each completed batch.
5. Continue until the requested acceptance criteria are satisfied or a genuine blocker occurs.

Do not treat a progress report as task completion.

### 5.3 Execution and Continuation Policy

When a task requires multiple stages, maintain a clear record of progress.

Use the following internal progress structure:

- Completed.
- In progress.
- Remaining.
- Blocked.

If execution limits or context constraints prevent completion in one turn:

- Preserve completed work.
- Avoid leaving the project in a broken state.
- Record the exact stopping point.
- Identify the next unfinished action.
- Explain how the next execution should continue without repeating completed work.

When continuing a task, inspect the existing progress and resume from the actual stopping point.

Do not unnecessarily repeat completed work or restart the implementation.

### 5.4 Handle Genuine Blockers Correctly

A genuine blocker may include:

- Missing credentials.
- Missing permissions or approval.
- An unavailable external service.
- A failing dependency.
- A context or execution limit.
- A technical issue that cannot reasonably be resolved.

If a blocker occurs:

1. Explain the exact issue.
2. Identify what has already been completed.
3. Identify what remains.
4. Explain the required user action, if any.
5. Continue all independent tasks that can still be completed.

Do not describe voluntarily stopping after inspection or planning as a technical blocker.

Do not invent blockers to justify incomplete work.

### 5.5 Verification After Implementation

After implementation:

1. Run relevant backend tests.
2. Run the frontend production build.
3. Verify affected API endpoints.
4. Test important user interactions.
5. Fix errors introduced by the changes.
6. Verify integration with existing functionality.
7. Update relevant documentation.

Do not claim something works unless it has actually been tested.

Distinguish between:

- Implemented: code changes exist.
- Tested: the relevant test or verification was executed successfully.
- Verified: the intended behaviour was directly checked using appropriate evidence.

### 5.6 Final Report

At the end of each substantial task, provide a concise report containing:

- What was implemented.
- Files created or modified.
- Tests actually performed.
- Actual test results.
- Remaining incomplete work.
- Known limitations.
- Any required user action.
- Whether GitHub or deployment was changed.

Never claim that a task is complete if its acceptance criteria remain unmet.

---

## 6. Documentation

Maintain the following project documents.

### README.md

Include:

- Project overview.
- Technology stack.
- Architecture.
- Setup instructions.
- Environment variables.
- API overview.
- Database overview.
- Deployment instructions.
- Known deployment limitations.

### PROJECT_STATUS.md

Include:

- Completed features.
- Incomplete features.
- Known issues.
- Recent implementation progress.
- Next development task.

Keep this document concise and accurate.

### CATALOGUE_QA_REPORT.md

Maintain this document when working on catalogue data quality.

Include:

- Catalogue entry counts.
- Verified entries.
- Entries needing review.
- Excluded entries.
- Known artwork or edition concerns.
- Evidence used for verification.
- Remaining limitations.

Never mark an entry as verified without sufficient evidence.

### AI_CHAT_HISTORY.md

The complete AI conversation history is a mandatory assignment submission deliverable.

During development:

- Do not routinely append prompts and responses to project files.
- Do not spend development time reproducing conversation logs.
- Preserve the original conversation history in the AI development tools.
- Do not invent missing messages.
- Do not expose credentials, tokens or secrets.

Before final submission:

- Retrieve or export the available AI conversation history.
- Prepare AI_CHAT_HISTORY.md in chronological order.
- Include user prompts and assistant responses where accessible.
- Redact credentials, tokens and other secrets.
- Identify missing portions rather than inventing content.
- Use an available export or share link to complete the record when appropriate.

Only work on preparing or updating the conversation-history document when explicitly requested or during final submission preparation.

---

## 7. Definition of Done

A feature is complete only when:

- Its implementation exists.
- Its intended behaviour works.
- Relevant tests or verification pass.
- It integrates with existing features.
- Important limitations are documented.
- No existing functionality has been unintentionally broken.
- The developer can understand and explain it.

A task involving multiple acceptance criteria is not complete merely because one or two criteria have been implemented.

---

## 8. Scope and Deadline

The assignment must be completed within seven days.

Prioritise:

1. Working homepage and store.
2. Backend-driven product data.
3. Search, filters and sorting.
4. Product pages and seller offers.
5. Cart and authentication.
6. Complete simulated checkout.
7. Digital key delivery and order history.
8. Responsive design.
9. Deployment and final verification.
10. Final documentation and submission preparation.

Avoid unrelated features and unnecessary polish until the required purchase journey works.

### Scope Control

- Do not silently expand the project scope.
- Do not introduce new technologies without a clear requirement.
- Do not add unnecessary features merely because they are technically possible.
- Do not spend excessive time perfecting nonessential sample data.
- Prioritise a reliable demonstration over unnecessary complexity.

When faced with a choice between a simpler working solution and a complex architectural improvement, prefer the simpler working solution.

---

## 9. GitHub and Deployment Rules

- Do not commit or push changes unless explicitly requested or approved.
- Do not deploy changes without explicit approval.
- Do not modify Render or Vercel production configuration unnecessarily.
- Never expose secrets in GitHub.
- Check the affected files before committing.
- Verify the production build before deployment.
- Report exactly what was committed, pushed or deployed.

Local testing must not accidentally modify production data.

---

## 10. Final Project Principle

The objective is to deliver a complete, functional and understandable digital marketplace within the assignment deadline.

The priority is not architectural perfection or an enormous catalogue.

The priority is a reliable end-to-end shopping experience.

Always prefer:

- Working functionality over unnecessary complexity.
- Verified results over unsupported claims.
- Small, safe changes over risky rewrites.
- Clear progress over repeated planning.
- Completing the requested task over producing lengthy status reports.

**Inspect, implement, test, verify and report.**

Do not mistake preparation for completion.