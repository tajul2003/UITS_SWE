package database

import (
	"context"
	"log"
	"time"

	"uits_swe/configs"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoClient global variable for hold client
var MongoClient *mongo.Client

func ConnectDB() {
	mongoURI := configs.EnvConfig("MONGO_URI")
	if mongoURI == "" {
		log.Fatal("MONGO_URI is not set in the .env file")
	}

	// create client instance
	client, err := mongo.NewClient(options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// try to connect database
	err = client.Connect(ctx)
	if err != nil {
		log.Fatal(err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("Failed to ping MongoDB: ", err)
	}

	MongoClient = client
	log.Println("Successfully connected to MongoDB!")
}

func GetCollection(collectionName string) *mongo.Collection {
	dbName := configs.EnvConfig("DB_NAME")
	if dbName == "" {
		log.Fatal("DB_NAME is not set in the .env file")
	}

	collection := MongoClient.Database(dbName).Collection(collectionName)
	return collection
}
