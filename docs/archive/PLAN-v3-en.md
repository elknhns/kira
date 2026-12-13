# Finance Simulator — Requirements Brainstorm (DRAFT for review)

> Status: draft v3. All the big decisions are made (table below). The remaining questions in §7 are minor. Next step: review the 4-week MVP in §5, then start building.

### Changes in v3
- **Target roles: front-end and full-stack, up to senior.** The frontend showcases (§4.4, new §4.7) are now the headline. The backend-heavy showcases (§4.1, §4.2, §4.6) are trimmed to what supports the story. Go stays, but as a lean, well-built API, not the main event.
- **Persona: 25–35, Indonesia** → new §3.8 with persona and life-event scenarios.
- **Timeline: 8 weeks total (4-week MVP + 4 weeks of improvements)** → §5 rewritten with a weekly plan, cuts, and a full-scope estimate (~15–16 weeks).
- **Hosting: free tier** → new §8 with a $0 stack and cost tiers.

### Decisions
| Topic | Decision | Where it shows up |
|---|---|---|
| Target roles | **Front-end + full-stack, up to senior** | §4 weighting, §4.7, §5 |
| Persona | **25–35, Indonesia**, one MVP persona, more in Phase 2 | §3.8 |
| Timeline | **8 weeks total**: 4 weeks MVP + 4 weeks improvements | §5 |
| Hosting | **Free tier** (Vercel + Neon), ~$1/month optional domain | §8 |
| Projection runtime | **Go → WASM** in a Web Worker; the same Go package runs natively on the server | §2.1, §4.3, §4.4, §5 |
| Money representation | **Decimals**: `shopspring/decimal` in Go, `NUMERIC` in Postgres, **strings in JSON**. `float64` only inside the projection engine | §2.2, §2.3 |
| Budget model | **Virtual envelopes**: allocations of real money, kept in a second double-entry book | §3.5, §4.5 |
| Currency | **IDR** base + **USD** second currency | §3.1, §3.7, §5 |

### Changes in v1 (from the second brief)
- **Multi-currency is now P0**, because the brief puts it in the core pitch. The MVP slice (§5) grows to pay for it.
- **New pillar: budget rule automation** (§3.5, §4.5). This is the "productivity" part of the brief.
- **Smooth UI is now a stated requirement** ("fast projections without sluggish UI renders"). This makes the Go→WASM or client-side engine and render-performance work (§4.4) more important.
- **Sliders are named:** inflation, returns, contributions. **New scenario event:** market dip.
- **Node.js vs Go:** still recommend Go (§2.7).
- **Integer vs decimal money:** both are valid; pick one in an ADR (§2.3).

## 1. One-line pitch

A personal wealth-planning workspace that keeps an **exact, auditable, multi-currency record of what you have** (double-entry ledger), **runs your monthly budget rules for you**, and answers **"what happens if…"** questions about your future, with visuals that explain the answer.

Three pillars, and each one shows a different skill:

| Pillar | Answers the user's question | Shows this skill |
|---|---|---|
| **Ledger** (the past and present) | "Where does my money go? What am I worth, in my home currency?" | Correctness, data modeling, transactional integrity |
| **Rules** (the routine) | "Put 20% of every paycheck aside without me thinking about it." | Domain modeling, scheduling, idempotency |
| **Simulator** (the future) | "Can I buy a house in 2029? What if the market drops 30%?" | Algorithms, performance, frontend rendering |

---

## 2. Review of the initial idea

What's already strong:
- **Double-entry ledger + decimal math** is the right thing to show for fintech, and most portfolio finance apps don't do it.
- **Server-side Go engine** gives the backend something real to do, so it isn't just CRUD.

What I'd challenge:

