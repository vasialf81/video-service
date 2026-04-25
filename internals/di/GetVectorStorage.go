package di

import (
	"context"
	"video-platform/video-service/internals/repository/implementation/milvus"
	"video-platform/video-service/internals/repository/interfaces"
)

func GetVectorStorage(ctx context.Context) interfaces.IVectorStorage {
	milvusClient, err := GetMilvusClient(ctx)

	if err != nil {
		panic("Couldn't get the milvus client, unable to proceed")
	}

	return &milvus.VectorStorage{
		MILVUS_CLIENT: milvusClient,
	}
}
