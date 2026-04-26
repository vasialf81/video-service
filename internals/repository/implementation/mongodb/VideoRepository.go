package mongodb

import (
	"context"
	"errors"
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
	var titleConditions []bson.M

	for _, lang := range []entity.Language{entity.ENGLISH, entity.GERMAN} {
		langCode := lang.String()
		titleConditions = append(titleConditions, bson.M{
			"titles." + langCode: bson.M{"$regex": searchPhrase, "$options": "i"},
		})
	}

	// Add description search
	titleConditions = append(titleConditions, bson.M{
		"description": bson.M{"$regex": searchPhrase, "$options": "i"},
	})

	// Wrap all conditions in $or
	return titleConditions
}

type UserPreviewView struct {
	Avatar string `bson:"avatar_img_ref"`
	Name   string `bson:"username"`
}

func (r *VideoRepository) GetUserView(ctx context.Context, userID string) (UserPreviewView, error) {
	collection := r.DB_CONNECTION.Collection("User")

	// Convert string ID to ObjectID
	objectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		// Invalid ID format
		return UserPreviewView{}, nil
	}

	// Struct to hold MongoDB result
	var result UserPreviewView

	// Query the user by ID
	err = collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// User not found
			return UserPreviewView{}, nil
		}
		// Any other DB error
		return UserPreviewView{}, err
	}

	return result, nil
}

