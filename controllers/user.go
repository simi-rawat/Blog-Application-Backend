package controllers

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"blog-go-backend/database"
	"blog-go-backend/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

type jwtClaims struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	jwt.RegisteredClaims
}

func SignupUser(c *gin.Context) {
	var body struct {
		Name     string `json:"name"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "Error while signing up user"})
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(body.Password), 10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "Error while signing up user"})
		return
	}

	user := models.User{
		ID:       primitive.NewObjectID(),
		Name:     body.Name,
		Username: body.Username,
		Password: string(hashed),
	}

	col := database.GetCollection("users")
	_, err = col.InsertOne(context.Background(), user)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			c.JSON(http.StatusBadRequest, gin.H{"msg": "Username already exists"})
			return
		}
		log.Printf("[SIGNUP] Error inserting user: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "Error while signing up user"})
		return
	}

	log.Printf("[SIGNUP] User created successfully: %s", body.Username)
	c.JSON(http.StatusOK, gin.H{"msg": "Signup successfull"})
}

func LoginUser(c *gin.Context) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		log.Printf("[LOGIN] Failed to parse request body: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"msg": "invalid request"})
		return
	}

	log.Printf("[LOGIN] Attempt for username: %s", body.Username)

	col := database.GetCollection("users")
	var user models.User
	err := col.FindOne(context.Background(), bson.M{"username": body.Username}).Decode(&user)
	if err != nil {
		log.Printf("[LOGIN] Username not found: %s, error: %v", body.Username, err)
		c.JSON(http.StatusBadRequest, gin.H{"msg": "Username does not match"})
		return
	}

	log.Printf("[LOGIN] User found: %s, checking password...", body.Username)

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password)); err != nil {
		log.Printf("[LOGIN] Password mismatch for user: %s", body.Username)
		c.JSON(http.StatusBadRequest, gin.H{"msg": "Password does not match"})
		return
	}

	accessClaims := &jwtClaims{
		ID:       user.ID.Hex(),
		Username: user.Username,
		Name:     user.Name,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		},
	}
	refreshClaims := &jwtClaims{
		ID:       user.ID.Hex(),
		Username: user.Username,
		Name:     user.Name,
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString([]byte(os.Getenv("ACCESS_SECRET_KEY")))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "error while login the user"})
		return
	}
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(os.Getenv("REFRESH_SECRET_KEY")))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "error while login the user"})
		return
	}

	tokenCol := database.GetCollection("tokens")
	tokenCol.InsertOne(context.Background(), models.Token{
		ID:    primitive.NewObjectID(),
		Token: refreshToken,
	})

	c.JSON(http.StatusOK, gin.H{
		"accessToken":  accessToken,
		"refreshToken": refreshToken,
		"name":         user.Name,
		"username":     user.Username,
	})
}

func LogoutUser(c *gin.Context) {
	var body struct {
		Token string `json:"token"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "invalid request"})
		return
	}

	col := database.GetCollection("tokens")
	col.DeleteOne(context.Background(), bson.M{"token": body.Token})
	c.JSON(http.StatusNoContent, gin.H{"msg": "logout successfull"})
}
