# Architecture Patterns

**Domain:** CLI API Tool for Conky
**Researched:** 2026-04-28
**Current Version:** Simple switch-case pattern with cmd/ package

## Current Architecture

### Overview Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                        main.go                              │
│  (Entry point, command routing, argument parsing)           │
└────────────┬───────────────────────────────┬───────────────┘
             │                               │
             ▼                               ▼
┌──────────────────────────┐   ┌─────────────────────────────┐
│   cmd/openrouter.go     │   │   cmd/hamqsl.go (planned)   │
│   ┌──────────────────┐  │   │   ┌──────────────────────┐  │
│   │ OpenRouter()    │  │   │   │ Hamqsl()             │  │
│   │ args, client    │  │   │   │ args, client         │  │
│   │ → (string, err) │  │   │   │ → (string, err)      │  │
│   └──────────────────┘  │   │   └──────────────────────┘  │
│                            │   │                             │
│  HTTPClient interface     │   │  HTTPClient interface       │
│  defaultClient (10s)     │   │  defaultClient (10s)       │
└──────────────────────────┘   └─────────────────────────────┘
             │                               │
             └───────────────┬───────────────┘
                             ▼
                  ┌──────────────────┐
                  │  External APIs   │
                  │  - OpenRouter    │
                  │  - HamQSL (planned) │
                  └──────────────────┘
```

### Component Boundaries

| Component | Responsibility | Communicates With |
|-----------|---------------|-------------------|
| **main.go** | Command routing, argument parsing, output handling | cmd/ package functions |
| **cmd/openrouter.go** | OpenRouter API integration, HTTP request/response handling | main.go, OpenRouter API |
| **cmd/hamqsl.go** (planned) | HamQSL API integration, HTTP request/response handling | main.go, HamQSL API |
| **HTTPClient interface** | Abstraction for HTTP calls, enables testing | Standard library http.Client, mock clients in tests |

### Data Flow

```
User Input (os.Args)
    │
    ▼
main.go: Parse command and arguments
    │
    ├─→ Validate command exists (switch case)
    │
    ▼
cmd.Xxx(args, client):
    │
    ├─→ Parse/validate args
    ├→ Create HTTP request
    ├→ Execute with HTTPClient (or defaultClient)
    ├→ Parse response (JSON unmarshal)
    ├→ Transform data
    │
    ▼
Return (string result, error)
    │
    ▼
main.go: Print result or error
```

## Recommended Architecture for Growth

### Option 1: Keep Current Pattern (Recommended for <5 APIs)

**Pros:**
- Minimal boilerplate
- Easy to understand
- No external dependencies
- Fast compile times

**Cons:**
- Manual help text maintenance
- No auto-completion
- Switch statement grows linearly
- No nested subcommands

**Structure:**
```
api-get/
├── main.go              # Command router (switch on function name)
├── cmd/
│   ├── openrouter.go    # OpenRouter API function
│   ├── openrouter_test.go
│   ├── hamqsl.go        # New: HamQSL API function
│   └── hamqsl_test.go
└── go.mod
```

### Option 2: Migrate to Cobra (Recommended for 5+ APIs)

**Pros:**
- Automatic help generation (`--help`)
- Shell completion (bash, zsh, fish)
- Nested subcommands
- Flag parsing built-in
- Industry standard (kubectl, gh, docker)

**Cons:**
- External dependency
- More boilerplate per command
- Learning curve

**Structure:**
```
api-get/
├── main.go              # Just calls cmd.Execute()
├── cmd/
│   ├── root.go          # Root command, global flags
│   ├── openrouter.go    # OpenRouter subcommand
│   ├── openrouter_test.go
│   ├── hamqsl.go        # New: HamQSL subcommand
│   └── hamqsl_test.go
└── go.mod               # + github.com/spf13/cobra
```

## Pattern for Adding New API Functions

### Current Pattern (switch-case)

**Step 1:** Create `cmd/hamqsl.go`:

```go
package cmd

import (
    "encoding/json"
    "fmt"
    "net/http"
)

// Response structure (if needed)
type hamqslResponse struct {
    // Define fields based on HamQSL API response
}

func Hamqsl(args []string, client HTTPClient) (string, error) {
    // 1. Validate args
    if len(args) < 1 {
        return "", fmt.Errorf("usage: api-get hamqsl <callsign>")
    }
    callsign := args[0]

    // 2. Create HTTP request
    url := fmt.Sprintf("https://hamqsl.api.example.com/%s", callsign)
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return "", fmt.Errorf("failed to create request: %w", err)
    }

    // 3. Execute request
    if client == nil {
        client = defaultClient
    }
    resp, err := client.Do(req)
    if err != nil {
        return "", fmt.Errorf("failed to make request: %w", err)
    }
    defer resp.Body.Close()

    // 4. Check status
    if resp.StatusCode != http.StatusOK {
        return "", fmt.Errorf("API returned status %d", resp.StatusCode)
    }

    // 5. Parse and transform
    var result hamqslResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return "", fmt.Errorf("failed to parse response: %w", err)
    }

    // 6. Return string result
    return fmt.Sprintf("..."), nil
}
```

**Step 2:** Update `main.go` switch statement:

```go
case "hamqsl":
    result, err = cmd.Hamqsl(args, nil)
