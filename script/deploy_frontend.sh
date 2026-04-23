#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SOURCE_DIR="${ROOT_DIR}/frontend/static"
TARGET_DIR="${1:-${ROOT_DIR}/frontend/dist}"

if [[ ! -d "${SOURCE_DIR}" ]]; then
  echo "frontend static directory not found: ${SOURCE_DIR}" >&2
  exit 1
fi

rm -rf "${TARGET_DIR}"
mkdir -p "${TARGET_DIR}"
cp -R "${SOURCE_DIR}/." "${TARGET_DIR}/"

cat <<EOF
Frontend static bundle exported to:
  ${TARGET_DIR}

Recommended deployment:
  1. Serve this directory from the web root.
  2. Keep /api/process and /api/healthz routed to the Go demo service.

Optional frontend-only debugging:
  python3 -m http.server 4173 -d "${TARGET_DIR}"

Note:
  The frontend is plain static HTML/CSS/JS. A standalone frontend project is optional,
  not required for normal backend or demo deployment.
EOF
