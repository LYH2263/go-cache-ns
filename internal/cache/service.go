package cache

import (
	"fmt"

	"github.com/LYH2263/go-cache-ns/internal/model"
	"github.com/LYH2263/go-cache-ns/internal/store"
)

type Service struct{ S *store.Store }

func New() *Service { return &Service{S: store.New()} }

func (c *Service) Set(ns, key, val string) error {
	if ns == "" || key == "" {
		return fmt.Errorf("empty ns/key")
	}
	c.S.Put(ns, key, val)
	return nil
}

func (c *Service) Get(ns, key string) (string, bool) {
	return c.S.Get(ns, key)
}

func (c *Service) PutEntry(e model.Entry) error {
	return c.Set(e.NS, e.Key, e.Value)
}
