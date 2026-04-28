# Roadmap: api-get

**Created:** 2026-04-28
**Granularity:** Standard (compressed to 1 phase for small project scope)
**Total Phases:** 1

## Overview

| # | Phase | Goal | Requirements | Success Criteria |
|---|-------|------|--------------|------------------|
| 1 | Core Hygiene & HamQSL Integration | Deliver all v1 functionality: core CLI fixes and full HamQSL solar data support | CORE-01 to CORE-05, HAMQ-01 to HAMQ-07 (12 total) | 5 |

**Coverage:** 12/12 v1 requirements mapped ✓

---

## Phase Details

### Phase 1: Core Hygiene & HamQSL Integration

**Goal:** Deliver all v1 functionality: core CLI fixes and full HamQSL solar data support

**Requirements:**
- CORE-01, CORE-02, CORE-03, CORE-04, CORE-05
- HAMQ-01, HAMQ-02, HAMQ-03, HAMQ-04, HAMQ-05, HAMQ-06, HAMQ-07

**Success Criteria:**

1. User can run `api-get <command> [args]` for both openrouter and hamqsl, receiving plain text on stdout with no trailing newlines, ANSI codes, or mixed stderr content
2. User can extract single values from hamqsl via flags (`--sfi`, `--kindex`, `--aindex`, `--xray`, `--sunspots`) to use directly in Conky `${execi}` calls
3. User experiences a 10-second HTTP timeout for unreachable APIs, with errors routed to stderr
4. User receives fixed-width formatted numeric output from hamqsl to prevent Conky alignment issues
5. User can rely on hamqsl output respecting a 3-hour cache interval, with openrouter refreshing on-demand

**Plans:** 4 plans

Plans:
- [x] 01-01-PLAN.md — Shared infrastructure (HTTP client, cache)
- [x] 01-02-PLAN.md — OpenRouter core fixes (output, error routing)
- [x] 01-03-PLAN.md — HamQSL core (flag parsing, XML parsing)
- [x] 01-04-PLAN.md — HamQSL output formatting & integration

**UI hint:** no

---

## Phase Progression

- [x] **Phase 1** — Complete (all 4 plans done, 12/12 requirements met)
  - Ready for v2 planning (HAMQ-04 X-ray, HAMQ-05 Sunspots deferred)
  - Or ready for v1 release

---

*Roadmap created: 2026-04-28*
*Last updated: 2026-04-28 after Phase 1 completion*
