package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func MaxUploadSize(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > limit {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": "File too large (Header check)",
			})
			c.Abort()
			return
		}

		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)

		c.Next()
	}
}

// example: AllowedTypes([]string{"image/jpeg", "image/png"})
func AllowedTypes(types []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		file, err := c.FormFile("image")
		if err != nil {
			c.Next()
			return
		}

		contentType := file.Header.Get("Content-Type")
		allowed := false
		for _, t := range types {
			if contentType == t {
				allowed = true
				break
			}
		}

		if !allowed {
			c.JSON(http.StatusUnsupportedMediaType, gin.H{
				"error": "File type not allowed",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
