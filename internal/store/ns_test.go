package store_test

import (
	"testing"

	"github.com/LYH2263/go-cache-ns/internal/store"
)

func TestPutGet(t *testing.T) {
	s := store.New()
	s.Put("n", "k", "v")
	if v, ok := s.Get("n", "k"); !ok || v != "v" {
		t.Fatalf("%q %v", v, ok)
	}
}
