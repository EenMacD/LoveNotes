package handlers

import (
	"net/http"

	"love-notes-backend/internal/database"

	"github.com/gin-gonic/gin"
)

// GetStats returns system statistics (admin only)
func GetStats(db *database.FirestoreDB) gin.HandlerFunc {
	return func(c *gin.Context) {
		stats, err := db.GetStats(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to get system statistics",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"stats": stats,
		})
	}
}




