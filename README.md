# auth-service

Backend service for authentication. It has **no public HTTP surface**; it is
reached exclusively over **gRPC** by the api-gateway.

## Service contract

`proto/auth/v1/auth.proto` defines the `auth.v1.AuthService` gRPC service
(`Health`, `Register`, `Login`). Generated Go code lives in `gen/`. The
api-gateway holds a copy of the same proto and talks to this service over the
standard `grpc.health.v1.Health` + `auth.v1.AuthService` contracts.

Currently only `Health` is implemented (it reports service + database status).
`Register`/`Login` return `Unimplemented` until the business logic lands.

## Running

The recommended path is `tilt up` from the `../api-gateway` directory, which
deploys this service, a postgres instance, and the migrations job to a local
kind cluster.

Alternatively, run locally against any postgres:

```sh
cp .env.example .env   # fill in DB_* values
go run ./cmd           # listens on :50051 (GRPC_PORT)
```

Explore the service with grpcurl:

```sh
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext localhost:50051 auth.v1.AuthService/Health
```

## Project layout

- `cmd/` entrypoint wiring the gRPC server, database, and health monitor.
- `internal/grpc/` gRPC server implementing `auth.v1.AuthService` plus a
  monitor that keeps `grpc.health.v1.Health` in sync with the database.
- `internal/service/`, `internal/models/`, `internal/token/`,
  `internal/password/`, `internal/otp/` business logic.
- `db/`, `queries/`, `migrations/`, `sqlc.yaml` database layer (sqlc + pgx).
- `k8s/` Kubernetes manifests; `deploy/migrate/` builds the goose migrations
  image.

## Proto regeneration

```sh
buf generate
```
