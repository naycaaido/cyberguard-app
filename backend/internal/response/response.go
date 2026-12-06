// Package response centralizes the API JSON envelope so every handler returns
// the same shapes.
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Error writes {"error":{"message":...}} (plus optional per-field messages) and
// aborts the request.
func Error(c *gin.Context, status int, message string, fields map[string]string) {
	e := gin.H{"message": message}
	if len(fields) > 0 {
		e["fields"] = fields
	}
	c.AbortWithStatusJSON(status, gin.H{"error": e})
}

// Data writes {"data":...}.
func Data(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

// OK writes {"data":...} with status 200.
func OK(c *gin.Context, data any) {
	Data(c, http.StatusOK, data)
}

// Page writes {"data":[...],"pagination":{...}}.
func Page(c *gin.Context, items any, page, perPage, total int) {
	c.JSON(http.StatusOK, gin.H{
		"data": items,
		"pagination": gin.H{
			"page":     page,
			"per_page": perPage,
			"total":    total,
		},
	})
}
