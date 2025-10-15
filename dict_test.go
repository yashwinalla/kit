//go:build integration
// +build integration

package cache

import "testing"

// TestCache should be used as part of intergration tests.
func TestCache(t *testing.T) {
	const key = "msg"
	const expected = "test value"

	kv := NewRedisDict(":6379", "", "main")
	err := kv.Set(key, expected)
	if err != nil {
		t.Errorf("failed to set value in cache: %v", err)
	}

	exists, err := kv.Exists(key)
	if err != nil {
		t.Errorf("failed to check if key value exists in cache: %v", err)
	}
	if !exists {
		t.Errorf("got %t, want %t", !exists, exists)
	}

	v, err := kv.Get(key)
	if err != nil {
		t.Errorf("failed to get key value from cache: %v", err)
	}

	if v != expected {
		t.Errorf("got %q, want %q", v, expected)
	}

}
