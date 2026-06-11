package middleware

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
)

type Claims struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	jwt.RegisteredClaims
}

func AuthenticateToken(c *gin.Context) {
	authHeader := c.GetHeader("authorization")
	if authHeader == "" {
		log.Printf("[AUTH] Unauthorized request to %s - token missing", c.Request.URL.Path)
		c.JSON(http.StatusUnauthorized, gin.H{"msg": "token is missing"})
		c.Abort()
		return
	}

	parts := strings.Split(authHeader, " ")
	tokenStr := parts[len(parts)-1]

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("ACCESS_SECRET_KEY")), nil
	})

	if err != nil || !token.Valid {
		log.Printf("[AUTH] Invalid token for request to %s: %v", c.Request.URL.Path, err)
		c.JSON(http.StatusForbidden, gin.H{"msg": "invalid token"})
		c.Abort()
		return
	}

	log.Printf("[AUTH] Authenticated user: %s -> %s", claims.Username, c.Request.URL.Path)
	c.Set("username", claims.Username)
	c.Set("name", claims.Name)
	c.Next()
}

func CreateNewToken(c *gin.Context) {
	var body struct {
		Token string `json:"token"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"msg": "Refresh token is missing"})
		return
	}

	parts := strings.Split(body.Token, " ")
	refreshTokenStr := parts[len(parts)-1]

	col := database.GetCollection("tokens")
	var stored models.Token
	err := col.FindOne(context.Background(), bson.M{"token": refreshTokenStr}).Decode(&stored)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"msg": "Refresh token is not valid"})
		return
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(refreshTokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("REFRESH_SECRET_KEY")), nil
	})

	if err != nil || !token.Valid {
		c.JSON(http.StatusInternalServerError, gin.H{"msg": "invalid refresh token"})
		return
	}

	newClaims := &Claims{
		ID:       claims.ID,
		Username: claims.Username,
		Name:     claims.Name,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		},
	}
	accessToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, newClaims).SignedString([]byte(os.Getenv("ACCESS_SECRET_KEY")))
	c.JSON(http.StatusOK, gin.H{"accessToken": accessToken})
}
