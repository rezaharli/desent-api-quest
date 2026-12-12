# API Quest

This REST API uses the Go standard library. It stores books in memory. A restart deletes all books.

## Run locally

1. Copy `.env.example` to `.env`.
2. Load the environment variables and start the server:

```sh
set -a; . ./.env; set +a
go run .
```

The default port is `8080`. Set `PORT` to use a different port.

## Deploy

1. Set the `STATIC_TOKEN` environment variable on your host. Keep the same value across deployments.
2. Set the build command to `go build -o desent-api-quest .`.
3. Set the start command to `./desent-api-quest`.

## Endpoints

- `GET /ping`
- `POST /echo`
- `POST /books`
- `GET /books`
- `GET /books/{id}`
- `PUT /books/{id}`
- `DELETE /books/{id}`
- `POST /auth/token`

Send `{"username":"admin","password":"password"}` to `POST /auth/token`. Use the returned token in the `Authorization: Bearer <token>` header for `GET /books`.

## Verification

```sh
go test -race ./...
go vet ./...
```
