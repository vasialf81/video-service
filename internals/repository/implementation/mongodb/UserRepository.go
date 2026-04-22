package mongodb

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type UserRepository struct {
	DB_CONNECTION *mongo.Database
}

// GetUserEmail fetches the "email" field from the "User" collection by userID
func (r *UserRepository) GetUserEmail(ctx context.Context, userID string) (string, error) {
	collection := r.DB_CONNECTION.Collection("User")

	// Convert string userID to ObjectID
	objectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return "", fmt.Errorf("invalid userID: %w", err)
	}

	// Filter by _id
	filter := bson.M{"_id": objectID}

	var result struct {
		Email string `bson:"email"`
	}

	err = collection.FindOne(ctx, filter).Decode(&result)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return "", nil
		}
		return "", fmt.Errorf("failed to fetch user email: %w", err)
	}

	return result.Email, nil
}