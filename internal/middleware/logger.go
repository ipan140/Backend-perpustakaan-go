package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger middleware: mencatat setiap request
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next() // lanjutkan request

		duration := time.Since(start)
		status := c.Writer.Status()
		log.Printf("[%d] %s %s in %v", status, c.Request.Method, c.Request.URL.Path, duration)
	}
}
