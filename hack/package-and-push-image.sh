#!/usr/bin/env bash
set -euo pipefail

IMAGE_REPOSITORY="docker.io/ravan/elemental-lifecycle-manager"
CONTAINER_TOOL="${CONTAINER_TOOL:-docker}"
PLATFORM="${PLATFORM:-linux/amd64}"

usage() {
  cat <<EOF
Usage: $(basename "$0") [tag]

Build and push ${IMAGE_REPOSITORY} to Docker Hub.

Arguments:
  tag    Optional image tag. Defaults to the current short git commit SHA.

Environment:
  CONTAINER_TOOL    Container tool to use through make. Defaults to docker.
  PLATFORM          Image platform to build. Defaults to linux/amd64.
EOF
}

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" ]]; then
  usage
  exit 0
fi

if [[ "$#" -gt 1 ]]; then
  usage >&2
  exit 2
fi

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -- "${SCRIPT_DIR}/.." && pwd)"

cd "${REPO_ROOT}"

TAG="${1:-$(git rev-parse --short HEAD)}"
IMAGE="${IMAGE_REPOSITORY}:${TAG}"

echo "Building ${IMAGE}"
make docker-build IMG="${IMAGE}" CONTAINER_TOOL="${CONTAINER_TOOL}" PLATFORM="${PLATFORM}"

echo "Pushing ${IMAGE}"
make docker-push IMG="${IMAGE}" CONTAINER_TOOL="${CONTAINER_TOOL}"

echo "Pushed ${IMAGE}"
