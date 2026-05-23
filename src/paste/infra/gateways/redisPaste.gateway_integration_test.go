package gateways

import (
	"context"
	"flag"
	"fmt"
	"os"
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

var testRedisClient *redis.Client

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		os.Exit(m.Run())
	}

	ctx := context.Background()

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "redis:7-alpine",
			ExposedPorts: []string{"6379/tcp"},
			WaitingFor:   wait.ForListeningPort("6379/tcp"),
		},
		Started: true,
	})
	if err != nil {
		panic(fmt.Sprintf("failed to start redis container: %v", err))
	}
	defer container.Terminate(ctx)

	host, err := container.Host(ctx)
	if err != nil {
		panic(fmt.Sprintf("failed to get container host: %v", err))
	}
	port, err := container.MappedPort(ctx, "6379")
	if err != nil {
		panic(fmt.Sprintf("failed to get container port: %v", err))
	}

	testRedisClient = redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", host, port.Port()),
	})
	defer testRedisClient.Close()

	// Initialise the singleton pool with the test Redis client.
	NewRedisPasteGateway(testRedisClient)

	os.Exit(m.Run())
}

// resetPool clears the in-memory pool and the Redis list between tests.
// It also skips the test when running in short mode.
func resetPool(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	poolInstance.mu.Lock()
	poolInstance.ids = nil
	poolInstance.mu.Unlock()
	testRedisClient.Del(context.Background(), idsListKey)
}

func TestGetId_WhenListHasIds_ThenReturnsId(t *testing.T) {
	resetPool(t)

	testRedisClient.RPush(context.Background(), idsListKey, "aB3x9Z1q")

	gw := NewRedisPasteGateway(testRedisClient)
	id := gw.GetId()

	if id != "aB3x9Z1q" {
		t.Errorf("expected %q, got %q", "aB3x9Z1q", id)
	}
}

func TestGetId_WhenCalledMultipleTimes_ThenReturnsDifferentIds(t *testing.T) {
	resetPool(t)

	testRedisClient.RPush(context.Background(), idsListKey, "aB3x9Z1q", "cD4y8W2r", "eF5z7V3s")

	gw := NewRedisPasteGateway(testRedisClient)
	seen := map[string]bool{}
	for range 3 {
		id := gw.GetId()
		if id == "" {
			t.Fatal("expected non-empty ID, got empty string")
		}
		if seen[id] {
			t.Errorf("duplicate ID returned: %q", id)
		}
		seen[id] = true
	}
}

func TestGetId_WhenPoolIsExhausted_ThenRefillsFromRedis(t *testing.T) {
	resetPool(t)

	ctx := context.Background()

	// Seed one ID so the first call loads it and exhausts the pool.
	testRedisClient.RPush(ctx, idsListKey, "aB3x9Z1q")

	gw := NewRedisPasteGateway(testRedisClient)
	first := gw.GetId()
	if first != "aB3x9Z1q" {
		t.Fatalf("expected %q on first call, got %q", "aB3x9Z1q", first)
	}

	// Pool is now empty and Redis list is empty.
	// Push a new ID to Redis to simulate a fresh batch being available.
	testRedisClient.RPush(ctx, idsListKey, "cD4y8W2r")

	// GetId must refill from Redis since the pool is empty.
	second := gw.GetId()
	if second != "cD4y8W2r" {
		t.Errorf("expected %q after pool refill, got %q", "cD4y8W2r", second)
	}
}

func TestGetId_WhenRedisAndPoolAreEmpty_ThenReturnsEmptyString(t *testing.T) {
	resetPool(t)

	gw := NewRedisPasteGateway(testRedisClient)
	id := gw.GetId()

	if id != "" {
		t.Errorf("expected empty string when no IDs are available, got %q", id)
	}
}
