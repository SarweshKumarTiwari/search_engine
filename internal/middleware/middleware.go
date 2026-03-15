package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		c.Next()
		endTime := time.Now()
		latency := endTime.Sub(startTime)
		method := c.Request.Method
		path := c.Request.URL.Path
		status := c.Writer.Status()
		if status >= 400 {
			gin.DefaultWriter.Write([]byte(
				"❌ " + method + " " + path + " " +
					http.StatusText(status) + " " + latency.String() + "\n",
			))
		} else {
			gin.DefaultWriter.Write([]byte(
				"✅ " + method + " " + path + " " +
					http.StatusText(status) + " " + latency.String() + "\n",
			))
		}
	}
}

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				gin.DefaultWriter.Write([]byte("🚨 Panic recovered: " + err.(string) + "\n"))
				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}()
		c.Next()
	}
}
