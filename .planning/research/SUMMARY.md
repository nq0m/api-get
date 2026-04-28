# Project Research Summary

**Project:** api-get (CLI API tool for Conky)
**Domain:** CLI API tools for Conky (Ham Radio / Solar Data focus)
**Researched:** 2026-04-28
**Confidence:** HIGH

## Executive Summary

api-get is a lightweight, zero-dependency Go CLI tool designed to fetch API data (initially OpenRouter credits, expanding to HamQSL solar propagation data) for direct consumption by Conky desktop widgets via stdout. Industry experts building similar Conky-focused CLI tools prioritize minimalism: using Go's standard library to avoid runtime dependencies, plain text output with no formatting, and strict separation of data (stdout) and errors (stderr) to align with Conky's `execi` execution model.

Research strongly recommends extending the existing architecture (manual switch-case routing in main.go, cmd/ package with mockable HTTPClient interface) for the initial HamQSL integration, avoiding premature migration to CLI frameworks like Cobra until 5+ APIs are added. The stack uses Go 1.24.x with only standard library packages (net/http for requests, encoding/xml for HamQSL XML parsing, fmt for plain text output) to keep the binary small, eliminate supply chain risk, and simplify maintenance.

Key risks include output corruption (trailing newlines, ANSI escape codes, variable-width text breaking Conky alignment), unhandled API rate limits, and breaking changes to output formats that break user Conky configs. Mitigations are enforced via code rules: use `fmt.Print` (not `Println`) for output, never emit ANSI codes, apply fixed-width formatting for numeric values, route all errors to stderr, and maintain backward-compatible output formats across versions.

## Key Findings

### Recommended Stack

The entire stack uses Go 1.24.x standard library with zero third-party dependencies. This minimizes supply chain risk, reduces binary size, and aligns with 2025 Go standards. All required functionality for 2-3 APIs is covered by stdlib, with no need for external HTTP clients, XML parsers, or CLI frameworks.

**Core technologies:**
- Go 1.24.x: Core language — 2025 standard release with performance improvements, generic type aliases, and full stdlib support
- net/http (stdlib): HTTP client — no third-party deps needed for simple GET requests, matches existing project pattern
- encoding/xml (stdlib): XML parsing — HamQSL returns XML, stdlib provides full unmarshaling support
- fmt (stdlib): Plain text output — Conky consumes stdout directly, no formatting libraries needed

### Expected Features

Table stakes focus on Conky compatibility: plain text output, subcommand interface, error routing to stderr, and single-value extraction for simple `execi` calls. Differentiators include multi-API support in a single binary, native XML/JSON parsing, and pre-calculated band conditions. Anti-features explicitly avoid GUI output, daemon mode, and heavy dependencies.

**Must have (table stakes):**
- Plain text output — Conky's `execi` reads stdout directly, no parsing needed
- Subcommand interface — matches existing `api-get openrouter` pattern, CLI conventions
- Error output to stderr — prevents corruption of Conky display
- Single value extraction — supports `${execi 300 api-get hamqsl --sfi}` use case
- No external dependencies — single binary, no runtime requirements beyond Go

**Should have (competitive):**
- HamQSL XML parsing native — eliminates need for `curl | xmlstarlet` pipelines
- Band condition output — pre-calculated Good/Fair/Poor per HF band from HamQSL
- Multi-API in single binary — one tool for openrouter, hamqsl, POTA instead of multiple scripts

**Defer (v2+):**
- POTA spots integration — requires JSON array parsing, more complex output
- NOAA SWPC JSON — redundant with HamQSL (which already uses NOAA data)
- Multi-value JSON output — nice-to-have but not required for basic Conky display

### Architecture Approach

The current architecture uses a thin main.go router with switch-case command dispatch, delegating logic to cmd/ package functions that accept a mockable HTTPClient interface. This pattern is recommended for <5 APIs; migration to Cobra is only advised when 5+ APIs are added to avoid over-engineering. Anti-patterns to avoid include putting business logic in main.go, hardcoding HTTP clients, and inconsistent function signatures.

**Major components:**
1. main.go — Command routing, argument parsing, output handling (thin router only)
2. cmd/ package (openrouter.go, hamqsl.go planned) — API-specific logic, HTTP requests, response parsing
3. HTTPClient interface — Abstraction for HTTP calls, enables testing with mocks, defaultClient (10s timeout) fallback

### Critical Pitfalls

1. **Trailing Newlines Corrupting Output** — Use `fmt.Print()` not `fmt.Println()` for final output, no automatic `\n` appended
2. **Mixing stdout and stderr Output** — Data ALWAYS to stdout, errors/warnings to stderr via `fmt.Fprint(os.Stderr)`
3. **Variable-Width Output Breaking Conky Alignment** — Use fixed-width formatting (e.g., `%8.2f`) for numeric values
4. **ANSI Escape Codes in Output** — Never use ANSI color codes, Conky uses `${color}` config syntax instead
5. **Inconsistent Exit Codes** — Use standard exit codes (0=success, 2=usage error, 3+=API errors) for scriptability

## Implications for Roadmap

Based on research, suggested phase structure:

