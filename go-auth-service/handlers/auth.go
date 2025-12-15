// handlers/auth.go
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"polyglot/go-auth/models"
	"polyglot/go-auth/utils"
)

var users = []models.User{
	{ID: "1", Username: "alice", Password: "password123"},
}

func Login(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	for _, u := range users {
		if u.Username == req.Username && u.Password == req.Password {
			token, _ := utils.GenerateJWT(u.Username)
			c.JSON(http.StatusOK, gin.H{"token": token})
			return
		}
	}
	c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
}

func Protected(c *gin.Context) {
	tokenStr := c.GetHeader("Authorization")
	if tokenStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
		return
	}
	token, err := utils.ValidateToken(tokenStr)
	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	// Extract claims safely
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		username := claims["username"].(string)
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello from Go Auth Service!",
			"user":    username,
		})
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid claims"})
	}
}