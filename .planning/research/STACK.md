# Technology Stack

**Project:** api-get (CLI API tool for Conky)
**Researched:** 2026-04-28
**Overall Confidence:** HIGH (verified with Context7 and official Go documentation)

## Recommended Stack

### Core Framework
| Technology | Version | Purpose | Why |
|------------|---------|---------|-----|
| Go | 1.24.x (latest 1.24 patch release) | Core programming language | Go 1.24 is the 2025 standard release (launched Feb 2025), with runtime performance improvements (2-3% CPU reduction), generic type alias support, and enhanced standard library features. Upgrades existing Go 1.21 module to supported 2025 standard. |
| net/http (standard library) | Go 1.24 built-in | HTTP client for API queries | No third-party dependencies required for simple GET requests. Existing project already uses net/http with a testable HTTPClient interface. Matches 2025 best practice for lightweight CLI tools querying simple APIs. |
| encoding/xml (standard library) | Go 1.24 built-in | Parse hamqsl XML solar data feed | hamqsl.com/solarxml.php returns XML. Standard library provides full XML unmarshaling support with no extra dependencies. Verified via Context7 encoding/xml docs. |
| fmt (standard library) | Go 1.24 built-in | Plain text output to stdout | Conky consumes plain text. No formatting libraries needed. Existing project uses fmt.Println/fmt.Sprintf successfully. |

### Supporting Libraries
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| None required | - | - | All required functionality is provided by Go standard library. No third-party dependencies are needed for the current use case (2 API endpoints, plain text output). |

## Alternatives Considered

| Category | Recommended | Alternative | Why Not |
|----------|-------------|-------------|---------|
| HTTP Client | net/http (standard library) | Resty v2.16.0 | Resty adds unnecessary features (retry logic, tracing, decompression) for simple 10-second timeout GET requests. Increases dependency footprint for no benefit. |
| XML Parsing | encoding/xml (standard library) | go-xmlquery v1.3.0 | Third-party XML libraries add parsing convenience but increase dependencies. Standard library is sufficient for simple hamqsl XML structure with 3 target fields (SFI, A-index, K-index). |
| CLI Command Parsing | Manual os.Args dispatch (existing) / flag package | Cobra v1.9.1 | Cobra is overkill for 2-3 subcommands (openrouter, hamqsl). Adds complexity and dependency for minimal benefit. Use Cobra only if >5 subcommands are added later. |
| Testing | testing (standard library) | testify v1.10.0 | Existing HTTPClient interface allows full HTTP mocking for unit tests. Testify adds assertion convenience but increases dependencies for simple test cases. |

## Installation & Upgrade

```bash
# 1. Upgrade Go to 1.24.x (2025 standard)
# Download from https://go.dev/dl/ or use package manager:
# Linux: sudo apt update && sudo apt install golang-1.24 (or equivalent)

# 2. Update go.mod to Go 1.24
go mod edit -go=1.24

# 3. No third-party dependencies required! Verify with:
go mod tidy
# Should show no new dependencies added
```

## Version Verification

| Component | Version Source | Confidence |
|-----------|----------------|------------|
| Go 1.24 | Official Go 1.24 release notes (go.dev/blog/go1.24, published 2025-02-11) | HIGH |
| net/http | Go 1.24 standard library (Context7 /golang/go docs) | HIGH |
| encoding/xml | Go 1.24 standard library (Context7 encoding/xml docs) | HIGH |
| hamqsl XML structure | Live feed fetch (hamqsl.com/solarxml.php, fetched 2026-04-28) | HIGH |

## Key Rationale

1. **Zero third-party dependencies**: The entire stack uses Go standard library, minimizing supply chain risk, reducing binary size, and simplifying maintenance.
2. **Conky compatibility**: Plain text output via fmt matches Conky's consumption requirements with no extra formatting.
3. **Testability**: Existing HTTPClient interface pattern (cmd/openrouter.go) allows full mocking of HTTP requests for hamqsl integration tests without third-party test libraries.
4. **2025 alignment**: Go 1.24 is the 2025 standard release, ensuring security updates and compatibility through 2026.

## Sources

- Context7 Go docs: /golang/go (verified 2026-04-28)
- Go 1.24 Release Notes: https://go.dev/blog/go1.24 (published 2025-02-11)
- Context7 Cobra docs: /spf13/cobra (v1.9.1, verified 2026-04-28)
- hamqsl XML feed: https://hamqsl.com/solarxml.php (fetched 2026-04-28)
- Existing project code: main.go, cmd/openrouter.go (read 2026-04-28)
