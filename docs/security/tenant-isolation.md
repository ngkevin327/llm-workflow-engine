# Tenant Data Isolation

## Overview

The workflow orchestrator enforces tenant boundaries at authentication, storage, and observability layers.

## Authentication

- Each tenant receives a unique API key validated by `TenantAuth` middleware.
- RBAC roles (`viewer`, `operator`, `admin`) scope administrative actions.

## Storage

- Workflow definitions and runs are keyed by `tenant_id` in Postgres.
- Redis checkpoint keys are prefixed with the tenant identifier.
- API key secrets are encrypted at rest via AES-GCM (`SecretStore`).

## Observability

- Logs include `tenant_id` with PII redaction on info-level messages.
- Traces propagate W3C `traceparent` headers without exposing tenant secrets.

## Operations

- Per-tenant concurrency quotas cap parallel workflow executions.
- Rate limits apply per tenant and reject chunked upload bypass attempts.
