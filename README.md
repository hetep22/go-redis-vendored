# go-redis-vendored

A Go module that pins [`github.com/redis/go-redis/v9`](https://github.com/redis/go-redis) and vendors it, together with all of its
dependencies, into `vendor/` so it builds with no network access.

| Module | Version | License file |
|---|---|---|
| github.com/cespare/xxhash/v2 | v2.3.0 | `vendor/github.com/cespare/xxhash/v2/LICENSE.txt` |
| github.com/redis/go-redis/v9 | v9.24.1 | `vendor/github.com/redis/go-redis/v9/LICENSE` |
| go.uber.org/atomic | v1.12.0 | `vendor/go.uber.org/atomic/LICENSE.txt` |
| golang.org/x/sys | v0.50.0 | `vendor/golang.org/x/sys/LICENSE` |

## Build / test offline

```sh
GOFLAGS=-mod=vendor GOPROXY=off go test ./...
```

## Updating

```sh
go get github.com/redis/go-redis/v9@latest
go mod tidy
go mod vendor
```

The included test parses a connection URL and checks that `Ping` fails cleanly when no server is running, so it needs no Redis server.
