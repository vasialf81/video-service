package milvus

import (
	"context"
	"fmt"
	"log"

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

func (v *VectorStorage) FindClosestVideos(ctx context.Context, topk int, videoEmbeddings []float64) ([]string, error) {

}
