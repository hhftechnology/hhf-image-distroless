# Adapted from the MIT-licensed 11notes/docker-distroless arch.dockerfile.
FROM alpine:3.23@sha256:469c9ea410b9215eaee7976ba6c0639039b444be8e5d638f7abbada189971eb2 AS distroless
ARG TARGETARCH
USER root
COPY apk-lock/ /locks/
RUN set -eux; \
    case "$TARGETARCH" in amd64) arch=x86_64 ;; arm64) arch=aarch64 ;; *) exit 1 ;; esac; \
    mkdir /packages; cd /packages; \
    while read -r digest filename; do \
      wget -q -O "$filename" "https://dl-cdn.alpinelinux.org/alpine/v3.23/main/$arch/$filename"; \
    done < "/locks/$TARGETARCH.sha256"; \
    sha256sum -c "/locks/$TARGETARCH.sha256"; \
    apk add --no-network /packages/*.apk; \
    mkdir -p /distroless/etc/ssl/certs /distroless/usr/share/ca-certificates \
      /distroless/usr/share/zoneinfo /distroless/run /distroless/tmp; \
    printf '%s\n' 'root:x:0:0:root:/root:/sbin/nologin' \
      'docker:x:1000:1000:docker:/:/sbin/nologin' > /distroless/etc/passwd; \
    printf '%s\n' 'root:x:0:root' 'docker:x:1000:docker' > /distroless/etc/group; \
    cp -R /usr/share/ca-certificates/. /distroless/usr/share/ca-certificates/; \
    cp -R /etc/ssl/certs/. /distroless/etc/ssl/certs/; \
    cp -R /usr/share/zoneinfo/. /distroless/usr/share/zoneinfo/; \
    mkdir -p /distroless/lib/apk/db; \
    cp -L /etc/os-release /distroless/etc/os-release; \
    awk 'BEGIN { RS=""; ORS="\n\n" } /(^|\n)P:(ca-certificates|ca-certificates-bundle|tzdata)\n/ {print}' /lib/apk/db/installed > /distroless/lib/apk/db/installed; \
    test "$(grep -c '^P:' /distroless/lib/apk/db/installed)" -eq 3; \
    chmod 1777 /distroless/tmp

FROM scratch
LABEL org.opencontainers.image.title="HHF Distroless" \
      org.opencontainers.image.description="Minimal CA, timezone, and identity filesystem; base for static applications" \
      org.opencontainers.image.vendor="HHF Technology"
COPY --from=distroless /distroless/ /
USER 1000:1000
