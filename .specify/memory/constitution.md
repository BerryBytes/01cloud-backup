<!--
Sync Impact Report
- Version change: template → 1.0.0 (initial ratification)
- Principles added: I–VI (all new)
- Sections added: Technology & Security Constraints, Development Workflow & Quality Gates, Governance
- Templates: .specify/templates/{plan,spec,tasks}-template.md reviewed — no changes required
- Follow-up TODOs: none
-->

# 01cloud-backup Constitution

## Core Principles

### I. Backups Are Never Silently Lost (NON-NEGOTIABLE)

01cloud-backup creates, restores, schedules and deletes Velero backups and CSI
volume snapshots for customer namespaces. Any change that touches these paths
MUST preserve data safety:

- Destructive operations (delete backup, delete PVC/Deployment/StatefulSet,
  overwrite on restore) MUST be explicit, scoped to a single namespace, and
  guarded (e.g. preserved backups cannot be deleted).
- Errors from Kubernetes, Velero or the database MUST be returned or logged
  with context — never discarded with `_ =` on a data path.
- Backup/restore state persisted in Postgres MUST stay consistent with the
  Velero objects it mirrors.

### II. Tests Accompany Every Change

- Every feature or bug fix MUST add or update automated tests (`go test ./...`).
- Kubernetes/Velero interactions are tested against fakes
  (controller-runtime `fake` client, client-go fakes) — never a live cluster
  in unit tests.
- `go build ./...`, `go vet ./...` and `go test ./...` MUST pass before merge.

### III. Stable Contracts

- The gRPC API in `pkg/proto` is a public contract: fields and RPCs are only
  added, never renumbered or removed without a MAJOR version bump and a
  documented migration.
- Velero CRD fields used by this service (Backup, Restore,
  DeleteBackupRequest; schedules are batch/v1 CronJobs, not Velero
  Schedules) MUST stay compatible with the Velero server versions running
  in target clusters; only set fields those servers understand.

### IV. Current, Secure Toolchain and Dependencies

- The Go version is the latest stable minor release (Go has no LTS; only the
  two newest minors receive security fixes). `go.mod`, `Dockerfile` and
  `README.md` MUST agree on it.
- `govulncheck` MUST report zero reachable vulnerabilities before a release.
  While govulncheck's source mode cannot load the Go 1.27 standard library,
  a `-mode=binary` scan of the Go-1.27-built `cmd/server` binary is accepted.
- Keep dependencies to a minimum; any new direct dependency needs a stated
  reason in the PR. When a dependency's `go.mod` uses `replace` directives
  that matter for correctness or security (e.g. Velero's kopia fork), mirror
  them here.

### V. Simple, Readable Go

- Code is formatted with `gofmt` and MUST NOT introduce new `golangci-lint`
  findings (v2 config in `.golangci.yml`; existing findings are tracked debt
  to be reduced, not grown). Code follows the existing layout: `cmd/server` (entry
  point), `internal/*` (private packages), `pkg/proto` (generated gRPC).
- Prefer small, explicit functions over clever abstractions; a junior
  developer should be able to follow a change without extra context.
- Thin interfaces wrap external clients (Velero, Kubernetes, DB) so they can be
  faked in tests.

### VI. Observable Operations

- Use structured logging via `logrus` with the namespace / backup name in
  context for every backup, restore and delete operation.
- Long-running operations report progress over the existing websocket/event
  channel rather than blocking callers.

## Technology & Security Constraints

- Stack: Go, gRPC/Protocol Buffers, Velero client (`velero.io/v1`),
  Kubernetes client-go / controller-runtime, CSI external-snapshotter
  (`snapshot.storage.k8s.io/v1`), Postgres via GORM.
- Configuration comes from environment variables (`.env.sample` documents
  them); secrets MUST NOT be committed, logged, or baked into images.
- The runtime container runs as a non-root user on a current Alpine base.

## Development Workflow & Quality Gates

- Commits follow Conventional Commits as enforced by `commitlint.config.cjs`
  (types: feat, fix, docs, style, refactor, perf, test, build, ci, chore,
  revert; header ≤ 72 chars, lowercase type/scope).
- Work happens on a feature branch; PRs into `main` require passing CI
  (pre-commit, lint, test workflows) and review.
- Features are specified with Spec Kit: `/speckit-specify` → `/speckit-plan` →
  `/speckit-tasks` → `/speckit-implement`. Plans MUST include a
  Constitution Check against the principles above.
- Dependency or Go upgrades MUST include before/after `govulncheck` results.

## Governance

- This constitution supersedes ad-hoc practices for this repository. Every PR
  and review verifies compliance; any deviation MUST be justified in the PR's
  Complexity Tracking.
- Amendments are made via PR updating this file, with a semantic version bump:
  MAJOR for removing/redefining a principle, MINOR for adding one, PATCH for
  clarifications.
- Runtime development guidance lives in `README.md` and `CONTRIBUTING.md`.

**Version**: 1.0.0 | **Ratified**: 2026-12-04 | **Last Amended**: 2026-12-04
