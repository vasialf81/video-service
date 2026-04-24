package mongodb

import (
	"context"
	"fmt"
	"video-platform/video-service/internals/entity"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// VideoRepository interacts with the MongoDB database for video-related operations
type VideoRepository struct {
	DB_CONNECTION *mongo.Database
}

// Function to create the filter with regex search for titles in all languages
func createSearchFilter(searchPhrase string) []bson.M {
	// Create a slice of regex conditions for the 'titles' field (to cover all language keys)
	var titleConditions []bson.M

	// Loop over all languages defined in the Language enum
	for _, lang := range []entity.Language{entity.ENGLISH, entity.GERMAN} { // Extend this list with more languages as needed
		langCode := lang.String()
		// Append the condition for each language key in 'titles'
		titleConditions = append(titleConditions, bson.M{
			"titles." + langCode: bson.M{"$regex": searchPhrase, "$options": "i"},
		})
	}

	return append(titleConditions, bson.M{
		"description": bson.M{"$regex": searchPhrase, "$options": "i"}, // Case-insensitive regex search in description
	})
}

func (r *VideoRepository) GetUserVideos(ctx context.Context, authorUserID, searchPhrase string, sortOption entity.VideoSortOption, videoCount, offset int, isToGetPrivate bool) ([]entity.PreviewUserVideo, error) {
	// Prepare to collect the results
	var videos []entity.PreviewUserVideo

	// Validate and convert authorUserID to ObjectID
	_, err := bson.ObjectIDFromHex(authorUserID)
	if err != nil {
		return videos, fmt.Errorf("invalid authorUserID: %w", err)
	}

	// Start constructing the filter
	filter := bson.M{
		"author_id": authorUserID,
	}

	// If isToGetPrivate is false, add a filter to only include public videos
	if !isToGetPrivate {
		filter["visibility_type"] = entity.VideoPublic
	}

	// If searchPhrase is provided, add a regex search on title or description
	if searchPhrase != "" {
		filter["or"] = createSearchFilter(searchPhrase)
	}

	// Set the sort option based on the provided sortOption
	var sort bson.D
	switch sortOption {
	case entity.LATEST:
		sort = bson.D{{Key: "timestamp", Value: -1}} // Sort by timestamp (latest first)
	case entity.OLDEST:
		sort = bson.D{{Key: "timestamp", Value: 1}} // Sort by timestamp (oldest first)
	case entity.POPULAR:
		sort = bson.D{{Key: "views_count", Value: -1}} // Sort by views count (most popular first)
	default:
		sort = bson.D{{Key: "timestamp", Value: -1}} // Default to LATEST if invalid sortOption
	}

	// Define pagination options
	findOptions := options.Find().
		SetSort(sort).
		SetLimit(int64(videoCount)).
		SetSkip(int64(offset))

	// Get the videos from the collection
	collection := r.DB_CONNECTION.Collection("Video")
	cursor, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return videos, fmt.Errorf("failed to find videos: %v", err)
	}
	defer func() { _ = cursor.Close(ctx) }()

	for cursor.Next(ctx) {
		var rawVideo bson.M
		if err := cursor.Decode(&rawVideo); err != nil {
			return nil, fmt.Errorf("failed to decode raw video: %v", err)
		}

		// Handle nested bson.D field "titles"
		titleDict, ok := rawVideo["titles"].(bson.D)
		if !ok {
			return nil, fmt.Errorf("expected 'titles' to be a bson.D but got %T", rawVideo["titles"])
		}

		langCodeToLang := make(map[int]string, 0)
		for _, item := range titleDict {
			val, _ := item.Value.(string)
			key := item.Key
			langCode, _ := entity.LanguageFromString(key)
			langCodeToLang[int(langCode)] = val
		}

		// Manually map the fields from the raw BSON map to PreviewUserVideo
		timestamp, _ := rawVideo["timestamp"].(int64)

		video := entity.PreviewUserVideo{
			Titles:           langCodeToLang,
			ThumbnailSrc:     rawVideo["preview_image_ref"].(string),
			CreatedTimestamp: timestamp, // Mongo stores timestamps as NumberInt (int32)
			Views:            rawVideo["views_count"].(int32),
			VisibilityType:   entity.VideoVisibilityType(rawVideo["visibility_type"].(int32)),
			VideoHash:        rawVideo["hash"].(string),
			AuthorID:         authorUserID,
		}

		// Add to the videos slice
		videos = append(videos, video)
	}

	// Check if there was an error iterating over the cursor
	if err := cursor.Err(); err != nil {
		return videos, fmt.Errorf("cursor iteration error: %v", err)
	}

	// Return the fetched videos (can be empty if no results)
	return videos, nil
}
