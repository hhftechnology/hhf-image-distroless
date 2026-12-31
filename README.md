# HHF Distroless — foundation pilot

Minimal scratch filesystem for statically linked applications. Includes user/group 1000:1000, TLS CA certificates, timezone data, and sticky /tmp. The selected Alpine package metadata and OS release identify the certificate and timezone components to vulnerability scanners; no APK executable or package installation capability is included. There is deliberately no shell, package manager or runnable default command. A consuming image must provide an executable entrypoint.

## Local build and test

```sh
docker build -t hhf-factory-pilot/distroless:phase1-base .
bash tests/smoke.sh hhf-factory-pilot/distroless:phase1-base
```

The test creates and cleans a disposable probe image and volume, runs the static Go probe against the original foundation image, tests non-root identity and CA/timezone data, rejects shell and package tools, and exercises read-only execution both without and with a writable /tmp mount. The upstream Dockerfile's CA/timezone/user staging is preserved, replacing Alpine edge with a pinned stable base and exact signed package hashes. No externally maintained helper image is required.

This pilot implements only the default base target on amd64/arm64. All other upstream specialized targets (including distroless:localhealth, ds, curl, node, noded, openssl, pnpm, git, tini, monolith and all other nondefault tool targets) are intentionally deferred until their own independently reviewed dependency and tests exist. Do not claim those variants are available. Local amd64 testing is separate from arm64 runtime checks; neither implies a production release. No image publication is part of this pilot.
