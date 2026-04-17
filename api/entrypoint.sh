#!/bin/sh
set -e

echo "🚀 Starting Phone Directory API..."
echo "✅ Database connection ready (handled by docker-compose healthcheck)"
echo "🎯 Starting API server on ${SERVER_PORT:-:8080}..."

exec "$@"