# syntax=docker/dockerfile:1
FROM golang:1.26-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/emby-next ./cmd/emby-next

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata wget \
    && adduser -D -u 1000 emby \
    && mkdir -p /data && chown -R emby:emby /data
COPY --from=build /out/emby-next /usr/local/bin/emby-next
USER emby
WORKDIR /data
EXPOSE 8097
ENV EMBYNEXT_ADDR=:8097 \
    EMBYNEXT_DATA_DIR=/data \
    EMBYNEXT_MEM_LIMIT_MB=256 \
    GOMEMLIMIT=256MiB
VOLUME ["/data"]
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8097/System/Ping >/dev/null || exit 1
ENTRYPOINT ["/usr/local/bin/emby-next"]
CMD ["serve"]
