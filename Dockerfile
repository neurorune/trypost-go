# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS build

WORKDIR /src

# Dependencies first so source edits do not invalidate the module cache.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# The source offer served at /source is built from this same checkout, so it
# always matches the binary (AGPL section 13). .env and data files are already
# excluded by .dockerignore.
RUN mkdir -p /out && tar -czf /out/source.tar.gz --exclude=./data --exclude=./.git .

ARG VERSION=dev
ENV CGO_ENABLED=0 GOOS=linux
RUN go build -trimpath \
    -ldflags "-s -w -X main.version=${VERSION}" \
    -o /out/trypost ./cmd/trypost

FROM alpine:3.22

RUN addgroup -S trypost && adduser -S -G trypost -h /data trypost \
    && mkdir -p /data && chown trypost:trypost /data

COPY --from=build /out/trypost /usr/local/bin/trypost
COPY --from=build /out/source.tar.gz /usr/share/trypost/source.tar.gz

USER trypost
WORKDIR /data

ENV TRYPOST_ADDR=:8080 \
    TRYPOST_DB=sqlite \
    TRYPOST_DATABASE_URL="file:/data/trypost.db?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)" \
    TRYPOST_MEDIA_DIR=/data/media

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1

ENTRYPOINT ["/usr/local/bin/trypost"]
CMD ["serve"]
