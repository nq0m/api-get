# Feature Landscape

**Domain:** CLI API tools for Conky (Ham Radio / Solar Data focus)
**Researched:** 2026-04-28
**Confidence:** HIGH (verified via official docs, websearch, and direct API fetches)

## Table Stakes

Features users expect in CLI API tools for Conky. Missing = users won't adopt.

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| **Plain text output** | Conky's `execi` reads stdout directly; no parsing needed | Low | Must output single values (e.g., "142" for SFI) not formatted text |
| **Subcommand interface** | Pattern established by `api-get openrouter`; matches CLI conventions | Low | `api-get <command> [args]` structure |
| **Error output to stderr** | Conky displays stdout; errors shouldn't corrupt display | Low | Use stderr for errors, stdout for data |
| **HTTP client with timeout** | API calls fail; need graceful timeout handling | Low | Already implemented in `cmd/openrouter.go` (10s default) |
| **No external dependencies** | Conky users expect single binary; no Python/Node runtime | Low | Go binary with no runtime deps (current project pattern) |
| **Cache-friendly updates** | Respect API rate limits (hamqsl updates every 3h for flux, 1h for X-ray) | Medium | Conky's `execi` interval handles timing; tool should support caching |
| **Single value extraction** | Users want `${execi 300 api-get hamqsl sfi}` to get one number | Low | Support flags like `--sfi`, `--kindex`, `--sunspots` |

## Differentiators

Features that set `api-get` apart from shell scripts and Python tools.

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| **Multi-API in single binary** | One tool for openrouter, hamqsl, POTA, QRZ - no need for multiple scripts | Medium | Already started with `openrouter` subcommand |
| **Structured output options** | Support `--json` for Lua scripts, `--plain` for direct Conky display | Low | Lua can parse JSON; plain text for simple `${execi}` |
| **Native Go performance** | Faster than Python/bash; lower resource usage for Conky's frequent updates | Low | Already achieved with current Go implementation |
| **HamQSL XML parsing native** | No need for `curl | xmlstarlet` pipelines; handles XML directly | Medium | HamQSL provides XML at `http://www.hamqsl.com/solarxml.php` |
| **NOAA SWPC JSON support** | Modern JSON endpoints (`services.swpc.noaa.gov/json/`) vs deprecated XML | Medium | NOAA SWPC has public JSON API (no auth required) |
| **Band condition output** | Pre-calculated HF band conditions (Good/Fair/Poor) from HamQSL | Low | HamQSL XML includes `<calculatedconditions>` block |
| **POTA spots API integration** | Fetch POTA spots directly via `api-get pota spots` | Medium | POTA API: `https://api.pota.app/spot/activator` (public, no auth) |

## Anti-Features

Features to explicitly NOT build.

| Anti-Feature | Why Avoid | What to Do Instead |
|--------------|-------------|-------------------|
| **GUI/Graphical output** | Conky handles display; CLI should output data only | Output plain text or JSON for Conky/Lua to render |
| **HTML parsing** | Brittle; sites change markup; APIs are stable | Use XML/JSON APIs (HamQSL XML, NOAA JSON, POTA JSON) |
| **Daemon mode** | Conky's `execi`/`texeci` handles scheduling; daemon is redundant | Let Conky manage update intervals via `execi 300` |
| **Interactive prompts** | Conky expects non-interactive stdout; prompts hang display | All args via CLI flags; no interactive input |
| **Heavy dependencies (jq/curl/wget)** | Breaks "single binary" advantage; requires setup | Use Go's `net/http` and XML/JSON parsers (stdlib) |
| **Image download/display** | Conky can display images via `${image}`; tool should fetch data not images | Output data; let Conky/user handle image rendering |
| **Authentication storage** | Security risk; Conky configs may be world-readable | Accept API keys as CLI args or environment variables |

## Feature Dependencies

```
hamqsl (parent command)
├── sfi (solar flux index) - from XML: /solar/solardata/solarflux
├── aindex - from XML: /solar/solardata/aindex
├── kindex - from XML: /solar/solardata/kindex
├── xray - from XML: /solar/solardata/xray
├── sunspots - from XML: /solar/solardata/sunspots
├── band-conditions - from XML: /solar/solardata/calculatedconditions
└── vhf-conditions - from XML: /solar/solardata/calculatedvhfconditions

noaa (parent command)
├── solar-flux - from JSON: services.swpc.noaa.gov/json/f107_cm_flux.json
├── k-index - from JSON: services.swpc.noaa.gov/json/planetary_k_index_1m.json
├── a-index - from JSON: services.swpc.noaa.gov/json/predicted_fredericksburg_a_index.json
└── alerts - from JSON: services.swpc.noaa.gov/json/edited_events.json

pota (parent command)
├── spots - from JSON: api.pota.app/spot/activator
├── search - filter spots by band/mode/callsign
└── user-stats - requires auth (defer to anti-feature)

Existing:
openrouter (already implemented)
└── credits - OpenRouter API
```

## MVP Recommendation

Prioritize for initial hamqsl support:
1. **Table stakes: Plain text output** - Core requirement for Conky integration
2. **Table stakes: Single value extraction** - `api-get hamqsl --sfi` returns "142"
3. **HamQSL XML parsing** - Fetch and parse `http://www.hamqsl.com/solarxml.php`
4. **One differentiator: Band conditions** - Output pre-calculated Good/Fair/Poor per band

