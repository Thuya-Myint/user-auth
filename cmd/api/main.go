package main

import (
	"log"

	"github.com/Thuya-Myint/user-auth/internal/cache"
	"github.com/Thuya-Myint/user-auth/internal/config"
	"github.com/Thuya-Myint/user-auth/internal/db"
	"github.com/Thuya-Myint/user-auth/internal/httpserver"
)

func main(){
	cfg :=config.Load()

	mongoClient, err:=db.ConnectMongo(cfg.MongoURI)
	if err !=nil{
		log.Fatal("Since, Mongo connecton Failed and server refused to start! error : ",err)
	}
	log.Println("MongoDB connected")

	redisClient, err:=cache.ConnectRedis(
		cfg.RedisAddr,
		cfg.RedisPassword,
		cfg.RedisDB,
	)
	if err!=nil{
		log.Fatal("Since, Redis connecton Failed and server refused to start! error : ",err)
	}
	log.Println("Redis connected")

	_ = mongoClient  
	_ = redisClient 

	addr := ":" + cfg.Port
	server :=httpserver.New(addr)
	log.Printf(
		"Starting %s in %s mode on %s",
		cfg.AppName,
		cfg.AppEnv,
		addr,
	)
	if err :=server.Start(); err!=nil{
		log.Fatalf("Failed to start server: %v", err)
	}
}
