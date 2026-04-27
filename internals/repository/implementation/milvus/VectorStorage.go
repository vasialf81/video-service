package milvus

import (
	"context"
	"fmt"
	"log"

	"github.com/milvus-io/milvus/client/v2/entity"
	"github.com/milvus-io/milvus/client/v2/milvusclient"
)

type VectorStorage struct {
	MILVUS_CLIENT *milvusclient.Client
}

const videoCollection = "video"

func (v *VectorStorage) DeleteVideo(ctx context.Context, videoID string) error {
	// Create a DeleteOption with the collection name and IDs to delete
	deleteOption := milvusclient.NewDeleteOption(videoCollection).
		WithStringIDs("id", []string{videoID})

	// Perform the delete operation
	deleteResult, err := v.MILVUS_CLIENT.Delete(ctx, deleteOption)
	if deleteResult.DeleteCount == 0 && err != nil {
		log.Printf("Failed to delete video with ID %v: %v", videoID, err)
		return fmt.Errorf("failed to delete video with ID %v: %v", videoID, err)
	}

	return nil
}

func (v *VectorStorage) FindClosestVideos(ctx context.Context, topk int, videoEmbeddings []float32) ([]string, error) {
	// 1. Define the search request
	// Note: Milvus typically expects []float32 for vector data
	searchOption := milvusclient.NewSearchOption(
		videoCollection, // Collection Name
		topk,            // Limit/TopK
		[]entity.Vector{entity.FloatVector(videoEmbeddings)}, // Query vector
	).WithOutputFields("id")

	// 2. Execute the search
	searchResult, err := v.MILVUS_CLIENT.Search(ctx, searchOption)
	if err != nil {
		log.Printf("Failed to search for closest videos: %v", err)
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// 3. Extract the IDs from the results
	var ids []string
	for _, res := range searchResult {
		// Milvus returns results in a nested structure (hits per query vector)
		// Since we sent one query vector, we look at the first result set
		idColumn := res.GetColumn("id")
		if idColumn == nil {
			continue
		}

		for i := 0; i < idColumn.Len(); i++ {
			val, err := idColumn.Get(i)
			if err != nil {
				return nil, fmt.Errorf("failed to extract ID at index %d: %w", i, err)
			}
			ids = append(ids, val.(string))
		}
	}

	return ids, nil
}
