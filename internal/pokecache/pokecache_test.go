package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	testCases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://example.com",
			val: []byte("testdata"),
		},
		{
			key: "https://example.com/path",
			val: []byte("moretestdata"),
		},
	}

	for _, testCase := range testCases {
		cache := NewCache(interval)
		cache.Add(testCase.key, testCase.val)
		entry, exists := cache.Get(testCase.key)
		if !exists {
			t.Errorf("expected to find key")
			return
		}
		if string(entry) != string(testCase.val) {
			t.Errorf("expected to find value")
			return
		}
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	_, exists := cache.Get("https://example.com")
	if !exists {
		t.Errorf("expected to find key")
		return
	}

	time.Sleep(waitTime)

	_, exists = cache.Get("https://example.com")
	if exists {
		t.Errorf("expected to not find key")
		return
	}
}
