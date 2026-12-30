// Homerun runs Redis for tests and for local development.
package main

import (
	"context"
	"crypto/rand"
	"dagger/homerun/internal/dagger"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

const (
	redisPort = 6379
	// renovate: datasource=docker depName=redis
	redisCliVersion = "8.8.6-alpine"
)

type Homerun struct{}

// RedisService returns Redis as a service for other containers.
func (m *Homerun) RedisService(
	// Tag of the image redis/redis-stack-server
	// +optional
	// renovate: datasource=docker depName=redis/redis-stack-server
	// +default="7.2.0-v20"
	version string,
	// Password, by default none. Without spaces and quotes
	// +optional
	password string,
) (*dagger.Service, error) {
	return redisServer(version, password, redisPort)
}

// RunRedis returns Redis as a service for the own computer. Use it with up.
func (m *Homerun) RunRedis(
	// Tag of the image redis/redis-stack-server
	// +optional
	// renovate: datasource=docker depName=redis/redis-stack-server
	// +default="7.2.0-v20"
	version string,
	// Port
	// +optional
	// +default=6379
	port int,
	// Password, by default none. Without spaces and quotes
	// +optional
	password string,
) (*dagger.Service, error) {
	return redisServer(version, password, port)
}

// GeneratePassword returns a random password.
//
// +cache="never"
func (m *Homerun) GeneratePassword(
	// Number of characters
	// +optional
	// +default=16
	length int,
) (string, error) {
	return randomPassword(length)
}

// RedisCli returns a container with redis-cli, connected to a new Redis. Use it
// with terminal.
func (m *Homerun) RedisCli(
	// Tag of the image redis/redis-stack-server
	// +optional
	// renovate: datasource=docker depName=redis/redis-stack-server
	// +default="7.2.0-v20"
	version string,
	// Password of Redis, by default none. Without spaces and quotes
	// +optional
	password string,
) (*dagger.Container, error) {
	redis, err := m.RedisService(version, password)
	if err != nil {
		return nil, err
	}
	command := []string{"redis-cli", "-h", "redis"}
	return dag.Container().
		From("redis:"+redisCliVersion).
		WithServiceBinding("redis", redis).
		// redis-cli takes the password from here.
		WithEnvVariable("REDISCLI_AUTH", password).
		WithEntrypoint(command).
		WithDefaultTerminalCmd(command), nil
}

// TestRedisConnection starts Redis and returns its answer to a ping.
//
// +cache="never"
func (m *Homerun) TestRedisConnection(
	ctx context.Context,
	// Tag of the image redis/redis-stack-server
	// +optional
	// renovate: datasource=docker depName=redis/redis-stack-server
	// +default="7.2.0-v20"
	version string,
	// Password of Redis, by default none. Without spaces and quotes
	// +optional
	password string,
) (string, error) {
	cli, err := m.RedisCli(version, password)
	if err != nil {
		return "", err
	}
	// -e: an answer that is an error is an error of the command, too.
	return cli.WithExec([]string{"redis-cli", "-e", "-h", "redis", "ping"}).Stdout(ctx)
}

// RunTestWithRedis runs the tests of a Go project next to a new Redis with a
// random password. They get REDIS_ADDR, REDIS_PORT, REDIS_PASSWORD and
// REDIS_STREAM.
//
// +cache="never"
func (m *Homerun) RunTestWithRedis(
	ctx context.Context,
	// Directory of the project
	source *dagger.Directory,
	// Version of Go
	// +optional
	// renovate: datasource=golang-version depName=golang
	// +default="1.27.5"
	goVersion string,
	// Tag of the image redis/redis-stack-server
	// +optional
	// renovate: datasource=docker depName=redis/redis-stack-server
	// +default="7.2.0-v20"
	redisVersion string,
	// Packages to test, e.g. ./...
	testPath string,
) (string, error) {
	password, err := randomPassword(24)
	if err != nil {
		return "", err
	}
	redis, err := m.RedisService(redisVersion, password)
	if err != nil {
		return "", err
	}
	return dag.Container().
		From("golang:"+goVersion+"-alpine").
		WithMountedCache("/go/pkg/mod", dag.CacheVolume("gomod")).
		WithMountedCache("/root/.cache/go-build", dag.CacheVolume("gobuild")).
		WithMountedDirectory("/src", source).
		WithWorkdir("/src").
		WithExec([]string{"go", "mod", "download"}).
		WithServiceBinding("redis", redis).
		WithEnvVariable("REDIS_ADDR", "redis").
		WithEnvVariable("REDIS_PORT", fmt.Sprint(redisPort)).
		WithEnvVariable("REDIS_STREAM", "messages").
		WithEnvVariable("REDIS_PASSWORD", password).
		WithExec([]string{"go", "test", "-count=1", "-v", testPath}).
		Stdout(ctx)
}

func redisServer(version, password string, port int) (*dagger.Service, error) {
	args, err := redisArgs(password, port)
	if err != nil {
		return nil, err
	}
	return dag.Container().
		From("redis/redis-stack-server:"+version).
		WithEnvVariable("REDIS_ARGS", args).
		WithExposedPort(port).
		AsService(), nil
}

// redisArgs returns the arguments of the server. Its start script splits them
// at spaces, and does not know quotes.
func redisArgs(password string, port int) (string, error) {
	args := fmt.Sprintf("--port %d", port)
	if password == "" {
		return args, nil
	}
	if strings.ContainsAny(password, " \t\r\n\"'\\*?[") {
		return "", errors.New("the password contains a space, a quote or one of \\ * ? [")
	}
	return args + " --requirepass " + password, nil
}

// randomPassword returns letters, digits, - and _. It starts with a letter,
// because redis would take one that starts with -- as an option.
func randomPassword(length int) (string, error) {
	if length < 1 {
		return "", fmt.Errorf("a password with %d characters is not possible", length)
	}
	random := make([]byte, length)
	for {
		if _, err := rand.Read(random); err != nil {
			return "", err
		}
		password := base64.RawURLEncoding.EncodeToString(random)[:length]
		if first := password[0]; first >= 'A' && first != '_' {
			return password, nil
		}
	}
}
