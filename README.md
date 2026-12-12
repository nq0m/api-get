# api-get

A small Go CLI for fetching one API value and printing it as plain text for display in Conky.

## Credentials

`api-get` reads API keys from the environment first, then from a local TOML file at
`~/.config/api-get/config.toml` (technically `os.UserConfigDir()/api-get/config.toml`, so
`$XDG_CONFIG_HOME` is honored when set). Environment values take precedence; an unset or empty
variable falls back to the file.

| Provider      | Environment variables                          | Config section  |
| ------------- | ---------------------------------------------- | --------------- |
| `openrouter`  | `OPENROUTER_API_KEY`                           | `[openrouter]`  |
| `opencode-go` | `OPENCODE_GO_API_KEY`, then `OPENCODE_API_KEY` | `[opencode-go]` |

The file is keyed by provider, one `api_key` per section:

```toml
# ~/.config/api-get/config.toml
[openrouter]
api_key = "<openrouter-api-key>"

[opencode-go]
api_key = "<opencode-go-api-key>"
```

Keep it private — the file holds usable secrets:

```sh
install -d -m 700 ~/.config/api-get
install -m 600 /dev/null ~/.config/api-get/config.toml
```

Keys are never accepted as command-line arguments (they would be visible to other users in the
process list) and are never echoed in errors or logs. A missing key names the environment variable
and config file to populate. The file parser accepts the subset of TOML shown above: `[section]`
headers, `key = "value"` string pairs, and `#` comments; a malformed file is reported by line number
without echoing its contents.

## Commands

### OpenRouter credits

```sh
export OPENROUTER_API_KEY="<openrouter-api-key>"
# or: api_key under [openrouter] in ~/.config/api-get/config.toml

api-get openrouter
```

### HamQSL solar data

No credentials required. Choose exactly one metric:

```sh
api-get hamqsl --sfi
api-get hamqsl --kindex
api-get hamqsl --aindex
```

### OpenCode Go usage

`api-get` reads the Go API key from `OPENCODE_GO_API_KEY`, falling back to `OPENCODE_API_KEY` (the
variable OpenCode itself uses for Go), so a machine that already runs OpenCode needs no extra setup.
Both names take precedence over `[opencode-go]` in the config file. The key is never accepted as an
argument and never printed.

Select exactly one account-wide usage window, or ask for all of them at once:

```sh
export OPENCODE_GO_API_KEY="<opencode-go-api-key>"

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

`--json` prints the whole quota summary on one line, omitting fields the response omits:

```text
{"usage":{"rolling":{"status":"ok","percent":19.5,"resetsAt":"2026-12-12T07:00:00Z"},"weekly":{"status":"ok","percent":29.7,"resetsAt":"2026-12-16T00:00:00Z"},"monthly":{"status":"ok","percent":25,"resetsAt":"2026-12-31T00:00:00Z"}}}
```

It calls `GET https://opencode.ai/zen/go/v1/usage` with Bearer authentication. The endpoint is the one
the OpenCode Console uses but is not part of the public Go documentation, so unknown response fields
are ignored rather than rejected. The values are account-wide quota windows, not local-machine
history, and are not cached.

Errors go to stderr with exit status 1 and never echo the key or the upstream body: a missing key
names both environment variables and the config path, `401` means the key was rejected, `403` means
the key has no Go subscription, and any other status, malformed body, or timeout is reported as an
upstream failure.
