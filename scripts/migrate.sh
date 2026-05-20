#!/bin/bash
set -e

if [ -z "$DATABASE_URL" ]; then
  echo "DATABASE_URL is not set"
  exit 1
fi

case "$1" in
  up)
    migrate -path ./migrations -database "$DATABASE_URL" up
    ;;
  down)
    migrate -path ./migrations -database "$DATABASE_URL" down 1
    ;;
  *)
    echo "Usage: $0 [up|down]"
    exit 1
    ;;
esac
