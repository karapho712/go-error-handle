package config

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var DB *mongo.Database

func ConnectMongo() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatal("Failed to connect to mongoDB", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("Mongodb ping error", err)
	}

	DB = client.Database("golang-error-handle")
	log.Println("MongoDB connected")
}

func GetCollection(name string) *mongo.Collection {
	return DB.Collection(name)
}
