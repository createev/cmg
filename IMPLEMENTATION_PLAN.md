# Codemagic Monitoring CLI - Implementation Plan

## Phase 1: API Validation
- [x] Confirm real Codemagic endpoints for `apps`, `builds`, and `logs`.
- [x] Define exact request/response models for each endpoint.
- [x] Document auth method, scopes, and rate-limit behavior.
- [x] Define terminal build statuses and error semantics.

## Phase 2: CLI Bootstrap (Go)
- [ ] Initialize Go module and project layout:
  - `cmd/`
  - `internal/codemagic/`
  - `internal/config/`
  - `internal/output/`
- [ ] Add Cobra root command.
- [ ] Add global flags:
  - `--json`
  - `--profile`
  - `--api-url`
  - `--verbose`
  - `--no-color`

## Phase 3: Config and Auth Foundation
- [ ] Implement profile-based config loading.
- [ ] Implement token priority: flag > env > config.
- [ ] Implement `auth login`.
- [ ] Implement `auth status`.
- [ ] Implement `auth logout`.

## Phase 4: API Client Core
- [ ] Build HTTP client with auth headers.
- [ ] Add retries/backoff for transient errors.
- [ ] Add sane default timeouts.
- [ ] Add typed error mapping (`401`, `404`, `429`, `5xx`).
- [ ] Implement pagination helper.

## Phase 5: Apps Commands
- [ ] Implement `apps list`.
- [ ] Implement `apps get`.
- [ ] Add table output.
- [ ] Add `--json` output.
- [ ] Add integration tests with mocked HTTP server.

## Phase 6: Builds Commands
- [ ] Implement `builds list`.
- [ ] Implement `builds get`.
- [ ] Support filters (`--app`, `--status`, `--limit`).
- [ ] Add consistent status mapping for human and machine output.

## Phase 7: Build Watch
- [ ] Implement `builds watch` polling loop.
- [ ] Exit on terminal states.
- [ ] Add timeout behavior.
- [ ] Return deterministic CI exit codes.

## Phase 8: Logs Commands
- [ ] Implement `logs url` first.
- [ ] Implement `logs` plain output.
- [ ] Implement `logs --follow` via best available API source.
- [ ] Add `--output` file support.

## Phase 9: UX and Hardening
- [ ] Standardize error messages and non-zero exits.
- [ ] Improve help text and command examples.
- [ ] Add command alias support (`cmg` as alias path/symlink).
- [ ] Add smoke tests for core command flows.

## Phase 10: Distribution
- [ ] Add GoReleaser config (multi-OS/arch binaries + checksums).
- [ ] Add GitHub Actions release workflow.
- [ ] Add Homebrew tap automation.
- [ ] Add one-command installers:
  - `install.sh`
  - `install.ps1`

## Phase 11: MVP Acceptance
- [ ] Run E2E checks against a real Codemagic account.
- [ ] Verify install flow (`brew install ...`).
- [ ] Verify required user journeys:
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
