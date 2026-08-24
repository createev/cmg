# cmg

`cmg` is a small command-line client for inspecting and debugging Codemagic CI/CD
builds. It is designed for both humans and local coding agents.

The primary binary is `codemagic`; `cmg` is the short equivalent.

> Status: pre-release. The existing monitoring commands are implemented, but the
> client is being updated to the current Codemagic API before its first release.

## Build from source

Go 1.25.6 or newer is required.

```bash
git clone https://github.com/createev/cmg.git
cd cmg
go build -o ./bin/cmg ./cmd/cmg
./bin/cmg --help
```

Published installers and Homebrew installation will be documented after the first
release is verified.

## Authentication

Create a Codemagic API token and save it in the default profile:

```bash
cmg auth login --token <token>
cmg auth status
```

You can also provide the token without saving it:

```bash
export CODEMAGIC_TOKEN=<token>
cmg apps list
```

Named profiles are supported:

```bash
cmg auth login --profile work --token <token>
cmg --profile work apps list
```

## Applications

List personal applications:

```bash
cmg apps list
cmg apps list --limit 20 --json
```

List applications belonging to a team:

```bash
cmg apps list --team <team_id>
cmg apps get <app_id> --team <team_id> --json
```

## Builds

List builds:

```bash
cmg builds list --team <team_id>
cmg builds list --team <team_id> --app <app_id> --status failed --limit 10
```

Inspect or watch a build:

```bash
cmg builds get <build_id> --team <team_id> --json
cmg builds watch <build_id> --team <team_id> --timeout 30m
```

The team requirement for build-scoped commands is temporary. Before the first
release, `builds get`, `builds watch`, and `logs` will work using only a build ID.

## Logs

Download the available build log artifact:

```bash
cmg logs <build_id> --team <team_id>
cmg logs <build_id> --team <team_id> --output build.log
cmg logs url <build_id> --team <team_id>
```

`--follow` currently polls until the build finishes and then downloads the log. It is
not a real-time log stream.

## Output and exit codes

Use `--json` for machine-readable output where supported:

```bash
cmg --json builds list --team <team_id>
```

Exit codes:

- `0` — success
- `1` — generic error or unsuccessful watched build
- `2` — authentication or authorization error
- `3` — not found
- `4` — watch/follow timeout

## Planned for the first MVP release

The current command structure will remain intact. The first release adds only the
build-control operations needed for CI/CD debugging:

```text
cmg builds run ...
cmg builds retry <build_id>
cmg builds cancel <build_id>
```

Implementation scope and acceptance criteria are tracked in
[docs/MVP.md](docs/MVP.md).

