# Upstream reference snapshot — non-executable

Source: 11notes/docker-distroless commit `10f46b29bda414da20e5aecfad0f47d62ebb656f`, under the MIT license in ../../LICENSE. These exact Dockerfiles, workflow YAML and metadata were copied as inert text for comparison and future stage parity, not execution; the SHA256SUMS authenticates byte preservation. They may contain upstream references, mutable branches, helper calls and registry writes; none is active in HHF.

The Phase 1 default root filesystem preserves the upstream default stage, using fixed digest/pinned APK checks and a genuinely non-runnable base. The separate HHF factory replaces upstream build/update orchestration. All 41 specialized tool targets plus the demonstration build Dockerfile are deferred. Every named recipe/workflow here is inventory/reference only; it is not an available HHF runtime image. 
