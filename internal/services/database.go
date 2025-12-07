package services

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	"gymnastics-go-server/internal/config"
	"gymnastics-go-server/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/gridfs"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type DatabaseService struct {
	client   *mongo.Client
	database *mongo.Database
	fs       *gridfs.Bucket
	config   *config.Config
}

func NewDatabaseService(cfg *config.Config) (*DatabaseService, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Use the SetServerAPIOptions() method to set the version of the Stable API on the client
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	clientOptions := options.Client().ApplyURI(cfg.Database.URI).SetServerAPIOptions(serverAPI)

	// Add connection options similar to Python server
	clientOptions.SetServerSelectionTimeout(10 * time.Second)
	clientOptions.SetConnectTimeout(20 * time.Second)
	clientOptions.SetSocketTimeout(120 * time.Second) // Increased for large file streaming
	clientOptions.SetHeartbeatInterval(10 * time.Second)

	// Connection pooling for better performance
	clientOptions.SetMaxPoolSize(20)
	clientOptions.SetMinPoolSize(5)
	clientOptions.SetMaxConnIdleTime(30 * time.Second)
	clientOptions.SetMaxConnecting(10)

	// Connect to MongoDB
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Send a ping to confirm a successful connection
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	database := client.Database(cfg.Database.Database)

	// Initialize GridFS bucket
	fs, err := gridfs.NewBucket(database)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize GridFS bucket: %w", err)
	}

	log.Println("✅ Connected to MongoDB successfully with GridFS support")

	return &DatabaseService{
		client:   client,
		database: database,
		fs:       fs,
		config:   cfg,
	}, nil
}

func (ds *DatabaseService) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return ds.client.Disconnect(ctx)
}

func (ds *DatabaseService) HealthCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return ds.client.Ping(ctx, readpref.Primary())
}

// Session operations
func (ds *DatabaseService) CreateSession(session *models.Session) (string, error) {
	collection := ds.database.Collection("sessions")

	session.CreatedAt = time.Now()
	session.UpdatedAt = session.CreatedAt

	result, err := collection.InsertOne(context.Background(), session)
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}

	return result.InsertedID.(primitive.ObjectID).Hex(), nil
}

func (ds *DatabaseService) GetSession(sessionID string) (*models.Session, error) {
	collection := ds.database.Collection("sessions")

	objectID, err := primitive.ObjectIDFromHex(sessionID)
	if err != nil {
		return nil, fmt.Errorf("invalid session ID: %w", err)
	}

	var session models.Session
	err = collection.FindOne(context.Background(), bson.M{"_id": objectID}).Decode(&session)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("session not found")
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	return &session, nil
}

func (ds *DatabaseService) GetSessionByVideoFilename(filename string) (*models.Session, error) {
	collection := ds.database.Collection("sessions")

	var session models.Session
	err := collection.FindOne(context.Background(), bson.M{
		"$or": []bson.M{
			{"original_filename": filename},
			{"processed_video_filename": filename},
		},
	}).Decode(&session)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("session not found for filename: %s", filename)
		}
		return nil, fmt.Errorf("failed to get session by filename: %w", err)
	}

	return &session, nil
}

func (ds *DatabaseService) GetAllSessions() ([]models.Session, error) {
	collection := ds.database.Collection("sessions")

	cursor, err := collection.Find(context.Background(), bson.M{})
	if err != nil {
		return nil, fmt.Errorf("failed to get sessions: %w", err)
	}
	defer cursor.Close(context.Background())

	var sessions []models.Session
	if err := cursor.All(context.Background(), &sessions); err != nil {
		return nil, fmt.Errorf("failed to decode sessions: %w", err)
	}

	return sessions, nil
}

func (ds *DatabaseService) UpdateSession(sessionID string, update bson.M) error {
	collection := ds.database.Collection("sessions")

	objectID, err := primitive.ObjectIDFromHex(sessionID)
	if err != nil {
		return fmt.Errorf("invalid session ID: %w", err)
	}

	update["updated_at"] = time.Now()

	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objectID},
		bson.M{"$set": update},
	)

	if err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	return nil
}

