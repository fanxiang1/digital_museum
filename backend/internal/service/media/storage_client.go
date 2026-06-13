package media

import (
	"context"
	"fmt"
)

type StorageClient interface {
	Save(ctx context.Context, key string, data []byte) (string, error)
}

type InMemoryStorageClient struct{}

func NewInMemoryStorageClient() *InMemoryStorageClient {
	return &InMemoryStorageClient{}
}

func (c *InMemoryStorageClient) Save(_ context.Context, key string, _ []byte) (string, error) {
	return fmt.Sprintf("memory://%s", key), nil
}
