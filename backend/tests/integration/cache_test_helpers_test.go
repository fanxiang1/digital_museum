package integration

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"digital_museum/backend/internal/domain/showcase"
)

type fakeShowcaseCache struct {
	mu        sync.Mutex
	values    map[string][]showcase.ShowcaseMaterial
	getErr    error
	setErr    error
	deleteErr error
}

func newFakeShowcaseCache() *fakeShowcaseCache {
	return &fakeShowcaseCache{values: map[string][]showcase.ShowcaseMaterial{}}
}

func (c *fakeShowcaseCache) GetMaterials(_ context.Context, key string) ([]showcase.ShowcaseMaterial, bool, error) {
	if c.getErr != nil {
		return nil, false, c.getErr
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	items, ok := c.values[key]
	if !ok {
		return nil, false, nil
	}
	clone := make([]showcase.ShowcaseMaterial, len(items))
	copy(clone, items)
	return clone, true, nil
}

func (c *fakeShowcaseCache) SetMaterials(_ context.Context, key string, items []showcase.ShowcaseMaterial, _ time.Duration) error {
	if c.setErr != nil {
		return c.setErr
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	clone := make([]showcase.ShowcaseMaterial, len(items))
	copy(clone, items)
	c.values[key] = clone
	return nil
}

func (c *fakeShowcaseCache) DeleteByPrefix(_ context.Context, prefix string) error {
	if c.deleteErr != nil {
		return c.deleteErr
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for key := range c.values {
		if strings.HasPrefix(key, prefix) {
			delete(c.values, key)
		}
	}
	return nil
}

func mustJSONMarshal(v any) []byte {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return raw
}

var errFakeCacheDown = errors.New("cache unavailable")