1. **"Stream data points to sliders" doesn't fit a deterministic projection.** 30 years × 12 months = 360 points, which Go computes in microseconds. Streaming that adds complexity without a reason, and a reviewer may notice. Streaming *does* make sense for **Monte Carlo** (e.g. 10k paths): send percentile bands as they converge (SSE). Options:
   - (a) Deterministic projection = plain debounced request/response. Monte Carlo = SSE with progressive results.
   - (b) **Compile the Go engine to WASM** so sliders recompute in the browser instantly, and the server runs the same code for saved scenarios and heavy Monte Carlo. One engine, two runtimes. This is the strongest technical story in the list.
   - **✅ v2 decision: (b).** Implications:
     - The engine lives in its own package (e.g. `engine/`) with **no DB, network or decimal-library imports**: pure functions over plain structs. A CI check (`go list -deps`) enforces this, because one stray import breaks the WASM build or bloats it.
     - **Binary size:** standard Go WASM is several MB. Try **TinyGo** first, which is much smaller and fine here since the engine only does `float64` math. Measure both and record the result in the WASM ADR. Lazy-load the binary only on the simulator page.
     - Runs in a **Web Worker**, so the main thread only renders charts.
     - **Parity test:** the same scenario fixtures run through native Go and through WASM (Node + `wasm_exec.js` in CI), and the outputs must match exactly.
     - Streaming is no longer needed for the deterministic projection. It stays an option for server-side Monte Carlo in Phase 2.
2. **Decimals everywhere is the wrong call; the skill is knowing where they go.** Use exact decimals in the **ledger** (real money). Projections are estimates, and `shopspring/decimal` is roughly 50–100× slower than `float64`, which hurts Monte Carlo. Use `float64` inside the simulation and round at the edges, and write the reasoning up as an ADR. That shows more judgment than "decimal everywhere".
3. **`NUMERIC(19,4)` is fine for amounts but not for FX rates.** Rates need more scale (e.g. `NUMERIC(20,10)`). Also: every ledger line carries its currency, each transaction balances **per currency**, and conversions go through an FX gain/loss account. Multi-currency is where most "double-entry" demos quietly break.
   - *v1:* The new brief says "exact **integer**/decimal math", which opens a second option: store **`int64` minor units** plus a per-currency exponent (JPY 0, USD 2, KWD 3). That's faster and simpler to reason about. Decimals handle FX conversion and pro-rating more naturally. Either one is defensible. Pick one, write the ADR, and test the rounding edge cases (allocating 100.00 three ways must still sum to 100.00).
   - **✅ v2 decision: decimals.** Amounts `NUMERIC(19,4)`, FX rates `NUMERIC(20,10)`. In the API, amounts are **JSON strings** (`"1500000.0000"`), never numbers, so JavaScript can't silently round them. The TS side does display formatting only and never does money arithmetic. The one conversion point is where ledger balances seed the projection (decimal → `float64`); that boundary is covered by the ADR.
4. **Pick one of each.** Choose `chi` over `fiber`: chi is stdlib `net/http`-compatible and more idiomatic Go. Choose **visx + d3-sankey** over Recharts: one charting system, and Sankey is built in.
5. **Missing: how does data get in?** Nobody types in 2 years of transactions by hand. A real app needs **CSV import** (bank exports) with dedup and categorization rules. Skip Plaid and similar bank APIs: they cost money, need approval, and add little to the portfolio.
6. **Missing: a demo mode.** Recruiters won't sign up. A **seeded demo persona** with 2–3 years of realistic history is required for a portfolio project.
7. **(v1) Node.js or Go?** Stay with **Go**. A Node backend next to a Next.js frontend reads as "one more JS service". Go puts a second language on the résumé, and Go is common at fintech and payments companies. It also gives you goroutines for Monte Carlo and the WASM option. Choose Node only if the target roles are TS-only full-stack jobs.

---

## 3. Requirements: real end-user needs

Priority: **P0** = MVP, **P1** = strong add, **P2** = stretch.

