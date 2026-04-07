# About 01cloud-backup

## Project Overview

`01cloud-backup` is a production-ready gRPC microservice that simplifies Kubernetes backup and restore orchestration. Built for platform engineers and DevOps teams, it provides a clean, versioned API surface for backup automation without requiring direct coupling to Velero CLIs or Custom Resource Definitions.

## Mission

To make Kubernetes backup workflows programmatic, observable, and composable—enabling teams to build feature-rich backup platforms and control planes at any scale.

## Why It Exists

Velero is powerful but CLI-driven and stateless. Organizations building internal platforms, dashboards, or multi-tenant backup systems need:

- **A persistent API** — gRPC service with lifecycle state tracking
- **Metadata management** — store backup labels, settings, and restore hints in a queryable database
- **Real-time notifications** — stream status updates without polling
- **Reproducible workflows** — save and reuse backup and restore configurations
- **Clean abstraction** — let platform teams own backup logic while users work through familiar UIs

`01cloud-backup` fills that gap.

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│              gRPC Client / Control Plane                │
└────────────────────┬────────────────────────────────────┘
                     │
                     v
        ┌────────────────────────┐
        │  01cloud-backup Service│
        │    (gRPC Server)       │
        └────────────────────────┘
         /        |         \
        /         |          \
       v          v           v
    Velero    PostgreSQL   WebSocket
   CRDs      (metadata)    (status)
```

### Components

- **gRPC API Layer** — handles backup lifecycle requests (create, list, detail, preserve, restore, delete)
- **Velero Integration** — translates API calls into Velero Backup, Restore, and Schedule CRD operations
- **PostgreSQL Backend** — persists backup metadata, labels, settings, and environment snapshots
- **WebSocket Server** — publishes real-time status updates to connected clients
- **Kubernetes Client** — queries cluster state and manages Velero resources

## Core Features

### Backup Lifecycle Management
- **Create** — initiate a new Velero-backed backup for a namespace or resource scope
- **List** — retrieve all backups with optional label and status filtering
- **Detail** — fetch comprehensive metadata including included resources and logs
- **Preserve** — mark backups to prevent automatic cleanup by retention policies
- **Restore** — trigger a restore from a named backup, with environment and add-on state replay
- **Delete** — remove a backup and associated metadata

### Settings & Scheduling
- Save and reuse backup configurations per namespace
- Define cron-based backup schedules
- Persistent backup labels and metadata for retrieval and cost attribution

### Real-Time Notifications
- WebSocket-based status streaming for zero-polling backup workflows
- Subscribe to backup and restore events as they occur

### Restore Fidelity
- Capture environment snapshots at backup time to replay during restore
- Optionally restore application state alongside cluster workloads

## Target Users

- **Platform Engineers** building internal backup systems
- **DevOps Teams** automating Kubernetes backup workflows
- **SaaS Providers** offering backup-as-a-service to customers
- **Enterprise IT** managing backup compliance and retention policies

## Technology Stack

- **Language** — Go 1.20+
- **API Protocol** — gRPC + Protocol Buffers
- **Database** — PostgreSQL
- **Kubernetes Integration** — client-go, Velero CRDs
- **Container Runtime** — Docker / OCI

## Deployment Model

Runs as a deployment or statefulset in your Kubernetes cluster. Communicates with Velero through the same cluster, requiring:
- Service account with permissions to read/write Velero CRDs
- Access to PostgreSQL (internal or external)
- Optional: WebSocket endpoint for status notifications

## Open Source

This project is licensed under the [Apache License 2.0](LICENSE). Contributions are welcome via pull requests. See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) for community standards.

## Getting Started

For setup and usage instructions, refer to [README.md](README.md).  
For development contribution details, see [CONTRIBUTING.md](CONTRIBUTING.md).  
For security concerns, see [SECURITY.md](SECURITY.md).