Defer:
- **POTA spots**: Requires JSON array parsing, more complex output formatting
- **NOAA SWPC JSON**: Redundant with HamQSL (HamQSL already uses NOAA data)
- **Multi-value output (JSON)**: Nice-to-have but not required for basic Conky display

## HamQSL Data Availability & Access

### Data Source
- **URL**: `http://www.hamqsl.com/solarxml.php` (XML format, no auth)
- **Update frequency**: 
  - Solar flux, A/K indices, sunspots: Every 3 hours
  - X-ray flux, proton/electron flux: Every 1 hour
  - VHF data: Every 30 minutes
- **Usage policy**: Free, request credit to HAMQSL.com, update no more than hourly

### Available Data Fields (from XML)
| Field | XML Path | Example | Description |
|-------|-----------|---------|-------------|
| Solar Flux Index (SFI) | `/solar/solardata/solarflux` | 142 | 10.7cm radio flux, indicates ionospheric ionization |
| A-Index | `/solar/solardata/aindex` | 7 | Daily average geomagnetic activity |
| K-Index | `/solar/solardata/kindex` | 0 | 3-hour geomagnetic activity (0-9 scale) |
| X-Ray Flux | `/solar/solardata/xray` | C1.7 | GOES X-ray flux classification |
| Sunspot Number | `/solar/solardata/sunspots` | 144 | Daily sunspot count |
| Helium Line | `/solar/solardata/heliumline` | 119.7 | 1083nm helium line intensity |
| Proton Flux | `/solar/solardata/protonflux` | 90 | >10 MeV proton flux |
| Electron Flux | `/solar/solardata/electonflux` | 2240 | >2 MeV electron flux |
| Solar Wind | `/solar/solardata/solarwind` | 355.0 | Solar wind speed (km/s) |
| Magnetic Field | `/solar/solardata/magneticfield` | 1.6 | Interplanetary magnetic field (nT) |
| Geomagnetic Field | `/solar/solardata/geomagfield` | INACTIVE | Overall geomagnetic state |
| Signal/Noise | `/solar/solardata/signalnoise` | S0-S1 | Expected HF noise level |
| Band Conditions | `/solar/solardata/calculatedconditions/band` | Good/Fair/Poor | Per-band HF conditions (day/night) |
| VHF Conditions | `/solar/solardata/calculatedvhfconditions/phenomenon` | Band Closed | Aurora, E-Skip conditions |

### Access Pattern for Conky
```conky
# Example Conky configuration snippets
${execi 10800 api-get hamqsl --sfi}  # Update every 3 hours (10800s)
${execi 10800 api-get hamqsl --kindex}
${execi 10800 api-get hamqsl --band 20m}  # Returns "Good"
```

## Other Common APIs in Conky Setups

Based on research, these APIs are frequently used with Conky (particularly in ham radio setups):

| API | Purpose | Auth | Format | Conky Usage Pattern |
|-----|---------|------|--------|---------------------|
| **HamQSL.com** | Solar/propagation data | None | XML | `${execi 10800 curl -s http://www.hamqsl.com/solarxml.php \| xmlstarlet ...}` (current workaround) |
| **NOAA SWPC** | Space weather data | None | JSON/Text | `${execi 3600 curl -s services.swpc.noaa.gov/json/f107_cm_flux.json \| jq '.f107'}` |
| **POTA API** | Parks on the Air spots | None | JSON | `${execi 300 curl -s https://api.pota.app/spot/activator \| jq '.[0]'}` |
| **OpenWeatherMap** | Weather forecasts | API Key | JSON | `${execi 600 curl -s api.openweathermap.org/... \| jq '.main.temp'}` |
| **wttr.in** | Weather (no API key) | None | Text/PNG | `${execi 1800 curl wttr.in/kyiv_0pq_lang=uk.png}` |
| **HamQTH.com** | Callsign lookup | Account | XML/JSON | Requires session ID; more complex setup |
| **QRZ.com** | Callsign lookup | Subscription | XML | XML API requires paid subscription |

## Sources

- **HamQSL XML Data**: Direct fetch of `http://www.hamqsl.com/solarxml.php` (2026-04-28)
- **HamQSL FAQ**: `https://www.hamqsl.com/FAQ.html` (HIGH confidence - official source)
- **NOAA SWPC Data Access**: `https://www.swpc.noaa.gov/content/data-access` (HIGH confidence - official source)
- **NOAA SWPC JSON Index**: `https://services.swpc.noaa.gov/json/` (HIGH confidence - verified live)
- **POTA API**: `https://api.pota.app/spot/activator` (MEDIUM confidence - websearch verified)
- **Conky Documentation**: `https://conky.cc/variables` (HIGH confidence - official docs)
- **Conky execi manpage**: `https://man.archlinux.org/man/extra/conky/conky.1.en` (HIGH confidence)
- **GitHub: km4ack/pi-scripts**: POTA/Conky integration examples (MEDIUM confidence - community code)
- **GitHub: canislupus11/HamQSL-XML-Parser**: ESP32 HamQSL parser reference (MEDIUM confidence)
