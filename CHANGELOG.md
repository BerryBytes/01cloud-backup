# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Open-source community files and governance documentation.
- `KUBECONFIG_BASE_DIR` (default `/data/config`): kubeconfig paths in gRPC requests must be inside it.

### Fixed
- Environment backup directories and files are created with `0750`/`0640` instead of no permissions at all, so the service no longer needs to run as root to use them.
- Namespaces used for backup file paths are validated as Kubernetes namespace names, blocking path traversal.
- `DB_BACKUP_PATH` without a trailing slash no longer produces paths like `.../databasemy-namespace`.
- The backup file was opened twice and one handle was never closed.

## [1.0.0] - 2026-03-30

### Added
- Initial public release of 01cloud-backup.
- gRPC API for backup lifecycle management.
- Velero-based Kubernetes backup integration.
- Backup settings and label management support.

[Unreleased]: https://github.com/berrybytes/01cloud-backup/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/berrybytes/01cloud-backup/releases/tag/v1.0.0
