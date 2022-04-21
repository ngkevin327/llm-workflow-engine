# Workflow lifecycle API

## Submit workflow

`POST /api/v1/workflows`

Creates a new workflow definition from a DAG payload.

### Request

```json
{
  "name": "example",
  "nodes": [{"id": "a", "type": "tool"}],
  "edges": []
}
```

### Response `201 Created`

```json
{
  "id": "uuid",
  "name": "example"
}
```

## List workflows

`GET /api/v1/workflows?limit=20&cursor=<token>`

Returns a cursor-paginated list of workflow definitions.

## Terminal webhooks

When a run reaches `succeeded`, `failed`, or `canceled`, the orchestrator
POSTs a JSON payload to configured subscriber URLs.

## Authentication

Pass tenant API key via `X-API-Key` header. Rate limits apply per tenant.

## RBAC

| Role     | Permissions                          |
|----------|--------------------------------------|
| viewer   | read workflows and run status        |
| operator | submit workflows, cancel runs        |
| admin    | manage tenants, keys, and webhooks   |
