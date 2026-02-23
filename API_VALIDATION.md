# Codemagic API Validation (Phase 1)

Date: 2026-02-23

## Scope
Validate the API contract needed for MVP commands:
- `apps list/get`
- `builds list/get/watch`
- `logs url/logs`

## Confirmed Authentication and Limits
From Codemagic v3 OpenAPI:
- Auth header: `x-auth-token: <token>`
- Rate limit: `5000` requests/hour
- Relevant headers: `ratelimit-limit`, `ratelimit-remaining`, `ratelimit-reset`

## Confirmed v3 Endpoints (usable for MVP)
Applications:
- `GET /api/v3/user/apps`
- `GET /api/v3/teams/{team_id}/apps`

Builds:
- `GET /api/v3/teams/{team_id}/builds`
- `GET /api/v3/teams/{team_id}/builds/{build_id}`
- `GET /api/v3/teams/{team_id}/builds/{build_id}/artifacts`

Related build endpoint:
- `POST /api/v3/builds/{build_id}/preview` (not required for MVP)

## Confirmed Build Status Enum (v3)
From `BuildStatus` schema:
- `finished`
- `building`
- `fetching`
- `publishing`
- `queued`
- `failed`
- `cancelled`
- `skipped`

Terminal status set for `builds watch`:
- `finished`, `failed`, `cancelled`, `skipped`

## Logs: Current State
Public v3 endpoints in current schema do not expose a direct build log endpoint.

Implication for MVP:
- `logs url` should use the best available URL from build/artifact payload when present.
- `logs --follow` should be implemented as status polling fallback unless a documented public log endpoint is confirmed.

## Legacy API Compatibility Note
Codemagic docs repository still references legacy endpoint style (for example):
- `GET https://api.codemagic.io/builds`

This suggests some legacy API paths may still be usable in the field. We should keep the client transport modular so we can:
- prefer v3 for apps/builds,
- optionally add legacy adapter only where v3 lacks required log capability.

## Data Model Notes for CLI
For MVP model layer:
- App: `id`, `name`, `icon_url`, `last_build_id`, `archived`
- Build: `id`, `app_id`, `status`, `workflow`, `index`, `created_at`, `started_at`, `finished_at`, branch/tag/commit fields
- Pagination params observed in v3: `page`, `page_size`

## Open Questions (to resolve during implementation)
- Whether any documented/public endpoint provides raw/stream logs for a build.
- Whether build payloads expose a stable `log_url` field in all plans/workflow types.
- Team discovery flow for user-friendly defaults (`/api/v3/user/teams`) and profile selection.

## Sources
- v3 OpenAPI schema: `https://codemagic.io/api/v3/schema/openapi.json`
- v3 schema UI: `https://codemagic.io/api/v3/schema`
- Codemagic docs repo (legacy REST example): `https://github.com/codemagic-ci-cd/codemagic-docs/blob/master/content/rest-api/builds.md`