// GridFS operations
func (ds *DatabaseService) UploadVideoToGridFS(filename string, data []byte, metadata map[string]interface{}) (string, error) {

	// Create upload stream
	uploadStream, err := ds.fs.OpenUploadStreamWithID(primitive.NewObjectID(), filename)
	if err != nil {
		return "", fmt.Errorf("failed to create upload stream: %w", err)
	}
	defer uploadStream.Close()

	// Write data
	_, err = uploadStream.Write(data)
	if err != nil {
		return "", fmt.Errorf("failed to write data to GridFS: %w", err)
	}

	log.Printf("📁 Uploaded video to GridFS: %s (%d bytes)", filename, len(data))
	return uploadStream.FileID.(primitive.ObjectID).Hex(), nil
}

func (ds *DatabaseService) GetVideoFromGridFS(videoID string) ([]byte, error) {

	objectID, err := primitive.ObjectIDFromHex(videoID)
	if err != nil {
		return nil, fmt.Errorf("invalid video ID: %w", err)
	}

	// Create download stream
	downloadStream, err := ds.fs.OpenDownloadStream(objectID)
	if err != nil {
		return nil, fmt.Errorf("failed to create download stream: %w", err)
	}
	defer downloadStream.Close()

	// Read all data
	data, err := io.ReadAll(downloadStream)
	if err != nil {
		return nil, fmt.Errorf("failed to read video data: %w", err)
	}

	log.Printf("📁 Retrieved video from GridFS: %s (%d bytes)", videoID, len(data))
	return data, nil
}

func (ds *DatabaseService) GetVideoInfoFromGridFS(videoID string) (*models.VideoMetadata, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(videoID)
	if err != nil {
		return nil, fmt.Errorf("invalid video ID: %w", err)
	}

	// Get file info from GridFS
	cursor, err := ds.fs.Find(bson.M{"_id": objectID})
	if err != nil {
		return nil, fmt.Errorf("failed to find video info: %w", err)
	}
	defer cursor.Close(ctx)

	var fileInfo bson.M
	if !cursor.Next(ctx) {
		return nil, fmt.Errorf("video not found")
	}

	if err := cursor.Decode(&fileInfo); err != nil {
		return nil, fmt.Errorf("failed to decode video info: %w", err)
	}

	metadata := &models.VideoMetadata{
		ID:          fileInfo["_id"].(primitive.ObjectID),
		Filename:    fileInfo["filename"].(string),
		ContentType: "video/mp4",
		Length:      fileInfo["length"].(int64),
		UploadDate:  fileInfo["uploadDate"].(primitive.DateTime).Time(),
	}

	return metadata, nil
}

func (ds *DatabaseService) StreamVideoFromGridFS(videoID string, start, end int64) ([]byte, error) {
	objectID, err := primitive.ObjectIDFromHex(videoID)
	if err != nil {
		return nil, fmt.Errorf("invalid video ID: %w", err)
	}

	// Create download stream
	downloadStream, err := ds.fs.OpenDownloadStream(objectID)
	if err != nil {
		return nil, fmt.Errorf("failed to create download stream: %w", err)
	}
	defer downloadStream.Close()

	// Get file size
	fileSize := downloadStream.GetFile().Length

	// For large files, use chunked reading instead of reading everything into memory
	threshold := ds.config.Video.LargeFileThreshold
	if threshold == 0 {
		threshold = 10 * 1024 * 1024 // Default 10MB threshold
	}
	if fileSize > threshold {
		return ds.streamLargeFileChunked(downloadStream, start, end, fileSize)
	}

	// For smaller files, read all data (existing behavior)
	allData, err := io.ReadAll(downloadStream)
	if err != nil {
		return nil, fmt.Errorf("failed to read video data: %w", err)
	}

	// Slice the requested range
	if start >= int64(len(allData)) {
		return []byte{}, nil
	}
	if end >= int64(len(allData)) {
		end = int64(len(allData)) - 1
	}

	rangeData := allData[start : end+1]
	log.Printf("📁 Streamed video range from GridFS: %s (%d-%d, %d bytes)", videoID, start, end, len(rangeData))
	return rangeData, nil
}

