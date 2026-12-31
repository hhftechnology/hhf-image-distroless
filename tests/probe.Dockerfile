FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa
WORKDIR /probe
COPY probe.go probe_test.go .
RUN --network=none CGO_ENABLED=0 GOTOOLCHAIN=local go test -count=1 probe.go probe_test.go
RUN --network=none CGO_ENABLED=0 GOTOOLCHAIN=local go build -trimpath -o /probe.bin probe.go
