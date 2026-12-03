package cache

import "sync"

// Cache is a concurrent map.
type Cache struct {
	mu sync.Mutex
	m  map[string]string
}
