# Codemagic Monitoring CLI - Implementation Plan

## Phase 1: API Validation
- [x] Confirm real Codemagic endpoints for `apps`, `builds`, and `logs`.
- [x] Define exact request/response models for each endpoint.
- [x] Document auth method, scopes, and rate-limit behavior.
- [x] Define terminal build statuses and error semantics.

## Phase 2: CLI Bootstrap (Go)
- [x] Initialize Go module and project layout:
  - `cmd/`
  - `internal/codemagic/`
  - `internal/config/`
  - `internal/output/`
- [x] Add Cobra root command.
- [x] Add global flags:
  - `--json`
  - `--profile`
  - `--api-url`
  - `--verbose`
  - `--no-color`

## Phase 3: Config and Auth Foundation
- [x] Implement profile-based config loading.
- [x] Implement token priority: flag > env > config.
- [x] Implement `auth login`.
- [x] Implement `auth status`.
- [x] Implement `auth logout`.

## Phase 4: API Client Core
- [x] Build HTTP client with auth headers.
- [x] Add retries/backoff for transient errors.
- [x] Add sane default timeouts.
- [x] Add typed error mapping (`401`, `404`, `429`, `5xx`).
- [x] Implement pagination helper.

## Phase 5: Apps Commands
- [x] Implement `apps list`.
- [x] Implement `apps get`.
- [x] Add table output.
- [x] Add `--json` output.
- [x] Add integration tests with mocked HTTP server.

## Phase 6: Builds Commands
- [x] Implement `builds list`.
- [x] Implement `builds get`.
- [x] Support filters (`--app`, `--status`, `--limit`).
- [x] Add consistent status mapping for human and machine output.

## Phase 7: Build Watch
- [x] Implement `builds watch` polling loop.
- [x] Exit on terminal states.
- [x] Add timeout behavior.
- [x] Return deterministic CI exit codes.

## Phase 8: Logs Commands
- [x] Implement `logs url` first.
- [x] Implement `logs` plain output.
- [x] Implement `logs --follow` via best available API source.
- [x] Add `--output` file support.

## Phase 9: UX and Hardening
- [x] Standardize error messages and non-zero exits.
- [x] Improve help text and command examples.
- [x] Add command alias support (`cmg` as alias path/symlink).
- [x] Add smoke tests for core command flows.

## Phase 10: Distribution
- [x] Add GoReleaser config (multi-OS/arch binaries + checksums).
- [x] Add GitHub Actions release workflow.
- [x] Add Homebrew tap automation.
- [x] Add one-command installers:
  - `install.sh`
  - `install.ps1`

## Phase 11: MVP Acceptance
- [x] Run local smoke checks (CLI startup, command routing, tests, exit-code behavior without credentials).
- [ ] Run E2E checks against a real Codemagic account.
- [ ] Verify install flow (`brew install ...`) against published release artifacts.
- [ ] Verify required user journeys on real account:
  - auth
  - apps list
  - builds list/get/watch
  - logs url/logs follow

## CI Exit Codes (Reference)
- `0` success
- `1` generic error
- `2` auth error
- `3` not found
- `4` watch timeout
