package di

import (
	"context"
	"fmt"
	"os"

	"github.com/milvus-io/milvus/client/v2/milvusclient"
)

func GetMilvusClient(ctx context.Context) (*milvusclient.Client, error) {
	// Read environment variables for Milvus connection
	host := os.Getenv("VECTOR_STORAGE_HOST")
	port := os.Getenv("VECTOR_STORAGE_PORT")

	if host == "" || port == "" {
		return nil, fmt.Errorf("environment variables VECTOR_STORAGE_HOST or VECTOR_STORAGE_PORT are not set")
	}

	// Combine the host and port to form the Milvus address
	milvusAddr := fmt.Sprintf("%s:%s", host, port)

	cli, err := milvusclient.New(ctx, &milvusclient.ClientConfig{
		Address: milvusAddr,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Milvus: %v", err)
	}

	return cli, nil
}