func (r *VideoRepository) GetUserVideos(ctx context.Context, authorUserID, searchPhrase string, sortOption entity.VideoSortOption, videoCount, offset int, isToGetPrivate bool) ([]entity.PreviewUserVideo, error) {
	// Prepare to collect the results
	var videos []entity.PreviewUserVideo

	// Validate and convert authorUserID to ObjectID
	_, err := bson.ObjectIDFromHex(authorUserID)
	if err != nil {
		return videos, fmt.Errorf("invalid authorUserID: %w", err)
	}

	userView, err := r.GetUserView(ctx, authorUserID)
	if err != nil {
		return videos, err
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
		filter["$or"] = createSearchFilter(searchPhrase)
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

		// get titles per each language
		langCodeToLang := make(map[int]string, 0)
		for _, item := range titleDict {
			val, _ := item.Value.(string)
			key := item.Key
			langCode, _ := entity.LanguageFromString(key)
			langCodeToLang[int(langCode)] = val
		}

		video := entity.PreviewUserVideo{
			Titles:           langCodeToLang,
			ThumbnailSrc:     rawVideo["preview_image_ref"].(string),
			CreatedTimestamp: int(rawVideo["timestamp"].(int32)),
			Views:            int(rawVideo["views_count"].(int32)),
			VisibilityType:   entity.VideoVisibilityType(rawVideo["visibility_type"].(int32)),
			VideoHash:        rawVideo["hash"].(string),
			AuthorID:         authorUserID,
			AuthorAvatar:     userView.Avatar,
			AuthorName:       userView.Name,
			Duration:         int(rawVideo["duration"].(int32)),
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

func (r *VideoRepository) GetVideoInfo(ctx context.Context, videoHash string) (entity.VideoInfo, error) {
	// Prepare the result to return
	var videoInfo entity.VideoInfo

	// Construct the filter to find the video by hash
	filter := bson.M{
		"hash": videoHash,
	}

	// Internal BSON struct to fetch data from MongoDB
	var videoInfoBSON struct {
		ID                 bson.ObjectID     `bson:"_id"`
		AuthorID           string            `bson:"author_id"`
		Timestamp          int               `bson:"timestamp"`
		LikeCount          int               `bson:"like_count"`
		DislikeCount       int               `bson:"dislike_count"`
		CommentCount       int               `bson:"comment_count"`
		AvailableQualities map[string]string `bson:"available_qualities"`
		Description        string            `bson:"description"`
		Titles             map[string]string `bson:"titles"` // Titles are in format "languageCode": title
		ViewsCount         int               `bson:"views_count"`
		VisibilityTypeRaw  int               `bson:"visibility_type"`
		IsIndecent         int               `bson:"isIndecent"`
		PreviewImageRef    string            `bson:"preview_image_ref"`
		Hash               string            `bson:"hash"`
		Lang               string            `bson:"lang"`
		Duration           int               `bson:"duration"`
		VideoEmbeddings    []float64         `bson:"videoEmbeddings"`
	}

	// Query the database using FindOne to fetch the video info
	err := r.DB_CONNECTION.Collection("Video").FindOne(ctx, filter).Decode(&videoInfoBSON)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// No video found with the given hash
			return videoInfo, fmt.Errorf("no video found with hash %s", videoHash)
		}
		// Handle other errors (e.g., database issues)
		return videoInfo, fmt.Errorf("failed to find video with hash %s: %w", videoHash, err)
	}

	userView, err := r.GetUserView(ctx, videoInfoBSON.AuthorID)
	if err != nil {
		return entity.VideoInfo{}, err
	}

	// Convert internal BSON struct to the entity.VideoInfo
	videoInfo = entity.VideoInfo{
		ID:                 videoInfoBSON.ID.Hex(),
		AuthorID:           videoInfoBSON.AuthorID,
		Timestamp:          videoInfoBSON.Timestamp,
		LikeCount:          videoInfoBSON.LikeCount,
		DislikeCount:       videoInfoBSON.DislikeCount,
		CommentCount:       videoInfoBSON.CommentCount,
		AvailableQualities: videoInfoBSON.AvailableQualities,
		Description:        videoInfoBSON.Description,
		ViewsCount:         videoInfoBSON.ViewsCount,
		VisibilityType:     entity.VideoVisibilityType(videoInfoBSON.VisibilityTypeRaw),
		IsIndecent:         videoInfoBSON.IsIndecent == 1,
		PreviewImageRef:    videoInfoBSON.PreviewImageRef,
		Hash:               videoInfoBSON.Hash,
		Lang:               videoInfoBSON.Lang,
		Duration:           videoInfoBSON.Duration,
		VideoEmbeddings:    videoInfoBSON.VideoEmbeddings,
		AuthorAvatar:       userView.Avatar,
		AuthorName:         userView.Name,
	}

	// Convert Titles map from map[string]string to map[int]string
	langCodeToLang := make(map[int]string)
	for langCodeStr, title := range videoInfoBSON.Titles {
		langCode, _ := entity.LanguageFromString(langCodeStr)
		langCodeToLang[int(langCode)] = title
	}

	// Assign the converted Titles map to the videoInfo
	videoInfo.Titles = langCodeToLang

	// Return the fetched and converted video info
	return videoInfo, nil
}

func (r *VideoRepository) GetVideoAuthorID(ctx context.Context, videoHash string) (string, error) {
	// Start constructing the filter to search by video hash
	filter := bson.M{
		"hash": videoHash,
	}

	// Query the database for the video using FindOne
	var result bson.M
	err := r.DB_CONNECTION.Collection("Video").FindOne(ctx, filter).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// No video found with this hash
			return "", nil
		}
		// Handle any other error (like a database connection issue)
		return "", fmt.Errorf("failed to find video with hash %s: %w", videoHash, err)
	}

	// Extract the author_id from the result
	authorID := result["author_id"].(string)

	// Return the author ID
	return authorID, nil
}

func (r *VideoRepository) SetVideoVisibility(ctx context.Context, videoHash string, visibility entity.VideoVisibilityType) error {
	// Construct the filter to find the video by its hash
	filter := bson.M{
		"hash": videoHash,
	}

	// Define the update operation to set the new visibility
	update := bson.M{
		"$set": bson.M{
			"visibility_type": visibility,
		},
	}

	// Execute the update operation
	result, err := r.DB_CONNECTION.Collection("Video").UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to update video visibility for hash %s: %w", videoHash, err)
	}

	// If no documents were matched, it means no video with that hash was found
	if result.MatchedCount == 0 {
		return fmt.Errorf("no video found with hash %s to update visibility", videoHash)
	}

	// If no documents were actually modified (i.e., the visibility was already the same)
	if result.ModifiedCount == 0 {
		return fmt.Errorf("video with hash %s already has the requested visibility", videoHash)
	}

	// Return nil if the operation was successful
	return nil
}

