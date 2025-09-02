package config

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/event"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var DB *mongo.Database

func ConnectMongo() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	monitor := &event.CommandMonitor{
		Started: func(_ context.Context, e *event.CommandStartedEvent) {
			fmt.Println(e.Command)
		},
		Succeeded: func(_ context.Context, e *event.CommandSucceededEvent) {
			fmt.Println(e.Reply)
		},
		Failed: func(_ context.Context, e *event.CommandFailedEvent) {
			fmt.Println(e.Failure)
		},
	}

	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://localhost:27017").SetMonitor(monitor))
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
