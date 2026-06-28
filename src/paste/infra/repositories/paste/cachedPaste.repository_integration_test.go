package paste

import (
	"context"
	"testing"
	"time"
)

func flushRedis(t *testing.T) {
	t.Helper()
	if err := testRedisClient.FlushDB(context.Background()).Err(); err != nil {
		t.Fatalf("failed to flush redis: %v", err)
	}
}

func TestCachedFindByCode_WhenCacheMiss_ThenFetchesFromDBAndPopulatesCache(t *testing.T) {
	skipIfShort(t)
	truncatePastes(t)
	flushRedis(t)

	inner := NewGormPasteRepository(testDB)
	repo := NewCachedPasteRepository(testRedisClient, inner)

	paste := newTestPaste(t, testID, testCode, "Cache Test")
	if err := inner.Save(paste); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	// First call — miss, fetches from DB and populates cache.
	result, err := repo.FindByCode(testCode)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil || result.Code != testCode {
		t.Fatalf("expected paste with code %q, got %v", testCode, result)
	}

	// Wipe DB so only the cache has the paste.
	truncatePastes(t)

	// Second call — should hit cache and return the paste despite DB being empty.
	cached, err := repo.FindByCode(testCode)
	if err != nil {
		t.Fatalf("unexpected error on cache hit: %v", err)
	}
	if cached == nil {
		t.Fatal("expected paste from cache, got nil")
	}
	if cached.Code != testCode {
		t.Errorf("expected Code %q, got %q", testCode, cached.Code)
	}
	if cached.ID != testID {
		t.Errorf("expected ID %v, got %v", testID, cached.ID)
	}
}

func TestCachedFindByCode_WhenPasteNotInDBOrCache_ThenReturnsNil(t *testing.T) {
	skipIfShort(t)
	truncatePastes(t)
	flushRedis(t)

	repo := NewCachedPasteRepository(testRedisClient, NewGormPasteRepository(testDB))

	result, err := repo.FindByCode("doesNotExist")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != nil {
		t.Errorf("expected nil for non-existent paste, got %v", result)
	}
}

func TestCachedDeleteByCode_WhenCalled_ThenDeletesFromDBAndEvictsFromCache(t *testing.T) {
	skipIfShort(t)
	truncatePastes(t)
	flushRedis(t)

	inner := NewGormPasteRepository(testDB)
	repo := NewCachedPasteRepository(testRedisClient, inner)

	paste := newTestPaste(t, testID, testCode, "Delete Test")
	if err := inner.Save(paste); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	// Populate cache.
	if _, err := repo.FindByCode(testCode); err != nil {
		t.Fatalf("unexpected error populating cache: %v", err)
	}

	// Delete via cached repo — must remove from both DB and cache.
	if err := repo.DeleteByCode(testCode); err != nil {
		t.Fatalf("unexpected error on DeleteByCode: %v", err)
	}

	// Both DB and cache are empty: FindByCode must return nil.
	result, err := repo.FindByCode(testCode)
	if err != nil {
		t.Fatalf("unexpected error after delete: %v", err)
	}
	if result != nil {
		t.Errorf("expected nil after delete, got paste with code %q", result.Code)
	}
}

func TestCachedFindByCode_WhenCachePopulated_ThenTTLShouldBe24Hours(t *testing.T) {
	skipIfShort(t)
	truncatePastes(t)
	flushRedis(t)

	inner := NewGormPasteRepository(testDB)
	repo := NewCachedPasteRepository(testRedisClient, inner)

	paste := newTestPaste(t, testID, testCode, "TTL Test")
	if err := inner.Save(paste); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	if _, err := repo.FindByCode(testCode); err != nil {
		t.Fatalf("unexpected error populating cache: %v", err)
	}

	ttl, err := testRedisClient.TTL(context.Background(), pasteCacheKey(testCode)).Result()
	if err != nil {
		t.Fatalf("failed to get TTL: %v", err)
	}

	const tolerance = 5 * time.Second
	if ttl < pasteCacheTTL-tolerance || ttl > pasteCacheTTL {
		t.Errorf("expected TTL ~%v, got %v", pasteCacheTTL, ttl)
	}
}

func TestCachedSave_WhenCalled_ThenDelegatesToInnerRepository(t *testing.T) {
	skipIfShort(t)
	truncatePastes(t)
	flushRedis(t)

	inner := NewGormPasteRepository(testDB)
	repo := NewCachedPasteRepository(testRedisClient, inner)

	paste := newTestPaste(t, testID, testCode, "Save Test")
	if err := repo.Save(paste); err != nil {
		t.Fatalf("unexpected error on Save: %v", err)
	}

	// Verify the paste is retrievable from the DB via inner repo.
	found, err := inner.FindByCode(testCode)
	if err != nil {
		t.Fatalf("unexpected error on FindByCode: %v", err)
	}
	if found == nil {
		t.Fatal("expected paste in DB after Save, got nil")
	}
}
