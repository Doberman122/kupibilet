package main

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Модели данных
type Booking struct {
	ID          uint        `json:"id" gorm:"primaryKey"`
	PNR         string      `json:"pnr" gorm:"uniqueIndex"`
	UserID      uint        `json:"user_id"`
	Status      string      `json:"status"` // confirmed, cancelled, completed
	TotalAmount float64     `json:"total_amount"`
	Currency    string      `json:"currency"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	Passengers  []Passenger `json:"passengers" gorm:"foreignKey:BookingID"`
	Flights     []Flight    `json:"flights" gorm:"foreignKey:BookingID"`
}

type Passenger struct {
	ID        uint   `json:"id" gorm:"primaryKey"`
	BookingID uint   `json:"booking_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Passport  string `json:"passport"`
}

type Flight struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	BookingID    uint      `json:"booking_id"`
	FlightID     string    `json:"flight_id"`
	Airline      string    `json:"airline"`
	FlightNumber string    `json:"flight_number"`
	Origin       string    `json:"origin"`
	Destination  string    `json:"destination"`
	Departure    time.Time `json:"departure"`
	Arrival      time.Time `json:"arrival"`
	Class        string    `json:"class"`
	Seat         string    `json:"seat"`
}

type ExchangeRequest struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	BookingID   uint      `json:"booking_id"`
	Status      string    `json:"status"` // pending, approved, rejected
	Reason      string    `json:"reason"`
	NewFlightID string    `json:"new_flight_id"`
	Fee         float64   `json:"fee"`
	CreatedAt   time.Time `json:"created_at"`
}

type RefundRequest struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	BookingID uint      `json:"booking_id"`
	Status    string    `json:"status"` // pending, approved, rejected
	Reason    string    `json:"reason"`
	Amount    float64   `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}

var db *gorm.DB
var rdb *redis.Client

func main() {
	// Инициализация базы данных
	dsn := "host=localhost user=postgres password=postgres dbname=kupibitlet port=5432 sslmode=disable"
	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Автомиграции
	db.AutoMigrate(&Booking{}, &Passenger{}, &Flight{}, &ExchangeRequest{}, &RefundRequest{})

	// Инициализация Redis
	rdb = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	// Инициализация HTTP сервера
	r := gin.Default()

	// Middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(corsMiddleware())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "booking-service"})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// Бронирование
		api.POST("/bookings", createBooking)
		api.GET("/bookings/:id", getBooking)
		api.GET("/bookings/user/:user_id", getUserBookings)
		api.PUT("/bookings/:id/cancel", cancelBooking)

		// Обмен и возврат
		api.POST("/bookings/:id/exchange", requestExchange)
		api.POST("/bookings/:id/refund", requestRefund)
		api.GET("/exchanges", getExchangeRequests)
		api.GET("/refunds", getRefundRequests)
		api.PUT("/exchanges/:id/approve", approveExchange)
		api.PUT("/refunds/:id/approve", approveRefund)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Booking Service starting on port %s", port)
	log.Fatal(r.Run(":" + port))
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// createBooking - создание бронирования
func createBooking(c *gin.Context) {
	var booking Booking
	if err := c.ShouldBindJSON(&booking); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// Генерируем PNR
	booking.PNR = generatePNR()
	booking.Status = "confirmed"
	booking.CreatedAt = time.Now()
	booking.UpdatedAt = time.Now()

	// Сохраняем в БД
	if err := db.Create(&booking).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create booking"})
		return
	}

	// Кэшируем в Redis
	_ = "booking:" + booking.PNR
	// Здесь можно добавить кэширование

	c.JSON(201, booking)
}

// getBooking - получение бронирования по ID
func getBooking(c *gin.Context) {
	id := c.Param("id")

	var booking Booking
	if err := db.Preload("Passengers").Preload("Flights").First(&booking, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Booking not found"})
		return
	}

	c.JSON(200, booking)
}

// getUserBookings - получение бронирований пользователя
func getUserBookings(c *gin.Context) {
	userID := c.Param("user_id")

	var bookings []Booking
	if err := db.Where("user_id = ?", userID).Preload("Passengers").Preload("Flights").Find(&bookings).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch bookings"})
		return
	}

	c.JSON(200, gin.H{"bookings": bookings})
}

// cancelBooking - отмена бронирования
func cancelBooking(c *gin.Context) {
	id := c.Param("id")

	var booking Booking
	if err := db.First(&booking, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Booking not found"})
		return
	}

	booking.Status = "cancelled"
	booking.UpdatedAt = time.Now()

	if err := db.Save(&booking).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to cancel booking"})
		return
	}

	c.JSON(200, gin.H{"message": "Booking cancelled successfully"})
}

// requestExchange - запрос на обмен билета
func requestExchange(c *gin.Context) {
	bookingID := c.Param("id")

	var req struct {
		Reason      string `json:"reason"`
		NewFlightID string `json:"new_flight_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	exchange := ExchangeRequest{
		BookingID:   parseUint(bookingID),
		Status:      "pending",
		Reason:      req.Reason,
		NewFlightID: req.NewFlightID,
		Fee:         1500.0, // Фиксированная комиссия
		CreatedAt:   time.Now(),
	}

	if err := db.Create(&exchange).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create exchange request"})
		return
	}

	c.JSON(201, exchange)
}

// requestRefund - запрос на возврат билета
func requestRefund(c *gin.Context) {
	bookingID := c.Param("id")

	var req struct {
		Reason string `json:"reason"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// Получаем бронирование для расчета суммы возврата
	var booking Booking
	if err := db.First(&booking, bookingID).Error; err != nil {
		c.JSON(404, gin.H{"error": "Booking not found"})
		return
	}

	refund := RefundRequest{
		BookingID: parseUint(bookingID),
		Status:    "pending",
		Reason:    req.Reason,
		Amount:    booking.TotalAmount * 0.8, // 80% возврата
		CreatedAt: time.Now(),
	}

	if err := db.Create(&refund).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create refund request"})
		return
	}

	c.JSON(201, refund)
}

// getExchangeRequests - получение запросов на обмен
func getExchangeRequests(c *gin.Context) {
	var exchanges []ExchangeRequest
	if err := db.Find(&exchanges).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch exchange requests"})
		return
	}

	c.JSON(200, gin.H{"exchanges": exchanges})
}

// getRefundRequests - получение запросов на возврат
func getRefundRequests(c *gin.Context) {
	var refunds []RefundRequest
	if err := db.Find(&refunds).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch refund requests"})
		return
	}

	c.JSON(200, gin.H{"refunds": refunds})
}

// approveExchange - одобрение обмена
func approveExchange(c *gin.Context) {
	id := c.Param("id")

	var exchange ExchangeRequest
	if err := db.First(&exchange, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Exchange request not found"})
		return
	}

	exchange.Status = "approved"
	if err := db.Save(&exchange).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to approve exchange"})
		return
	}

	c.JSON(200, gin.H{"message": "Exchange approved successfully"})
}

// approveRefund - одобрение возврата
func approveRefund(c *gin.Context) {
	id := c.Param("id")

	var refund RefundRequest
	if err := db.First(&refund, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Refund request not found"})
		return
	}

	refund.Status = "approved"
	if err := db.Save(&refund).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to approve refund"})
		return
	}

	c.JSON(200, gin.H{"message": "Refund approved successfully"})
}

// Вспомогательные функции
func generatePNR() string {
	// Простая генерация PNR (в реальном проекте должна быть более сложная)
	return "ABC123"
}

func parseUint(s string) uint {
	val, _ := strconv.ParseUint(s, 10, 32)
	return uint(val)
}
