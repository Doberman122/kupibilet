package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"kupibitlet/services/user-service/handlers"
	"kupibitlet/services/user-service/middleware"
	"kupibitlet/services/user-service/models"
	"kupibitlet/services/user-service/repository"
	"kupibitlet/services/user-service/service"
)

func main() {
	// Инициализация базы данных
	dsn := "host=localhost user=postgres password=postgres dbname=kupibitlet port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Автомиграции
	db.AutoMigrate(&models.User{}, &models.UserProfile{}, &models.UserSession{}, &models.LoyaltyTransaction{})

	// Инициализация Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	// Инициализация слоев
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo, rdb)
	userHandler := handlers.NewUserHandler(userService)

	// Инициализация HTTP сервера
	r := gin.Default()

	// Middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "user-service"})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// Аутентификация
		api.POST("/auth/register", userHandler.Register)
		api.POST("/auth/login", userHandler.Login)
		api.POST("/auth/logout", userHandler.Logout)
		api.POST("/auth/refresh", userHandler.RefreshToken)

		// Пользователи
		api.GET("/users/:id", userHandler.GetUser)
		api.PUT("/users/:id", userHandler.UpdateUser)
		api.DELETE("/users/:id", userHandler.DeleteUser)
		api.GET("/users", userHandler.GetUsers)

		// Профили
		api.GET("/users/:id/profile", userHandler.GetUserProfile)
		api.PUT("/users/:id/profile", userHandler.UpdateUserProfile)

		// Лояльность
		api.GET("/users/:id/loyalty", userHandler.GetUserLoyalty)
		api.POST("/users/:id/loyalty/earn", userHandler.EarnLoyaltyPoints)
		api.POST("/users/:id/loyalty/redeem", userHandler.RedeemLoyaltyPoints)
		api.GET("/users/:id/loyalty/history", userHandler.GetLoyaltyHistory)

		// Сессии
		api.GET("/sessions/user/:user_id", userHandler.GetUserSessions)
		api.DELETE("/sessions/:id", userHandler.DeleteSession)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("User Service starting on port %s", port)
	log.Fatal(r.Run(":" + port))
}
