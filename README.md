<p align="center">
  <img src="docs/brand/kira-wordmark.svg" alt="Kira" height="56">
</p>

<p align="center">
  <strong>Kira: Your Money Planner.</strong> A personal-finance planning workspace for young Indonesians.<br>
  You record your money precisely, give every rupiah a job, and then ask <em>"what if…?"</em>.
</p>

<p align="center">
  <a href="https://kira-nine-cyan.vercel.app"><strong>Live demo →</strong></a>
  &nbsp;·&nbsp; <a href="docs/CASE_STUDY.md"><strong>Case study</strong></a>
  &nbsp;·&nbsp; <a href="docs/TECH_DESIGN.md">Tech design</a>
  &nbsp;·&nbsp; <a href="docs/PLAN.md">Plan</a>
  &nbsp;·&nbsp; <a href="docs/adr/">ADRs</a>
</p>

<p align="center">
  <img src="docs/screenshots/home.jpg" alt="Home: net worth, cash flow and accounts" width="250">
  &nbsp;
  <img src="docs/screenshots/simulate.jpg" alt="Simulator: buying a house with a mortgage" width="250">
  &nbsp;
  <img src="docs/screenshots/debts.jpg" alt="Debts: credit limits, installments and debt-to-income ratio" width="250">
</p>

---

## Why this exists

Most finance apps for Indonesians are either expense trackers ("where did my money go?") or investment storefronts ("buy this fund"). Neither answers the questions a 29-year-old in Jakarta actually loses sleep over:

> *When can I afford the down payment on a house? If I take a 20-year mortgage, how much of my salary goes to installments? What happens to my wedding fund if the market drops 30%?*

Kira answers them **from your own numbers**. It is built around four pillars:

| Pillar | The user's question | Status |
|---|---|---|
| **Record** (ledger) | "What is my net worth? Where does my money go?" | ✅ Live: accounts, transactions, net-worth chart, cash-flow Sankey, credit limits and installments |
| **Simulate** | "When can I buy a house? What if the market drops?" | ✅ Live: projection engine in WebAssembly, goals, mortgage, market-dip, wedding and supporting-parents scenarios, nominal vs. real, Monte Carlo fan chart with "chance of reaching it" |
| **Plan** (envelopes and rules) | "Every payday, put 20% into my emergency fund." | ✅ Live: envelope budgets, a payday rule with a dry run that runs exactly once per salary |
| **Ask Kira** (AI assistant) | "When can I afford the down payment? Is my installment ratio safe?" | ✅ Live (v2): streaming bilingual chat that answers from your data, runs the same engine (projection and Monte Carlo), runs a financial health check and replies with chart cards; scored by a [15-question eval](docs/evals.md) |

Everything is local first: IDR and USD, KPR (mortgages), *dana darurat* (emergency fund), THR, paylater, and the 30–35% debt-to-income guidance banks actually use. The whole UI is bilingual from day one (`/id`, `/en`).

The demo runs as **Raka**, a 29-year-old Jakarta employee with a salary, a credit card, a personal loan (KTA), a paylater balance, a 0% laptop installment and three goals. It is read-only and needs no sign-up, so a reviewer gets value in under a minute.

> Kira is a simulation and education tool. It is **not** investment advice.

---

## Architecture

```mermaid
flowchart LR
  subgraph Browser
    UI["Next.js UI<br/>(RSC + client islands)"]
    W["Web Worker<br/>engine.wasm"]
    UI <-- "Comlink" --> W
  end

  subgraph Vercel["Vercel · sin1 (one deployment)"]
    WEB["web service<br/>Next.js 16"]
    API["api service (private)<br/>Go + chi"]
    WEB -- "service binding<br/>(no public route)" --> API
  end

  GW["Vercel AI Gateway<br/>Claude Haiku"]
  WEB -- "AI SDK, read-only tools" --> GW

  DB[("Neon Postgres<br/>Singapore<br/>one schema per module")]

  UI -- "HTML / RSC payload" --> WEB
  API --> DB

  ENGINE["packages/engine<br/>pure Go"] -. "same code,<br/>compiled to WASM" .-> W
  ENGINE -. "native (AI tools)" .-> API
```

