package controllers

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
	"realm1-task-api/auth"
	"realm1-task-api/database"
	"realm1-task-api/models"
)

func sendAuthResponse(c *gin.Context, status int, success bool, message string, data interface{}) {
	c.JSON(status, gin.H{
		"success": success,
		"message": message,
		"data":    data,
	})
}

func createTokenPair(user models.User) (gin.H, error) {
	accessToken, err := auth.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	refreshToken, err := auth.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	tokenRecord := models.RefreshToken{
		UserID:    user.ID,
		TokenHash: auth.HashRefreshToken(refreshToken),
		ExpiresAt: now.Add(auth.RefreshTokenDuration()),
		CreatedAt: now,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := database.RefreshTokenCollection.InsertOne(ctx, tokenRecord); err != nil {
		return nil, err
	}

	return gin.H{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"expires_in":    int(auth.AccessTokenDuration().Seconds()),
	}, nil
}

func Register() gin.HandlerFunc {
	return func(c *gin.Context) {
		var request models.RegisterRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			sendAuthResponse(c, http.StatusBadRequest, false, "Invalid JSON request", nil)
			return
		}

		request.Email = strings.ToLower(strings.TrimSpace(request.Email))
		if request.Email == "" || !strings.Contains(request.Email, "@") {
			sendAuthResponse(c, http.StatusBadRequest, false, "A valid email is required", nil)
			return
		}
		if len(request.Password) < 8 {
			sendAuthResponse(c, http.StatusBadRequest, false, "Password must be at least 8 characters", nil)
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		var existingUser models.User
		err := database.UserCollection.FindOne(ctx, bson.M{"email": request.Email}).Decode(&existingUser)
		if err == nil {
			sendAuthResponse(c, http.StatusConflict, false, "Email is already registered", nil)
			return
		}
		if err != mongo.ErrNoDocuments {
			sendAuthResponse(c, http.StatusInternalServerError, false, "Could not check user", nil)
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
		if err != nil {
			sendAuthResponse(c, http.StatusInternalServerError, false, "Could not secure password", nil)
			return
		}

		user := models.User{
			Email:     request.Email,
			Password:  string(hashedPassword),
			Role:      "user",
			CreatedAt: time.Now(),
		}

		result, err := database.UserCollection.InsertOne(ctx, user)
		if err != nil {
			sendAuthResponse(c, http.StatusInternalServerError, false, "Could not register user", nil)
			return
		}
		user.ID = result.InsertedID.(primitive.ObjectID)
		user.Password = ""

		sendAuthResponse(c, http.StatusCreated, true, "User registered", user)
	}
}

func Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		var request models.LoginRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			sendAuthResponse(c, http.StatusBadRequest, false, "Invalid JSON request", nil)
			return
		}

		request.Email = strings.ToLower(strings.TrimSpace(request.Email))
		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		var user models.User
		err := database.UserCollection.FindOne(ctx, bson.M{"email": request.Email}).Decode(&user)
		if err != nil {
			sendAuthResponse(c, http.StatusUnauthorized, false, "Invalid email or password", nil)
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
			sendAuthResponse(c, http.StatusUnauthorized, false, "Invalid email or password", nil)
			return
		}

		tokens, err := createTokenPair(user)
		if err != nil {
			sendAuthResponse(c, http.StatusInternalServerError, false, "Could not create tokens", nil)
			return
		}

		sendAuthResponse(c, http.StatusOK, true, "Login successful", tokens)
	}
}

func Refresh() gin.HandlerFunc {
	return func(c *gin.Context) {
		var request models.RefreshRequest
		if err := c.ShouldBindJSON(&request); err != nil || strings.TrimSpace(request.RefreshToken) == "" {
			sendAuthResponse(c, http.StatusBadRequest, false, "Refresh token is required", nil)
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		var tokenRecord models.RefreshToken
		err := database.RefreshTokenCollection.FindOne(ctx, bson.M{
			"token_hash": auth.HashRefreshToken(request.RefreshToken),
			"expires_at": bson.M{"$gt": time.Now()},
		}).Decode(&tokenRecord)
		if err != nil {
			sendAuthResponse(c, http.StatusUnauthorized, false, "Invalid or expired refresh token", nil)
			return
		}

		var user models.User
		err = database.UserCollection.FindOne(ctx, bson.M{"_id": tokenRecord.UserID}).Decode(&user)
		if err != nil {
			sendAuthResponse(c, http.StatusUnauthorized, false, "User not found", nil)
			return
		}

		_, err = database.RefreshTokenCollection.DeleteOne(ctx, bson.M{"_id": tokenRecord.ID})
		if err != nil {
			sendAuthResponse(c, http.StatusInternalServerError, false, "Could not rotate refresh token", nil)
			return
		}

		tokens, err := createTokenPair(user)
		if err != nil {
			sendAuthResponse(c, http.StatusInternalServerError, false, "Could not create new tokens", nil)
			return
		}

		sendAuthResponse(c, http.StatusOK, true, "Tokens refreshed", tokens)
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		sendAuthResponse(c, http.StatusOK, true, "Admin access granted", gin.H{
			"email": c.GetString("user_email"),
			"role":  c.GetString("user_role"),
		})
	}
}
