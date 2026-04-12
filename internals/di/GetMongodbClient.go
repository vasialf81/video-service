package di

import (
	"context"
	"fmt"
	"os"

	log "github.com/sirupsen/logrus"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

var mongoDatabase *mongo.Database

// GetMongodbClient initializes and returns a MongoDB database
func GetMongodbClient(ctx context.Context) *mongo.Database {
	if mongoDatabase != nil {
		return mongoDatabase
	}

	// Read environment variables
	host := os.Getenv("MONGO_HOST")
	port := os.Getenv("MONGO_PORT")
	user := os.Getenv("MONGO_USER")
	password := os.Getenv("MONGO_PASSWORD")
	dbName := os.Getenv("MONGO_DB")

	if host == "" || port == "" || user == "" || password == "" || dbName == "" {
		log.Fatal("MongoDB environment variables are not properly set")
	}

	// Build MongoDB URI
	uri := fmt.Sprintf("mongodb://%s:%s@%s:%s/%s?authSource=admin", user, password, host, port, dbName)

	// Set client options
	clientOptions := options.Client().ApplyURI(uri)

	client, err := mongo.Connect(clientOptions)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	// Ping to confirm connection
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		log.Fatalf("Failed to ping MongoDB: %v", err)
	}

	log.Infof("Connected to MongoDB database: %s", dbName)

	// Get a handle to the database
	mongoDatabase = client.Database(dbName)
	return mongoDatabase
}