func (r *VideoRepository) DeleteVideo(ctx context.Context, videoHash string) error {
	// Construct filter to find the video by hash
	filter := bson.M{
		"hash": videoHash,
	}

	// Perform delete operation
	result, err := r.DB_CONNECTION.Collection("Video").DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to delete video with hash %s: %w", videoHash, err)
	}

	// If no documents were deleted, it means the video wasn't found
	if result.DeletedCount == 0 {
		return fmt.Errorf("no video found with hash %s to delete", videoHash)
	}

	// Return nil if deletion was successful
	return nil
}

func (r *VideoRepository) AddComment(ctx context.Context, comment entity.AddComment) error {
	collection := r.DB_CONNECTION.Collection("Comment")

	// Prepare the document to insert
	doc := bson.M{
		"user_id":       comment.AuthorID,
		"video_id":      comment.VideoHash,
		"text":          comment.Text,
		"like_count":    int32(0),
		"dislike_count": int32(0),
		"timestamp":     comment.Timestamp,
	}

	// Handle parent comment
	if comment.ParentComment != "" {
		doc["parent_comment"] = comment.ParentComment
	} else {
		doc["parent_comment"] = nil // store null in MongoDB
	}

	// Insert the comment into the collection
	_, err := collection.InsertOne(ctx, doc)
	if err != nil {
		return fmt.Errorf("failed to add comment: %w", err)
	}

	return nil
}

func (r *VideoRepository) GetUsersVideoReaction(ctx context.Context, videoHash, userID string) (entity.UserReaction, error) {
	collection := r.DB_CONNECTION.Collection("video_reactions")

	// Define a local struct to decode the result
	var result struct {
		ReactionType int32 `bson:"reaction_type"`
	}

	// Filter by video_id (hash) and user_id
	filter := bson.M{
		"video_id": videoHash,
		"user_id":  userID,
	}

	err := collection.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// If no record exists, the user hasn't reacted
			return entity.NO_REACTION, nil
		}
		return entity.NO_REACTION, err
	}

	// Convert the int32 from DB to our entity enum
	return entity.UserReaction(result.ReactionType), nil
}

func (r *VideoRepository) IncreaseVideoViewCount(ctx context.Context, videoHash string) error {
	collection := r.DB_CONNECTION.Collection("Video")

	// Filter by the unique hash of the video
	filter := bson.M{"hash": videoHash}

	// Use $inc to atomically increment the views_count field by 1
	update := bson.M{
		"$inc": bson.M{
			"views_count": 1,
		},
	}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("video not found")
	}

	return nil
}

func (r *VideoRepository) AddVideoToUserHistory(ctx context.Context, videoHash, userID string, timestamp int) error {
	collection := r.DB_CONNECTION.Collection("UserWatchHistory")

	// 1. Find the most recent video in the user's history
	var lastEntry struct {
		VideoHash string `bson:"video_hash"`
	}

	opts := options.FindOne().SetSort(bson.D{{Key: "timestamp", Value: -1}})
	err := collection.FindOne(ctx, bson.M{"user_id": userID}, opts).Decode(&lastEntry)

	// 2. Check if we should skip the insertion
	// If no document is found (mongo.ErrNoDocuments), it's the user's first video, so we proceed.
	if err == nil && lastEntry.VideoHash == videoHash {
		// The previous video is the same as the current one; do nothing.
		return nil
	} else if err != nil && err != mongo.ErrNoDocuments {
		// An actual database error occurred
		return err
	}

	// 3. Insert the new record
	_, err = collection.InsertOne(ctx, bson.M{
		"user_id":    userID,
		"video_hash": videoHash,
		"timestamp":  timestamp,
	})

	return err
}
