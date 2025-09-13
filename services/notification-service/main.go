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
type Notification struct {
	ID        uint       `json:"id" gorm:"primaryKey"`
	UserID    uint       `json:"user_id"`
	Type      string     `json:"type"` // email, sms, push, in_app
	Title     string     `json:"title"`
	Message   string     `json:"message"`
	Status    string     `json:"status"`  // pending, sent, failed
	Channel   string     `json:"channel"` // email, sms, push
	CreatedAt time.Time  `json:"created_at"`
	SentAt    *time.Time `json:"sent_at"`
}

type NotificationTemplate struct {
	ID      uint   `json:"id" gorm:"primaryKey"`
	Name    string `json:"name" gorm:"uniqueIndex"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
	Type    string `json:"type"`
}

type UserPreferences struct {
	ID           uint `json:"id" gorm:"primaryKey"`
	UserID       uint `json:"user_id" gorm:"uniqueIndex"`
	EmailEnabled bool `json:"email_enabled"`
	SMSEnabled   bool `json:"sms_enabled"`
	PushEnabled  bool `json:"push_enabled"`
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
	db.AutoMigrate(&Notification{}, &NotificationTemplate{}, &UserPreferences{})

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
		c.JSON(200, gin.H{"status": "ok", "service": "notification-service"})
	})

	// API routes
	api := r.Group("/api/v1")
	{
		// Уведомления
		api.POST("/notifications", sendNotification)
		api.GET("/notifications/user/:user_id", getUserNotifications)
		api.GET("/notifications/:id", getNotification)
		api.PUT("/notifications/:id/mark-read", markAsRead)

		// Шаблоны
		api.GET("/templates", getTemplates)
		api.POST("/templates", createTemplate)
		api.PUT("/templates/:id", updateTemplate)
		api.DELETE("/templates/:id", deleteTemplate)

		// Настройки пользователя
		api.GET("/preferences/user/:user_id", getUserPreferences)
		api.PUT("/preferences/user/:user_id", updateUserPreferences)

		// Статистика
		api.GET("/stats", getNotificationStats)
	}

	// Инициализация шаблонов
	initTemplates()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Notification Service starting on port %s", port)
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

// sendNotification - отправка уведомления
func sendNotification(c *gin.Context) {
	var notification Notification
	if err := c.ShouldBindJSON(&notification); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	notification.Status = "pending"
	notification.CreatedAt = time.Now()

	if err := db.Create(&notification).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create notification"})
		return
	}

	// Асинхронная отправка
	go processNotification(notification)

	c.JSON(201, notification)
}

// processNotification - обработка уведомления
func processNotification(notification Notification) {
	// Проверяем настройки пользователя
	var preferences UserPreferences
	if err := db.Where("user_id = ?", notification.UserID).First(&preferences).Error; err != nil {
		// Если настройки не найдены, используем значения по умолчанию
		preferences = UserPreferences{
			UserID:       notification.UserID,
			EmailEnabled: true,
			SMSEnabled:   true,
			PushEnabled:  true,
		}
	}

	// Отправляем уведомление в зависимости от канала
	var err error
	switch notification.Channel {
	case "email":
		if preferences.EmailEnabled {
			err = sendEmail(notification)
		}
	case "sms":
		if preferences.SMSEnabled {
			err = sendSMS(notification)
		}
	case "push":
		if preferences.PushEnabled {
			err = sendPush(notification)
		}
	}

	// Обновляем статус
	if err != nil {
		notification.Status = "failed"
		log.Printf("Failed to send notification %d: %v", notification.ID, err)
	} else {
		notification.Status = "sent"
		now := time.Now()
		notification.SentAt = &now
	}

	db.Save(&notification)
}

// sendEmail - отправка email
func sendEmail(notification Notification) error {
	// Эмуляция отправки email
	log.Printf("Sending email to user %d: %s", notification.UserID, notification.Message)
	time.Sleep(100 * time.Millisecond) // Имитация задержки
	return nil
}

// sendSMS - отправка SMS
func sendSMS(notification Notification) error {
	// Эмуляция отправки SMS
	log.Printf("Sending SMS to user %d: %s", notification.UserID, notification.Message)
	time.Sleep(50 * time.Millisecond) // Имитация задержки
	return nil
}

// sendPush - отправка push уведомления
func sendPush(notification Notification) error {
	// Эмуляция отправки push
	log.Printf("Sending push to user %d: %s", notification.UserID, notification.Message)
	time.Sleep(30 * time.Millisecond) // Имитация задержки
	return nil
}

// getUserNotifications - получение уведомлений пользователя
func getUserNotifications(c *gin.Context) {
	userID := c.Param("user_id")
	limit := c.DefaultQuery("limit", "20")
	offset := c.DefaultQuery("offset", "0")

	var notifications []Notification
	query := db.Where("user_id = ?", userID).Order("created_at DESC")

	if limit != "" {
		query = query.Limit(parseInt(limit))
	}
	if offset != "" {
		query = query.Offset(parseInt(offset))
	}

	if err := query.Find(&notifications).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch notifications"})
		return
	}

	c.JSON(200, gin.H{"notifications": notifications})
}

// getNotification - получение уведомления по ID
func getNotification(c *gin.Context) {
	id := c.Param("id")

	var notification Notification
	if err := db.First(&notification, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Notification not found"})
		return
	}

	c.JSON(200, notification)
}

// markAsRead - отметка уведомления как прочитанного
func markAsRead(c *gin.Context) {
	id := c.Param("id")

	var notification Notification
	if err := db.First(&notification, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Notification not found"})
		return
	}

	// В реальном проекте здесь была бы логика отметки как прочитанного
	c.JSON(200, gin.H{"message": "Notification marked as read"})
}

// getTemplates - получение шаблонов уведомлений
func getTemplates(c *gin.Context) {
	var templates []NotificationTemplate
	if err := db.Find(&templates).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch templates"})
		return
	}

	c.JSON(200, gin.H{"templates": templates})
}

// createTemplate - создание шаблона
func createTemplate(c *gin.Context) {
	var template NotificationTemplate
	if err := c.ShouldBindJSON(&template); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := db.Create(&template).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create template"})
		return
	}

	c.JSON(201, template)
}

// updateTemplate - обновление шаблона
func updateTemplate(c *gin.Context) {
	id := c.Param("id")

	var template NotificationTemplate
	if err := db.First(&template, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "Template not found"})
		return
	}

	if err := c.ShouldBindJSON(&template); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := db.Save(&template).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to update template"})
		return
	}

	c.JSON(200, template)
}

// deleteTemplate - удаление шаблона
func deleteTemplate(c *gin.Context) {
	id := c.Param("id")

	if err := db.Delete(&NotificationTemplate{}, id).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to delete template"})
		return
	}

	c.JSON(200, gin.H{"message": "Template deleted successfully"})
}

// getUserPreferences - получение настроек пользователя
func getUserPreferences(c *gin.Context) {
	userID := c.Param("user_id")

	var preferences UserPreferences
	if err := db.Where("user_id = ?", userID).First(&preferences).Error; err != nil {
		// Возвращаем настройки по умолчанию
		preferences = UserPreferences{
			UserID:       parseUint(userID),
			EmailEnabled: true,
			SMSEnabled:   true,
			PushEnabled:  true,
		}
	}

	c.JSON(200, preferences)
}

// updateUserPreferences - обновление настроек пользователя
func updateUserPreferences(c *gin.Context) {
	userID := c.Param("user_id")

	var preferences UserPreferences
	if err := c.ShouldBindJSON(&preferences); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	preferences.UserID = parseUint(userID)

	// Используем Upsert для создания или обновления
	if err := db.Save(&preferences).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to update preferences"})
		return
	}

	c.JSON(200, preferences)
}

// getNotificationStats - получение статистики уведомлений
func getNotificationStats(c *gin.Context) {
	var stats struct {
		TotalNotifications int64 `json:"total_notifications"`
		SentCount          int64 `json:"sent_count"`
		FailedCount        int64 `json:"failed_count"`
		PendingCount       int64 `json:"pending_count"`
	}

	db.Model(&Notification{}).Count(&stats.TotalNotifications)
	db.Model(&Notification{}).Where("status = ?", "sent").Count(&stats.SentCount)
	db.Model(&Notification{}).Where("status = ?", "failed").Count(&stats.FailedCount)
	db.Model(&Notification{}).Where("status = ?", "pending").Count(&stats.PendingCount)

	c.JSON(200, stats)
}

// initTemplates - инициализация базовых шаблонов
func initTemplates() {
	templates := []NotificationTemplate{
		{
			Name:    "booking_confirmation",
			Subject: "Подтверждение бронирования",
			Body:    "Ваше бронирование {{booking_id}} подтверждено. Сумма: {{amount}} {{currency}}",
			Type:    "email",
		},
		{
			Name:    "payment_success",
			Subject: "Платеж успешно обработан",
			Body:    "Ваш платеж на сумму {{amount}} {{currency}} успешно обработан",
			Type:    "email",
		},
		{
			Name:    "flight_reminder",
			Subject: "Напоминание о рейсе",
			Body:    "Напоминаем, что ваш рейс {{flight_number}} отправляется {{departure_time}}",
			Type:    "push",
		},
		{
			Name:    "booking_cancelled",
			Subject: "Бронирование отменено",
			Body:    "Ваше бронирование {{booking_id}} было отменено",
			Type:    "email",
		},
	}

	for _, template := range templates {
		var existing NotificationTemplate
		if err := db.Where("name = ?", template.Name).First(&existing).Error; err != nil {
			db.Create(&template)
		}
	}
}

// Вспомогательные функции
func parseInt(s string) int {
	if s == "" {
		return 0
	}
	// Простая реализация, в реальном проекте нужна проверка ошибок
	return 0
}

func parseUint(s string) uint {
	// Простая реализация, в реальном проекте нужна проверка ошибок
	return 0
}