- **The browser never talks to the API directly.** React Server Components fetch from the Go service over a private Vercel service binding. The API has no public route at all.
- **The simulation engine is a single Go package.** It runs natively in tests and in the AI tools, and as WebAssembly in a Web Worker in the browser. A parity test guarantees both produce byte-identical output.
- **`openapi.yaml` is the contract.** Go models and the TypeScript client are both generated from it, so a breaking change fails to compile on both sides.

---

## Tech stack

| Layer | Choice |
|---|---|
| Frontend | Next.js 16 (App Router, React Server Components, Cache Components), React 19, TypeScript, Tailwind CSS 4 with design tokens |
| Charts | visx (line, area, Sankey), hand-written for full control over mobile layout and accessible data tables |
| i18n / state | next-intl (`id`, `en`), nuqs for URL state, Comlink for the worker |
| API | Go, chi, pgx, sqlc, goose migrations, shopspring/decimal |
| Contract | OpenAPI 3 → oapi-codegen (Go models) + openapi-typescript / openapi-fetch (TS client) |
| Engine | Pure Go → WebAssembly (standard Go toolchain), run in a Web Worker |
| Data | PostgreSQL 17 locally, Neon in production |
| Hosting | Vercel Services (Next.js + private Go service in one deployment), region `sin1` |
| Quality | Go tests against a real Postgres, golden files, WASM parity test, Vitest, ESLint, GitHub Actions |

---

## Key decisions and trade-offs

Each of these was a real fork in the road. The short version is here; the long version lives in the [tech design](docs/TECH_DESIGN.md) and the [ADRs](docs/adr/).

### 1. Go for the backend and the engine, not Node

A TypeScript-everywhere stack would have been faster to start. I chose Go because:

- **One engine, two runtimes.** The same Go package runs natively on the server and as WASM in the browser. When the AI assistant answers "when can I buy a house?", it calls exactly the code the slider uses, so the chart in the chat and the chart in the simulator cannot disagree.
- **Same Monte Carlo everywhere.** 1,000 seeded paths run in ~7 ms natively and ~15 ms in WASM, so the fan chart in the simulator and the chance Kira quotes come from the same seed and the same code.
- **It is what fintech backends look like.** Strict types, explicit errors and decimal arithmetic are first-class.

**Cost:** two languages, two toolchains, and a generated contract between them. The OpenAPI-first workflow (below) is what keeps that cost manageable.

### 2. Compile the engine to WASM instead of rewriting it in TypeScript

A TS port of the projection would be smaller and simpler to ship. But two implementations of financial math *will* drift. With one Go package:

- a **parity test** runs every fixture through the native build and the WASM build in Node and compares the output byte for byte;
- CI **rebuilds `engine.wasm` and fails if it differs** from the committed file, so the shipped binary always matches the source.

**Standard Go vs. TinyGo** ([ADR 0004](docs/adr/0004-engine-wasm.md)): TinyGo would produce a smaller file but supports less of the standard library. I measured instead of guessing:

| Build | Brotli size |
|---|---|
| Standard Go + `encoding/json` | 908 KB |
| Standard Go, hand-written JSON encoder, no `encoding/json` | **468 KB** |
| Runtime floor (empty `main`) | 449 KB |

Dropping `encoding/json` from the WASM build halved the size. A test asserts the hand-written encoder produces exactly what `encoding/json` would. The file loads lazily, only on the simulator page, inside a worker, so it never blocks first paint.

### 3. Money is never a float

Money is `decimal.Decimal` in Go, `NUMERIC` in Postgres and a **string** in JSON and TypeScript. Ratios and percentages are computed on the server. There are exactly two documented places where floats are allowed: inside the projection engine (where we model uncertain futures, not account balances) and in `toPlotValue`, which turns a money string into chart geometry. Nothing else in the frontend calls `Number()` on money.

### 4. A real double-entry ledger, with the rules enforced by the database

Many budget apps store "transactions" as rows with a signed amount. Kira uses **double-entry bookkeeping**: every journal entry must balance to zero, and journals are **append-only**, so corrections are reversal entries, just like real accounting.

