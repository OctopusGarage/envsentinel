# Env Sentinel

Terminal-first local environment audit for Claude Code users.

`envsentinel` checks timezone, system proxy, shell environment, developer-tool proxy settings, Claude settings, and optional network exit details. It focuses on China-related local signals, not on forcing a specific target country.

It also checks local consistency signals such as DNS resolvers, timezone-vs-exit context, hosting-like ASN names, macOS language/locale/input-source settings, and device names.

## Safety Boundary

This tool does not automate account evasion, bypass service rules, purchase infrastructure, configure VPN/proxy software, or modify payment, phone, browser fingerprint, or identity details. It is a local configuration audit tool.

Fix mode stays explicit and preview-first. The current implementation only renders a dry-run plan.

## Run

### One-click install (recommended)

If you have **Go** and **Node.js** installed:

```bash
./scripts/install.sh
```

This installs the `envsentinel` CLI and sets up the browser detector dependencies + Playwright Chromium in one go.

After install, run a full check:

```bash
make check
```

Or save a JSON report:

```bash
make check-json
```

### Manual install

Install only the CLI:

```bash
go install ./cmd/envsentinel
```

Install CLI + browser detector dependencies:

```bash
make install-all
```

Then run:

```bash
envsentinel analyse
envsentinel analyse --json
envsentinel analyse --no-network
envsentinel analyse --verbose
envsentinel analyse --explain
envsentinel analyse --quiet
envsentinel analyse --browser              # include browser fingerprint check
envsentinel analyse --browser --browser-dir ./web/browser-detector
envsentinel fix --dry-run
envsentinel config path
envsentinel config init
envsentinel config show
envsentinel completion zsh
envsentinel completion install zsh
envsentinel doctor
envsentinel inspect shell
envsentinel inspect proxy
envsentinel inspect network
envsentinel inspect device
envsentinel inspect tools
envsentinel inspect browser                # browser fingerprint signals
envsentinel inspect all
envsentinel rules
envsentinel --version
```

`analyze` is accepted as an alias, but `analyse` is the canonical command.

## One-shot full check

To run **system checks + browser fingerprint check** in one command and print a terminal report:

```bash
make check
```

This builds the CLI and runs:

```bash
envsentinel analyse --browser --verbose
```

To save the full report as JSON instead:

```bash
make check-json   # writes envsentinel-report.json
```

Prerequisites for the browser check:

```bash
cd web/browser-detector
npm install
npx playwright install chromium firefox
```

If Node or Playwright is missing, the browser check is reported as a `NOTICE` and the rest of the report still completes.

Optional config file: `~/.config/envsentinel/config.json`

```json
{
  "network_endpoint": "https://ipinfo.io/json",
  "default_no_network": false,
  "network_cache_ttl_minutes": 5,
  "extra_china_terms": ["example-provider"]
}
```

Command-line flags override config defaults.

Network lookups are cached for `network_cache_ttl_minutes` at `~/.cache/envsentinel/ipinfo.json` by default.

## Checks

- Timezone from `/etc/localtime`, `TZ`, and Node `Intl.DateTimeFormat` when Node is available
- macOS system proxy via `scutil --proxy`
- macOS device locality: language, locale, input sources, and computer/host names
- Current environment variables matching proxy, Claude, Anthropic, or base URL names
- Shell startup files: `~/.zshrc`, `~/.zshenv`, `~/.bashrc`, `~/.bash_profile`, `~/.profile`
- npm and Git proxy configuration
- Homebrew proxy-related config lines
- Claude settings at `~/.claude/settings.json`
- Network exit via `https://ipinfo.io/json`, unless `--no-network` is set
- Network consistency: DNS resolvers, timezone-vs-exit mismatch, and hosting-like ASN heuristics
- Optional browser fingerprint signals via `inspect browser` or `analyse --browser`

## Browser signals

The browser detector lives in `web/browser-detector/` and is optional. It runs a headless browser and checks:

- `navigator.language(s)` and `Intl` locale / numbering system / calendar
- Timezone and UTC offset
- First day of week
- Chinese font availability (via `document.fonts.check` or Canvas fallback)
- CJK punctuation rendering width
- Screen / hardware / scrollbar auxiliary signals
- Optional async signals: `userAgentData` high-entropy values and keyboard layout

Enable it with:

```bash
envsentinel inspect browser
envsentinel inspect browser --browser-dir ./web/browser-detector
envsentinel analyse --browser
```

Setup (only needed once):

```bash
cd web/browser-detector
npm install
npx playwright install chromium firefox
```

If Node or the detector files are missing, the check is reported as a notice rather than an error.

## Output

Terminal mode prints a compact report:

```text
Env Sentinel  China Signal ● Clear  9 clean · 2.2s
────────────────────────────────────────────────────────

No China-related signals found.

Verified  9 checks clean · network JP  (use --verbose to show)

Next  No action needed. Use --verbose for details.
```

JSON mode prints:

```bash
envsentinel analyse --json
```

stdout redirection also switches to JSON automatically.

Use `--verbose` to show OK checks and full verified evidence. The default terminal report hides clean checks and focuses on findings and notices.

Use `--explain` to include the rule behind each check:

```bash
envsentinel analyse --explain
```

Use `--quiet` for scripts. It prints one word:

- `clear`: no high or warning signals
- `review`: warning signals found
- `high`: high-risk China-related signals found

Exit codes:

- `0`: no high or warning signals
- `1`: warning or high signals found
- `2`: CLI/runtime error

## Fix Preview

`fix` is deliberately dry-run only for now:

```bash
envsentinel fix --dry-run
```

It reports safe cleanup suggestions based on the current findings without changing files.

## Shell Completion

For zsh:

```bash
envsentinel completion install zsh
```

Or write the script manually:

```bash
envsentinel completion zsh > ~/.zfunc/_envsentinel
```

Then ensure `~/.zfunc` is in `fpath` and reload completion.

## Focused Views

Use `inspect` when you only want one group:

```bash
envsentinel inspect shell
envsentinel inspect proxy
envsentinel inspect network
envsentinel inspect device
envsentinel inspect tools
envsentinel inspect browser
envsentinel inspect all
```

Use `doctor` to check the CLI installation, config file, network cache, and completion file:

```bash
envsentinel doctor
```

Use `rules` to inspect the built-in China-signal rule list:

```bash
envsentinel rules
```

## Development

```bash
make test
make build
make build VERSION=1.2.3
make install              # CLI only
make install-all          # CLI + browser detector deps
make setup                # same as ./scripts/install.sh
make check                # full system + browser check
make check-json           # save full report as JSON
make release VERSION=1.2.3
go test ./...
go run ./cmd/envsentinel analyse --no-network
go run ./cmd/envsentinel analyse --explain
go run ./cmd/envsentinel analyse --json --no-network
```

Browser detector tests (requires Node and Playwright browsers):

```bash
cd web/browser-detector
npm install
npx playwright install chromium firefox
npm test
```
