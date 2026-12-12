# api-get

A small Go CLI for fetching one API value and printing it as plain text for display in Conky.

## Commands

### OpenRouter credits

```sh
api-get openrouter <api-key>
```

### HamQSL solar data

Choose exactly one metric:

```sh
api-get hamqsl --sfi
api-get hamqsl --kindex
api-get hamqsl --aindex
```

### OpenCode Go usage

`api-get` reads the Go API key from `OPENCODE_GO_API_KEY`, falling back to `OPENCODE_API_KEY` (the
variable OpenCode itself uses for Go), so a machine that already runs OpenCode needs no extra setup.
The key is never accepted as an argument and never printed.

Select exactly one account-wide usage window, or ask for all of them at once:

```sh
export OPENCODE_GO_API_KEY='sk-…'

api-get opencode-go --rolling5h    # rolling 5-hour window
api-get opencode-go --weekly       # weekly window
api-get opencode-go --monthly      # monthly window
api-get opencode-go --json         # all three windows as JSON
```

The selected window prints its used percentage as a bare number (`19.5`, no `%` sign, no trailing
newline), so a Conky line can append the unit itself: `${exec api-get opencode-go --weekly}%`.

Add `--field` to print the other values the endpoint reports for that window:

```sh
api-get opencode-go --weekly --field reset    # RFC 3339 timestamp, e.g. 2026-12-16T00:00:00Z
api-get opencode-go --weekly --field status   # e.g. ok
```

`--json` prints the whole quota summary, omitting fields the response omits:

```json
{"usage":{"rolling":{"status":"ok","percent":19.5,"resetsAt":"2026-12-12T07:00:00Z"},"weekly":{"status":"ok","percent":29.7,"resetsAt":"2026-12-16T00:00:00Z"},"monthly":{"status":"ok","percent":25,"resetsAt":"2026-12-31T00:00:00Z"}}}
```

It calls `GET https://opencode.ai/zen/go/v1/usage` with Bearer authentication. The endpoint is the one
the OpenCode Console uses but is not part of the public Go documentation, so unknown response fields
are ignored rather than rejected. The values are account-wide quota windows, not local-machine
history, and are not cached.

Errors go to stderr with exit status 1 and never echo the key or the upstream body: a missing key
names both environment variables, `401` means the key was rejected, `403` means the key has no Go
subscription, and any other status, malformed body, or timeout is reported as an upstream failure.
