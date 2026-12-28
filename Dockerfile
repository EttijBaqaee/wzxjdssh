ARG GO_IMAGE=golang:1.27.3-alpine@sha256:d200d2dd76b03a99b52651fd1325aff7dcd35422c35c01bac56571b0507f3deb
FROM ${GO_IMAGE} AS dependencies
WORKDIR /src
ENV GOPROXY=https://goproxy.cn,direct
COPY go.mod go.sum ./
RUN go mod download all && go mod verify

# Keep static files in a reusable layer independent of application builds.
FROM ${GO_IMAGE} AS assets
COPY configs/wzxjdssh.conf /rootfs/etc/wzxjdssh/config
COPY LICENSE THIRD-PARTY-NOTICES.txt /notices/
RUN mkdir -p /rootfs/etc/ssl/certs /rootfs/licenses /rootfs/data /rootfs/var/lib/wzxjdssh && \
    chmod 0700 /rootfs/data /rootfs/var/lib/wzxjdssh && \
    chown 65532:65532 /rootfs/data /rootfs/var/lib/wzxjdssh && \
    cp /etc/ssl/certs/ca-certificates.crt /rootfs/etc/ssl/certs/ && \
    for f in LICENSE THIRD-PARTY-NOTICES.txt; do \
        gzip -9c < "/notices/$f" > "/rootfs/licenses/$f.gz" && \
        gzip -dc "/rootfs/licenses/$f.gz" | cmp - "/notices/$f" || exit 1; \
    done

FROM dependencies AS source
COPY *.go ./
COPY web/ ./web/
COPY geodata/cn-divisions.json ./geodata/cn-divisions.json

FROM source AS builder
ARG VERSION=2.5.0
ARG VCS_REF=unknown
ARG BUILD_NUMBER=0
ARG BUILD_TIME=unknown
RUN --mount=type=cache,target=/root/.cache/go-build go mod verify && CGO_ENABLED=0 go build -mod=readonly -buildvcs=false -trimpath -ldflags="-s -w -buildid= -X main.version=${VERSION} -X main.buildNumber=${BUILD_NUMBER} -X main.buildRevision=${VCS_REF} -X main.buildTime=${BUILD_TIME}" -o /wzxjdssh .

FROM scratch AS runtime
ARG VERSION=2.5.0
ARG VCS_REF=unknown
ARG BUILD_NUMBER=0
ARG BUILD_TIME=unknown
LABEL io.wzxjdssh.build.number="${BUILD_NUMBER}" io.wzxjdssh.build.time="${BUILD_TIME}"
LABEL org.opencontainers.image.revision="${VCS_REF}"
LABEL org.opencontainers.image.title="wzxjdssh" org.opencontainers.image.version="${VERSION}" org.opencontainers.image.licenses="AGPL-3.0-only" org.opencontainers.image.source="https://github.com/EttijBaqaee/wzxjdssh" org.opencontainers.image.description="SSH transport honeypot with delayed authentication, SQLite records and Web UI"
COPY --from=assets /rootfs/ /
COPY --from=builder /wzxjdssh /wzxjdssh
ENV WZXJDSSH_CONFIG=/etc/wzxjdssh/config
ENV SQLITE_TMPDIR=/var/lib/wzxjdssh
USER 65532:65532
VOLUME ["/data", "/var/lib/wzxjdssh"]
EXPOSE 2222/tcp 2223/tcp
STOPSIGNAL SIGTERM
HEALTHCHECK --interval=30s --timeout=3s --start-period=300s --retries=3 CMD ["/wzxjdssh", "-health"]
ENTRYPOINT ["/wzxjdssh"]
