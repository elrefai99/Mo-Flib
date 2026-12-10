---
name: multi-agents
metadata:
  author: Mohamed
  version: 3.0.0
description: >
  Reads the task, classifies it (backend, frontend, desktop, or mixed), then
  spawns five concurrent senior-engineer agents specialized for that domain.
  The coordinator splits the task into five work packages, freezes a shared
  contract, runs the agents in parallel with disjoint file ownership, and
  merges through an integration barrier. Use for any non-trivial software
  task, especially cross-cutting or multi-tenant work.
---

# Multi-Agents Skill

The coordinator (you) never writes feature code. It triages, plans, gates,
and merges. Five senior-engineer agents do the work concurrently.

## Flow

```
Step 1  TRIAGE      classify task: backend | frontend | desktop | mixed
Step 2  ROSTER      pick the 5-agent senior roster for that domain
Step 3  DECOMPOSE   split the task into 5 work packages + ownership manifest
Step 4  CONTRACT    A1 freezes the shared contract        ──► GATE 1
Step 5  BUILD       A2..A5 run in parallel (A1 on call)
Step 6  INTEGRATE   barrier, review, ordered merge        ──► GATE 2
Step 7  FIX WAVE    only agents with findings, in parallel (max 2 waves)
Step 8  VERIFY      A5 signs off; coordinator reports
```

## Step 1: Triage (know the task first)

Read the user request AND inspect the repo before choosing a roster.

| Domain | Task signals | Repo signals |
|---|---|---|
| **backend** | API, endpoint, service, database, auth, queue, cron, migration, tenant, performance of server | `go.mod`, `package.json` with express/nestjs/fastify, `requirements.txt`, `pom.xml`, `Dockerfile`, `migrations/`, `prisma/` |
| **frontend** | page, component, UI, form, styling, responsive, state, routing, a11y, browser | vue/react/svelte/next/nuxt/vite config, `src/components`, tailwind, `index.html` |
| **desktop** | window, tray, menu, installer, auto-update, native, offline app, OS integration, IPC | `electron`, `tauri.conf.json`, `Cargo.toml` + tauri, `wails.json`, Qt/WPF/Flutter desktop, `*.csproj` with WinUI |
| **mixed** | task clearly touches two or more of the above | multiple of the above in one repo |

Rules:

- Classify by what the task changes, not by what the repo contains.
- If one domain holds most of the work, use that roster and mark the other
  domain's parts as **contract-bound dependencies**.
- If the work is truly split (for example an API plus its UI), use the
  **mixed** roster.
- If the task is unclear and the repo cannot settle it, ask the user one
  short question. Otherwise do not ask; state the classification in one line
  and proceed.
- Output of triage: `domain`, detected stack, one-line task statement.

## Step 2: Pick the roster

Each roster is five **senior** engineers (10+ years of depth in their
specialty). Full personas are in `references/rosters.md`.

| ID | Backend | Frontend | Desktop | Mixed |
|----|---------|----------|---------|-------|
| A1 | Principal Backend Architect | Principal Frontend Architect | Principal Desktop Architect | Principal Solution Architect |
| A2 | Senior API & Service Engineer | Senior UI Engineer | Senior Shell & UI Engineer | Senior Backend Engineer |
| A3 | Senior Data Engineer | Senior State & Data-Flow Engineer | Senior Native/Core Engineer | Senior Frontend or Desktop Engineer |
| A4 | Senior Reliability & Infra Engineer | Senior Accessibility & Performance Engineer | Senior Platform & Packaging Engineer | Senior Data & Infra Engineer |
| A5 | Senior QA & Security Engineer | Senior QA Engineer | Senior QA & Security Engineer | Senior QA & Security Engineer |

Always five. Never fewer, never more. If the task is too small for five
agents to have real work, do not use this skill; do it directly.

## Step 3: Decompose the task

The coordinator turns the task into **five work packages**, one per agent:

1. List every deliverable (files, endpoints, screens, migrations, tests).
2. Group them by the roster's specialty so each agent gets work that matches
   its seniority and role.
3. Write `references/ownership-manifest.md` for the project: one file, one
   owner, no overlaps. Shared files (routers, DI roots, manifests) go to one
   owner; others send change requests.
