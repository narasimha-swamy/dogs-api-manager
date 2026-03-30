package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/imart/dogs-api-manager/internal/handler"
	"github.com/imart/dogs-api-manager/internal/middleware"
	"github.com/imart/dogs-api-manager/internal/repository"
	"github.com/imart/dogs-api-manager/internal/service"
)

//go:embed all:static
var staticFiles embed.FS

//go:embed seed/dogs.json
var seedData []byte

func main() {
	port := getEnv("PORT", "8080")
	dataPath := getEnv("DATA_PATH", "./data/dogs.json")
	ginMode := getEnv("GIN_MODE", "debug")

	gin.SetMode(ginMode)

	// Initialize repository
	repo, err := repository.NewJSONRepository(dataPath, seedData)
	if err != nil {
		log.Fatalf("Failed to initialize repository: %v", err)
	}

	// Initialize service and handler
	svc := service.NewBreedService(repo)
	h := handler.NewBreedHandler(svc)

	// Setup router
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())
	r.Use(middleware.RequestLogger())

	// Register API routes
	h.RegisterRoutes(r)

	// Serve frontend static files
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatalf("Failed to setup static files: %v", err)
	}
	r.GET("/", func(c *gin.Context) {
		data, err := fs.ReadFile(staticFS, "index.html")
		if err != nil {
			c.String(http.StatusInternalServerError, "failed to load page")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})
	r.StaticFS("/css", http.FS(mustSub(staticFS, "css")))
	r.StaticFS("/js", http.FS(mustSub(staticFS, "js")))

	// Setup HTTP server with graceful shutdown
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	go func() {
		log.Printf("Dogs API server starting on http://localhost:%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server stopped")
}

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		log.Fatalf("Failed to create sub filesystem for %s: %v", dir, err)
	}
	return sub
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
