# Paste Bin Go Clone

A pastebin backend service written in Go, following clean architecture principles.

## Overview

elevator-go exposes a REST API for creating and managing pastes stored in S3-compatible object storage. Paste codes are pre-generated and pooled in Redis to enable fast, conflict-free URL assignment. Users authenticate via JWT.

## Tech Stack

- **Go** with [Gin](https://github.com/gin-gonic/gin) (HTTP framework)
- **PostgreSQL** via [GORM](https://gorm.io) (users and paste metadata)
- **PgBouncer** — connection pooler in front of PostgreSQL
- **Redis** — two instances: paste code pool and paste read-through cache
- **S3-compatible storage** (paste content; [MinIO](https://min.io) in dev)
- **nginx** — reverse proxy / load balancer (dev setup runs two API replicas)
- **JWT** authentication

## Architecture

The codebase follows a layered clean architecture:

```
src/
├── main/
│   ├── api/     # HTTP server entrypoint
│   └── batch/   # Paste code seeder entrypoint
├── paste/       # Paste domain (entity, use cases, infra, presentation)
├── user/        # User domain (entity, use cases, infra, presentation)
└── shared/      # Cross-cutting concerns (mediator, UoW, databases, middleware)
```

## Getting Started

### Prerequisites

- Docker and Docker Compose

### Running locally

1. Copy the example env file:

```bash
cp docker/dev/.env.example docker/dev/.env
```

2. Start all services (two API replicas behind nginx, batch seeder, PostgreSQL + PgBouncer, Redis, MinIO):

```bash
make dev
```

The API will be available at `http://localhost:8080`.

3. Stop services:

```bash
make dev-down
```

## Environment Variables

| Variable | Required | Default | Description |
|---|---|---|---|
| `PORT` | | `8080` | HTTP listen port |
| `DB_HOST` | yes | | PostgreSQL host |
| `DB_PORT` | yes | | PostgreSQL port |
| `DB_USER` | yes | | PostgreSQL user |
| `DB_PASSWORD` | yes | | PostgreSQL password |
| `DB_NAME` | yes | | PostgreSQL database name |
| `DB_SSL_MODE` | | `disable` | PostgreSQL SSL mode |
| `DB_MAX_OPEN_CONNS` | | `25` | PostgreSQL max open connections |
| `DB_MAX_IDLE_CONNS` | | `10` | PostgreSQL max idle connections |
| `REDIS_HOST` | yes | | Redis host (paste code pool) |
| `REDIS_PORT` | yes | | Redis port |
| `REDIS_USERNAME` | | | Redis username |
| `REDIS_PASSWORD` | | | Redis password |
| `REDIS_DB` | | `0` | Redis database index |
| `REDIS_PASTES_CACHE_HOST` | yes | | Redis host (paste cache) |
| `REDIS_PASTES_CACHE_PORT` | yes | | Redis port (paste cache) |
| `REDIS_PASTES_CACHE_USERNAME` | | | Redis username (paste cache) |
| `REDIS_PASTES_CACHE_PASSWORD` | | | Redis password (paste cache) |
| `S3_BUCKET` | yes | | S3 bucket name |
| `AWS_ENDPOINT_URL` | yes | | S3 endpoint (internal, used for server-side operations) |
| `AWS_PUBLIC_ENDPOINT_URL` | yes | | S3 endpoint used in presigned URLs |
| `AWS_ACCESS_KEY_ID` | yes | | AWS / MinIO access key |
| `AWS_SECRET_ACCESS_KEY` | yes | | AWS / MinIO secret key |
| `AWS_REGION` | yes | | AWS region (e.g. `us-east-1`) |
| `JWT_SECRET` | yes | | JWT signing secret |
| `JWT_ISSUER` | yes | | JWT issuer claim |
| `JWT_AUDIENCE` | yes | | JWT audience claim |
| `JWT_EXPIRATION_HOURS` | | `24` | JWT lifetime in hours |
| `BATCH_MAX` | yes (batch) | | Total paste codes to seed |
| `BATCH_CHUNK_SIZE` | yes (batch) | | Codes written per Redis pipeline |

## API

Base path: `/api/v1`

### Auth

| Method | Path | Auth | Description |
|---|---|---|---|
| `POST` | `/sign-up` | no | Register a new user; returns a JWT |
| `POST` | `/sign-in` | no | Authenticate; returns a JWT |

### Pastes

All paste endpoints require `Authorization: Bearer <token>`.

| Method | Path | Description |
|---|---|---|
| `GET` | `/paste` | List all active pastes belonging to the authenticated user |
| `POST` | `/paste/create/upload-url` | Reserve a paste code and get a presigned S3 upload URL |
| `POST` | `/paste/create` | Finalise a paste after the file is uploaded |
| `GET` | `/paste/:code` | Retrieve paste metadata and a presigned download URL |

#### List user pastes

```
GET /api/v1/paste
```

Response `200` — array of paste objects (expired pastes are excluded):

```json
[
  {
    "ID": "<uuid>",
    "Code": "<paste-code>",
    "UserId": "<user-id>",
    "Title": "My Paste",
    "CreatedAt": "2024-01-01T00:00:00Z",
    "ExpirationType": 0,
    "Exposure": 0,
    "Folder": null,
    "Tags": null
  }
]
```

#### Create upload URL

```json
POST /api/v1/paste/create/upload-url

{ "expiration_seconds": 900 }
```

`expiration_seconds` must be between `1` and `86400` (24 hours).

Response `201`:

```json
{
  "code": "<paste-code>",
  "upload_url": "<s3-presigned-put-url>"
}
```

PUT your gzip-compressed file to `upload_url` before calling `/paste/create`.

#### Create paste

```json
POST /api/v1/paste/create

{
  "code": "<paste-code>",
  "title": "My Paste",
  "expiration_type": 0,
  "exposure": 0,
  "folder": "my-folder",
  "password": "optional",
  "tags": ["go", "example"]
}
```

**`expiration_type`** values:

| Value | Meaning |
|---|---|
| `0` | Never |
| `1` | Burn after read |
| `2` | 10 minutes |
| `3` | 1 hour |
| `4` | 1 day |
| `5` | 1 week |
| `6` | 2 weeks |
| `7` | 1 month |
| `8` | 2 months |
| `9` | 6 months |
| `10` | 1 year |

**`exposure`** values: `0` = public, `1` = private, `2` = unlisted.

Response `201`:

```json
{
  "ID": "<uuid>",
  "Code": "<paste-code>",
  "UserId": "<user-id>",
  "Title": "My Paste",
  "CreatedAt": "2024-01-01T00:00:00Z",
  "ExpirationType": 0,
  "Exposure": 0,
  "Folder": "my-folder",
  "Tags": ["go", "example"]
}
```

#### Get paste

```
GET /api/v1/paste/:code
X-Paste-Password: <password>   # required only for password-protected pastes
```

Response `200`:

```json
{
  "paste": { "Code": "...", "Title": "...", ... },
  "download_url": "<s3-presigned-get-url>"
}
```

## Testing

```bash
make test-unit         # unit tests only
make test-integration  # integration tests (requires Docker for Testcontainers)
make test-e2e          # end-to-end tests (requires Docker for Testcontainers)
make test-load-upload  # k6 upload load test (requires a running API and k6)
make test-load-download # k6 download load test (requires a running API and k6)
```

Integration and e2e tests spin up real PostgreSQL, Redis, and MinIO instances via [Testcontainers](https://golang.testcontainers.org).

A `requests.http` file at the project root contains ready-to-run examples for every endpoint (compatible with the VS Code REST Client and JetBrains HTTP Client).

## License

See [LICENSE](LICENSE).