case "help":
    // Update help text to include hamqsl
```

**Step 3:** Create `cmd/hamqsl_test.go` following the mock pattern in `openrouter_test.go`.

### Recommended Pattern (if migrating to Cobra)

```go
// cmd/hamqsl.go
var hamqslCmd = &cobra.Command{
    Use:   "hamqsl <callsign>",
    Short: "Get HamQSL information for a callsign",
    Long:  `Retrieves amateur radio QSL information from the HamQSL API.`,
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        client := cmd.Context().Value("httpClient").(HTTPClient)
        result, err := Hamqsl(args, client)
        if err != nil {
            return err
        }
        fmt.Println(result)
        return nil
    },
}

func init() {
    rootCmd.AddCommand(hamqslCmd)
}
```

## Anti-Patterns to Avoid

### Anti-Pattern 1: Business Logic in main.go
**What:** Putting HTTP requests directly in main.go instead of cmd/ functions
**Why bad:** Makes testing impossible, no separation of concerns
**Instead:** Keep main.go as thin router, put logic in cmd/ functions

### Anti-Pattern 2: Skipping HTTPClient Interface
**What:** Using `http.DefaultClient` directly in cmd functions
**Why bad:** Cannot mock for testing, no timeout control
**Instead:** Always use the `HTTPClient` interface parameter with `defaultClient` fallback

### Anti-Pattern 3: Inconsistent Function Signatures
**What:** Mixing signatures like `func Hamqsl(callsign string)` vs `func Hamqsl(args []string, client HTTPClient)`
**Why bad:** Hard to maintain, breaks patterns
**Instead:** Standardize on `func Name(args []string, client HTTPClient) (string, error)`

### Anti-Pattern 4: No Error Wrapping
**What:** Returning raw errors without context
**Why bad:** Hard to debug, unclear where error originated
**Instead:** Use `fmt.Errorf("context: %w", err)` for error wrapping

## Scalability Considerations

| Concern | At 2 APIs (current) | At 5 APIs | At 10+ APIs |
|---------|---------------------|-----------|-------------|
| **Command routing** | Switch in main.go | Switch in main.go | Cobra recommended |
| **Help text** | Manual in main.go | Manual, error-prone | Auto-generated |
| **Testing** | Mock HTTPClient | Same pattern | Same pattern |
| **Build speed** | Instant | Instant | Cobra overhead |
| **Discovery** | Read source | Read source | `api-get --help` |

## Build Order Implications for Roadmap

### Phase 1: Core Infrastructure (if adopting Cobra)
1. Add Cobra dependency
2. Refactor main.go to use cmd.Execute()
3. Create cmd/root.go with root command
4. Migrate openrouter to Cobra command

**Dependencies:** None (can be done first)

### Phase 2: Add HamQSL API
1. Create cmd/hamqsl.go with Hamqsl() function
2. Create cmd/hamqsl_test.go with mock tests
3. Register in router (switch or Cobra AddCommand)

**Dependencies:** Phase 1 (or use current pattern without Phase 1)

### Phase 3: Additional APIs (WIPL, QRZ, etc.)
1. Repeat pattern from Phase 2
2. Each API is independent, can be parallelized

**Dependencies:** Phase 2 pattern established

### Recommended Build Order
```
Phase 1: HamQSL with current pattern (faster delivery)
    ↓
Phase 2: Add more APIs (WIPL, QRZ) with current pattern
    ↓
Phase 3: Migrate to Cobra when 5+ APIs (if needed)
```

## Sources

- **Current codebase analysis** (HIGH confidence): `/home/jeremy/Documents/vscode/api-get/main.go`, `cmd/openrouter.go`
- **Cobra documentation** (HIGH confidence via Context7): `/spf13/cobra` library docs
- **CLI architecture patterns** (MEDIUM confidence): Web search results from Stack Overflow, Cobra dev docs, DevPro Portal
- **Industry examples** (MEDIUM confidence): GitHub CLI, Docker CLI, Argo CD CLI structures observed via web search

## Confidence Assessment

| Area | Confidence | Notes |
|------|------------|-------|
| Current architecture | HIGH | Directly observed from codebase |
| Adding new APIs (current pattern) | HIGH | Clear from existing openrouter.go pattern |
| Cobra migration benefits | HIGH | Well-documented, industry standard |
| Scalability thresholds | MEDIUM | Based on general CLI best practices, not measured |
| HamQSL API specifics | LOW | API not yet implemented, based on pattern matching |

## Gaps to Address

- [ ] HamQSL API specification (endpoint, request format, response structure)
- [ ] Decision: Keep current pattern vs migrate to Cobra (depends on number of planned APIs)
- [ ] Whether to introduce pkg/ layer for shared business logic between APIs
- [ ] Error handling standardization across all API functions
