package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"kupibitlet/services/flight-search-service/handlers"
	"kupibitlet/services/flight-search-service/middleware"
	"kupibitlet/services/flight-search-service/models"
	"kupibitlet/services/flight-search-service/repository"
	"kupibitlet/services/flight-search-service/service"
)

func main() {
	// Инициализация базы данных
	dsn := "host=localhost user=postgres password=postgres dbname=kupibitlet port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Автомиграции
	db.AutoMigrate(&models.Airport{}, &models.Airline{}, &models.FareRule{})

	// Инициализация Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	// Инициализация слоев
	flightRepo := repository.NewFlightRepository(db)
	flightService := service.NewFlightService(flightRepo, rdb)
	flightHandler := handlers.NewFlightHandler(flightService)

	// Инициализация HTTP сервера
	r := gin.Default()

	// Middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "flight-search-service"})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		api.GET("/search", flightHandler.SearchFlights)
		api.GET("/airports", flightHandler.GetAirports)
		api.GET("/airlines", flightHandler.GetAirlines)
		api.GET("/fares/:id", flightHandler.GetFareRules)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Flight Search Service starting on port %s", port)
	log.Fatal(r.Run(":" + port))
}
