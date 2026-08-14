package main

import (
	"fmt"

	"github.com/LYH2263/go-cache-ns/internal/cache"
)

func main() {
	c := cache.New()
	_ = c.Set("app", "k", "v")
	v, _ := c.Get("app", "k")
	fmt.Println(v)
}
