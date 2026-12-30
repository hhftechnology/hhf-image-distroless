# Target-level dependency boundaries and bootstrap

Reference: 11notes/docker-util commit `24c385914db8c1d8e049ec88806d3ce0d2a95464`; its `arch.dockerfile` standalone scripts target is built from Alpine, but `bin.dockerfile` pulls distroless:upx, strip, file, pv, curl, jq, unrar, and ds, then adds those scripts. The default Go image pulls util:bin. Distroless:ds uses that Go image, and distroless:unrar directly pulls util:bin. This creates both a Go/tool/util cycle and a direct unrar/util cycle at target level. A blind import would require trusted prebuilt third-party images indefinitely.

Phase 1 deliberately has a DAG:
- official Alpine stable OCI + signed hash-locked CA and tzdata APKs -> HHF distroless default -> statically linked application runtimes;
- official Go Alpine OCI + signed hash-locked Git closure -> HHF Go -> application build stages;
- official Go Alpine immutable OCI -> independent test probe only; no helper dependency in default distroless or Go.
- util:bin and every specialized tool remain out of scope. Both base images require no internal bootstrap seed and do not consume any 11notes runtime image.

Future targets need independent pinned licensed upstream source, build/test contract, and per-target DAG. For upx, strip, file, pv, curl and jq, prefer audited package/source building without util:bin. For unrar, first review its separate redistribution restrictions. For ds and localhealth (which point at 11notes/go-ds and go-localhealth) and any other custom upstream helper lacking explicit verified license, do not copy code or binaries; independently implement only the minimal necessary behavior and document tests, or choose an explicitly licensed alternative. Rust, node/noded, pnpm and other toolchain stages must be evaluated individually. Never bootstrap via mutable or unreviewed third-party artifacts.

The target graph can only move from reference to enabled when its dependencies are reviewed and built without a cycle. Original workflow/recipe text is preserved for parity study under docs/baseline, not executed.
