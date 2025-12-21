# vod-lab
An experimental video-on-demand platform built to understand media pipelines, object storage, and streaming workflows.

## Local infrastructure (Docker Compose)

This repo includes a `docker-compose.yml` that runs Postgres, Redis, and MinIO on a single Docker network named `vod-net`.

### Start

1) Create a local env file:

```bash
cp .env.example .env
```

2) Start services:

```bash
docker compose --env-file .env up -d
```

Note: `vod-minio-init` runs once to create the bucket and then exits (this is expected).

### Stop

```bash
docker compose --env-file .env down
```

To also delete persisted data (named volumes):

```bash
docker compose --env-file .env down -v
```

### MinIO access

- **Console**: `http://localhost:9001`
- **S3 endpoint**: `http://localhost:9000`
- **Credentials**: `MINIO_ROOT_USER` / `MINIO_ROOT_PASSWORD` from `.env`
- **Bucket**: `MINIO_BUCKET` (auto-created on startup by the `minio/mc` init container)

## Go services (no routes yet)

Both binaries load typed config from env:

- `SERVICE_NAME` (`api` or `worker`)
- `HTTP_PORT` (default: `8080`)
- `POSTGRES_DSN` (required)
- `REDIS_ADDR` (required)
- `MINIO_ENDPOINT` (required)
- `MINIO_ACCESS_KEY` / `MINIO_SECRET_KEY` (required; will also accept `MINIO_ROOT_USER` / `MINIO_ROOT_PASSWORD`)
- `MINIO_BUCKET` (default: `vod`)

Convenience targets (will also read `.env` if present):

```bash
make api
```

```bash
make worker
```