### Phase 1: Core Hygiene & HamQSL MVP
**Rationale:** First address critical pitfalls in existing openrouter.go code, then implement HamQSL MVP using the well-established current architecture pattern to deliver immediate value to Conky users.
**Delivers:** Fixed openrouter output (no trailing newlines, correct exit codes), HamQSL subcommand with `--sfi`, `--kindex`, `--aindex`, `--band-conditions` flags, all critical pitfalls enforced.
**Addresses:** Table stakes features (plain text output, single value extraction, error to stderr), HamQSL differentiator from FEATURES.md
**Avoids:** Pitfalls #1 (trailing newlines), #2 (stdout/stderr mix), #4 (ANSI codes), #6 (exit codes), #7 (HTTPClient interface), #9 (resource leaks)

### Phase 2: Expanded HamQSL & Output Formatting
**Rationale:** HamQSL has 12+ available data fields; add remaining fields with fixed-width formatting for Conky alignment, plus optional `--json`/`--plain` flags for power users.
**Delivers:** All HamQSL data fields (xray, sunspots, solar wind, etc.), fixed-width formatting for all numeric output, `--json` flag for Lua scripts, `--plain` flag for direct Conky use.
**Uses:** encoding/xml (stdlib) from STACK.md
**Implements:** cmd/hamqsl.go extended functionality
**Avoids:** Pitfall #3 (variable width), #8 (output format changes)

### Phase 3: Additional APIs (POTA Spots)
**Rationale:** Reuse established cmd/ pattern for new API, independent of HamQSL, adds high-value POTA spot data for ham radio users.
**Delivers:** POTA subcommand with spots, search filters, rate limit handling for public POTA API.
**Addresses:** POTA differentiator from FEATURES.md
**Avoids:** Pitfall #5 (rate limits), #7 (HTTPClient interface)

### Phase 4: Cobra Migration (Conditional)
**Rationale:** Only if 5+ APIs are added; current switch-case pattern becomes unwieldy, Cobra adds auto-generated help, shell completion, and nested subcommands.
**Delivers:** Migrated to Cobra framework, auto-generated `--help`, shell completion (bash/zsh/fish).
**Uses:** Cobra v1.9.1 from STACK.md alternatives
**Implements:** cmd/root.go, migrated subcommands
**Avoids:** Over-engineering if <5 APIs

### Phase Ordering Rationale

- HamQSL first: Core user need (solar data for ham radio Conky setups), builds on existing API integration pattern
- Expanded HamQSL next: Completes the primary new feature set before adding unrelated APIs
- POTA after HamQSL: Independent API, reuses established pattern, no dependencies on HamQSL
- Cobra last: Avoids premature framework adoption, only adds value at scale

### Research Flags

Phases likely needing deeper research during planning:
- **Phase 3 (POTA Spots):** POTA API response structure, rate limits, and output formatting for spots needs validation
- **Phase 4 (Cobra Migration):** Cost/benefit analysis if approaching 5 APIs, migration effort estimation

Phases with standard patterns (skip research-phase):
- **Phase 1:** Current architecture pattern well-documented in ARCHITECTURE.md, HamQSL XML fields verified in FEATURES.md
- **Phase 2:** Fixed-width formatting and stdlib XML parsing are standard Go patterns with high confidence

## Confidence Assessment

| Area | Confidence | Notes |
|------|------------|-------|
| Stack | HIGH | All stdlib, verified via Context7 official Go docs, live API fetches |
| Features | HIGH | Verified via HamQSL live feed, Conky official docs, websearch |
| Architecture | HIGH | Directly observed existing codebase, patterns validated against openrouter.go |
| Pitfalls | HIGH | Real-world GitHub issues, CLI best practices, Conky community docs |

**Overall confidence:** HIGH

### Gaps to Address

- HamQSL XML response parsing: Need to implement and test parsing of live solarxml.php feed, though all fields are documented
- Cobra migration trigger: Track API count, decide at 5 APIs whether to migrate
- Output format documentation: Per-subcommand output format must be documented to avoid breaking Conky configs
- Caching strategy: Evaluate if Conky's `execi` caching is sufficient or tool-level cache is needed for rate-limited APIs

## Sources

### Primary (HIGH confidence)
- Context7 /golang/go: Go 1.24 docs, net/http, encoding/xml
- Context7 /spf13/cobra: Cobra v1.9.1 docs (alternative)
- https://go.dev/blog/go1.24: Official Go 1.24 release notes
- https://hamqsl.com/solarxml.php: Live HamQSL XML feed fetched 2026-04-28
- https://conky.cc/variables: Official Conky documentation
- Existing project code: main.go, cmd/openrouter.go (verified 2026-04-28)
- CLI Spec (clispec.dev): Industry CLI best practices

### Secondary (MEDIUM confidence)
- GitHub km4ack/pi-scripts: POTA/Conky integration examples
- GitHub canislupus11/HamQSL-XML-Parser: ESP32 HamQSL parser reference
- https://api.pota.app/spot/activator: POTA API (websearch verified)

### Tertiary (LOW confidence)
- NOAA SWPC JSON endpoints: Redundant with HamQSL, deferred to v2+

---
*Research completed: 2026-04-28*
*Ready for roadmap: yes*
