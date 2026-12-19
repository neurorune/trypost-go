#!/usr/bin/env bash
# Empty the TryPost post tables (and unused uploaded media) in the Docker
# Compose deployment. Channels, workspaces, labels and ideas are kept.
#
# Usage:
#   ./scripts/reset-posts.sh                 # confirm, rebuild, stop, reset, restart
#   ./scripts/reset-posts.sh --yes           # no prompt
#   ./scripts/reset-posts.sh --keep-media    # keep uploaded media rows/files
#   ./scripts/reset-posts.sh --no-build      # use the current image
#
# Extra arguments are passed to `trypost reset-posts`.
set -euo pipefail

usage() {
  cat <<'EOF'
Empty the TryPost post tables (and unused uploaded media) in the Docker
Compose deployment. Channels, workspaces, labels and ideas are kept.

Usage:
  ./scripts/reset-posts.sh                 # confirm, rebuild, stop, reset, restart
  ./scripts/reset-posts.sh --yes           # no prompt
  ./scripts/reset-posts.sh --keep-media    # keep uploaded media rows/files
  ./scripts/reset-posts.sh --no-build      # use the current image

Extra arguments are passed to `trypost reset-posts`.
EOF
}

cd "$(dirname "${BASH_SOURCE[0]}")/.."

if ! command -v docker >/dev/null 2>&1; then
  echo "docker is required" >&2
  exit 1
fi

if [[ ! -f compose.yaml ]]; then
  echo "compose.yaml not found; run this from the repository checkout" >&2
  exit 1
fi

build=1
args=()
for arg in "$@"; do
  case "$arg" in
    --no-build) build=0 ;;
    --help|-h)
      usage
      exit 0
      ;;
    *) args+=("$arg") ;;
  esac
done

if [[ "$build" -eq 1 ]]; then
  echo "Building the API image so the reset command is available..."
  docker compose build api
fi

# SQLite must have a single writer while rows are deleted and VACUUM runs.
restore() {
  local status=$?
  trap - EXIT
  docker compose up -d api >/dev/null 2>&1 || true
  exit "$status"
}
trap restore EXIT

docker compose stop api >/dev/null
docker compose run --rm --no-deps --entrypoint /usr/local/bin/trypost api \
  reset-posts ${args[@]+"${args[@]}"}
