package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database

func Connect() {
	url := os.Getenv("DB")
	if url == "" {
		url = "mongodb://localhost:27017/blog"
		fmt.Println("      DB env not set, using default: mongodb://localhost:27017/blog")
	} else {
		fmt.Printf("      Connecting to: %s\n", url)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(url))
	if err != nil {
		log.Fatal("      [ERROR] Error connecting to database: ", err)
	}

	if err = client.Ping(ctx, nil); err != nil {
		log.Fatal("      [ERROR] Could not ping database. Is MongoDB running? ", err)
	}

	DB = client.Database("blog")
	fmt.Println("      Database connected successfully")
}

func GetCollection(name string) *mongo.Collection {
	return DB.Collection(name)
}