### 3.1 Accounts & ledger
- **P0** Accounts by type: asset (cash, brokerage, property), liability (credit card, mortgage, loan), income, expense, equity.
- **P0** Record transactions; every transaction balances to zero. Corrections are **reversing entries**, never edits.
- **P0** Net worth at any date (point-in-time balance query).
- **P0** *(was P1)* Multi-currency accounts with a base reporting currency and daily historical FX rates (fetched by a scheduled job from a free source, e.g. ECB reference rates). Net worth shows in the base currency, and you can break it down by currency.
- **P0** *(v2)* Demo uses **IDR + USD**: a USD savings account (and optionally a USD side income), converted to IDR at the daily rate. Shows: a balanced IDR↔USD conversion through the FX gain/loss account, net worth moving purely because the IDR/USD rate moved, and per-currency balance checks.
- **P1** FX exposure view: "38% of your net worth is in USD". Revaluation gains/losses as their own line.
- **P1** Manual valuation updates for illiquid assets (house, car), posted as unrealized gain/loss entries.
- **P2** Investment holdings (lots, cost basis). Large scope, likely cut.

### 3.2 Getting data in
- **P0** CSV import with column mapping, preview, and **idempotent dedup** (re-importing the same file creates no duplicates).
- **P1** Categorization rules ("description contains GRAB → Transport"), applied on import.
- **P1** Recurring transactions (salary, rent, subscriptions), which also seed the projection.

### 3.3 Understanding the present
- **P0** Net worth over time (stacked area: assets vs liabilities).
- **P0** Cash flow **Sankey**: income → categories → savings, for a chosen period.
- **P1** Savings rate and burn rate; "months of runway" if income stopped.

### 3.4 Planning the future
- **P0** Baseline projection from current balances, recurring flows, and growth/inflation assumptions.
- **P0** **Goals**: target amount + date (emergency fund, down payment). Show "on track / short by X / reachable by date Y".
- **P0** **Scenarios**: branch off the baseline with events (buy house in 2028, savings-rate change, job change, sabbatical, inflation shock, **market dip**) and **compare side by side**.
- **P0** *(v1)* **Draggable sliders** for inflation, expected return, and monthly contribution. The chart updates while you drag, not after you let go.
- **P1** *(v1)* Market dip modeled properly: a drawdown of X% in year N, then recovery. The demo shows **sequence-of-returns risk** (the same crash hurts more just before retirement than 20 years earlier). It's a strong visual.
- **P1** Nominal vs **real (inflation-adjusted)** toggle. Users underestimate inflation; this is a very effective visual.
- **P1** Debt payoff strategies: avalanche vs snowball, with the interest saved.
- **P1** **Monte Carlo**: probability of reaching a goal, shown as a percentile fan chart.
- **P2** Simple tax model (flat effective rate per income type). Real tax rules are a scope trap; say so in the README.

