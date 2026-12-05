# syntax=docker/dockerfile:1.7
FROM golang:1.26.11-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -buildvcs=false \
      -ldflags="-s -w" -o /backup-agent .

# postgres:16-alpine menyediakan pg_dump, pg_restore, dan psql dengan versi
# yang cocok untuk server PostgreSQL 16.
FROM postgres:16-alpine
COPY --from=build /backup-agent /backup-agent
ENV BACKUP_ADDR=:8080 \
    BACKUP_DIR=/var/backups/tka \
    MEDIA_DIR=/data/media \
    PROJECT_DIR=/project
EXPOSE 8080
ENTRYPOINT ["/backup-agent"]
