// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"log"
	"os"

	"github.com/gittuf/visualizer/go-backend/internal/handlers"
	"github.com/gittuf/visualizer/go-backend/internal/logger"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("Error loading .env file")
	}

	// Initialize zap logger
	logger.Initialize()
	defer logger.Sync()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := newRouter().Run(":" + port); err != nil {
		logger.Sugar.Fatal(err)
	}
}

func newRouter() *gin.Engine {
	router := gin.Default()

	// CORS configuration for React frontend
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{
		"http://localhost:3000",
		"http://localhost:5173",
	}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	router.Use(cors.New(config))

	router.GET("/health", handlers.Health)

	// Remote repository endpoints
	router.POST("/commits", handlers.ListCommits)
	router.POST("/metadata", handlers.GetMetadata)
	router.POST("/policy-query", handlers.QueryPolicy)

	// Local repository endpoints
	router.POST("/commits-local", handlers.ListCommitsLocal)
	router.POST("/metadata-local", handlers.GetMetadataLocal)
	router.POST("/policy-query-local", handlers.QueryPolicyLocal)

	return router
}