// streamLargeFileChunked handles large files with chunked reading
func (ds *DatabaseService) streamLargeFileChunked(stream *gridfs.DownloadStream, start, end, fileSize int64) ([]byte, error) {
	// Validate range
	if start >= fileSize {
		return []byte{}, nil
	}
	if end >= fileSize {
		end = fileSize - 1
	}

	// For large files, we need to read the entire file and slice the range
	// This is because GridFS DownloadStream doesn't support seeking
	// In a production environment, you might want to implement a more sophisticated
	// streaming approach or use MongoDB's native streaming capabilities

	allData, err := io.ReadAll(stream)
	if err != nil {
		return nil, fmt.Errorf("failed to read large file: %w", err)
	}

	// Slice the requested range
	rangeData := allData[start : end+1]
	log.Printf("📁 Streamed large video range: (%d-%d, %d bytes)", start, end, len(rangeData))
	return rangeData, nil
}

func min(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func (ds *DatabaseService) UploadAnalyticsToGridFS(filename string, data []byte, metadata map[string]interface{}) (string, error) {

	// Create upload stream
	uploadStream, err := ds.fs.OpenUploadStreamWithID(primitive.NewObjectID(), filename)
	if err != nil {
		return "", fmt.Errorf("failed to create upload stream: %w", err)
	}
	defer uploadStream.Close()

	// Write data
	_, err = uploadStream.Write(data)
	if err != nil {
		return "", fmt.Errorf("failed to write analytics data to GridFS: %w", err)
	}

	log.Printf("📊 Uploaded analytics to GridFS: %s (%d bytes)", filename, len(data))
	return uploadStream.FileID.(primitive.ObjectID).Hex(), nil
}

func (ds *DatabaseService) GetAnalyticsFromGridFS(analyticsID string) (*models.AnalyticsData, error) {

	objectID, err := primitive.ObjectIDFromHex(analyticsID)
	if err != nil {
		return nil, fmt.Errorf("invalid analytics ID: %w", err)
	}

	// Create download stream
	downloadStream, err := ds.fs.OpenDownloadStream(objectID)
	if err != nil {
		return nil, fmt.Errorf("failed to create download stream: %w", err)
	}
	defer downloadStream.Close()

	// Read all data
	data, err := io.ReadAll(downloadStream)
	if err != nil {
		return nil, fmt.Errorf("failed to read analytics data: %w", err)
	}

	// Parse JSON data
	var analyticsData models.AnalyticsData
	err = bson.Unmarshal(data, &analyticsData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse analytics data: %w", err)
	}

	log.Printf("📊 Retrieved analytics from GridFS: %s (%d bytes)", analyticsID, len(data))
	return &analyticsData, nil
}

// Additional methods from Python server
func (ds *DatabaseService) GetSessionsByUser(userID string) ([]models.Session, error) {
	collection := ds.database.Collection("sessions")

	cursor, err := collection.Find(context.Background(), bson.M{"user_id": userID})
	if err != nil {
		return nil, fmt.Errorf("failed to get sessions by user: %w", err)
	}
	defer cursor.Close(context.Background())

	var sessions []models.Session
	if err := cursor.All(context.Background(), &sessions); err != nil {
		return nil, fmt.Errorf("failed to decode sessions: %w", err)
	}

	return sessions, nil
}

func (ds *DatabaseService) DeleteSession(sessionID string) error {
	collection := ds.database.Collection("sessions")

	objectID, err := primitive.ObjectIDFromHex(sessionID)
	if err != nil {
		return fmt.Errorf("invalid session ID: %w", err)
	}

	_, err = collection.DeleteOne(context.Background(), bson.M{"_id": objectID})
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}

	return nil
}

func (ds *DatabaseService) GetProcessedVideos() ([]map[string]interface{}, error) {
	collection := ds.database.Collection("sessions")

	cursor, err := collection.Find(context.Background(), bson.M{
		"$or": []bson.M{
			{"processed_video_filename": bson.M{"$ne": ""}},
			{"gridfs_video_id": bson.M{"$ne": ""}},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get processed videos: %w", err)
	}
	defer cursor.Close(context.Background())

	var results []map[string]interface{}
	if err := cursor.All(context.Background(), &results); err != nil {
		return nil, fmt.Errorf("failed to decode processed videos: %w", err)
	}

	return results, nil
}

// SaveClassificationResults saves classification results to MongoDB session
func (ds *DatabaseService) SaveClassificationResults(sessionID string, classifications map[string]interface{}) error {
	collection := ds.database.Collection("sessions")

	objectID, err := primitive.ObjectIDFromHex(sessionID)
	if err != nil {
		return fmt.Errorf("invalid session ID: %w", err)
	}

	update := bson.M{
		"updated_at":                  time.Now(),
		"classification_results":      classifications,
		"classification_completed_at": time.Now(),
	}

	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objectID},
		bson.M{"$set": update},
	)

	if err != nil {
		return fmt.Errorf("failed to save classification results: %w", err)
	}

	log.Printf("✅ Saved classification results for session: %s", sessionID)
	return nil
}

