#!/usr/bin/env bash
set -euo pipefail

source .env
(
  cd sql/schema
  goose postgres $DB_URL "$1"
)
