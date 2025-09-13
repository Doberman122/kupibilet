package repository

import (
	"kupibitlet/services/user-service/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// CreateUser - создание пользователя
func (r *UserRepository) CreateUser(user *models.User) error {
	return r.db.Create(user).Error
}

// GetUserByID - получение пользователя по ID
func (r *UserRepository) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	err := r.db.Preload("Profile").First(&user, id).Error
	return &user, err
}

// GetUserByEmail - получение пользователя по email
func (r *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

// GetUserByEmailOrPhone - получение пользователя по email или телефону
func (r *UserRepository) GetUserByEmailOrPhone(email, phone string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ? OR phone = ?", email, phone).First(&user).Error
	return &user, err
}

// UpdateUser - обновление пользователя
func (r *UserRepository) UpdateUser(user *models.User) error {
	return r.db.Save(user).Error
}

// DeleteUser - удаление пользователя
func (r *UserRepository) DeleteUser(id uint) error {
	return r.db.Delete(&models.User{}, id).Error
}

// GetUsers - получение списка пользователей
func (r *UserRepository) GetUsers(limit, offset int) ([]models.User, error) {
	var users []models.User
	query := r.db.Preload("Profile")

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	err := query.Find(&users).Error
	return users, err
}

// CreateUserProfile - создание профиля пользователя
func (r *UserRepository) CreateUserProfile(profile *models.UserProfile) error {
	return r.db.Create(profile).Error
}

// GetUserProfile - получение профиля пользователя
func (r *UserRepository) GetUserProfile(userID uint) (*models.UserProfile, error) {
	var profile models.UserProfile
	err := r.db.Where("user_id = ?", userID).First(&profile).Error
	return &profile, err
}

// UpdateUserProfile - обновление профиля пользователя
func (r *UserRepository) UpdateUserProfile(profile *models.UserProfile) error {
	return r.db.Save(profile).Error
}

// CreateSession - создание сессии
func (r *UserRepository) CreateSession(session *models.UserSession) error {
	return r.db.Create(session).Error
}

// GetSessionByToken - получение сессии по токену
func (r *UserRepository) GetSessionByToken(token string) (*models.UserSession, error) {
	var session models.UserSession
	err := r.db.Where("token = ?", token).First(&session).Error
	return &session, err
}

// DeleteSession - удаление сессии
func (r *UserRepository) DeleteSession(id uint) error {
	return r.db.Delete(&models.UserSession{}, id).Error
}

// DeleteSessionByToken - удаление сессии по токену
func (r *UserRepository) DeleteSessionByToken(token string) error {
	return r.db.Where("token = ?", token).Delete(&models.UserSession{}).Error
}

// GetUserSessions - получение сессий пользователя
func (r *UserRepository) GetUserSessions(userID uint) ([]models.UserSession, error) {
	var sessions []models.UserSession
	err := r.db.Where("user_id = ?", userID).Find(&sessions).Error
	return sessions, err
}

// CreateLoyaltyTransaction - создание транзакции лояльности
func (r *UserRepository) CreateLoyaltyTransaction(transaction *models.LoyaltyTransaction) error {
	return r.db.Create(transaction).Error
}

// GetLoyaltyHistory - получение истории лояльности
func (r *UserRepository) GetLoyaltyHistory(userID uint) ([]models.LoyaltyTransaction, error) {
	var transactions []models.LoyaltyTransaction
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&transactions).Error
	return transactions, err
}

// UpdateLoyaltyPoints - обновление баллов лояльности
func (r *UserRepository) UpdateLoyaltyPoints(userID uint, points int) error {
	return r.db.Model(&models.UserProfile{}).Where("user_id = ?", userID).Update("loyalty_points", points).Error
}

// GetLoyaltyPoints - получение баллов лояльности
func (r *UserRepository) GetLoyaltyPoints(userID uint) (int, error) {
	var profile models.UserProfile
	err := r.db.Where("user_id = ?", userID).First(&profile).Error
	return profile.LoyaltyPoints, err
}
