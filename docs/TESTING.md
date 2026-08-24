# MVP test strategy

The MVP is developed test-first. The default suite is intentionally expected to fail
until the implementation satisfies the contract in [MVP.md](MVP.md).

## Test layers

| Layer | Command | Purpose |
| --- | --- | --- |
| Unit and mocked contract | `go test ./...` | Fast, deterministic API, CLI, config, output, and release contract checks. |
| Race detection | `go test -race ./...` | Detect unsafe shared state in polling and command execution. |
| Live Codemagic read flow | `go test -tags=e2e ./internal/cli` | Validate auth, apps, builds, and logs against a real account. |
| Live Codemagic control flow | `CMG_E2E_ALLOW_MUTATION=1 go test -tags=e2e ./internal/cli` | Start, cancel, retry, watch, and download logs for real builds. |
| Published installer smoke | `go test -tags=release_e2e .` | Install a published tag in a clean temporary directory and run both binaries. |

The mocked contract follows the current
[Codemagic v3 schema](https://codemagic.io/api/v3/schema) for reads and the documented
[build-control API](https://docs.codemagic.io/rest-api/builds/) for `POST /builds` and
`POST /builds/{id}/cancel`.

## Acceptance coverage

| MVP acceptance criterion | Automated coverage |
| --- | --- |
| Valid and invalid `auth status` | `TestAuthStatusValidatesTokenAgainstUserEndpoint`, `TestAuthStatusRejectsInvalidTokenWithAuthExitCode` |
| Token source priority | `TestResolveTokenPriority`, `TestResolveTokenFallsBackToActiveProfile` |
| Team source priority, single-team discovery, ambiguity | `TestBuildListTeamResolutionPriority`, `TestBuildListAutoResolvesOnlyTeam`, `TestBuildListReportsAmbiguousTeams` |
| Personal and team apps | `TestAppsListAndGetUseCurrentV3Envelopes` |
| Build list filters, v3 envelope, cursor contract | `TestListBuildsPathAndFilters`, `TestBuildsListUsesCursorContractAndPreservesAPIStatus` |
| Teamless build get and useful model preservation | `TestGetBuild`, `TestGetBuildPreservesUsefulV3Model`, `TestBuildScopedCommandsDoNotRequireTeam` |
| Every terminal build status and deterministic exit codes | `TestIsTerminalBuildStatus`, `TestBuildWatchTerminalStatusesAndExitCodes`, `TestBuildWatchPollingDeadlineUsesTimeoutExitCode` |
| Embedded log discovery and supported artifact types | `TestGetBuildLogURLUsesEmbeddedSupportedArtifactTypes`, `TestGetBuildLogURLPrefersArtifactTypeOverFilenameGuess` |
| Raw logs, output file, follow, timeout | `TestLogsWritesRawContentToStdout`, `TestLogsOutputFileDoesNotDuplicateRawContentOnStdout`, `TestLogsFollowPollsThenDownloadsWithProgressOnStderr`, `TestLogsFollowDeadlineUsesTimeoutExitCode` |
| Build run payload, refs, labels, optional wait | `TestBuildsRunSendsDocumentedLegacyRequest`, `TestBuildsRunSupportsTagRef`, `TestBuildsRunValidatesRequiredAndExclusiveRefsBeforeRequest`, `TestBuildsRunWaitPollsV3AndReturnsFinalJSON` |
| Safe retry and dry-run | `TestBuildsRetryDryRunReconstructsWithoutMutation`, `TestBuildsRetryFetchesV3ThenStartsLegacyBuild`, `TestBuildsRetryRefusesUnsafeReconstruction` |
| Cancel and already-terminal response | `TestBuildsCancelUsesLegacyEndpointAndHandlesAlreadyTerminal` |
| Stable auth/not-found/generic/timeout codes | `TestResolveExitCode`, `TestBuildControlMapsAPIErrorsToStableExitCodes`, watch/follow timeout tests |
| Parseable JSON and stdout/stderr separation | JSON assertions throughout CLI tests, especially `TestBuildWatchJSONKeepsProgressOffStdout` and logs tests |
| Full list -> get/logs -> retry -> watch flow | `TestCompleteAgentDebugFlow` |
| Pull-request CI, release metadata, checksums, installers | root package release contract tests |
| Real account acceptance | `TestLiveMVPReadFlow`, `TestLiveMVPBuildControlFlow` |
| Published clean install | `TestPublishedInstallerFromCleanDirectory` |

## Live test configuration

Read-only live tests require:

```text
CODEMAGIC_TOKEN
CODEMAGIC_TEAM_ID
CMG_E2E_BUILD_ID
```

The mutation test additionally requires:

```text
CMG_E2E_ALLOW_MUTATION=1
CMG_E2E_APP_ID
CMG_E2E_WORKFLOW_ID
CMG_E2E_BRANCH
```

It starts real Codemagic builds and cancels one of them. Use a dedicated test app and
workflow with no publishing side effects.

Published installer smoke tests require `CMG_E2E_VERSION` set to an existing tag.
Run them on Linux, macOS, and Windows. Homebrew installation must also be verified on
macOS after the tap formula is published.