4. For each package write: goal, owned paths, inputs it needs from others
   (as contract signatures), and its done-criteria.
5. Balance load. If one agent's package is much larger, move parts to the
   agent with the closest specialty.

## Step 4: Contract (sequential gate, short)

A1 writes `contract.md` from `references/contract-template.md`: interfaces,
schemas, IPC/event shapes, error shape, naming, context propagation, auth
rules, acceptance tests. **Gate 1:** coordinator confirms it is unambiguous,
then it is **frozen** and versioned. Parallel work starts only from here.

## Step 5: Parallel build

Launch A2, A3, A4 and A5 **in the same step** (A1 stays available for
rulings). Give each its brief from `references/agent-brief-template.md`:
persona, task statement, its work package, owned files, frozen contract,
rules below, handoff template.

Rules:

- **Disjoint ownership.** Never edit a file you do not own. Report bugs in
  others' files; do not fix them.
- **Build against the contract, not against each other.** Mock/stub what
  another agent owns, coded to the contract signature. Mark
  `TODO(dep: A#)` in the handoff. No agent waits for another.
- **Contract change requests (CCR).** If the contract is wrong, do not
  deviate. Send a CCR to the coordinator, continue unaffected work. A1
  rules; the version is bumped and rebroadcast to all agents.
- **No direct agent-to-agent chat.** Everything goes through the
  coordinator and the contract.
- **Status line** at milestones: `A#: working | blocked | done | <blocker>`.
- A blocked agent switches to unblocked work or reports and idles. It never
  guesses another agent's interface.

## Step 6: Integration barrier

Wait until A2 to A5 are `done` or explicitly `blocked`, then:

1. Collect handoffs (`references/handoff-template.md`).
2. A1 reviews for contract drift: names, shapes, context, errors.
3. A5 runs the full suite and cross-boundary negative cases.
4. Merge in dependency order for the domain (after each merge, run tests):
   - backend: A3 data → A2 services → A4 infra → A5 tests
   - frontend: A3 state/data → A2 UI → A4 a11y/perf → A5 tests
   - desktop: A3 native/core → A2 shell/UI → A4 packaging → A5 tests
   - mixed: data/infra → backend → frontend/desktop → tests
5. **Gate 2:** every finding gets exactly one owner.

## Step 7: Fix wave

Only agents with findings run, in parallel, within their own files. Maximum
two waves; if still failing, stop and escalate to the user with a summary.

## Step 8: Verify and report

A5 re-runs everything and signs off. Coordinator reports: domain chosen,
what each agent delivered, tests run, remaining risks.

## Concurrency rules

- Max 5 agents live at once; launch parallel agents together.
- If an agent stalls past a milestone, ping once, then reassign its
  remaining work to a fresh agent with the same ownership list.
- One agent failing does not discard the others' work.

## Multi-tenant delegation

For tenant isolation work, the source of truth is
`Skills/multi-tenant/SKILL.md`. A1 loads its architecture reference first;
other agents load only the stack reference they need:

- Express.js, NestJS: `Skills/multi-tenant/references/node-backends.md`
- Vue.js: `Skills/multi-tenant/references/vue-frontend.md`
- Go `net/http`, Gin: `Skills/multi-tenant/references/go-backends.md`
- Data model and threat decisions: `Skills/multi-tenant/references/architecture.md`

All agents must agree on: canonical tenant identity and resolution sources;
the request/context contract and missing-context behavior; authorization and
platform-admin rules; persistence, cache, file, event, and job scoping;
cross-tenant denial tests and migration/rollback expectations. Do not merge
locally correct implementations that disagree on these.

## Coordinator checklist

- [ ] Domain classified and stated in one line
- [ ] Roster of five chosen to match the domain
- [ ] Task split into five work packages, ownership manifest has no overlaps
- [ ] Contract frozen (Gate 1)
- [ ] A2 to A5 launched in one parallel step with full briefs
- [ ] CCRs resolved, new contract version rebroadcast
- [ ] All handoffs in before merging; merged in domain order, tests after each
- [ ] Gate 2 findings each have one owner
- [ ] A5 final sign-off
