
# Project: Eneba Marketplace Internship Assignment 2027

## 1. Objective

Build a functional digital marketplace inspired by https://www.eneba.com

within a strict seven-day deadline.

Follow the requirements in the assignment PDF.

The application must support:

- Homepage with backend-driven content blocks
- Product catalogue
- Product filtering and sorting
- Global product search
- Partial and typo-tolerant search
- Product detail pages
- Multiple seller offers per product
- Shopping cart
- User registration and login
- Protected checkout
- Simulated payment
- Digital key generation and delivery
- Order history
- Consistent Eneba-inspired design

Prioritise a complete, working purchase journey over
unnecessary additional features.

## 2. Technology Stack

Frontend:
- React
- TypeScript
- Vite
- Tailwind CSS

Backend:
- Go
- Gin
- REST API

Database:
- SQLite
- Use a simple database access approach.
- Avoid introducing an ORM unless genuinely necessary.
- Use database migrations or a simple repeatable schema
  initialisation mechanism.

Authentication:
- JWT authentication.
- Send JWT through the Authorization Bearer header.
- Store the token in localStorage for this MVP.
- Hash passwords using bcrypt.
- Validate authentication on protected backend endpoints.

Testing:
- Backend tests for critical business logic.
- API verification for important endpoints.
- Manual or automated end-to-end verification
  of the complete purchase journey.
- Basic responsive UI verification.

## 3. Architecture: Keep It Simple

Use a straightforward monolithic architecture.

Frontend:
- Reusable React components.
- Separate API communication from UI components.
- Use React state and Context where appropriate.
- Avoid Redux unless a genuine requirement arises.

Backend:
- Keep handlers, database operations and business
  logic clearly organised.
- Avoid excessive abstraction layers.
- Avoid unnecessary interfaces, factories,
  dependency injection and repository patterns.
- Keep the implementation understandable to
  a beginner.

Database:
- Use SQLite locally and for the demonstration deployment.
- Automatically initialise the schema and seed sample
  products/offers when the database is empty.
- Do not introduce an external database solely to
  achieve permanent storage.
- Document that deployed data may reset if the hosting
  platform uses ephemeral filesystem storage.

Do not introduce:
- Microservices
- Kubernetes
- Docker unless required for deployment
- Complex state management
- Unnecessary frameworks
- Unnecessary dependencies

## 4. Development Rules

- Inspect existing files before modifying them.
- Preserve working functionality.
- Avoid duplicate components, endpoints and logic.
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

## 5. Implementation Workflow

Work in small, complete stages.

Before major implementation tasks:
1. Inspect the existing project.
2. Explain the planned changes briefly.
3. Identify affected files.
4. Identify potential risks.

After implementation:
1. Run relevant backend tests.
2. Run the frontend production build.
3. Verify affected API endpoints.
4. Fix errors introduced by the changes.
5. Explain the important code and data flow.
6. Report anything incomplete.

Do not claim something works unless it has been
verified.

Do not begin unrelated features while critical
functionality is broken.

## 6. Documentation

Maintain these project documents:

README.md
- Project overview
- Technology stack
- Architecture
- Setup instructions
- API overview
- Database overview
- Deployment instructions

PROJECT_STATUS.md
- Completed features
- Incomplete features
- Known issues
- Next development task

AI_CHAT_HISTORY.md
- Preserve user prompts and assistant responses in chronological order for the assignment submission.
- After each task, append the new conversation messages, including the final response where accessible. If a response cannot be recorded until the turn ends, append it at the start of the next task.
- Redact credentials, tokens and other secrets. Never copy private environment files into the log.
- If the complete history is unavailable, state the gap rather than inventing missing messages; use an export or a share link to complete the record.

## 7. Definition of Done

A feature is complete only when:

- Its implementation exists.
- Its intended behaviour works.
- Relevant tests or verification pass.
- It integrates with existing features.
- Important limitations are documented.
- The developer can understand and explain it.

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
8. Deployment and final verification.

Avoid unrelated features and unnecessary polish
until the required purchase journey works.

When faced with a choice between a simpler working
solution and a complex architectural improvement,
prefer the simpler working solution.

Do not silently expand the project scope.
