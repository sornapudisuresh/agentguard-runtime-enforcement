#!/usr/bin/env bash
set -euo pipefail

COMPOSE="docker compose -f ../docker-compose.yml"
services=(postgres opa temporal temporal-ui backend frontend)

echo "Waiting for services to become healthy..."

for service in "${services[@]}"; do
  printf "  %-14s " "${service}:"
  timeout=180
  while [ "$timeout" -gt 0 ]; do
    status=$($COMPOSE ps --format json "$service" 2>/dev/null | grep -o '"Health":"[^"]*"' | head -1 | cut -d'"' -f4)
    if [ "$status" = "healthy" ]; then
      echo "healthy"
      break
    fi
    sleep 2
    timeout=$((timeout - 2))
  done
  if [ "$timeout" -le 0 ]; then
    echo "timeout"
    exit 1
  fi
done

echo "All services are healthy."
