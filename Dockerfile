# syntax=docker/dockerfile:1

# Keep in sync with go.mod.
FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS build

WORKDIR /src

COPY go.mod go.sum ./
COPY cmd ./cmd
COPY internal ./internal

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /telesfor ./cmd/telesfor

FROM alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e

LABEL org.opencontainers.image.title="telesfor" \
      org.opencontainers.image.description="A virtual TV tuner for Plex: live TV from streaming providers as an HDHomeRun network tuner." \
      org.opencontainers.image.source="https://github.com/combor/telesfor" \
      org.opencontainers.image.licenses="BSD-3-Clause"

# /data keeps the sign-ins to providers. Mount a volume there to keep them
# when the container is replaced.
RUN apk add --no-cache ffmpeg && install -d -o 65532 -g 65532 -m 700 /data
ENV TELESFOR_DATA=/data
VOLUME /data

COPY --from=build /telesfor /usr/local/bin/telesfor
COPY LICENSE /usr/share/licenses/telesfor/LICENSE

EXPOSE 5004

HEALTHCHECK --interval=30s --timeout=10s --start-period=30s --start-interval=2s \
    CMD ["/usr/local/bin/telesfor", "-healthcheck"]

USER 65532:65532
ENTRYPOINT ["/usr/local/bin/telesfor"]
