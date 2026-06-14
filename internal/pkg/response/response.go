package response

import "github.com/gin-gonic/gin"

// Error writes a consistent JSON error envelope.
func Error(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}