// SaveMetricsResults saves metrics results from metrics server to MongoDB session
func (ds *DatabaseService) SaveMetricsResults(sessionID string, metricsResults []interface{}) error {
	collection := ds.database.Collection("sessions")

	objectID, err := primitive.ObjectIDFromHex(sessionID)
	if err != nil {
		return fmt.Errorf("invalid session ID: %w", err)
	}

	update := bson.M{
		"updated_at":                time.Now(),
		"metrics_results":           metricsResults,
		"metrics_completed_at":      time.Now(),
		"agent_processing_status":   "pending",  // Mark as ready for agent worker
		"ready_for_agent_at":        time.Now(),
	}

	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objectID},
		bson.M{"$set": update},
	)

	if err != nil {
		return fmt.Errorf("failed to save metrics results: %w", err)
	}

	log.Printf("✅ Saved metrics results for session: %s (%d frames)", sessionID, len(metricsResults))
	log.Printf("🤖 Session marked for agent processing: %s", sessionID)
	return nil
}

// SaveCompleteAnalysis saves both classification and metrics results together
func (ds *DatabaseService) SaveCompleteAnalysis(sessionID string, classifications map[string]interface{}, metricsResults []interface{}) error {
	collection := ds.database.Collection("sessions")

	objectID, err := primitive.ObjectIDFromHex(sessionID)
	if err != nil {
		return fmt.Errorf("invalid session ID: %w", err)
	}

	update := bson.M{
		"updated_at":                  time.Now(),
		"classification_results":      classifications,
		"metrics_results":             metricsResults,
		"classification_completed_at": time.Now(),
		"metrics_completed_at":        time.Now(),
		"analysis_status":             "completed",
	}

	_, err = collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objectID},
		bson.M{"$set": update},
	)

	if err != nil {
		return fmt.Errorf("failed to save complete analysis: %w", err)
	}

	log.Printf("✅ Saved complete analysis (classification + metrics) for session: %s", sessionID)
	return nil
}

// UpsertSessionByFilename creates or updates a session by filename (similar to Python server)
func (ds *DatabaseService) UpsertSessionByFilename(session *models.Session) (string, error) {
	collection := ds.database.Collection("sessions")

	if session.OriginalFilename == "" {
		return "", fmt.Errorf("original_filename is required for upsert")
	}

	// Find existing session
	var existingSession models.Session
	err := collection.FindOne(context.Background(), bson.M{
		"original_filename": session.OriginalFilename,
	}).Decode(&existingSession)

	if err != nil && err != mongo.ErrNoDocuments {
		return "", fmt.Errorf("failed to check for existing session: %w", err)
	}

	now := time.Now()
	session.UpdatedAt = now

	if err == mongo.ErrNoDocuments {
		// Create new session
		session.CreatedAt = now
		session.ID = primitive.NewObjectID()

		result, err := collection.InsertOne(context.Background(), session)
		if err != nil {
			return "", fmt.Errorf("failed to create session: %w", err)
		}

		sessionID := result.InsertedID.(primitive.ObjectID).Hex()
		log.Printf("✅ Created new session: %s", sessionID)
		return sessionID, nil
	} else {
		// Update existing session
		session.ID = existingSession.ID
		session.CreatedAt = existingSession.CreatedAt

		_, err = collection.UpdateOne(
			context.Background(),
			bson.M{"_id": existingSession.ID},
			bson.M{"$set": session},
		)

		if err != nil {
			return "", fmt.Errorf("failed to update session: %w", err)
		}

		sessionID := existingSession.ID.Hex()
		log.Printf("✅ Updated existing session: %s", sessionID)
		return sessionID, nil
	}
}
