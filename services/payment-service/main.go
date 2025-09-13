package main

import (
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Модели данных
type Payment struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	BookingID     uint      `json:"booking_id"`
	Amount        float64   `json:"amount"`
	Currency      string    `json:"currency"`
	Status        string    `json:"status"`   // pending, completed, failed, refunded
	Method        string    `json:"method"`   // card, bank_transfer, wallet
	Provider      string    `json:"provider"` // stripe, paypal, sberbank
	TransactionID string    `json:"transaction_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type PaymentMethod struct {
	ID          uint   `json:"id" gorm:"primaryKey"`
	UserID      uint   `json:"user_id"`
	Type        string `json:"type"` // card, bank_account
	Provider    string `json:"provider"`
	LastFour    string `json:"last_four"`
	ExpiryMonth int    `json:"expiry_month"`
	ExpiryYear  int    `json:"expiry_year"`
	IsDefault   bool   `json:"is_default"`
}

type Refund struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	PaymentID uint      `json:"payment_id"`
	Amount    float64   `json:"amount"`
	Reason    string    `json:"reason"`
	Status    string    `json:"status"` // pending, completed, failed
	RefundID  string    `json:"refund_id"`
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
	db.AutoMigrate(&Payment{}, &PaymentMethod{}, &Refund{})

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
		c.JSON(200, gin.H{"status": "ok", "service": "payment-service"})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// Платежи
		api.POST("/payments", createPayment)
		api.GET("/payments/:id", getPayment)
		api.POST("/payments/:id/process", processPayment)
		api.POST("/payments/:id/cancel", cancelPayment)

		// Методы оплаты
		api.GET("/payment-methods/user/:user_id", getUserPaymentMethods)
		api.POST("/payment-methods", addPaymentMethod)
		api.DELETE("/payment-methods/:id", deletePaymentMethod)

		// Возвраты
		api.POST("/refunds", createRefund)
		api.GET("/refunds/:id", getRefund)
		api.POST("/refunds/:id/process", processRefund)

		// Статистика
		api.GET("/payments/stats", getPaymentStats)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Payment Service starting on port %s", port)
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

// createPayment - создание платежа
func createPayment(c *gin.Context) {
	var payment Payment
	if err := c.ShouldBindJSON(&payment); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	payment.Status = "pending"
	payment.CreatedAt = time.Now()
	payment.UpdatedAt = time.Now()

	if err := db.Create(&payment).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create payment"})
		return
	}

	c.JSON(201, payment)
}

// getPayment - получение платежа по ID
func getPayment(c *gin.Context) {
	id := c.Param("id")

	var payment Payment
	if err := db.First(&payment, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Payment not found"})
		return
	}

	c.JSON(200, payment)
}

// processPayment - обработка платежа
func processPayment(c *gin.Context) {
	id := c.Param("id")

	var payment Payment
	if err := db.First(&payment, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Payment not found"})
		return
	}

	// Эмуляция обработки платежа
	// В реальном проекте здесь будет интеграция с платежными системами
	payment.Status = "completed"
	payment.TransactionID = generateTransactionID()
	payment.UpdatedAt = time.Now()

	if err := db.Save(&payment).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to process payment"})
		return
	}

	// Отправляем событие в Kafka о успешном платеже
	// sendPaymentEvent(payment)

	c.JSON(200, gin.H{
		"message": "Payment processed successfully",
		"payment": payment,
	})
}

// cancelPayment - отмена платежа
func cancelPayment(c *gin.Context) {
	id := c.Param("id")

	var payment Payment
	if err := db.First(&payment, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Payment not found"})
		return
	}

	payment.Status = "failed"
	payment.UpdatedAt = time.Now()

	if err := db.Save(&payment).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to cancel payment"})
		return
	}

	c.JSON(200, gin.H{"message": "Payment cancelled successfully"})
}

// getUserPaymentMethods - получение методов оплаты пользователя
func getUserPaymentMethods(c *gin.Context) {
	userID := c.Param("user_id")

	var methods []PaymentMethod
	if err := db.Where("user_id = ?", userID).Find(&methods).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch payment methods"})
		return
	}

	c.JSON(200, gin.H{"payment_methods": methods})
}

// addPaymentMethod - добавление метода оплаты
func addPaymentMethod(c *gin.Context) {
	var method PaymentMethod
	if err := c.ShouldBindJSON(&method); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := db.Create(&method).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to add payment method"})
		return
	}

	c.JSON(201, method)
}

// deletePaymentMethod - удаление метода оплаты
func deletePaymentMethod(c *gin.Context) {
	id := c.Param("id")

	if err := db.Delete(&PaymentMethod{}, id).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to delete payment method"})
		return
	}

	c.JSON(200, gin.H{"message": "Payment method deleted successfully"})
}

// createRefund - создание возврата
func createRefund(c *gin.Context) {
	var refund Refund
	if err := c.ShouldBindJSON(&refund); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	refund.Status = "pending"
	refund.CreatedAt = time.Now()

	if err := db.Create(&refund).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create refund"})
		return
	}

	c.JSON(201, refund)
}

// getRefund - получение возврата по ID
func getRefund(c *gin.Context) {
	id := c.Param("id")

	var refund Refund
	if err := db.First(&refund, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Refund not found"})
		return
	}

	c.JSON(200, refund)
}

// processRefund - обработка возврата
func processRefund(c *gin.Context) {
	id := c.Param("id")

	var refund Refund
	if err := db.First(&refund, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Refund not found"})
		return
	}

	refund.Status = "completed"
	refund.RefundID = generateRefundID()

	if err := db.Save(&refund).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to process refund"})
		return
	}

	c.JSON(200, gin.H{
		"message": "Refund processed successfully",
		"refund":  refund,
	})
}

// getPaymentStats - получение статистики платежей
func getPaymentStats(c *gin.Context) {
	var stats struct {
		TotalPayments   int64   `json:"total_payments"`
		TotalAmount     float64 `json:"total_amount"`
		SuccessfulCount int64   `json:"successful_count"`
		FailedCount     int64   `json:"failed_count"`
	}

	db.Model(&Payment{}).Count(&stats.TotalPayments)
	db.Model(&Payment{}).Select("COALESCE(SUM(amount), 0)").Where("status = ?", "completed").Scan(&stats.TotalAmount)
	db.Model(&Payment{}).Where("status = ?", "completed").Count(&stats.SuccessfulCount)
	db.Model(&Payment{}).Where("status = ?", "failed").Count(&stats.FailedCount)

	c.JSON(200, stats)
}

// Вспомогательные функции
func generateTransactionID() string {
	return "TXN" + time.Now().Format("20060102150405")
}

func generateRefundID() string {
	return "REF" + time.Now().Format("20060102150405")
}