These rules are not left to application code. They are Postgres **constraint triggers**: an unbalanced entry or an `UPDATE`/`DELETE` on a posted journal is rejected by the database itself, whatever code path tries it. Envelope budgets are a second double-entry book on top, with a cross-book trigger that keeps "money assigned to envelopes" consistent with "money in budgeted accounts".

**Cost:** more tables and more ceremony per transaction. In exchange, the net-worth chart, the cash-flow Sankey and the simulator baseline are all derived from one source of truth that cannot silently go out of balance.

**Payday rules** sit on top ([ADR 0002](docs/adr/0002-envelopes-and-payday-rules.md)): one pure function computes the split (bills for next month, a fixed investment, then 40/40/20 of the rest into goals, each rounded down to whole rupiah), and both the dry run and the real run call it, so a preview can never disagree with what gets recorded. A unique key on *(rule, salary journal)* plus an idempotency key on the ledger write mean a salary is split exactly once, even if the request is retried halfway. The seeded persona's last eleven paydays were split by this same rule. See also [ADR 0001](docs/adr/0001-ledger-double-entry.md) (ledger) and [ADR 0003](docs/adr/0003-decimal-boundary.md) (decimal boundary).

### 5. Contract first: OpenAPI generates both sides

`packages/api-spec/openapi.yaml` is written by hand and is the source of truth. `task gen` produces the Go models (oapi-codegen) and a typed TS client (openapi-typescript + openapi-fetch, a few KB at runtime). Handlers stay thin; a renamed field breaks the build on both sides instead of breaking the demo.

### 6. sqlc instead of an ORM

Queries are plain SQL in `db/queries/<module>/` and sqlc generates typed Go functions. Ledger queries (balances as of a date, running net worth, envelope balances) are exactly the kind of SQL an ORM makes awkward. With sqlc, the SQL you review is the SQL that runs.

### 7. A modular monolith with one Postgres schema per module

One Go binary, but each module (`ledger`, `credit`, `market`, `goals`, `reports`, `sim`, …) owns its own Postgres schema and is the **only writer** to it. Other modules read only through Go interfaces or `v_*` views, and foreign keys follow the dependency direction. You get most of the isolation of microservices with none of the network hops, and splitting a module out later is a mechanical change.

### 8. Vercel Services: a private API in the same deployment

The Next.js app and the Go API ship as **one atomic deployment** with Vercel Services. The API has no public route and is reached through a service binding, so preview deployments are always in sync and there is no CORS, no API key in the browser and no public attack surface. Postgres runs on Neon in the same region (Singapore), close to Indonesian users.

**Cost:** Services is in beta, and the API service builds from `services/api` alone, so it cannot import the shared engine module yet. That is a known week-5 item in ADR 0004. The API is a plain `http.Handler`, so moving it to a container elsewhere is cheap if needed.

### 9. Server Components for data, the URL for UI state

Pages fetch with React Server Components inside Suspense boundaries; there is no client-side data-fetching library yet because nothing needs one. Interactive state that matters, such as simulator sliders and scenario toggles, lives **in the URL** (nuqs, throttled), so every scenario is a shareable link: tap *Share*, send it to your partner, and they see the same projection.

### 10. Read-only demo, no auth (on purpose)

A reviewer should not have to sign up to evaluate a portfolio project. The demo is a seeded persona and every endpoint is read-only. Auth (Better Auth + JWT verified in Go) is designed in the tech design but deliberately not on the critical path.

### 11. The AI assistant never does the math

Ask Kira is a chat, but every number in it comes from a **tool**: seven read-only tools call the Go API, and "when can I buy a house?" runs the same engine as the simulator through a native endpoint, with the same scenario presets. Each tool returns a full `view` for the chart card and a small aggregate `summary` for the model, so prompts stay cheap and no account numbers or raw transactions leave Kira. After each answer a **number checker** matches every amount and percentage in the text against the tool data, and flags anything the model made up. Kira explains and simulates; it refuses to recommend specific products, because investment advice is a licensed profession in Indonesia. Cost is capped in layers: per-visitor and daily message limits plus a monthly budget in Postgres, and a hard budget on the AI Gateway behind it. See [ADR 0005](docs/adr/0005-ai-assistant-tools.md).

