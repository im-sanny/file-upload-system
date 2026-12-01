package middleware

import (
	"FUS/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func AuthRequired(c *gin.Context) {
	accessToken, err := c.Cookie("accessToken")
	if err != nil || accessToken == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "no access token provided"})
		return
	}

	claims, err := utils.ValidateToken(accessToken)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
		return
	}

	if claims.UserId == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token payload"})
		return
	}

	// Convert the string claim into the uint your models use.
	userId, err := strconv.ParseUint(claims.UserId, 10, 64)
	if err != nil || userId == 0 {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token payload"})
		return
	}

	c.Set("userId", uint(userId))
	c.Next()
}
