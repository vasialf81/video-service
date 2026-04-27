package mongodb

import (
	"context"
	"errors"
	"fmt"
	"video-platform/video-service/internals/api/grpc/pb"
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
	Avatar            string        `bson:"avatar_img_ref"`
	Name              string        `bson:"username"`
	SubscriptionCount int32         `bson:"subscription_count"`
	ID                bson.ObjectID `bson:"_id"`
}

func (r *VideoRepository) GetUsersPreviewView(ctx context.Context, userIDs []string) ([]UserPreviewView, error) {
	userCollection := r.DB_CONNECTION.Collection("User")
	statsCollection := r.DB_CONNECTION.Collection("UserStatistic")

	// 1. Convert string IDs to ObjectIDs
	var objectIDs []bson.ObjectID
	for _, id := range userIDs {
		if objID, err := bson.ObjectIDFromHex(id); err == nil {
			objectIDs = append(objectIDs, objID)
		}
	}

	if len(objectIDs) == 0 {
		return []UserPreviewView{}, nil
	}

	// 2. Batch Fetch from "User" collection
	userCursor, err := userCollection.Find(ctx, bson.M{"_id": bson.M{"$in": objectIDs}})
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = userCursor.Close(ctx)
	}()

	// Temporary map to store results for merging
	resultsMap := make(map[string]*UserPreviewView)
	var finalResults []UserPreviewView

	for userCursor.Next(ctx) {
		var user UserPreviewView
		if err := userCursor.Decode(&user); err == nil {
			resultsMap[user.ID.Hex()] = &user
		}
	}

	// 3. Batch Fetch from "UserStatistic" collection
	statsCursor, err := statsCollection.Find(ctx, bson.M{"_id": bson.M{"$in": objectIDs}})
	if err != nil {
		// Log error but perhaps continue if basic user info is more important
		return nil, err
	}
	defer func() {
		_ = statsCursor.Close(ctx)
	}()

	for statsCursor.Next(ctx) {
		var stats struct {
			ID                bson.ObjectID `bson:"_id"`
			SubscriptionCount int32         `bson:"subscription_count"`
		}
		if err := statsCursor.Decode(&stats); err == nil {
			idStr := stats.ID.Hex()
			if user, exists := resultsMap[idStr]; exists {
				user.SubscriptionCount = stats.SubscriptionCount
			}
		}
	}

	// 4. Convert map back to slice
	for _, user := range resultsMap {
		finalResults = append(finalResults, *user)
	}

	return finalResults, nil
}

