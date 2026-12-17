# Case study: Kira, a money planner that answers "what if?"

*A personal-finance planner for young Indonesians, built as a portfolio project: Next.js, Go, WebAssembly, Postgres and an AI assistant that is not allowed to do math.*

**[Live demo](https://kira-nine-cyan.vercel.app)** · [README](../README.md) · [Tech design](TECH_DESIGN.md) · [ADRs](adr/) · [Storybook](https://kira-storybook.vercel.app)

<p align="center">
  <img src="demo.gif" alt="Demo: home screen, the simulator with a mortgage scenario, and Kira answering a question with a chart card" width="300">
</p>

---

## 1. The problem

Indonesians can borrow in one tap, but planning still takes a spreadsheet. 93.6% of Indonesians use a financial product and only 69.6% are financially literate ([BPS](https://www.bps.go.id/id/news/2026/08/22/936)). Online-loan (*pinjol*) debt reached Rp106 trillion ([OJK](https://ojk.go.id/id/berita-dan-kegiatan/siaran-pers/Pages/RDKB-November-2026.aspx)), and 50.7% of the bad part is owed by borrowers aged 19–34 ([Katadata](https://katadata.co.id/digital/fintech/6afaa8e73315f/ojk-ungkap-51-kredit-macet-pinjol-berasal-dari-peminjam-usia-19-34-tahun)): the age of first jobs, first homes and weddings.

The apps they have answer the wrong question. Expense trackers look backwards ("where did my money go?"). Investment apps answer a question nobody asked yet ("buy this fund"). What a 29-year-old in Jakarta actually wants to know is:

> *When can I afford the down payment? If I take a 20-year KPR, how much of my salary goes to installments? What happens to my wedding fund if the market drops 30%?*

So the brief I gave myself was: **answer those questions from the user's own numbers, honestly, on a phone, in Indonesian and English.**

### Who it is for

**Raka**, the demo persona: 29, employee in Jakarta, salary plus THR, a credit card, a personal loan, a paylater balance, a 0% laptop installment, and three goals (emergency fund, house down payment, wedding). The demo is read-only and needs no sign-up, so a reviewer gets value in under a minute.

## 2. What I built

Four pillars, each answering one question:

| Pillar | Question | What it does |
|---|---|---|
| **Record** | "What is my net worth?" | A real double-entry ledger, credit limits and installments, net-worth and cash-flow charts |
| **Simulate** | "When can I buy the house?" | A projection engine in the browser (WebAssembly), mortgage, market-dip, wedding and supporting-parents scenarios, and a Monte Carlo fan chart with "chance of reaching it" |
| **Plan** | "Every payday, put 20% into my emergency fund." | Envelope budgets and a payday rule with a dry run |
| **Ask Kira** | "Is my installment ratio safe?" | A bilingual AI chat that answers from tools, with chart cards |

## 3. The decisions that shaped it

The README lists twelve decisions. These five are the ones I would talk about in an interview, because each one cost something.

### One engine, two runtimes

The projection engine is a single pure Go package. It runs natively on the server (for the AI) and as WebAssembly in a Web Worker (for the slider). The alternative, a TypeScript port, would have been simpler to ship, but two implementations of financial math drift. The chart in the chat and the chart in the simulator **cannot disagree**, because they are the same code: a parity test compares native and WASM output byte for byte, and CI rebuilds the binary and fails on any difference.

*Cost:* a 486 KB binary. I measured instead of guessing ([ADR 0004](adr/0004-engine-wasm.md)): dropping `encoding/json` for a hand-written encoder halved the size, and the file loads only on the simulator page, inside a worker, so it never blocks first paint.

*What it taught me:* "reproducible" needs proof. The CI check stayed red from week 4 until week 7 before I traced it: Go stamps the git revision into the binary, and CI was silently building with an older Go version. Both are now pinned (`-buildvcs=false`, a `toolchain` line in `go.work`), and a build in a clean Linux container matches the committed file.

### Money is never a float, and the database enforces the books

Money is `decimal.Decimal` in Go, `NUMERIC` in Postgres and a string in JSON and TypeScript. The ledger is double-entry and append-only, and those rules live in **Postgres constraint triggers**, not application code: an unbalanced entry or an edit to a posted journal is rejected whatever code path tries it. A payday rule's preview and its real run call the same pure function, and a unique key per (rule, salary) means a salary is split exactly once, even on retry.

*Cost:* more ceremony per transaction. *Gain:* the net-worth chart, the cash-flow Sankey and the simulator baseline all come from one source of truth that cannot silently go out of balance.

### The AI assistant is not allowed to do math

LLMs are confident and bad at arithmetic, and a finance app that invents a number loses all trust. So in Ask Kira **every number comes from a tool** ([ADR 0005](adr/0005-ai-assistant-tools.md)):

- seven read-only tools call the Go API; "when can I buy a house?" runs the same engine as the simulator;
- each tool returns a full view for the chart card and a small summary for the model, so prompts stay cheap and raw transactions never leave Kira;
- after every answer, a **number checker** matches each amount and percentage in the text against the tool data and flags anything the model made up;
- Kira refuses to recommend specific products: investment advice is a licensed profession in Indonesia.

It is measured, not assumed: a 15-question bilingual eval runs in CI and scores **93%** (14/15). The one failure is an honest one: the checker caught the model writing a rounded number that is not in the data. The average conversation costs about **US$0.001**, and spend is capped in layers (per visitor, per day, per month, plus a hard limit at the gateway).

### A private API in the same deployment

The Next.js app and the Go API ship as one atomic deployment (Vercel Services). The browser never talks to the API: Server Components call it over a private service binding, so there is no CORS, no API key in the browser and no public attack surface. The contract is a hand-written OpenAPI file that generates both the Go models and the TypeScript client, so a renamed field breaks the build on both sides instead of breaking the demo.

### Craft is enforced, not promised

Performance and accessibility are **budgets in CI**, not intentions: Lighthouse (mobile), JavaScript size and slider INP fail the build on regression, axe runs on every page in both languages and both themes, every Storybook story is a test, and charts have visual-regression screenshots. The budgets paid for themselves twice: they caught the AI consent card rendering only after hydration (LCP 3.5 s), and Sentry's browser SDK adding 61 KB to every page (now loaded only when an error happens).

## 4. The numbers

| What | Result |
|---|---|
| Lighthouse mobile (slow 4G, 4× CPU): home, simulator, assistant | Performance **100**, LCP **0.9 s**, CLS **0** |
| JavaScript per page | **~314 KB** (budget 350 KB) |
| Slider INP at 4× CPU slowdown | **32–48 ms** (budget 200 ms) |
| Slider input → new projection (desktop) | p50 **3.7 ms**, p95 **8.8 ms** |
| Monte Carlo, 1,000 paths × 10 years | **~7 ms** native, **~15 ms** WASM |
| AI eval (15 bilingual questions) | **93%** pass, p50 **3.1 s**, ~**US$0.001** per conversation |
| Real phone (mid-range Android) | see [device testing](DEVICE_TESTING.md) |

## 5. Privacy as a product decision

A finance app has to earn trust before it asks for data, so the defaults are conservative:

- **AI:** explicit consent before the first message; conversations are not stored; only token counts and cost are recorded, per hashed visitor.
- **Analytics:** Vercel Web Analytics, no cookies and no cross-day identity. Query strings are stripped before sending, because simulator URLs contain the visitor's numbers.
- **Feedback:** the button stores the page path, language, rating and message. No email, name or IP; a salted IP hash is used only for the daily limit.
- **Errors:** Sentry with user data, headers, cookies, bodies and AI inputs and outputs switched off.

## 6. What I cut, and what comes next

The plan was eight weeks for roughly half of the full scope. These were cut on purpose, in this order of value. Work on a closed beta has since picked some of them up:

1. **Accounts and real data entry**: the biggest gap between a demo and a product. *Now built for the closed beta:* invite-only login, onboarding, recording and correcting transactions, and editable envelopes and payday rules. Data export and account deletion are built too; a privacy page is still to come before anyone is invited.
2. **AI proposes, user confirms**: let Kira draft a transaction or a rule as a confirmation card instead of only answering.
3. **Bank statement import**, the realistic way people would start. *CSV is now built*, with a preview and duplicate detection; PDF statements are next.
4. **Scheduled payday rules** and month rollover. Rules can now run for real, but only after the user confirms.
5. **Installable PWA**, then a store app only if the validation signals below say people want one.
6. Debt payoff strategies (avalanche vs. snowball) and AI memory across sessions.

### How I will know whether it is worth continuing

The analytics and feedback button exist to answer three questions: do people outside my circle **enter their own numbers** (not just try the demo); do they **come back monthly**, for example on payday; and which pillar do they use most (simulate, ask or record). That decides what gets built next, including whether a mobile app is worth it at all.

## 7. What I would do differently

- **Measure on a real phone early, not in the last week.** Lab numbers on a laptop with CPU throttling are an approximation of a budget Android phone, not a measurement of one.
- **Pin every toolchain on day one.** A reproducibility check that is allowed to stay red teaches everyone to ignore red; this one stayed red for three milestones.
- **Put budgets in CI as soon as there is a page.** Performance budgets arrived in week 7 and immediately found a slow assistant page that had shipped in week 5.

---

*Kira is a simulation and education tool, not a licensed financial advisor.*
