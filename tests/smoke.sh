#!/bin/sh
set -eu
image=${1:?usage: smoke.sh IMAGE}
cd "$(dirname "$0")"
test "$(docker image inspect "$image" --format '{{.Config.User}}')" = "1000:1000"
test -z "$(docker image inspect "$image" --format '{{if .Config.Entrypoint}}{{json .Config.Entrypoint}}{{end}}')"
probe="hhf-distroless-smoke:local-$$"
volume="hhf-distroless-smoke-$$"
cleanup() {
  docker volume rm "$volume" >/dev/null 2>&1 || true
  docker image rm "$probe" >/dev/null 2>&1 || true
}
trap cleanup EXIT
docker build --network=none -t "$probe" -f probe.Dockerfile .
docker volume create "$volume" >/dev/null
docker run --rm --network none --cap-drop ALL --security-opt no-new-privileges \
  --mount "type=volume,source=$volume,target=/probe-out" "$probe" \
  sh -ec 'cp /probe.bin /probe-out/probe; chmod 0555 /probe-out/probe'
docker run --rm --network none --read-only --cap-drop ALL --security-opt no-new-privileges \
  --mount "type=volume,source=$volume,target=/probe-out,readonly" --entrypoint /probe-out/probe "$image"
docker run --rm --network none --read-only --cap-drop ALL --security-opt no-new-privileges \
  --mount "type=volume,source=$volume,target=/probe-out,readonly" --entrypoint /probe-out/probe \
  --tmpfs /tmp:rw,noexec,nodev,nosuid,mode=1777 "$image" writable-tmp
