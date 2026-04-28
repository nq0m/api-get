# Domain Pitfalls: CLI API Tool for Conky

**Domain:** CLI tool outputting plain text to stdout for Conky desktop widget consumption
**Researched:** 2026-04-28
**Confidence:** HIGH (verified via websearch, GitHub issues, CLI best practices)

## Critical Pitfalls

Mistakes that cause rewrites or major issues.

### Pitfall 1: Trailing Newlines Corrupting Output

**What goes wrong:** CLI tools often output a trailing newline after the data (default behavior of `fmt.Println`, `echo`, etc.). When Conky displays this output, the newline can cause formatting issues, extra blank lines, or misalignment in the widget display.

**Why it happens:** Go's `fmt.Println` automatically appends `\n`. Shell commands like `echo` do the same. Developers often don't notice because terminal output looks fine.

**Consequences:**
- Extra blank lines appear in Conky display
- Text alignment breaks
- In script pipelines, the trailing newline can cause issues with string comparisons

**Prevention:** Use `fmt.Print()` or `fmt.Printf()` instead of `fmt.Println()` for the final output. Explicitly control newlines.

```go
// BAD - adds trailing newline
func OpenRouter(args []string, client HTTPClient) (string, error) {
    // ... 
    return fmt.Sprintf("%.2f", remaining), nil
}

// In main.go - BAD
fmt.Println(result)  // Adds newline

// GOOD - no trailing newline
fmt.Print(result)

// Or even better, let the caller control it:
fmt.Printf("%s", result)
```

**Detection:** Run `api-get openrouter <key> | cat -A` — if you see `$` at end of line (or extra line), you have trailing newline.

**Phase to address:** Phase 1 (all new API functions must follow this pattern)

**Real-world example:** GitHub issue #29176 in anthropics/claude-code shows how `echo` piping to CLI tools adds unwanted newlines to environment variables, corrupting API keys and tokens.

---

### Pitfall 2: Mixing stdout and stderr Output

**What goes wrong:** Printing error messages, debug info, or status messages to stdout instead of stderr. When Conky captures stdout for display, these messages appear as data, corrupting the output.

**Why it happens:** Developers use `fmt.Println` for both data and errors, or log libraries default to stdout.

**Consequences:**
- Conky displays error messages as if they were data
- Piping output to other tools breaks (error messages get piped too)
- Impossible for users to separate data from errors

**Prevention:** 
- Data ALWAYS goes to stdout
- Errors/warnings ALWAYS go to stderr
- Use `fmt.Fprint(os.Stderr, ...)` for errors

```go
// BAD
fmt.Println("Error: API request failed")  // Goes to stdout!
fmt.Println(result)

// GOOD
fmt.Fprintf(os.Stderr, "Error: API request failed\n")
fmt.Print(result)
```

**Detection:** Run `api-get <function> 2>/dev/null` — if you still see error messages, they're going to stdout.

**Phase to address:** Phase 1 (critical for all functions)

**Sources:** CLI Spec (clispec.dev), "Designing Errors Out of Your Go CLI" (DEV Community)

---

### Pitfall 3: Variable-Width Output Breaking Conky Alignment

**What goes wrong:** Outputting numbers or text without fixed width causes Conky display to "wiggle" as values change. Example: "1.23" vs "123.45" — the changing character count shifts subsequent text.

**Why it happens:** Numeric values naturally have varying widths. Conky uses monospace fonts but doesn't auto-pad.

**Consequences:**
- Conky text jumps left/right as values update
- Visual misalignment breaks the aesthetic
- Other Conky elements positioned relative to text get displaced

**Prevention:** Use fixed-width formatting with padding:

```go
// BAD - variable width
return fmt.Sprintf("%.2f", remaining), nil  // "1.23" or "123.45"

// GOOD - fixed width (e.g., 8 characters)
return fmt.Sprintf("%8.2f", remaining), nil  // "    1.23" or "  123.45"
```

For Conky specifically, consider right-alignment:
```go
// Return value Conky can use with ${alignr}
return fmt.Sprintf("%8.2f", remaining), nil
```

**Detection:** Watch your Conky display update — if text "dances" left and right, you have this problem.

**Phase to address:** Phase 2 (when adding display-heavy functions like hamqsl with multiple values)

**Sources:** Unix Stack Exchange "Conky string formatting" discussion, Conky variables documentation

---

### Pitfall 4: ANSI Escape Codes in Output (Conky Can't Parse Them)

**What goes wrong:** CLI tools sometimes output colored text using ANSI escape sequences (e.g., `\x1b[31mError\x1b[0m`). Conky displays these as literal characters, showing garbage like `^[31mError^[0m`.

**Why it happens:** 
- Using libraries that auto-add color
- Copying code from terminal-outputting tools
- Not checking if stdout is a TTY before coloring

**Consequences:**
- Conky displays raw escape sequences as visible characters
- Ugly output with `^[[` symbols
- Users can't read the actual data

