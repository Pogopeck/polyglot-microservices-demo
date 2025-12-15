// main.go
package main

import (
	"encoding/json"
	"os"
	"polyglot/go-auth/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	// Structured JSON logging (no extra deps)
	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		log := map[string]interface{}{
			"status":    param.StatusCode,
			"method":    param.Method,
			"path":      param.Path,
			"latency":   param.Latency.String(),
			"client_ip": param.ClientIP,
			"time":      param.TimeStamp.Format("2006-01-02 15:04:05"),
		}
		if param.ErrorMessage != "" {
			log["error"] = param.ErrorMessage
		}
		b, _ := json.Marshal(log)
		return string(b) + "\n"
	}))

	r.Use(gin.Recovery())

	r.POST("/login", handlers.Login)
	r.GET("/protected", handlers.Protected)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}