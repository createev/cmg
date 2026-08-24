# cmg MVP task

Updated: 2026-08-24

## Objective

Finish `cmg` as a reliable CLI for humans and local coding agents that debug
Codemagic CI/CD:

1. Find a recent or failed build.
2. Inspect its status and metadata.
3. Read the available logs.
4. Start, retry, or cancel a build.
5. Wait for a deterministic terminal result.

This is not a task to wrap the entire Codemagic API.

## Public interface

Keep the existing command structure:

```text
auth login|status|logout
apps list|get
builds list|get|watch
logs <build_id>
logs url <build_id>
```

Add only:

```text
builds run
builds retry <build_id>
builds cancel <build_id>
```

Do not move `logs`, rename `watch`, or otherwise redesign existing commands.
`--team` remains accepted as an override but becomes optional where possible.

## Required behavior

### Authentication

- Preserve token priority: flag, `CODEMAGIC_TOKEN`, active profile.
- Make `auth status` validate the token through `GET /api/v3/user`.

### Team resolution

Only team-scoped list operations require a team ID at the API layer.

Resolution priority:

1. `--team`.
2. `CODEMAGIC_TEAM_ID`.
3. Default team stored in the active profile.
4. The only team returned by `GET /api/v3/user/teams`.

If several teams are available and no default is configured, return an actionable
error. `builds get`, `builds watch`, `logs`, `retry`, and `cancel` must not require a
team.

### Output for agents

- Support `--json` consistently for non-raw commands.
- Write machine-readable data to stdout and progress/errors to stderr.
- Write raw logs to stdout or the requested output file.
- Keep exit codes deterministic: `0` success, `1` generic/failed build, `2` auth,
  `3` not found, `4` timeout.
- Do not prompt when all required arguments are supplied explicitly.

## API contract

Current v3 schema:
`https://codemagic.io/api/v3/schema/openapi.json`

Use these v3 endpoints:

```text
GET /api/v3/user
GET /api/v3/user/teams
GET /api/v3/user/apps
GET /api/v3/teams/{team_id}/apps
GET /api/v3/teams/{team_id}/builds
GET /api/v3/builds/{build_id}
```

Important corrections to the current implementation:

- A single build is `/api/v3/builds/{build_id}`, not a team-scoped path.
- Build lists use `cursor` and `page_size`; app lists use `page` and `page_size`.
- Current responses wrap objects and lists in `data`.
- Build artifacts are embedded in build responses; the current separate team build
  artifacts path does not exist.
- Current statuses include `initializing`, `preparing`, `testing`, `finishing`, and
  terminal `timeout`.
- The API spelling is `canceled`. Accept `cancelled` as CLI input if desired, but send
  `canceled` over the wire and preserve API values in JSON.

Log discovery must prefer artifact types `log`, `logcat`, `flutter_drive_log`,
`ios_simulator_log`, and `xcodebuild_log`. There is no documented public v3 real-time
log stream. Preserve `logs --follow`, but document it as status polling followed by a
log download.

The current v3 schema does not provide build start or cancel. Isolate the documented
legacy operations behind a separate build-control adapter:

```text
POST https://api.codemagic.io/builds
POST https://api.codemagic.io/builds/{build_id}/cancel
```

`builds retry` fetches the previous build and reconstructs a start request using only
available app, workflow, branch/tag, and label data. Secret environment overrides
cannot be recovered. If retry would materially differ, fail clearly instead of
guessing. Support `--dry-run` for the reconstructed request.

## Work

### 1. Repair existing commands

- [ ] Update the single-build endpoint and response models.
- [ ] Remove unnecessary team requirements from build-scoped commands.
- [ ] Read log artifacts from build responses.
- [ ] Implement cursor pagination for builds.
- [ ] Correct status filters and terminal-state handling.
- [ ] Validate tokens server-side.
- [ ] Add automatic team resolution.
- [ ] Add contract tests using current v3 paths and response envelopes.
- [ ] Make JSON and stdout/stderr behavior consistent.

### 2. Add build control

- [ ] Implement the isolated legacy build-control client.
- [ ] Implement `builds run` with app, workflow, branch/tag, labels, and optional wait.
- [ ] Implement `builds retry`, including `--dry-run` and optional wait.
- [ ] Implement `builds cancel`.
- [ ] Return affected build IDs in stable text and JSON forms.
- [ ] Add mocked contract tests for run, retry, and cancel.

### 3. Verify and release

- [ ] Run the complete flow against a real Codemagic account.
- [ ] Add CI checks on pull requests and main.
- [ ] Publish a tagged release with checksums.
- [ ] Create and verify the Homebrew tap.
- [ ] Verify the Unix, PowerShell, and Homebrew installers from clean environments.

## Acceptance criteria

The MVP is accepted only when all of the following pass against a real Codemagic
account:

- [ ] `auth status` accepts a valid token and rejects an invalid token.
- [ ] Team auto-resolution works for a single team and reports ambiguity for several.
- [ ] `apps list/get` work for the supported personal and team cases.
- [ ] `builds list` returns current builds and applies app/status filters correctly.
- [ ] `builds get <id>` works without `--team` and preserves the complete useful model.
- [ ] `builds watch <id>` reaches every terminal status, returns the documented exit
  code, and works without `--team`.
- [ ] `logs <id>` finds and downloads a real log artifact without `--team`.
- [ ] `logs --follow` behaves exactly as documented and times out deterministically.
- [ ] `builds run` starts a build and returns its new build ID.
- [ ] `builds retry` reconstructs a safe build or refuses with an actionable error.
- [ ] `builds cancel` cancels an active build and handles an already-terminal build.
- [ ] The full agent flow passes: list -> get/logs -> retry -> watch.
- [ ] JSON is parseable and contains no progress text; progress/errors use stderr.
- [ ] Automated contract tests pass.
- [ ] A published release installs successfully through all supported installers.

## Out of scope

Build steps/actions, remote SSH/VNC access, first-class artifact commands, previews,
tester groups, OTA, variable groups, team administration, billing, and subscriptions
are deferred until there is a demonstrated agent-debugging need.

