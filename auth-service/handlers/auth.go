package handlers

import (
	"auth-service/jwt"
	"auth-service/middleware"
	"net/http"
	"shared/logger"

	gin "github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type User struct {
	//ID       string `json:"id"`
	Username string `json:"username"`
	//Email    string `json:"email"`
	Password string `json:"password"`
}

var users = map[string]string{}

// var users = []User{
// 	{ID: "1", Username: "John Doe", Email: "john.doe@example.com", Password: "password"},
// 	{ID: "2", Username: "Jane Doe", Email: "jane.doe@example.com", Password: "password"},
// }

func RegisterUser(c *gin.Context) {
	var user User
	if err := c.BindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if _, ok := users[user.Username]; ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User already exists"})
		return
	}

	users[user.Username] = user.Password
	logger.WithContext(c.Request.Context()).Info("User registered successfully", zap.String("username", user.Username))
	logger.WithContext(c.Request.Context()).Info("User registered successfully", zap.Any("user", user))
	c.JSON(http.StatusOK, gin.H{"message": "User registered successfully"})

}

func LoginUser(c *gin.Context) {
	var user User
	if err := c.BindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pass, exists := users[user.Username]
	if !exists || pass != user.Password {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	token, err := jwt.GenerateToken(user.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	logger.WithContext(c.Request.Context()).Info("Token generated successfully", zap.String("username", user.Username))

	c.JSON(http.StatusOK, gin.H{"token": token})
}

func ValidateToken(c *gin.Context) {
	token := c.GetHeader("Authorization")
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token is required"})
		return
	}

	//	username, err := jwt.ValidateToken(token)
	username, exists := c.MustGet(middleware.UserContextKey).(string)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	logger.WithContext(c.Request.Context()).Info("Token validated successfully", zap.String("username", username))

	c.JSON(http.StatusOK, gin.H{"message": "Token validated successfully", "valid": true, "username": username})
}
