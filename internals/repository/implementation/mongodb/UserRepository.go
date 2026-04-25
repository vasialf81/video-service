package mongodb

import (
	"context"
	"fmt"
	"video-platform/video-service/internals/entity"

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

func (r *UserRepository) GetUserType(context context.Context, userID string) (entity.UserType, error) {
	collection := r.DB_CONNECTION.Collection("User")

	// Convert string ID to ObjectID
	objectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return entity.GuestUser, fmt.Errorf("invalid userID: %w", err)
	}

	var result struct {
		UserType int32 `bson:"user_type"`
	}

	// Query the user by ID
	err = collection.FindOne(context, bson.M{"_id": objectID}).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// User not found
			return entity.GuestUser, nil
		}
		// Any other DB error
		return entity.GuestUser, err
	}

	userType := entity.UserType(result.UserType)

	return userType, nil
}

func (r *UserRepository) DecreaseUserVideoCount(ctx context.Context, userID string) error {
	collection := r.DB_CONNECTION.Collection("UserStatistic")

	// Convert userID to ObjectID
	objectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("invalid userID: %w", err)
	}

	// Use an update operation to decrease the "videos_count" field
	update := bson.M{
		"$inc": bson.M{"videos_count": -1}, // Decrease the videos_count by 1
	}

	// Perform the update operation
	result, err := collection.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		return fmt.Errorf("failed to update videos_count: %w", err)
	}

	// Check if the document was found and updated
	if result.MatchedCount == 0 {
		return fmt.Errorf("no UserStatistic found for userID: %s", userID)
	}

	return nil
}