### 12. A codebase written to be read by humans and AI agents

Every Go module starts with a **module card** (`doc.go`): what it owns, what it exposes, what it must never do. [`AGENTS.md`](AGENTS.md) is a one-page map of the repo with its non-negotiable rules. Feedback loops are fast: one module's tests run in seconds with `task test:api -- ./internal/ledger/...`. This project was built with AI pair-programming, and these conventions are what keep that collaboration safe.

---

## Numbers

Measured, not estimated.

| What | Result |
|---|---|
| Simulator slider latency, production build (desktop Chrome, M-series Mac) | p50 **3.7 ms**, p95 **8.8 ms**, max 14.4 ms from input to new projection |
| One 10-year projection with a mortgage and a market dip (`go test -bench`) | **~1.3 µs** |
| `engine.wasm` size | 486 KB brotli at max compression |
| Monte Carlo, 1,000 paths × 10 years | **~7 ms** native, **~15 ms** in WASM |
| Lighthouse (mobile, simulated slow 4G + 4× CPU), home / simulator / assistant | Performance **100**, LCP **0.9 s**, TBT **< 25 ms**, CLS **0** |
| JavaScript per page (transferred) | **~314 KB**, budget 350 KB |
| Simulator slider INP at 4× CPU slowdown (Event Timing API) | **32–48 ms**, budget 200 ms |

The last three are **budgets enforced in CI** on every push ([`perf/`](apps/web/perf)): a regression fails the build. They already caught two things: the AI consent card rendered only after hydration (LCP 3.5 s on the assistant page, now server-rendered) and Sentry's browser SDK adding 61 KB to every page (now loaded only when an error happens).

Lab numbers approximate a budget phone; real-device results and the checklist live in [docs/DEVICE_TESTING.md](docs/DEVICE_TESTING.md).

---

## Quality

