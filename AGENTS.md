# api-get

Small Go CLI that fetches one piece of API data and prints it to stdout bare, for display in Conky.
Subcommands: `openrouter` (remaining credits), `hamqsl` (exactly one of `--sfi`,
`--kindex`, `--aindex`), and `opencode-go` (exactly one of `--rolling5h`, `--weekly`, `--monthly`,
or `--json` for all three; `--field percent|reset|status` picks the value). Provider API keys come
from the environment (`OPENROUTER_API_KEY`; `OPENCODE_GO_API_KEY`, falling back to
`OPENCODE_API_KEY`) with the api-get config file as the fallback source; they are never CLI
arguments.

## Build / Test / Lint

Run from the repo root with a Go toolchain at least as new as the `go 1.26` directive in `go.mod`
(verified here with Go 1.27.5). No third-party dependencies, and no `.github/workflows` — there is
no CI, so these local commands are the only gate:

- `go build ./...` — compile every package (`go build -o api-get .` for the binary; `api-get` is gitignored)
- `go vet ./...`
- `go test ./...` — `cmd` and `internal/credentials` have tests today
- `gofmt -l .` — must print nothing

Lint is configured through Trunk (`.trunk/trunk.yaml` enables golangci-lint2, gofmt, markdownlint,
prettier, yamllint, checkov, grype, osv-scanner, trufflehog). `trunk check` is the intended runner,
but the Trunk CLI is not installed on this workstation, so that command is unverified here — install
it before relying on it.

## Layout

- `main.go` — entry point; dispatches `openrouter` / `hamqsl` / `opencode-go` / `help`, builds the shared HTTP client and cache.
- `cmd/` — one file per subcommand (`openrouter.go`, `hamqsl.go`, `opencode_go.go`) plus `_test.go` coverage for each.
- `internal/client/` — `HTTPClient` interface (`Do`, `Fetch`) and `DefaultClient` with a 10s timeout.
- `internal/credentials/` — provider key resolution: a non-empty environment variable wins, otherwise
  `api_key` under the provider's section of `os.UserConfigDir()/api-get/config.toml`
  (`~/.config/api-get/config.toml` on Linux). `config.go` parses the TOML subset the file uses;
  parse errors name the line, never its contents.
- `internal/cache/` — file cache under `os.UserCacheDir()/api-get` with a 3h TTL; `ShouldCache` skips `openrouter`. `opencode-go` never caches: its values are live account-wide quota windows.
- `.trunk/` — Trunk CLI config plus markdownlint and yamllint settings.
- `.planning/` — GSD phase notes and research; these files are tracked in git, so the `.gitignore`
  entry for `.planning/` does not apply to them (edits there are committed changes, not scratch).

## Conventions

- Stdlib only; `go.mod` has no `require` block — don't add a dependency for what the stdlib already does.
- Libraries and `cmd` functions return errors; only `main` and the `Run*` wrappers print. stdout carries
  the bare value with no trailing newline and ANSI stripped (Conky consumes it); errors go to stderr,
  as does usage when no subcommand or an unknown one is given (`api-get help` prints usage to stdout).
- Subcommands are testable through interfaces: tests inject mock `HTTPClient` and cache implementations
  instead of touching the network (see `cmd/hamqsl_test.go`, `cmd/openrouter_test.go`), and the package
  `credentialResolver` is swapped for a temp config file plus in-memory environment via
  `useCredentials` in `cmd/openrouter_test.go` — tests must never read real credentials.
- API keys are never CLI arguments, never printed, and never embedded in error messages; missing-key
  errors name the environment variable and config file instead.
- Test names follow `Test<Command>_<Case>` (e.g. `TestHamQSL_SFI_Flag_Returns3CharWide`).
- Commit messages use Conventional Commits with an optional phase scope: `feat(01-04): ...`, `fix: ...`,
  `chore: ...`, `docs: ...`, `test: ...`.
