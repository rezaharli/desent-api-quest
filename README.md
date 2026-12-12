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

## Search and pagination

Use `GET /books?author=George%20Orwell` for an exact author match. The match is case-sensitive.

Use `GET /books?page=1&limit=2` for pagination. You can combine both options. The API filters books before pagination and returns a JSON array in ID order.

Page numbers start at `1`. If you supply only `limit`, the page is `1`. If you supply only `page`, the limit is `20`. Without pagination parameters, the API returns all matching books.

Invalid pagination values return `400`. Empty results return `[]`. A bearer token is required.

## Verification

```sh
go test -race ./...
go vet ./...
```