- **Database tests** run against a real Postgres, so the ledger, credit and goals modules are tested with the triggers and constraints that protect them.
- **Golden tests** for the engine: a mortgage annuity table generated independently with Python's `Decimal`, plus four scenario fixtures (baseline, mortgage, market dip, combined).
- **WASM parity**: every fixture produces byte-identical output in native Go and in WASM under Node.
- **Reproducible build**: CI rebuilds the WASM and fails on any diff with the committed binary.
- **Import boundaries**: CI checks that the engine never imports I/O (`net`, `os`, `database/sql`) or the decimal library, so it stays a pure function in both builds.
- **End-to-end smoke tests**: Playwright opens every page in both languages on a phone and a desktop viewport against a freshly seeded database, runs an axe scan (no serious or critical WCAG 2.1 AA violations allowed), and exercises the budget dry-run and the WASM simulator.
- **Accessibility**: every chart has a matching data table for screen readers, and controls are labelled in both languages. Dark mode re-maps the same design tokens and is axe-tested on every page.
- **[Storybook](https://kira-storybook.vercel.app)**: charts, UI primitives and Kira's tool cards, in light and dark. Every story is also a test (Vitest browser mode): it renders, runs its interaction (`play`) and fails on any axe violation.
- **Visual regression**: Playwright screenshots of every chart story in light and dark, compared against baselines in a pinned Linux container (`.github/workflows/visual.yml`).
- **Privacy-respecting analytics and feedback**: Vercel Web Analytics without cookies, with query strings stripped (simulator URLs contain the visitor's numbers). A feedback button stores only the page path, language, rating and message; no email, name or IP.
- **Error monitoring**: Sentry on the Next.js server, the browser (lazy-loaded) and the Go API (panics and 5xx), with user data, headers, cookies, bodies and AI inputs/outputs switched off.
- `task check` runs everything CI runs: gofmt, vet (native and `js/wasm`), Go tests with `-race`, parity, ESLint, type-checking and Vitest.

---

## Running locally

**Prerequisites:** Go 1.26+, Node 22, pnpm, [Task](https://taskfile.dev), and PostgreSQL on port `5433`.

```bash
pnpm install
```

```bash
task db:reset
```

```bash
task dev:api
```

```bash
task dev:web
```

`task db:reset` creates the database from scratch and seeds the Raka persona. Copy the variables you need (`DATABASE_URL`, `DEMO_USER_ID`, `API_BASE_URL`) into a root `.env` first. For Ask Kira, put an `AI_GATEWAY_API_KEY` in `apps/web/.env.local` (on Vercel the deployment authenticates with OIDC instead).

| Command | What it does |
|---|---|
| `task --list` | All commands |
| `task gen` | Regenerate sqlc code, Go models and the TS client after changing SQL or `openapi.yaml` |
| `task engine:build` | Rebuild `engine.wasm` after changing `packages/engine` |
| `task test:engine` | Engine tests + WASM parity |
| `task test:api -- ./internal/ledger/...` | One Go module's tests |
| `task jobs:run -- fx news` | Fetch the real ECB rate and RSS headlines into your database |
| `task test:e2e` | Playwright + axe smoke tests against a running app |
| `task check` | Everything CI checks |
| `task storybook` | Storybook on :6006 (`task test:storybook` runs every story as a test) |
| `task test:perf` | INP budget for the simulator slider against a running app |
| `task feedback` | Latest visitor feedback from `DATABASE_URL` (`-- -n 100` for more) |
| `task eval` | Run the Ask Kira eval set against a running API (needs `AI_GATEWAY_API_KEY`); writes [`docs/evals.md`](docs/evals.md) |

---

## Repository layout

```
apps/web/               Next.js app (App Router, next-intl)
  features/             one folder per area (home, ledger, sim, budget, kira)
  lib/engine/           worker, useProjection hook, scenario presets
  lib/money/            money formatting; the only float boundary (toPlotValue)
packages/
  api-spec/             openapi.yaml, the contract
  api-client/           generated TypeScript client
  engine/               pure Go projection engine (native + WASM)
services/api/
  internal/<module>/    one module per folder, card in doc.go
  db/migrations/        goose migrations
  db/queries/<module>/  SQL for sqlc
docs/                   PLAN, TECH_DESIGN, ADRs, brand, screenshots
```

---

## Roadmap

The plan is eight weeks at ~15–20 hours per week, deployed from week 1. Weeks 1–4 (the MVP), 5 and 6 are done.

- [x] **Week 1, Foundation:** monorepo, ledger schema and invariants, OpenAPI → TS client, i18n, seed persona, CI, first deploy
- [x] **Week 2, Record:** accounts, transactions, credit limits and installments, net-worth chart, cash-flow Sankey, mobile layout
- [x] **Week 3, Simulate:** Go → WASM engine in a worker, sliders, goals, mortgage and market-dip scenarios, nominal vs. real, parity tests
- [x] **Week 4, Plan + home (MVP):** envelope budgets, payday rules with dry run, ECB rate + BI-Rate ticker and RSS news, axe + Playwright smoke tests
- [x] **Week 5, Ask Kira v1:** streaming bilingual chat, read-only tools plus `run_projection`, chart cards in chat, guardrails and usage limits
- [x] **Week 6, Ask Kira v2 + Monte Carlo:** financial health check, wedding and supporting-parents scenarios, eval set (15 questions, ≥ 90% pass) in CI, fan chart with "chance of reaching your goal"
- [ ] **Week 7, Craft:** ✅ Storybook with interaction + a11y tests, ✅ visual regression for charts, ✅ Lighthouse + INP budgets in CI, ✅ dark mode, ✅ error monitoring (Sentry), ✅ [Storybook deployed](https://kira-storybook.vercel.app); left: connect the Sentry account
- [ ] **Week 8, Story:** ✅ [case study](docs/CASE_STUDY.md) with a demo GIF, ✅ privacy-respecting analytics + feedback button, ✅ [real-device checklist](docs/DEVICE_TESTING.md); left: run it on a mid-range Android phone and an iPhone

---

<p align="center"><sub>Built by <a href="https://github.com/elknhns">elknhns</a> as a portfolio project. Kira is a simulation and education tool, not a licensed financial advisor.</sub></p>
