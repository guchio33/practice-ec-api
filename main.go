package main

import (
	"practice-ec-api/config"
	"practice-ec-api/handlers"
	"practice-ec-api/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// データベース初期化
	db := config.InitDatabase()

	// ルーター設定
	r := gin.Default()

	// 認証エンドポイント
	auth := r.Group("/api/auth")
	{
			auth.POST("/register", handlers.Register(db))
			auth.POST("/login", handlers.Login(db))
	}

	// 保護されたエンドポイント
	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{
			api.GET("/profile", handlers.GetProfile(db))
	}

	r.Run(":8080")
}