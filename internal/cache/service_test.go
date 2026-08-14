package cache_test

import (
	"testing"

	"github.com/LYH2263/go-cache-ns/internal/cache"
	"github.com/LYH2263/go-cache-ns/internal/model"
)

func TestSetNewNamespace(t *testing.T) {
	c := cache.New()
	if err := c.Set("ns1", "a", "1"); err != nil {
		t.Fatal(err)
	}
	v, ok := c.Get("ns1", "a")
	if !ok || v != "1" {
		t.Fatalf("got %q ok=%v", v, ok)
	}
}

func TestPutEntry(t *testing.T) {
	c := cache.New()
	if err := c.PutEntry(model.Entry{NS: "x", Key: "k", Value: "v"}); err != nil {
		t.Fatal(err)
	}
}
