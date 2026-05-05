package cache_test

import (
  "testing"

  "github.com/LucaLucareli/lru-cache-study/internal/cache"
)

func TestLRUCache_PutAndGet(t *testing.T) {
	lru := cache.NewLRUCache(2)

	lru.Put(1, 10)
	lru.Put(2, 20)

	if value := lru.Get(1); value != 10 {
		t.Errorf("expected 10, got %d", value)
	}

	if value := lru.Get(2); value != 20 {
		t.Errorf("expected 20, got %d", value)
	}
}

func TestLRUCache_EvictLeastRecentlyUsed(t *testing.T) {
	lru := cache.NewLRUCache(2)

	lru.Put(1, 10)
	lru.Put(2, 20)

	lru.Get(1)

	lru.Put(3, 30)

	if value := lru.Get(2); value != -1 {
		t.Errorf("expected -1, got %d", value)
	}

	if value := lru.Get(1); value != 10 {
		t.Errorf("expected 10, got %d", value)
	}

	if value := lru.Get(3); value != 30 {
		t.Errorf("expected 30, got %d", value)
	}
}

func TestLRUCache_UpdateExistingKey(t *testing.T) {
	lru := cache.NewLRUCache(2)

	lru.Put(1, 10)
	lru.Put(1, 100)

	if value := lru.Get(1); value != 100 {
		t.Errorf("expected 100, got %d", value)
	}
}

func TestLRUCache_GetNonExistentKey(t *testing.T) {
	lru := cache.NewLRUCache(2)

	if value := lru.Get(999); value != -1 {
		t.Errorf("expected -1, got %d", value)
	}
}

func TestLRUCache_CapacityOne(t *testing.T) {
	lru := cache.NewLRUCache(1)

	lru.Put(1, 10)

	if value := lru.Get(1); value != 10 {
		t.Errorf("expected 10, got %d", value)
	}

	lru.Put(2, 20)

	if value := lru.Get(1); value != -1 {
		t.Errorf("expected -1, got %d", value)
	}

	if value := lru.Get(2); value != 20 {
		t.Errorf("expected 20, got %d", value)
	}
}

func TestLRUCache_RecentlyAccessedItemShouldNotBeEvicted(t *testing.T) {
	lru := cache.NewLRUCache(2)

	lru.Put(1, 10)
	lru.Put(2, 20)

	lru.Get(1)

	lru.Put(3, 30)

	if value := lru.Get(2); value != -1 {
		t.Errorf("expected -1, got %d", value)
	}

	if value := lru.Get(1); value != 10 {
		t.Errorf("expected 10, got %d", value)
	}
}
