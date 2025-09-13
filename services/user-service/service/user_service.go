package service

import (
	"errors"
	"kupibitlet/services/user-service/models"
	"kupibitlet/services/user-service/repository"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo *repository.UserRepository
	rdb      *redis.Client
}

func NewUserService(userRepo *repository.UserRepository, rdb *redis.Client) *UserService {
	return &UserService{
		userRepo: userRepo,
		rdb:      rdb,
	}
}

// Register - регистрация пользователя
func (s *UserService) Register(user *models.User) (*models.User, *models.UserSession, error) {
	// Проверяем, существует ли пользователь
	_, err := s.userRepo.GetUserByEmailOrPhone(user.Email, user.Phone)
	if err == nil {
		return nil, nil, errors.New("user already exists")
	}

	// Хэшируем пароль
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, err
	}

	user.Password = string(hashedPassword)
	user.IsActive = true
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	// Создаем пользователя
	if err := s.userRepo.CreateUser(user); err != nil {
		return nil, nil, err
	}

	// Создаем профиль пользователя
	profile := &models.UserProfile{
		UserID:        user.ID,
		LoyaltyPoints: 0,
	}
	if err := s.userRepo.CreateUserProfile(profile); err != nil {
		return nil, nil, err
	}

	// Создаем сессию
	session := s.createSession(user.ID)

	// Убираем пароль из ответа
	user.Password = ""

	return user, session, nil
}

// Login - вход пользователя
func (s *UserService) Login(email, password string) (*models.User, *models.UserSession, error) {
	user, err := s.userRepo.GetUserByEmail(email)
	if err != nil {
		return nil, nil, errors.New("invalid credentials")
	}

	// Проверяем пароль
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, nil, errors.New("invalid credentials")
	}

	// Создаем сессию
	session := s.createSession(user.ID)

	// Убираем пароль из ответа
	user.Password = ""

	return user, session, nil
}

// Logout - выход пользователя
func (s *UserService) Logout(token string) error {
	return s.userRepo.DeleteSessionByToken(token)
}

// RefreshToken - обновление токена
func (s *UserService) RefreshToken(token string) (*models.UserSession, error) {
	session, err := s.userRepo.GetSessionByToken(token)
	if err != nil {
		return nil, errors.New("invalid token")
	}

	// Проверяем, не истек ли токен
	if time.Now().After(session.ExpiresAt) {
		return nil, errors.New("token expired")
	}

	// Создаем новую сессию
	newSession := s.createSession(session.UserID)

	// Удаляем старую сессию
	s.userRepo.DeleteSession(session.ID)

	return newSession, nil
}

// GetUser - получение пользователя по ID
func (s *UserService) GetUser(id uint) (*models.User, error) {
	user, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return nil, err
	}
	user.Password = ""
	return user, nil
}

// UpdateUser - обновление пользователя
func (s *UserService) UpdateUser(id uint, updateData *models.User) (*models.User, error) {
	user, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return nil, err
	}

	// Обновляем только разрешенные поля
	user.FirstName = updateData.FirstName
	user.LastName = updateData.LastName
	user.Phone = updateData.Phone
	user.UpdatedAt = time.Now()

	if err := s.userRepo.UpdateUser(user); err != nil {
		return nil, err
	}

	user.Password = ""
	return user, nil
}

// DeleteUser - удаление пользователя
func (s *UserService) DeleteUser(id uint) error {
	return s.userRepo.DeleteUser(id)
}

// GetUsers - получение списка пользователей
func (s *UserService) GetUsers(limitStr, offsetStr string) ([]models.User, error) {
	limit := parseInt(limitStr)
	offset := parseInt(offsetStr)

	users, err := s.userRepo.GetUsers(limit, offset)
	if err != nil {
		return nil, err
	}

	// Убираем пароли
	for i := range users {
		users[i].Password = ""
	}

	return users, nil
}

// GetUserProfile - получение профиля пользователя
func (s *UserService) GetUserProfile(userID uint) (*models.UserProfile, error) {
	return s.userRepo.GetUserProfile(userID)
}

