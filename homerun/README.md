# homerun

> Needs Dagger CLI and engine **1.0 or later**. With 0.21, use a tag up to
> `v0.143.1`, see [Dagger version](../README.md#dagger-version).

Runs Redis for tests and for local development. It is
[Redis Stack](https://hub.docker.com/r/redis/redis-stack-server), so JSON and
search are available.

| Function | |
|---|---|
| `run-test-with-redis` | run the tests of a Go project next to Redis |
| `run-redis` | run Redis on the own computer |
| `redis-cli` | open `redis-cli` with a new, empty Redis |
| `test-redis-connection` | check that Redis starts and answers |
| `redis-service` | Redis as a service for other modules |
| `generate-password` | create a random password |

## Tests

```bash
dagger call -m homerun run-test-with-redis --source tests/homerun --test-path ./...
```

The tests get `REDIS_ADDR` (a host without port), `REDIS_PORT`, `REDIS_PASSWORD`
and `REDIS_STREAM`. The password is a new one every time.

## Local development

```bash
dagger call -m homerun run-redis --port 6380 --password mypass up
```

Redis runs until you press Ctrl+C. Connect from another terminal:

```bash
REDISCLI_AUTH=mypass redis-cli -p 6380
```

The password must not contain spaces or quotes. Without `--password`, everyone
who reaches the port has access.

To only try some commands:

```bash
dagger call -m homerun redis-cli terminal
```

## In a module

```go
redis := dag.Homerun().RedisService(dagger.HomerunRedisServiceOpts{Password: "mypass"})

return dag.Container().
	From("redis:8-alpine").
	WithServiceBinding("redis", redis).
	WithEnvVariable("REDISCLI_AUTH", "mypass").
	WithExec([]string{"redis-cli", "-h", "redis", "ping"}).
	Stdout(ctx)
```

## Versions

`--version`, or `--redis-version` for `run-test-with-redis`, is a tag of
`redis/redis-stack-server`.

## Test

```bash
./tests/smoke/homerun.sh
```
