package repository

import (
	"sync/atomic"
)

type StorageMetrics struct {
	cacheHit      uint64
	cacheMiss     uint64
	cacheFallback uint64
	cacheErrors   uint64
}

func NewStorageMetrics() *StorageMetrics {
	return &StorageMetrics{}
}

func (m *StorageMetrics) IncCacheHit() {
	atomic.AddUint64(&m.cacheHit, 1)
}

func (m *StorageMetrics) IncCacheMiss() {
	atomic.AddUint64(&m.cacheMiss, 1)
}

func (m *StorageMetrics) IncCacheFallback() {
	atomic.AddUint64(&m.cacheFallback, 1)
}

func (m *StorageMetrics) IncCacheErrors() {
	atomic.AddUint64(&m.cacheErrors, 1)
}

func (m *StorageMetrics) Snapshot() map[string]uint64 {
	return map[string]uint64{
		"cache_hit":      atomic.LoadUint64(&m.cacheHit),
		"cache_miss":     atomic.LoadUint64(&m.cacheMiss),
		"cache_fallback": atomic.LoadUint64(&m.cacheFallback),
		"cache_errors":   atomic.LoadUint64(&m.cacheErrors),
	}
}
