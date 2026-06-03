package applicationfeed

import (
	"testing"
	"time"
)

func TestFeedPageCacheTTLFirstPage(t *testing.T) {
	firstPageTTL := 5 * time.Second
	pageTTL := 45 * time.Second

	// First page (empty cursor) should use firstPageTTL with jitter
	ttl := feedPageCacheTTL("", "feed:page:v1:timeline:limit:10:first", firstPageTTL, pageTTL)
	if ttl < firstPageTTL || ttl > firstPageTTL+firstPageTTL/5 {
		t.Fatalf("first page TTL out of range: %v (expected ~%v)", ttl, firstPageTTL)
	}
}

func TestFeedPageCacheTTLSubsequentPage(t *testing.T) {
	firstPageTTL := 5 * time.Second
	pageTTL := 45 * time.Second

	// Subsequent page (non-empty cursor) should use pageTTL with jitter
	ttl := feedPageCacheTTL("abc123", "feed:page:v1:timeline:limit:10:cursor:sha1hash", firstPageTTL, pageTTL)
	if ttl < pageTTL || ttl > pageTTL+pageTTL/5 {
		t.Fatalf("subsequent page TTL out of range: %v (expected ~%v)", ttl, pageTTL)
	}
}

func TestFeedPageCacheTTLDeterministic(t *testing.T) {
	firstPageTTL := 5 * time.Second
	pageTTL := 45 * time.Second
	key := "feed:page:v1:timeline:limit:10:cursor:abc"

	// Same key should always produce same TTL (deterministic jitter)
	ttl1 := feedPageCacheTTL("abc", key, firstPageTTL, pageTTL)
	ttl2 := feedPageCacheTTL("abc", key, firstPageTTL, pageTTL)
	if ttl1 != ttl2 {
		t.Fatalf("non-deterministic TTL: %v != %v", ttl1, ttl2)
	}
}

func TestFeedPageCacheTTLZeroDuration(t *testing.T) {
	ttl := feedPageCacheTTL("", "key", 0, 0)
	if ttl != 0 {
		t.Fatalf("expected 0 for zero duration, got %v", ttl)
	}
}

func TestFeedPageCacheTTLJitterRange(t *testing.T) {
	firstPageTTL := 5 * time.Second
	pageTTL := 45 * time.Second

	// Test multiple keys to verify jitter range is 10-20%
	for i := 0; i < 100; i++ {
		key := "feed:page:v1:timeline:limit:10:cursor:test" + string(rune('a'+i%26))
		ttl := feedPageCacheTTL("cursor", key, firstPageTTL, pageTTL)
		jitter := ttl - pageTTL
		jitterPercent := float64(jitter) / float64(pageTTL) * 100
		if jitterPercent < 9.5 || jitterPercent > 20.5 {
			t.Fatalf("jitter percent %.1f out of range for key %s", jitterPercent, key)
		}
	}
}

func TestFeedPageCacheKeyFirstPage(t *testing.T) {
	key := feedPageCacheKey("timeline", "", 10)
	if key != "feed:page:v1:timeline:limit:10:first" {
		t.Fatalf("unexpected key: %s", key)
	}
}

func TestFeedPageCacheKeyWithCursor(t *testing.T) {
	key := feedPageCacheKey("recommend", "abc123", 20)
	if key == "" {
		t.Fatal("expected non-empty key")
	}
	// Should contain scene and limit
	if !contains(key, "recommend") || !contains(key, "limit:20") {
		t.Fatalf("key missing expected parts: %s", key)
	}
	// Should not be the same as first page key
	firstKey := feedPageCacheKey("recommend", "", 20)
	if key == firstKey {
		t.Fatal("cursor key should differ from first page key")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstr(s, substr))
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
