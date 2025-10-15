package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v4"

	"github.com/Raghukingmaker/url-shortener/cache"
	"github.com/Raghukingmaker/url-shortener/handler"
	"github.com/Raghukingmaker/url-shortener/repository"
	"github.com/Raghukingmaker/url-shortener/service"
)

func apiKeyAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := os.Getenv("ADMIN_API_KEY")
		reqKey := c.GetHeader("X-API-KEY")
		if apiKey == "" || reqKey != apiKey {
			c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
			return
		}
		c.Next()
	}
}

func main() {
	// PostgreSQL DSN construction
	pgURL := os.Getenv("POSTGRES_URL")
	pgUser := os.Getenv("POSTGRES_USER")
	pgPass := os.Getenv("POSTGRES_PASSWORD")
	pgDB := os.Getenv("POSTGRES_DB")
	if pgURL == "" || pgUser == "" || pgPass == "" || pgDB == "" {
		log.Fatal("Missing PostgreSQL environment variables")
	}
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable", pgUser, pgPass, pgURL, pgDB)

	// connect to PostgreSQL
	db, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer db.Close(context.Background())

	// Redis configuration
	redisURL := os.Getenv("REDIS_URL")
	redisPassword := os.Getenv("REDIS_PASSWORD")
	if redisURL == "" {
		log.Fatal("Missing REDIS_URL environment variable")
	}
	var redisHost, redisPort string
	parts := strings.Split(redisURL, ":")
	if len(parts) == 2 {
		redisHost = parts[0]
		redisPort = parts[1]
	} else {
		redisHost = redisURL
		redisPort = "6379"
	}

	redisCfg := cache.Config{
		Host:     redisHost,
		Port:     redisPort,
		Password: redisPassword,
		DB:       0,
	}
	cache, err := cache.NewCache(redisCfg)
	if err != nil {
		log.Printf("Warning: Failed to connect to Redis: %v. Continuing without cache.", err)
		cache = nil
	} else {
		defer cache.Close()
	}

	repo := repository.NewRepository(db)
	svc := service.NewService(repo, cache)
	h := handler.NewHandler(svc)

	// setup router
	r := gin.Default()

	// API v1 group
	v1 := r.Group("/api/v1")
	{
		// Public endpoints
		v1.POST("/shorten", h.Shorten)
		v1.GET("/url/:code", h.Redirect)

		// Admin endpoints (protected by API key middleware)
		admin := v1.Group("/admin", apiKeyAuthMiddleware())
		{
			admin.GET("/urls", h.ListURLs)
			admin.GET("/stats", h.GetStats)
		}
	}

	// Short URL redirect endpoint
	r.GET("/:code", h.Redirect)

	// create server - read PORT from env (default 8080)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// log base URL if provided (helpful when using reverse proxies)
	base := os.Getenv("BASE_URL")
	if base != "" {
		log.Printf("Base URL: %s\n", base)
	}

	// start server
	go func() {
		log.Printf("Server running on port %s\n", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	fmt.Println("Server exiting")
}