func (r *VideoRepository) GetUserVideos(ctx context.Context, authorUserID, searchPhrase string, sortOption entity.VideoSortOption, videoCount, offset int, isToGetPrivate bool) ([]entity.PreviewUserVideo, error) {
	// Prepare to collect the results
	var videos []entity.PreviewUserVideo

	// Validate and convert authorUserID to ObjectID
	_, err := bson.ObjectIDFromHex(authorUserID)
	if err != nil {
		return videos, fmt.Errorf("invalid authorUserID: %w", err)
	}

	_userView, err := r.GetUsersPreviewView(ctx, []string{authorUserID})
	if err != nil {
		return videos, err
	}
	userView := UserPreviewView{}
	if len(_userView) != 0 {
		userView = _userView[0]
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
		VideoEmbeddings    []float32         `bson:"videoEmbeddings"`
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

	_userView, err := r.GetUsersPreviewView(ctx, []string{videoInfoBSON.AuthorID})
	if err != nil {
		return entity.VideoInfo{}, err
	}

	userView := _userView[0]

	// Convert internal BSON struct to the entity.VideoInfo
	videoInfo = entity.VideoInfo{
		ID:                      videoInfoBSON.ID.Hex(),
		AuthorID:                videoInfoBSON.AuthorID,
		Timestamp:               videoInfoBSON.Timestamp,
		LikeCount:               videoInfoBSON.LikeCount,
		DislikeCount:            videoInfoBSON.DislikeCount,
		CommentCount:            videoInfoBSON.CommentCount,
		AvailableQualities:      videoInfoBSON.AvailableQualities,
		Description:             videoInfoBSON.Description,
		ViewsCount:              videoInfoBSON.ViewsCount,
		VisibilityType:          entity.VideoVisibilityType(videoInfoBSON.VisibilityTypeRaw),
		IsIndecent:              videoInfoBSON.IsIndecent == 1,
		PreviewImageRef:         videoInfoBSON.PreviewImageRef,
		Hash:                    videoInfoBSON.Hash,
		Lang:                    videoInfoBSON.Lang,
		Duration:                videoInfoBSON.Duration,
		VideoEmbeddings:         videoInfoBSON.VideoEmbeddings,
		AuthorAvatar:            userView.Avatar,
		AuthorName:              userView.Name,
		AuthorSubscriptionCount: int(userView.SubscriptionCount),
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

func (r *VideoRepository) AddComment(ctx context.Context, comment entity.AddComment) (string, error) {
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
		doc["parent_comment"] = nil
	}

	// 1. Capture the result of the insertion
	result, err := collection.InsertOne(ctx, doc)
	if err != nil {
		// Return empty string and the error
		return "", fmt.Errorf("failed to add comment: %w", err)
	}

	// 2. Extract the InsertedID and convert it to string
	if oid, ok := result.InsertedID.(bson.ObjectID); ok {
		return oid.Hex(), nil
	}

	// Fallback if the ID isn't an ObjectID for some reason
	return fmt.Sprintf("%v", result.InsertedID), nil
}

func (r *VideoRepository) GetUsersVideoReaction(ctx context.Context, videoID, userID string) (entity.UserReaction, error) {
	collection := r.DB_CONNECTION.Collection("VideoReaction")

	// Define a local struct to decode the result
	var result struct {
		ReactionType int32 `bson:"reaction_type"`
	}

	// Filter by video_id (hash) and user_id
	filter := bson.M{
		"video_id": videoID,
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

func (r *VideoRepository) IncreaseVideoCommentsCount(ctx context.Context, videoHash string) error {
	collection := r.DB_CONNECTION.Collection("Video")

	// Filter by the unique hash of the video
	filter := bson.M{"hash": videoHash}

	// Use $inc to atomically increment the views_count field by 1
	update := bson.M{
		"$inc": bson.M{
			"comment_count": 1,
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

func (r *VideoRepository) GetVideoComments(ctx context.Context, videoHash string, offset int, count int) ([]*pb.VideoComment, error) {
	collection := r.DB_CONNECTION.Collection("Comment")

	// 1. Fetch comments from MongoDB
	filter := bson.M{"video_id": videoHash}
	findOptions := options.Find().
		SetSkip(int64(offset)).
		SetLimit(int64(count)).
		SetSort(bson.D{{Key: "timestamp", Value: -1}})

	cursor, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to find comments: %w", err)
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()

	var rawComments []struct {
		ID            bson.ObjectID `bson:"_id"`
		UserID        string        `bson:"user_id"`
		Text          string        `bson:"text"`
		LikeCount     int32         `bson:"like_count"`
		DislikeCount  int32         `bson:"dislike_count"`
		Timestamp     int64         `bson:"timestamp"`
		ParentComment *string       `bson:"parent_comment"`
	}

	if err := cursor.All(ctx, &rawComments); err != nil {
		return nil, fmt.Errorf("failed to decode comments: %w", err)
	}

	if len(rawComments) == 0 {
		return []*pb.VideoComment{}, nil
	}

	// 2. Collect unique User IDs
	userIDs := make([]string, 0)
	userMap := make(map[string]bool)
	for _, c := range rawComments {
		if !userMap[c.UserID] {
			userMap[c.UserID] = true
			userIDs = append(userIDs, c.UserID)
		}
	}

	// 3. Batch fetch user information using your GetUsersPreviewView
	previews, err := r.GetUsersPreviewView(ctx, userIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user previews: %w", err)
	}

	// Map database struct (UserPreviewView) to Protobuf struct (pb.User)
	userLookup := make(map[string]*pb.User)
	for _, p := range previews {
		idStr := p.ID.Hex()
		userLookup[idStr] = &pb.User{
			Id:           idStr,
			Name:         p.Name,
			ThumbnailSrc: p.Avatar,
			// Note: SubscriptionCount is in UserPreviewView but not in pb.User
			// based on your provided struct. If you need it, add it to the proto.
		}
	}

	// 4. Build final Protobuf response
	result := make([]*pb.VideoComment, 0, len(rawComments))
	for _, c := range rawComments {
		parentID := ""
		if c.ParentComment != nil {
			parentID = *c.ParentComment
		}

		// Retrieve mapped user or create a placeholder
		user, exists := userLookup[c.UserID]
		if !exists {
			user = &pb.User{Id: c.UserID, Name: "Deleted User"}
		}

		result = append(result, &pb.VideoComment{
			Id:              c.ID.Hex(),
			Text:            c.Text,
			ParentCommentID: parentID,
			LikeCount:       c.LikeCount,
			DislikeCount:    c.DislikeCount,
			Timestamp:       c.Timestamp,
			User:            user,
			UserReaction:    0,
		})
	}

	return result, nil
}

func (r *VideoRepository) GetUserHistory(ctx context.Context, userID string, offset int, count int) ([]entity.PreviewUserVideo, error) {
	collection := r.DB_CONNECTION.Collection("UserWatchHistory")

	// --- STEP 1: Get Video Hashes from History ---
	opts := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}).
		SetSkip(int64(offset)).
		SetLimit(int64(count))

	cursor, err := collection.Find(ctx, bson.M{"user_id": userID}, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch history hashes: %w", err)
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()

	var historyHashes []string
	for cursor.Next(ctx) {
		var entry struct {
			VideoHash string `bson:"video_hash"`
		}
		if err := cursor.Decode(&entry); err == nil {
			historyHashes = append(historyHashes, entry.VideoHash)
		}
	}

	if len(historyHashes) == 0 {
		return []entity.PreviewUserVideo{}, nil
	}

	// --- STEP 2: Fetch Video Raw Data by Hashes ---
	videoCollection := r.DB_CONNECTION.Collection("Video")
	// Use $in to get all videos in this batch
	videoCursor, err := videoCollection.Find(ctx, bson.M{"hash": bson.M{"$in": historyHashes}})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch video data: %w", err)
	}
	defer func() {
		_ = videoCursor.Close(ctx)
	}()

	// Temporary map to store videos by hash for easy access and preserving history order
	videoMap := make(map[string]bson.M)
	var authorIDs []string

	for videoCursor.Next(ctx) {
		var rawVideo bson.M
		if err := videoCursor.Decode(&rawVideo); err == nil {
			hash := rawVideo["hash"].(string)
			videoMap[hash] = rawVideo
			authorIDs = append(authorIDs, rawVideo["author_id"].(string))
		}
	}

	// --- STEP 3: Get Author Info via helper function ---
	// Assuming GetUsersPreviewView returns a slice of UserPreviewView
	// and we map it by UserID for quick lookup
	usersPreview, err := r.GetUsersPreviewView(ctx, authorIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch author details: %w", err)
	}

	authorMap := make(map[string]UserPreviewView)
	for _, u := range usersPreview {
		authorMap[u.ID.Hex()] = u
	}

	// --- STEP 4: Combine Results (Preserving History Order) ---
	var finalVideos []entity.PreviewUserVideo
	for _, hash := range historyHashes {
		rawVideo, exists := videoMap[hash]
		if !exists {
			continue
		}

		// Parse titles (same logic as GetUserVideos)
		titleDict, _ := rawVideo["titles"].(bson.D)
		langCodeToLang := make(map[int]string)
		for _, item := range titleDict {
			val, _ := item.Value.(string)
			langCode, _ := entity.LanguageFromString(item.Key)
			langCodeToLang[int(langCode)] = val
		}

		authorID := rawVideo["author_id"].(string)
		authorInfo := authorMap[authorID]

		finalVideos = append(finalVideos, entity.PreviewUserVideo{
			Titles:           langCodeToLang,
			ThumbnailSrc:     rawVideo["preview_image_ref"].(string),
			CreatedTimestamp: int(rawVideo["timestamp"].(int32)),
			Views:            int(rawVideo["views_count"].(int32)),
			VisibilityType:   entity.VideoVisibilityType(rawVideo["visibility_type"].(int32)),
			VideoHash:        hash,
			AuthorID:         authorID,
			AuthorAvatar:     authorInfo.Avatar,
			AuthorName:       authorInfo.Name,
			Duration:         int(rawVideo["duration"].(int32)),
		})
	}

	return finalVideos, nil
}

func (r *VideoRepository) GetVideoEmbeddings(ctx context.Context, videoHashes []string) ([][]float32, error) {
	if len(videoHashes) == 0 {
		return [][]float32{}, nil
	}

	collection := r.DB_CONNECTION.Collection("Video")

	// 1. Define the filter to find all videos with the matching hashes
	filter := bson.M{"hash": bson.M{"$in": videoHashes}}

	// 2. Only project the fields we need (hash and videoEmbbedings) for efficiency
	projection := bson.M{"hash": 1, "videoEmbbedings": 1, "_id": 0}
	opts := options.Find().SetProjection(projection)

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to find video embeddings: %w", err)
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()

	// 3. Map results by hash to maintain the input order later
	embeddingMap := make(map[string][]float32)

	for cursor.Next(ctx) {
		var result struct {
			Hash       string    `bson:"hash"`
			Embeddings []float32 `bson:"videoEmbbedings"` // Matching your schema name
		}
		if err := cursor.Decode(&result); err != nil {
			return nil, fmt.Errorf("failed to decode video embedding: %w", err)
		}

		// Convert float32 slice to float64 slice
		conv := make([]float32, len(result.Embeddings))
		for i, v := range result.Embeddings {
			conv[i] = float32(v)
		}
		embeddingMap[result.Hash] = conv
	}

	// 4. Construct the final slice in the same order as the input videoHashes
	// This is crucial for matching the vectors back to the requested IDs
	finalEmbeddings := make([][]float32, 0, len(videoHashes))
	for _, hash := range videoHashes {
		if emb, exists := embeddingMap[hash]; exists {
			finalEmbeddings = append(finalEmbeddings, emb)
		}
	}

	return finalEmbeddings, nil
}

func (r *VideoRepository) GetUserLikedVideos(ctx context.Context, userID string) ([]entity.PreviewUserVideo, error) {
	reactionCollection := r.DB_CONNECTION.Collection("VideoReaction")

	// --- STEP 1: Get latest Liked Video IDs ---
	// Assuming reaction_type 1 represents a 'LIKE'
	filter := bson.M{
		"user_id":       userID,
		"reaction_type": entity.LIKE,
	}

	opts := options.Find().SetSort(bson.D{{Key: "timestamp", Value: -1}})

	cursor, err := reactionCollection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch liked reactions: %w", err)
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()

	var likedVideoIDs []bson.ObjectID
	for cursor.Next(ctx) {
		var entry struct {
			VideoID bson.ObjectID `bson:"video_id"`
		}
		if err := cursor.Decode(&entry); err == nil {
			likedVideoIDs = append(likedVideoIDs, entry.VideoID)
		}
	}

	if len(likedVideoIDs) == 0 {
		return []entity.PreviewUserVideo{}, nil
	}

	// --- STEP 2: Fetch Video Raw Data by IDs ---
	videoCollection := r.DB_CONNECTION.Collection("Video")
	videoCursor, err := videoCollection.Find(ctx, bson.M{"_id": bson.M{"$in": likedVideoIDs}})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch videos: %w", err)
	}
	defer func() {
		_ = videoCursor.Close(ctx)
	}()

	// Map videos by their ID string to preserve chronological "Like" order later
	videoMap := make(map[string]bson.M)
	var authorIDs []string

	for videoCursor.Next(ctx) {
		var rawVideo bson.M
		if err := videoCursor.Decode(&rawVideo); err == nil {
			id := rawVideo["_id"].(bson.ObjectID).Hex()
			videoMap[id] = rawVideo
			authorIDs = append(authorIDs, rawVideo["author_id"].(string))
		}
	}

	// --- STEP 3: Get Author Info ---
	usersPreview, err := r.GetUsersPreviewView(ctx, authorIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch author details: %w", err)
	}

	authorMap := make(map[string]UserPreviewView)
	for _, u := range usersPreview {
		authorMap[u.ID.Hex()] = u
	}

	// --- STEP 4: Combine into final structure ---
	var finalVideos []entity.PreviewUserVideo
	for _, vidID := range likedVideoIDs {
		rawVideo, exists := videoMap[vidID.Hex()]
		if !exists {
			continue
		}

		// Parse titles
		titleDict, _ := rawVideo["titles"].(bson.D)
		langCodeToLang := make(map[int]string)
		for _, item := range titleDict {
			val, _ := item.Value.(string)
			langCode, _ := entity.LanguageFromString(item.Key)
			langCodeToLang[int(langCode)] = val
		}

		authorID := rawVideo["author_id"].(string)
		authorInfo := authorMap[authorID]

		finalVideos = append(finalVideos, entity.PreviewUserVideo{
			Titles:           langCodeToLang,
			ThumbnailSrc:     rawVideo["preview_image_ref"].(string),
			CreatedTimestamp: int(rawVideo["timestamp"].(int32)),
			Views:            int(rawVideo["views_count"].(int32)),
			VisibilityType:   entity.VideoVisibilityType(rawVideo["visibility_type"].(int32)),
			VideoHash:        rawVideo["hash"].(string),
			AuthorID:         authorID,
			AuthorAvatar:     authorInfo.Avatar,
			AuthorName:       authorInfo.Name,
			Duration:         int(rawVideo["duration"].(int32)),
		})
	}

	return finalVideos, nil
}

func (r *VideoRepository) GetUserSubscriptions(ctx context.Context, userID string) ([]string, error) {
	// Note: Updated collection name to "UserSubscription" based on your schema
	collection := r.DB_CONNECTION.Collection("UserSubscription")

	// Filter where 'user_id' is the current user (the subscriber)
	filter := bson.M{"user_id": userID}

	// Project only the 'subscribed_user_id' field
	findOptions := options.Find().SetProjection(bson.M{
		"subscribed_user_id": 1,
		"_id":                0,
	})

	cursor, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user subscriptions: %w", err)
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()

	// Using a slice of structs to decode efficiently
	var results []struct {
		SubscribedUserID string `bson:"subscribed_user_id"`
	}

	if err := cursor.All(ctx, &results); err != nil {
		return nil, fmt.Errorf("failed to decode subscriptions: %w", err)
	}

	// Extract strings from the struct slice
	subscriptions := make([]string, len(results))
	for i, res := range results {
		subscriptions[i] = res.SubscribedUserID
	}

	return subscriptions, nil
}

func (r *VideoRepository) GetPreviewUserVideoInfo(ctx context.Context, videoIds []string) ([]entity.PreviewUserVideo, error) {
	if len(videoIds) == 0 {
		return []entity.PreviewUserVideo{}, nil
	}

	// Convert string IDs to ObjectIDs
	var objectIDs []bson.ObjectID
	for _, id := range videoIds {
		objID, err := bson.ObjectIDFromHex(id)
		if err == nil {
			objectIDs = append(objectIDs, objID)
		}
	}

	videoCollection := r.DB_CONNECTION.Collection("Video")

	// Step 1: Fetch Video documents
	cursor, err := videoCollection.Find(ctx, bson.M{"_id": bson.M{"$in": objectIDs}})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch video previews: %w", err)
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()

	videoMap := make(map[string]bson.M)
	var authorIDs []string

	for cursor.Next(ctx) {
		var rawVideo bson.M
		if err := cursor.Decode(&rawVideo); err == nil {
			id := rawVideo["_id"].(bson.ObjectID).Hex()
			videoMap[id] = rawVideo
			authorIDs = append(authorIDs, rawVideo["author_id"].(string))
		}
	}

	// Step 2: Fetch Author metadata
	usersPreview, err := r.GetUsersPreviewView(ctx, authorIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch authors for previews: %w", err)
	}

	authorMap := make(map[string]UserPreviewView)
	for _, u := range usersPreview {
		authorMap[u.ID.Hex()] = u
	}

	// Step 3: Map to entity and preserve input order
	var finalVideos []entity.PreviewUserVideo
	for _, id := range videoIds {
		rawVideo, exists := videoMap[id]
		if !exists {
			continue
		}

		// Parse titles (bson.D to map)
		titleDict, _ := rawVideo["titles"].(bson.D)
		langCodeToLang := make(map[int]string)
		for _, item := range titleDict {
			val, _ := item.Value.(string)
			langCode, _ := entity.LanguageFromString(item.Key)
			langCodeToLang[int(langCode)] = val
		}

		authorID := rawVideo["author_id"].(string)
		authorInfo := authorMap[authorID]

		finalVideos = append(finalVideos, entity.PreviewUserVideo{
			Titles:           langCodeToLang,
			ThumbnailSrc:     rawVideo["preview_image_ref"].(string),
			CreatedTimestamp: int(rawVideo["timestamp"].(int32)),
			Views:            int(rawVideo["views_count"].(int32)),
			VisibilityType:   entity.VideoVisibilityType(rawVideo["visibility_type"].(int32)),
			VideoHash:        rawVideo["hash"].(string),
			AuthorID:         authorID,
			AuthorAvatar:     authorInfo.Avatar,
			AuthorName:       authorInfo.Name,
			Duration:         int(rawVideo["duration"].(int32)),
		})
	}

	return finalVideos, nil
}

func (r *VideoRepository) SetUserVideoReaction(ctx context.Context, userID string, videoID string, reaction entity.UserReaction, timestamp int) error {
	reactionCollection := r.DB_CONNECTION.Collection("VideoReaction")

	// Convert string IDs to ObjectID if your schema uses them,
	// otherwise use the strings directly if your DB stores them as UUID strings.
	uid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("invalid user id: %w", err)
	}

	vid, err := bson.ObjectIDFromHex(videoID)
	if err != nil {
		return fmt.Errorf("invalid video id: %w", err)
	}

	// Filter to find the specific reaction record
	filter := bson.M{
		"user_id":  uid,
		"video_id": vid,
	}

	// Data to update/insert
	update := bson.M{
		"$set": bson.M{
			"reaction_type": int32(reaction),
			"timestamp":     timestamp,
		},
	}

	// Upsert: true creates the document if it doesn't exist
	opts := options.UpdateOne().SetUpsert(true)

	_, err = reactionCollection.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		return fmt.Errorf("failed to set user reaction: %w", err)
	}

	return nil
}

func (r *VideoRepository) SubscribeToUser(ctx context.Context, userID string, subscriptionUserID string, timestamp int) (bool, error) {
	collection := r.DB_CONNECTION.Collection("UserSubscription")

	// Filter to identify the unique relationship between the two users
	filter := bson.M{
		"user_id":            userID,
		"subscribed_user_id": subscriptionUserID,
	}

	// 1. Attempt to delete the record (Unsubscribe)
	result, err := collection.DeleteOne(ctx, filter)
	if err != nil {
		return false, fmt.Errorf("failed to execute unsubscribe check: %w", err)
	}

	// 2. If a document was deleted, the user has now UN-subscribed
	// Return false (current status: not subscribed)
	if result.DeletedCount > 0 {
		return false, nil
	}

	// 3. If no document was deleted, create the subscription (Subscribe)
	newSubscription := bson.M{
		"user_id":            userID,
		"subscribed_user_id": subscriptionUserID,
		"datetime":           int32(timestamp),
	}

	_, err = collection.InsertOne(ctx, newSubscription)
	if err != nil {
		return false, fmt.Errorf("failed to insert subscription: %w", err)
	}

	// 4. Return true (current status: subscribed)
	return true, nil
}

func (r *VideoRepository) IncreaseSubscriptionCount(ctx context.Context, userID string, count int) error {
	statsCollection := r.DB_CONNECTION.Collection("UserStatistic")

	// 1. Convert string ID to ObjectID
	objID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return fmt.Errorf("invalid userID format: %w", err)
	}

	// 2. Update the document using the $inc operator
	_, err = statsCollection.UpdateOne(
		ctx,
		bson.M{"_id": objID},
		bson.M{"$inc": bson.M{"subscription_count": int32(count)}},
		options.UpdateOne(),
	)

	if err != nil {
		return fmt.Errorf("failed to update subscription count: %w", err)
	}

	return nil
}

func (r *VideoRepository) SearchVideos(ctx context.Context, searchPhrase string, videoCount, offset int, isToGetPrivate bool) ([]entity.PreviewUserVideo, error) {
	var videos []entity.PreviewUserVideo
	collection := r.DB_CONNECTION.Collection("Video")

	// 1. Construct the filter
	filter := bson.M{}

	// If isToGetPrivate is false, only show public videos
	if !isToGetPrivate {
		filter["visibility_type"] = entity.VideoPublic
	}

	// Apply search filter on title/description
	if searchPhrase != "" {
		filter["$or"] = createSearchFilter(searchPhrase)
	}

	// 2. Define FindOptions (Defaulting to Latest for search)
	findOptions := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}).
		SetLimit(int64(videoCount)).
		SetSkip(int64(offset))

	// 3. Execute Query
	cursor, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to search videos: %w", err)
	}
	defer func() { _ = cursor.Close(ctx) }()

	// Temporary slice to hold raw data while we collect author IDs
	type rawVideoData struct {
		data     bson.M
		authorID string
	}
	var rawResults []rawVideoData
	authorIDsSet := make(map[string]struct{})

	for cursor.Next(ctx) {
		var raw bson.M
		if err := cursor.Decode(&raw); err != nil {
			return nil, err
		}

		aID := raw["author_id"].(string)
		authorIDsSet[aID] = struct{}{}
		rawResults = append(rawResults, rawVideoData{data: raw, authorID: aID})
	}

	// 4. Batch fetch all Authors involved in the search results
	uniqueAuthorIDs := make([]string, 0, len(authorIDsSet))
	for id := range authorIDsSet {
		uniqueAuthorIDs = append(uniqueAuthorIDs, id)
	}

	authorsPreview, err := r.GetUsersPreviewView(ctx, uniqueAuthorIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch authors for search: %w", err)
	}

	// Map authors for quick lookup by ID
	authorMap := make(map[string]UserPreviewView)
	for _, a := range authorsPreview {
		authorMap[a.ID.Hex()] = a
	}

	// 5. Final Mapping
	for _, item := range rawResults {
		raw := item.data
		author := authorMap[item.authorID]

		// Handle titles bson.D
		titleDict, _ := raw["titles"].(bson.D)
		langCodeToLang := make(map[int]string)
		for _, titleItem := range titleDict {
			val, _ := titleItem.Value.(string)
			langCode, _ := entity.LanguageFromString(titleItem.Key)
			langCodeToLang[int(langCode)] = val
		}

		videos = append(videos, entity.PreviewUserVideo{
			Titles:           langCodeToLang,
			ThumbnailSrc:     raw["preview_image_ref"].(string),
			CreatedTimestamp: int(raw["timestamp"].(int32)),
			Views:            int(raw["views_count"].(int32)),
			VisibilityType:   entity.VideoVisibilityType(raw["visibility_type"].(int32)),
			VideoHash:        raw["hash"].(string),
			AuthorID:         item.authorID,
			AuthorAvatar:     author.Avatar,
			AuthorName:       author.Name,
			Duration:         int(raw["duration"].(int32)),
		})
	}

	return videos, nil
}
