package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	userapi "github.com/Thuya-Myint/user-auth/internal/api/http"
	"github.com/Thuya-Myint/user-auth/internal/cache"
	"github.com/Thuya-Myint/user-auth/internal/config"
	"github.com/Thuya-Myint/user-auth/internal/db"
	"github.com/Thuya-Myint/user-auth/internal/httpserver"
	"github.com/Thuya-Myint/user-auth/internal/repository/mongodb"
	"github.com/Thuya-Myint/user-auth/internal/repository/redis"
	"github.com/Thuya-Myint/user-auth/internal/service"
)

func main() {
	cfg := config.Load()

	// 1. Connect to MongoDB
	mongoClient, err := db.ConnectMongo(cfg.MongoURI)
	if err != nil {
		log.Fatal("MongoDB connection failed: ", err)
	}
	log.Println("MongoDB connected")

	// 2. Connect to Redis
	redisClient, err := cache.ConnectRedis(
		cfg.RedisAddr,
		cfg.RedisPassword,
		cfg.RedisDB,
	)
	if err != nil {
		log.Fatal("Redis connection failed: ", err)
	}
	log.Println("Redis connected")

	// 3. Initialize Repositories
	userRepo := mongodb.NewUserRepository(mongoClient.Database("user-auth"))
	userCache := redis.NewUserCache(redisClient, 1*time.Hour)

	// 4. Initialize Services
	userService := service.NewUserService(userRepo, userCache)

	// 5. Initialize Handlers
	userHandler := userapi.NewUserHandler(userService)

	// 6. Initialize Server
	addr := ":" + cfg.Port
	server := httpserver.New(addr, userHandler)

	// 7. Graceful Shutdown
	go func() {
		log.Printf("Starting %s in %s mode on %s", cfg.AppName, cfg.AppEnv, addr)
		if err := server.Start(); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := mongoClient.Disconnect(ctx); err != nil {
		log.Printf("Error disconnecting MongoDB: %v", err)
	}
	if err := redisClient.Close(); err != nil {
		log.Printf("Error closing Redis: %v", err)
	}

	log.Println("Server stopped")
}
