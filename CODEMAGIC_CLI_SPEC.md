# Codemagic Monitoring CLI - MVP Spec

## 1) Goal
A CLI for reading Codemagic state: applications, builds, statuses, and logs.

Out of scope for MVP: running complex workflows, signing management, artifact deployment.

## 2) Naming and Binary
Decision:
- Project name: `codemagic-monitor` (working name, can change).
- Primary binary: `codemagic`.
- Short alias: `cmg`.

Why:
- `codemagic` is immediately clear to users.
- `cmg` is convenient for daily usage.
- Keep `cmg` as an alias/symlink, not the only command name.

## 3) What Already Exists (to avoid overlap)
- Codemagic already provides official `codemagic-cli-tools` (Python), focused on local CI tasks: signing, build/deploy helpers.
- This CLI is separate: focused on observability and operational access to data (apps/builds/status/logs).

## 4) MVP Scope

### 4.1 Auth
- `codemagic auth login --token <token>`
- `codemagic auth status`
- `codemagic auth logout`

Token source priority:
1. `--token`
2. `CODEMAGIC_TOKEN`
3. local config/profile

### 4.2 Apps
- `codemagic apps list [--limit 50] [--json]`
- `codemagic apps get <app_id> [--json]`

### 4.3 Builds
- `codemagic builds list --app <app_id> [--status <...>] [--limit 20] [--json]`
- `codemagic builds get <build_id> [--json]`
- `codemagic builds watch <build_id> [--interval 5s] [--timeout 30m]`

### 4.4 Logs
- `codemagic logs <build_id> [--follow] [--output build.log]`
- `codemagic logs url <build_id>`

### 4.5 Global Flags
- `--json`
- `--profile <name>`
- `--api-url <url>`
- `--verbose`
- `--no-color`

### 4.6 Exit Codes
- `0` success
- `1` generic error
- `2` auth error
- `3` not found
- `4` timeout (watch)

## 5) Technical Approach
- Language: Go.
- CLI framework: Cobra.
- API client: `net/http` + retry/pagination helpers.
- Config path: `~/.config/codemagic/config.yaml` (or `XDG_CONFIG_HOME`).
- Secrets: token in keychain/secure storage when available; fallback to config file with warning.

## 6) Distribution
Minimum:
1. GitHub Releases (darwin/linux/windows, amd64/arm64, checksums).
2. Homebrew tap:
   - `brew install <org>/tap/codemagic`
3. One-command installer:
   - Unix: `curl -fsSL https://raw.githubusercontent.com/<org>/<repo>/main/install.sh | sh`
   - Windows: `irm https://raw.githubusercontent.com/<org>/<repo>/main/install.ps1 | iex`

## 7) API Risks and Limitations (Important)
- Official Codemagic API is in transition/preview, and endpoint coverage can differ from MVP expectations.
- Before implementing `builds list/get` and especially `logs`, confirm public endpoints and log format.
- If there is no public log streaming endpoint, MVP should do:
  - `logs url` as the primary path,
  - `logs --follow` via polling of available status/log source.

## 8) Implementation Plan
1. Confirm actual Codemagic API endpoints for apps/builds/logs.
2. Build CLI skeleton (`auth`, `apps`, `builds`, `logs`) with a mock client.
3. Integrate real API + robust error handling (`401/404/429/5xx`).
4. Add `watch` and `--json` output.
5. Add release pipeline (GoReleaser + Homebrew tap + installers).

## 9) Definition of Done (MVP)
- Users can install with one command (`brew install ...`).
- Users can authenticate using a token.
- Users can see application list.
- Users can see build list and current build status.
- Users can get log URL and basic CLI log output (if API supports it).