### 3.5 Budget rule automation *(new in v1)*
A rule is **trigger → condition → action**:
- **Triggers:** income posted to account X; start of month; a category crosses its limit.
- **Actions:** allocate % or a fixed amount into an envelope or goal; roll unspent budget over (or don't); notify.

Requirements:
- **P0** Monthly category budgets (limit per category, actual vs budget).
- **P0** Allocation rules on income: "on salary, move 20% → Emergency Fund, 10% → House goal".
- **P0** **Dry-run preview**: "This rule would have moved Rp X last month." Users won't trust automation they can't preview.
- **P1** Rollover rules and overspend alerts (in-app; email is P2).
- **P1** Rules feed the simulator: projecting the future runs the same rules forward, so "save 20% of salary" isn't entered twice.
- **P2** Rule ordering and conflict detection (two rules each claiming 60% of the same income).

Design (✅ v2: **virtual envelopes**). Money stays in the real accounts (BCA, Jago, cash…). Envelopes only label **what that money is for**, the zero-based budgeting model:
- A **second, separate double-entry book**, the *allocation journal*, with accounts `Unassigned` and one account per envelope (Food, Rent, Emergency Fund, House DP…).
- Income landing in an on-budget real account raises `Unassigned`. Allocation rules post `Unassigned → Envelope`. Spending in a category posts `Envelope → (spent)`, mirroring the real ledger transaction that caused it.
- **Cross-book invariant:** `Unassigned + Σ envelopes = Σ on-budget real account balances` at every point in time. The DB enforces it, and property tests check it. This invariant is the main thing to show off here.
- An envelope can go **negative** (overspent); the UI flags it and the rollover rule decides what happens next month.
- Goals (§3.4) are envelopes with a target amount and date, so goal progress comes straight from the allocation journal.

Why not plain ledger sub-accounts: real sub-accounts would mean pretending to move money between bank accounts that don't exist. Virtual envelopes match how people actually budget, and two books linked by one invariant is a stronger modeling story.

### 3.6 Trust & privacy
- **P0** Auth; users only ever see their own data.
- **P1** Export all data (CSV/JSON) and delete account.
- **P1** Clear disclaimer: "simulation, not financial advice".

### 3.7 IDR localization *(new in v2)*
Base currency is **IDR**. This makes the app feel built for a real market instead of a generic USD demo.
- **P0** Formatting with the `id-ID` locale: `Rp 1.500.000` (dot as thousands separator). Whole rupiah in the UI, but full precision stored.
- **P0** Compact chart axes in Indonesian units: `Rp 850 rb`, `Rp 12,5 jt`, `Rp 1,2 M` (ribu / juta / miliar). Net worth and house prices are in the billions, so raw numbers are unreadable on an axis.
- **P0** **Rounding policy for allocations:** IDR is officially 2-decimal (ISO 4217) but nobody uses sen. Allocations round **down to whole rupiah**, and the remainder stays in `Unassigned`. Example to test: 20% of Rp 12.345.678 = Rp 2.469.135, with Rp 0,6 left unassigned.
- **P0** FX source that includes IDR: ECB daily reference rates (free, includes IDR), with Bank Indonesia's JISDOR as an alternative for USD/IDR.
- **P1** Indonesian-specific recurring events and scenarios:
  - **THR** (holiday bonus, an extra month of salary once a year) as a recurring income event the rules can allocate.
  - **KPR** (mortgage) scenario: down payment, then a fixed-rate period followed by a floating rate. That's the realistic Indonesian structure and a good amortization test.
  - **Gold (emas)** and **reksa dana** (mutual funds) as asset types with manual valuations.
- **P1** Default assumptions (inflation, returns) seeded from Indonesian sources, e.g. Bank Indonesia's inflation target. Cite the source in the UI.
- **P2** Bahasa Indonesia UI (i18n). *(v3: moved up to week 7; see §5.)*

### 3.8 Persona & life-event scenarios *(new in v3)*
Target users are **25–35 years old in Indonesia**. **Design mobile-first**: most Indonesians in this age group manage money on their phones, so every chart and slider must work at 375 px wide with touch input.

**MVP demo persona (one).** Proposal: *"Raka", 29, software engineer in Jakarta.*
- Salary paid in IDR, plus THR once a year. A USD savings account funded by occasional IDR→USD conversions.
- Accounts: a bank account, a digital bank account, an e-wallet, a credit card, a USD savings account, and a small gold holding.
- Goal: a KPR down payment for a house within about 4 years; an emergency fund of 6× monthly expenses.
- 2–3 years of seeded history with realistic Jakarta spending categories (rent/kos, transport, food delivery, family support).

**Post-8-week persona switcher** (a strong demo feature: "see how the plan changes for someone else"):
| Persona | Age | Situation | Scenarios that matter |
|---|---|---|---|
| Fresh grad | 25 | First job, kos, paying off a laptop on installments (cicilan) | Emergency fund, first investments, debt payoff |
| Mid-career (MVP persona) | 29 | Single, saving for KPR | House purchase, market dip, USD exposure |
| Young family | 34 | Married, one child, KPR running | School fees, supporting parents, KPR floating-rate jump |

**Life-event scenario library** (the MVP ships the first two, week 6 adds "supporting parents", the rest are post-8-week):
1. **KPR house purchase**: down payment, then fixed rate followed by floating rate.
2. **Market dip**: drawdown of X% in year N, then recovery.
3. **Wedding**: a large one-off cost. In Indonesia it's often a major savings goal of its own.
4. **Child**: recurring costs, plus school fees later.
5. **Supporting parents** (the "sandwich generation"): a recurring outflow that grows with inflation. Very common in Indonesia, rarely modeled by Western apps.
6. **Savings-rate change / job change**: income step up or down.

---

## 4. Requirements: skill showcases

Grouped by the signal each one sends to a reviewer. Pick a few and go deep; don't try them all.

**v3 weighting for front-end / full-stack senior roles:**
| Priority | Sections | Why |
|---|---|---|
| **Headline** | §4.4 Frontend craft, §4.7 Senior frontend signals | This is what front-end interviewers will open first |
| **Strong supporting** | §4.3 Architecture, §4.5 Rule engine, the DB invariant + property tests from §4.1 | The "full-stack" half: shows you can model a domain and design an API, not only build screens |
| **Trimmed** | Rest of §4.1, §4.2, §4.6 | Backend depth that front-end reviewers won't weigh much. Kept as P2 |

A senior reviewer looks for **decisions with evidence**: ADRs, measured performance, a deliberate testing strategy. A long feature list counts for less. Each headline item should leave something visible behind (a number, a chart, a Storybook page, a test report).

### 4.1 Correctness & data integrity (the fintech signal)
- **Balance invariant enforced in the DB**, not just in Go: a deferred constraint trigger checks that each transaction sums to 0 per currency at commit.
- **Append-only ledger tables**: no `UPDATE`/`DELETE` grants on entries for the app role.
- **Idempotency keys** on write endpoints (`Idempotency-Key` header, stored response replay).
- **Property-based tests** (e.g. `rapid`) checking invariants: any random sequence of valid postings keeps the trial balance at 0; reversals restore the prior state.
- **Go fuzz tests** on the CSV parser and the money/decimal parsing.
- **Golden tests** for financial formulas (amortization, compound growth) cross-checked against a spreadsheet, with the spreadsheet committed.

*v3: keep the DB invariant, the property tests and the golden tests. Fuzzing and append-only grants are P2.*

### 4.2 Performance & concurrency (the Go signal) *(v3: mostly P2)*
*Monte Carlo now runs in browser workers (§4.4); the Go worker pool and the snapshot benchmarks are P2.*
- **Balance snapshots/checkpoints** so point-in-time queries don't scan the full history. Benchmark with and without at 1M entries and publish the numbers.
- **Monte Carlo worker pool** with goroutines, context cancellation (slider moved → old run cancelled), and a **seeded RNG** so results are reproducible. Put the seed in the URL so a scenario can be shared.
- `go test -bench` results and a pprof flame graph in the README.

### 4.3 Architecture & API design
- **Scenario = baseline + ordered list of events** (event-sourced style). It stays deterministic, diffable, and easy to test.
- **Contract-first API**: OpenAPI spec → `oapi-codegen` (Go) + `openapi-typescript` (TS client). No hand-written types drifting apart.
- **sqlc** for type-safe SQL instead of an ORM (a good fit for ledger queries); `goose` or `atlas` for migrations.
- **Go → WASM shared engine** (✅ decided; see §2.1). Pure `engine/` package, an import-boundary check in CI, and a native-vs-WASM parity test.
- **ADRs** (`docs/adr/`) for the big decisions: decimal vs float boundary, ledger design, WASM runtime (TinyGo vs standard Go, with measured sizes), virtual envelopes as a second book.

### 4.4 Frontend craft *(weighted up in v1)*
- **Performance budget, measured**: the slider-drag-to-chart-update time (INP) stays under 100 ms with 30-year monthly data plus a Monte Carlo fan. Show it with React Profiler or Chrome traces in the README.
- Compute off the main thread (Web Worker running the WASM engine; drop stale results when a newer slider value arrives). Memoized chart layers. Canvas instead of SVG for dense Monte Carlo paths.
- Debounced sliders with optimistic, interruptible updates (no janky charts).
- **Accessible charts**: every chart has a data-table fallback and keyboard-navigable tooltips.
- Scenario comparison UI: overlay two projections and highlight the delta.
- URL-encoded state, so any view is shareable and bookmarkable.

### 4.5 Rule engine *(new in v1)*
- Rules stored as **typed JSON validated by a schema** (not free-form scripts). Each rule evaluates as a pure function: `(rule, event, balances) → []PostingProposal`, which is easy to unit-test.
- Rule actions post to the **allocation journal** (virtual envelopes), never to the real ledger. A buggy rule can't change what the bank says you have, and that's worth saying in the README.
- **Exactly-once execution**: every rule run gets a key of (rule, trigger event, period). Re-running a month or retrying after a crash never posts twice.
- Scheduled month-start runs (Go scheduler or a platform cron) with a **rule run log** (what fired, what it posted, why something was skipped).
- Same rule evaluator used by the live ledger and the projection engine: one source of truth.

### 4.6 Production readiness
- Docker Compose one-command local setup; CI (lint, test, migration check).
- OpenTelemetry tracing across Next.js → Go → Postgres.
- Postgres **Row-Level Security** as defense in depth for multi-tenant data.
- Live deployment + seeded demo account.

*v3: OTel and RLS are P2. Keep Docker Compose, CI and the live deploy from week 1.*

### 4.7 Senior frontend signals *(new in v3)*
- **Design system**: design tokens (color, spacing, type, a dedicated chart palette), accessible primitives (e.g. Radix-based), documented in **Storybook** with interaction tests.
- **State architecture, written down in an ADR**: server state (TanStack Query over the generated client) vs URL state (scenario parameters) vs worker state (engine results) vs local UI state. Senior candidates are expected to explain *why each piece of state lives where it does*.
- **Testing strategy**:
  - Vitest for units
  - Playwright for end-to-end flows
  - **visual regression** for charts
  - axe accessibility checks in CI
  - a short `TESTING.md` explaining what each layer catches
- **Performance as a feature**:
  - Lighthouse CI budgets
  - a measured INP for slider drags on a throttled mid-range phone profile
  - bundle analysis, with the WASM file lazy-loaded
  - a README section with before/after numbers
- **Mobile-first and touch** (§3.8): thumb-friendly sliders, charts that reflow rather than shrink, bottom-sheet details on small screens.
- **Internationalization**: Bahasa Indonesia / English with `Intl` number and date formatting, which goes beyond hard-coded `Rp`.
- **PWA with an offline simulator**: the engine is client-side WASM, so the simulator keeps working with no connection. It's a distinctive feature that falls naturally out of the architecture.
- **Motion & polish**: chart transitions when switching scenarios, with `prefers-reduced-motion` respected.
- **Case-study write-up**: the problem, the decisions, the numbers, what you'd do next. For senior roles this often counts for as much as the code.

---

## 5. Timeline: 8 weeks (4-week MVP + 4 weeks of improvements) *(rewritten in v3)*

**Assumption:** about 15–20 focused hours per week (evenings + weekends). If you work full-time on it, the plan has slack. If it's fewer hours, cut from the bottom of each phase.

**Main rule:** **deploy in week 1** and keep the live URL green from then on. A portfolio project that's "almost deployed" at week 4 looks worse than a smaller one that's live.

### MVP (weeks 1–4): one persona, end to end, live

My v2 estimate was 6–8 weeks, so v3 makes these cuts for a 4-week MVP:
- **CSV import → Phase 2.** The seeded persona covers the demo.
- **Scheduled rule runs → Phase 2.** The MVP uses a manual "Run this month's rules" button. The run is still idempotent, which is the part that matters.
- **Scenario events: 3 → 2** (KPR house purchase + market dip).
- **Envelope rules: one rule type only** (percentage allocation on income), with dry-run.

| Week | Goal | Done when |
|---|---|---|
| **1. Foundations** | Monorepo (`web/` Next.js, `api/` Go, `engine/` Go), Postgres schema for ledger + FX + allocation journal, DB-enforced balance invariant, OpenAPI → generated TS client, seed script for the persona, CI, **first deploy** | The live URL shows the persona's accounts from the real API |
| **2. Ledger UI** | Accounts + transactions views, IDR/USD formatting (`id-ID`, rb/jt/M), **net worth chart** (visx), **cash-flow Sankey**, responsive layout, design tokens + base components | Net worth and Sankey work on a phone screen |
| **3. Simulator** | `engine/` → WASM (TinyGo) in a Web Worker, **inflation / return / contribution sliders**, goals, 2 scenario events, **side-by-side comparison**, URL-encoded state, parity test | Dragging a slider updates the chart while you drag, on a mid-range phone |
| **4. Envelopes + polish** | Virtual envelopes + allocation journal + cross-book invariant, % allocation rule with dry-run, a11y pass (axe in CI), Playwright smoke tests, README with architecture diagram, 4 ADRs, demo GIF | A stranger can open the link, understand it in 60 s, and find the README |

### Improvements (weeks 5–8)

**Total timeline: 8 weeks from now** (4 MVP + 4 improvements). That's half the improvement time v3 assumed, so only the **highest-signal items for front-end / full-stack senior roles** stay in. Each week ends with something visible on the live site or in the README.

| Week | Theme | Items | Done when |
|---|---|---|---|
| **5** | Proof of frontend craft | Storybook for the design system + interaction tests; **visual regression** tests for charts (Playwright screenshots); **performance budget** in CI (Lighthouse CI + an INP measurement for slider drags on a throttled phone profile); Sentry (about an hour of setup) | Storybook is deployed, and the README shows the performance numbers |
| **6** | Simulator depth | **Monte Carlo** fan chart (several Web Workers, canvas rendering, seeded and shareable via URL); nominal vs real (inflation-adjusted) toggle; 3rd scenario event: **supporting parents** | The fan chart stays smooth while you drag a slider |
| **7** | Reach & resilience | **Bahasa Indonesia / English** i18n; dark mode; **PWA with an offline simulator** | The simulator works in airplane mode, in either language |
| **8** | Story & buffer | **Case-study write-up** (problem → decisions → measurements → what's next); README polish + demo GIF/video; bug bash on real phones. Keep **about half this week as buffer** for whatever slipped | You'd be comfortable sending the link to a hiring manager |

**Cut from v3's weeks 5–12** (they become the "what's next" section of the case study, which reads as good scoping rather than unfinished work):
- CSV import + categorization rules. *The biggest cut. If you want one more full-stack feature, swap it in for week 7's i18n.*
- Scheduled rule runs, rollover, overspend alerts.
- Persona switcher; wedding and child scenarios.
- Debt payoff; FX exposure view.

**Never planned** (P2 / out): investment lots + cost basis, tax model, OpenTelemetry tracing, Postgres RLS, 1M-row balance-snapshot benchmark, email notifications.

### Full-potential effort estimate

Everything in §3 and §4 (P0–P2), so you can see what the 8 weeks leave out:

| Bucket | Approx. weeks (at 15–20 h/wk) |
|---|---|
| MVP (weeks 1–4) | 4 |
| Improvements (weeks 5–8) | 4 |
| Cut items above (CSV import, scheduled rules, persona switcher, extra scenarios, debt payoff, FX exposure) | 4 |
| Remaining P2 + backend showcases (lots/cost basis, tax, OTel, RLS, snapshot benchmarks, email, rule conflict detection) | 3–4 |
| **Total "full potential"** | **~15–16 weeks** |

So the 8-week plan covers about **55–60% of the full scope**. It covers nearly all of the part that front-end / full-stack reviewers weigh most: the visuals, the performance evidence, the testing, and the write-up.

---

## 6. Explicitly out of scope (proposed)
- Real bank integrations (Plaid, Brick, Brankas, etc.).
- Real tax computation (PPh 21 etc.).
- Trading or broker integration.
- **Native** mobile app. (A responsive web app / PWA is **in** scope; see §4.7.)
- Investment advice of any kind.

---

## 7. Open questions for you

All resolved in v3:
1. ~~Target roles~~ → **Front-end and full-stack, up to senior** (v3). Weighting moved to §4.4 + §4.7.
2. ~~Second currency~~ → **IDR + USD** (v2).
3. ~~Where the projection runs~~ → **Go→WASM** (v2).
3b. ~~Money representation~~ → **decimals** (v2).
3c. ~~Real vs virtual envelopes~~ → **virtual** (v2).
4. ~~Persona~~ → **25–35, Indonesia** (v3); see §3.8.
5. ~~Hosting~~ → **free tier** (v3); see §8.
6. ~~Time~~ → **8 weeks total: 4 MVP + 4 improvements** (v3); see §5.

Remaining, smaller:
- **Hours per week**: is 15–20 h/week about right? It changes how much of §5 fits.
- **Persona name and story**: any preference, or should I draft one?

---

## 8. Hosting & cost *(new in v3)*

Client-side WASM pays off here: the server only serves ledger reads and writes, so **free tiers are enough**. Prices and limits below are approximate, from my knowledge as of mid-2026. **Check the current pricing pages before committing.**

### Recommended free-tier stack ($0/month)

| Piece | Service | Free tier (approx.) | Gotcha |
|---|---|---|---|
| Next.js frontend | **Vercel Hobby** | Free for non-commercial / personal projects | A portfolio project counts as personal use |
| Go API | **Vercel Functions (Go runtime)**, in the same project as the frontend | Included in Hobby | Wrap the `chi` router in one function handler. Alternative: **Google Cloud Run** (generous free requests, scales to zero, fast Go cold starts) |
| Postgres | **Neon** free tier (available via the Vercel Marketplace) | ~0.5 GB storage, scales to zero | First query after idle has a short cold start. The demo data is only a few MB |
| Scheduled jobs (daily FX fetch, month-start rules) | **Vercel Schedules** | Available on all plans | Hobby cadence limits; daily and monthly jobs are fine |
| FX rates | **ECB reference rates** | Free, no key | Business days only, so carry the last rate over weekends and holidays |
| Auth | Self-hosted library (e.g. Better Auth / Auth.js) in Next.js, sessions in Neon; Go verifies the token | Free | Add a **"Try the demo" button** that signs in as the read-only demo persona; reviewers won't register |
| CI | **GitHub Actions** | Free for public repos | Keep the repo public; it's a portfolio |
| Errors | **Sentry** developer plan | ~5k errors/month | Plenty for a demo |
| Domain | `*.vercel.app` | Free | See below for a custom domain |

**Why not the alternatives:** Supabase's free tier pauses projects after about a week of inactivity, so a recruiter could land on a dead demo. Fly.io no longer has a free tier for new accounts. Render's free web services sleep and take tens of seconds to wake.

### Cost tiers

| Tier | What you get | Approx. cost |
|---|---|---|
| **Free** (MVP + most of Phase 2) | Everything above | **$0/month** |
| **Recommended** | + custom domain (a `.dev` domain, or a cheaper `.my.id` / `.web.id` Indonesian domain) | **~$1/month** (~$10–15/year for `.dev`, less for `.my.id`) |
| **Full potential** | Vercel Pro (no non-commercial limit, more function time and analytics) + Neon paid (no cold starts, more storage, branching per preview) + Sentry Team | **~$45–70/month**. Only worth it if the project gets real users; **not needed for a portfolio** |

**Recommendation:** stay on **Free + custom domain (~$1/month)** for all 8 weeks. A custom domain looks noticeably more professional on a CV.