// UpdateUserProfile - обновление профиля пользователя
func (s *UserService) UpdateUserProfile(userID uint, updateData *models.UserProfile) (*models.UserProfile, error) {
	profile, err := s.userRepo.GetUserProfile(userID)
	if err != nil {
		return nil, err
	}

	// Обновляем профиль
	profile.DateOfBirth = updateData.DateOfBirth
	profile.Gender = updateData.Gender
	profile.Nationality = updateData.Nationality
	profile.Passport = updateData.Passport
	profile.Address = updateData.Address
	profile.City = updateData.City
	profile.Country = updateData.Country
	profile.PostalCode = updateData.PostalCode

	if err := s.userRepo.UpdateUserProfile(profile); err != nil {
		return nil, err
	}

	return profile, nil
}

// GetUserLoyalty - получение информации о лояльности
func (s *UserService) GetUserLoyalty(userID uint) (int, string, error) {
	points, err := s.userRepo.GetLoyaltyPoints(userID)
	if err != nil {
		return 0, "", err
	}

	tier := getLoyaltyTier(points)
	return points, tier, nil
}

// EarnLoyaltyPoints - начисление бонусных баллов
func (s *UserService) EarnLoyaltyPoints(userID uint, amount int, description string, bookingID *uint) (int, *models.LoyaltyTransaction, error) {
	// Получаем текущие баллы
	currentPoints, err := s.userRepo.GetLoyaltyPoints(userID)
	if err != nil {
		return 0, nil, err
	}

	// Обновляем баллы
	newPoints := currentPoints + amount
	if err := s.userRepo.UpdateLoyaltyPoints(userID, newPoints); err != nil {
		return 0, nil, err
	}

	// Создаем транзакцию
	transaction := &models.LoyaltyTransaction{
		UserID:      userID,
		Type:        "earn",
		Amount:      amount,
		Description: description,
		BookingID:   bookingID,
		CreatedAt:   time.Now(),
	}

	if err := s.userRepo.CreateLoyaltyTransaction(transaction); err != nil {
		return 0, nil, err
	}

	return newPoints, transaction, nil
}

// RedeemLoyaltyPoints - списание бонусных баллов
func (s *UserService) RedeemLoyaltyPoints(userID uint, amount int, description string) (int, *models.LoyaltyTransaction, error) {
	// Получаем текущие баллы
	currentPoints, err := s.userRepo.GetLoyaltyPoints(userID)
	if err != nil {
		return 0, nil, err
	}

	// Проверяем баланс
	if currentPoints < amount {
		return 0, nil, errors.New("insufficient loyalty points")
	}

	// Списываем баллы
	newPoints := currentPoints - amount
	if err := s.userRepo.UpdateLoyaltyPoints(userID, newPoints); err != nil {
		return 0, nil, err
	}

	// Создаем транзакцию
	transaction := &models.LoyaltyTransaction{
		UserID:      userID,
		Type:        "redeem",
		Amount:      -amount,
		Description: description,
		CreatedAt:   time.Now(),
	}

	if err := s.userRepo.CreateLoyaltyTransaction(transaction); err != nil {
		return 0, nil, err
	}

	return newPoints, transaction, nil
}

// GetLoyaltyHistory - получение истории лояльности
func (s *UserService) GetLoyaltyHistory(userID uint) ([]models.LoyaltyTransaction, error) {
	return s.userRepo.GetLoyaltyHistory(userID)
}

// GetUserSessions - получение сессий пользователя
func (s *UserService) GetUserSessions(userID uint) ([]models.UserSession, error) {
	return s.userRepo.GetUserSessions(userID)
}

// DeleteSession - удаление сессии
func (s *UserService) DeleteSession(sessionID uint) error {
	return s.userRepo.DeleteSession(sessionID)
}

// Вспомогательные функции
func (s *UserService) createSession(userID uint) *models.UserSession {
	session := &models.UserSession{
		UserID:    userID,
		Token:     generateToken(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
		CreatedAt: time.Now(),
	}

	s.userRepo.CreateSession(session)
	return session
}

func generateToken() string {
	// Простая генерация токена (в реальном проекте должна быть более сложная)
	return "token_" + time.Now().Format("20060102150405")
}

func getLoyaltyTier(points int) string {
	if points >= 10000 {
		return "gold"
	} else if points >= 5000 {
		return "silver"
	} else if points >= 1000 {
		return "bronze"
	}
	return "basic"
}

func parseInt(s string) int {
	val, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return val
}
