package models

import "time"

// User - модель пользователя
type User struct {
	ID        uint        `json:"id" gorm:"primaryKey"`
	Email     string      `json:"email" gorm:"uniqueIndex"`
	Phone     string      `json:"phone" gorm:"uniqueIndex"`
	FirstName string      `json:"first_name"`
	LastName  string      `json:"last_name"`
	Password  string      `json:"-"`
	IsActive  bool        `json:"is_active"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
	Profile   UserProfile `json:"profile" gorm:"foreignKey:UserID"`
}

// UserProfile - профиль пользователя
type UserProfile struct {
	ID            uint       `json:"id" gorm:"primaryKey"`
	UserID        uint       `json:"user_id" gorm:"uniqueIndex"`
	DateOfBirth   *time.Time `json:"date_of_birth"`
	Gender        string     `json:"gender"`
	Nationality   string     `json:"nationality"`
	Passport      string     `json:"passport"`
	Address       string     `json:"address"`
	City          string     `json:"city"`
	Country       string     `json:"country"`
	PostalCode    string     `json:"postal_code"`
	LoyaltyPoints int        `json:"loyalty_points"`
}

// UserSession - сессия пользователя
type UserSession struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id"`
	Token     string    `json:"token" gorm:"uniqueIndex"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// LoyaltyTransaction - транзакция лояльности
type LoyaltyTransaction struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	UserID      uint      `json:"user_id"`
	Type        string    `json:"type"` // earn, redeem, expire
	Amount      int       `json:"amount"`
	Description string    `json:"description"`
	BookingID   *uint     `json:"booking_id"`
	CreatedAt   time.Time `json:"created_at"`
}
