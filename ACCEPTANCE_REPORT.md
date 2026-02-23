# MVP Acceptance Report

Date: 2026-02-23

## Completed Locally
- `go test ./...` passes.
- CLI command tree is available for:
  - `auth`
  - `apps`
  - `builds`
  - `logs`
- Alias binary entrypoint (`cmg`) works.
- Exit-code plumbing is active in CLI runner (`cmd/codemagic/main.go`, `cmd/cmg/main.go`).
- `auth status` returns an error when unauthenticated (expected in this environment).

## Deferred (Needs Real Environment)
- Validate against real Codemagic account/token.
- Verify live API behavior for:
  - `apps list/get`
  - `builds list/get/watch`
  - `logs url/logs --follow`
- Verify distribution install flow with published artifacts:
  - `brew install <org>/tap/codemagic`
  - `install.sh`
  - `install.ps1`

## Notes
- Current logs implementation uses artifact-based log URL discovery and polling fallback for `--follow`.
- A direct public v3 log-stream endpoint was not confirmed during Phase 1 validation.