**Prevention:**
1. Never output ANSI codes — Conky uses `${color}` syntax instead
2. If you must support both terminal and Conky, detect TTY:

```go
// Detect if stdout is a terminal
func isTerminal(f *os.File) bool {
    return isatty.IsTerminal(f.Fd())  // need github.com/mattn/go-isatty
}

// Then:
if isTerminal(os.Stdout) {
    fmt.Print("\x1b[32m")  // green for terminal
}
fmt.Print(result)
if isTerminal(os.Stdout) {
    fmt.Print("\x1b[0m")  // reset for terminal
}
```

**Better approach for this project:** Since this tool ONLY outputs to Conky (by design), NEVER use ANSI codes.

**Detection:** Run `api-get <function> | cat -v` — if you see `^[` sequences, you have ANSI codes.

**Phase to address:** Phase 1 (set this as a rule for all functions)

**Sources:** GitHub issue #542 "Conky curl not displaying characters correctly", feature request #338 in pimutils/khal

---

### Pitfall 5: Not Handling API Rate Limits Gracefully

**What goes wrong:** API returns 429 (Too Many Requests) or hits rate limit. CLI tool either crashes with ugly error OR outputs nothing, leaving Conky displaying stale/empty data.

**Why it happens:** Developers only handle 200 OK and general errors, not rate limit specifics.

**Consequences:**
- Conky shows error messages (if printed to stdout)
- Conky shows nothing (if program exits without output)
- Users don't know why data stopped updating
- Rapid retries can get you banned

**Prevention:**
1. Check for rate limit headers
2. Output a sensible fallback (previous value, "N/A", or last known value)
3. Print rate limit info to stderr, not stdout

```go
// In your HTTP response handling:
if resp.StatusCode == 429 {
    // Rate limited
    retryAfter := resp.Header.Get("Retry-After")
    fmt.Fprintf(os.Stderr, "Rate limited. Retry after: %s\n", retryAfter)
    
    // Return a special value that Conky can display
    return "N/A (rate limited)", nil  // Still goes to stdout for Conky
}

// Or better: use cached/previous value if available
```

**Detection:** Run your tool rapidly in a loop — if it suddenly stops working, check for rate limits.

**Phase to address:** Phase 3+ (as you add APIs with rate limits like OpenRouter)

**Sources:** GitHub issues #4443, #13279 in cli/cli about rate limiting and caching

---

### Pitfall 6: Inconsistent Exit Codes

**What goes wrong:** Tool returns exit code 1 for all errors (or worse, always returns 0). Scripts can't distinguish between "API down" vs "user error" vs "success".

**Why it happens:** Developers don't think about exit codes, or always use `log.Fatal` which exits with 1.

**Consequences:**
- Scripts can't handle different error types differently
- Conky can't detect failures to show error states
- Debugging is harder (all errors look the same)

**Prevention:** Use standard exit codes:
- 0: Success
- 1: General/unknown error
- 2: Usage error (wrong args, missing required flags)
- 3+: Specific API errors (rate limit, auth failure, etc.)

```go
// In main.go
switch function {
case "openrouter":
    result, err = cmd.OpenRouter(args, nil)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        // Check error type and exit accordingly
        if strings.Contains(err.Error(), "API returned status 401") {
            os.Exit(3)  // Auth error
        }
        os.Exit(1)
    }
    fmt.Print(result)
}
```

**Detection:** Run `api-get bad-args; echo $?` — check exit code is meaningful.

**Phase to address:** Phase 1 (implement for all functions)

**Sources:** "Creating Robust Command-Line Tools" (clouddevs.com), CLI Spec

---

## Moderate Pitfalls

Mistakes that cause annoyance or technical debt.

### Pitfall 7: Not Using HTTPClient Interface for Testability

**What goes wrong:** Hard-coding `http.DefaultClient` or `&http.Client{}` in API functions. Makes testing impossible without actual HTTP calls.

**Why it happens:** Seems simpler to just create the client in the function.

**Consequences:**
- Can't unit test without hitting real APIs
- Tests are slow and flaky (network dependent)
- Can't simulate error conditions (500, timeout, malformed JSON)

**Prevention:** Follow the existing pattern with `HTTPClient` interface:

```go
// GOOD - follows existing pattern from openrouter.go
type HTTPClient interface {
    Do(req *http.Request) (*http.Response, error)
}

func OpenRouter(args []string, client HTTPClient) (string, error) {
    if client == nil {
        client = defaultClient
    }
    // ... use client.Do(req)
}
```

**Detection:** Try to write a unit test without mocking — if you can't, you have this problem.

**Phase to address:** Phase 1 (already done for openrouter, apply to all new functions)

---

### Pitfall 8: Output Format Changes Breaking Conky Configs

**What goes wrong:** Changing the output format of an API function (e.g., "1.23" to "1.23 credits") breaks user's Conky config that expects the old format.

**Why it happens:** Developers don't realize Conky configs parse/display the exact output string.

**Consequences:**
- Users' Conky setups break after tool update
- Users have to update their Conky configs
- Frustration and trust loss

