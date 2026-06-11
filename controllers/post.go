package controllers

import (
	"context"
	"net/http"
	"time"

	"blog-go-backend/database"
	"blog-go-backend/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CreatePost(c *gin.Context) {
	var post models.Post
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	post.ID = primitive.NewObjectID()
	post.CreatedDate = time.Now()

	col := database.GetCollection("posts")
	_, err := col.InsertOne(context.Background(), post)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, "Post saved successfully")
}

func UpdatePost(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "invalid id"})
		return
	}

	var body bson.M
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	col := database.GetCollection("posts")
	result, err := col.UpdateOne(context.Background(), bson.M{"_id": id}, bson.M{"$set": body})
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"msg": "Post not found"})
		return
	}
	c.JSON(http.StatusOK, "post updated successfully")
}

func DeletePost(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "invalid id"})
		return
	}

	col := database.GetCollection("posts")
	_, err = col.DeleteOne(context.Background(), bson.M{"_id": id})
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, "post deleted successfully")
}

func GetPost(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "invalid id"})
		return
	}

	col := database.GetCollection("posts")
	var post models.Post
	err = col.FindOne(context.Background(), bson.M{"_id": id}).Decode(&post)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, post)
}

func GetAllPosts(c *gin.Context) {
	username := c.Query("username")
	category := c.Query("category")

	filter := bson.M{}
	if username != "" {
		filter = bson.M{"username": username}
	} else if category != "" {
		filter = bson.M{"categories": category}
	}

	col := database.GetCollection("posts")
	cursor, err := col.Find(context.Background(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	defer cursor.Close(context.Background())

	var posts []models.Post
	if err = cursor.All(context.Background(), &posts); err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
		return
	}
	if posts == nil {
		posts = []models.Post{}
	}
	c.JSON(http.StatusOK, posts)
}
