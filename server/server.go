package server

import (
	"context"
	"fmt"
	"gridfs-rest-api/server/storage"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

func ServeGin() {
	log.Println("Ordering File-Server Gin...")

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC1123),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	}))
	r.Use(gin.Recovery())

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	port := os.Getenv("PORT")
	uri := os.Getenv("MONGODB_URI")
	dbName := os.Getenv("BUCKET_DB")

	storageClient, err := storage.InitStorage(
		ctx,
		uri,
		dbName,
	)
	if err != nil {
		log.Fatalf("Failed to init storage: %s", err.Error())
	}

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"identity": "file-server",
		})
	})

	AddLargeFileRoutes(r, storageClient)

	if port == "" {
		port = "8080"
	}
	config := fmt.Sprintf(":%s", port)
	log.Printf("Serving FS Gin on port :%s", port)
	r.Run(config)
}