**Prevention:**
1. Document the exact output format for each function
2. Never change output format in a minor version
3. If you must change, provide a flag for old format:

```go
// If you add features, keep backward compatibility
func OpenRouter(args []string, client HTTPClient) (string, error) {
    // ...
    if *formatFlag == "verbose" {
        return fmt.Sprintf("Credits remaining: %.2f", remaining), nil
    }
    // Default: backward-compatible format
    return fmt.Sprintf("%.2f", remaining), nil
}
```

**Detection:** Review your changes — did output format change?

**Phase to address:** All phases (be mindful when modifying existing functions)

---

### Pitfall 9: Resource Leak from Unclosed Response Bodies

**What goes wrong:** Forgetting to call `resp.Body.Close()` after HTTP requests. Over time, this exhausts file descriptors.

**Why it happens:** Developers assume Go GC will clean up, or forget `defer`.

**Consequences:**
- Eventually hit "too many open files" error
- Tool crashes after extended use
- System resources wasted

**Prevention:** ALWAYS defer close:

```go
// GOOD - from existing openrouter.go
resp, err := client.Do(req)
if err != nil {
    return "", fmt.Errorf("failed to make request: %w", err)
}
defer resp.Body.Close()  // Always close!

// Then read body...
```

**Detection:** Run tool in loop, check file descriptors: `lsof -p $(pidof api-get) | wc -l`

**Phase to address:** Phase 1 (already correct in openrouter.go, verify for all new functions)

---

## Minor Pitfalls

Annoyances that should be avoided but aren't critical.

### Pitfall 10: Not Trimming Whitespace from API Responses

**What goes wrong:** API returns `" 1.23 "` (with spaces). Output includes these spaces, causing Conky alignment issues.

**Prevention:** Use `strings.TrimSpace()` on parsed values.

### Pitfall 11: Panic Instead of Returning Errors

**What goes wrong:** Using `panic()` for API errors. Crashes the whole tool instead of graceful error.

**Prevention:** Return errors, don't panic (except for truly unrecoverable bugs like nil pointer dereference in logic).

### Pitfall 12: Hardcoding API URLs

**What goes wrong:** API URL is hardcoded in function. Can't test against mock server or change endpoints.

**Prevention:** Consider making API URL configurable or at least a constant:

```go
const openRouterAPIURL = "https://openrouter.ai/api/v1/credits"
```

---

## Phase-Specific Warnings

| Phase Topic | Likely Pitfall | Mitigation |
|-------------|---------------|------------|
| Adding new API function | #1 (trailing newlines), #4 (ANSI codes) | Use `fmt.Print()` not `Println()`, never use color codes |
| Adding functions with rate limits | #5 (rate limit handling) | Check 429 status, output "N/A" to stdout, log to stderr |
| Adding functions with multiple values | #3 (variable width) | Use fixed-width formatting (`%8.2f` not `%.2f`) |
| Modifying existing functions | #8 (breaking output format) | Never change output format without version flag |
| Testing new functions | #7 (HTTPClient interface) | Follow existing pattern with mockable interface |

---

## Conky-Specific Output Guidelines

Based on research from Conky documentation and community discussions:

1. **Plain text only** — No ANSI codes, no markup. Conky uses `${color}` syntax in its config, not in your output.

2. **Fixed width formatting** — Use padding in your format strings:
   ```go
   fmt.Printf("%8.2f", value)  // "   1.23" or " 123.45"
   ```

3. **No trailing newline** — Conky executes command and displays output directly. Extra newlines = extra blank lines.

4. **Single line preferred** — Conky's `${exec}` uses one line. Multi-line needs `${execp}` or special handling.

5. **Error messages to stderr** — Conky captures stdout only. Errors should never appear in Conky display.

6. **Consider execi interval** — Conky's `${execi 300 command}` caches for 300 seconds. Your tool should be idempotent (safe to run multiple times).

---

## Sources

| Source | Confidence | Notes |
|--------|-----------|-------|
| GitHub Issues (cli/cli, anthropics/claude-code) | HIGH | Real-world bug reports |
| CLI Spec (clispec.dev) | HIGH | Industry best practices |
| Conky Documentation (conky.cc, sourceforge.net) | HIGH | Authoritative for Conky behavior |
| "Designing Errors Out of Your Go CLI" (DEV Community) | HIGH | Go-specific patterns |
| "Creating Robust Command-Line Tools" (clouddevs.com) | MEDIUM | General guidance |
| Stack Exchange (Unix, AskUbuntu) | MEDIUM | Community solutions |
| Existing codebase (openrouter.go) | HIGH | Verified working pattern |

---

## Research Flags for Future Phases

- **Phase with hamqsl:** Research SFI/A/K index formatting — what width is needed?
- **Phase with caching:** Investigate if Conky's `execi` caching is sufficient or if tool needs its own cache
- **Phase adding 5+ APIs:** Consider if flat `main.go` switch is sustainable or if Cobra/CLI framework needed
