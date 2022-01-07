#!/usr/bin/env bash
set -euo pipefail

# Bootstrap local Temporal for workflow development.
TEMPORAL_VERSION="${TEMPORAL_VERSION:-1.22.0}"
CONTAINER_NAME="${CONTAINER_NAME:-temporal-dev}"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
  echo "Temporal dev container already running: ${CONTAINER_NAME}"
  exit 0
fi

echo "Starting Temporal auto-setup ${TEMPORAL_VERSION}..."
docker run -d --rm \
  --name "${CONTAINER_NAME}" \
  -p 7233:7233 \
  -p 8233:8233 \
  "temporalio/auto-setup:${TEMPORAL_VERSION}"

echo "Temporal UI: http://localhost:8233"
echo "gRPC: localhost:7233"
