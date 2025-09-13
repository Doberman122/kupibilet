package repository

import (
	"kupibitlet/services/flight-search-service/models"
	"time"

	"gorm.io/gorm"
)

type FlightRepository struct {
	db *gorm.DB
}

func NewFlightRepository(db *gorm.DB) *FlightRepository {
	return &FlightRepository{db: db}
}

// GetAirports - получение списка аэропортов
func (r *FlightRepository) GetAirports() ([]models.Airport, error) {
	var airports []models.Airport
	err := r.db.Find(&airports).Error
	return airports, err
}

// GetAirlines - получение списка авиакомпаний
func (r *FlightRepository) GetAirlines() ([]models.Airline, error) {
	var airlines []models.Airline
	err := r.db.Find(&airlines).Error
	return airlines, err
}

// GetFareRules - получение правил тарифа
func (r *FlightRepository) GetFareRules(fareID string) (*models.FareRule, error) {
	var rule models.FareRule
	err := r.db.Where("fare_id = ?", fareID).First(&rule).Error
	return &rule, err
}

// SearchFlights - поиск рейсов (моковая реализация)
func (r *FlightRepository) SearchFlights(req *models.SearchRequest) ([]models.Flight, error) {
	// В реальном проекте здесь будет интеграция с GDS
	// Пока возвращаем моковые данные
	flights := []models.Flight{
		{
			ID:             "FL001",
			Airline:        "Аэрофлот",
			FlightNumber:   "SU123",
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartureTime:  time.Now().Add(24 * time.Hour),
			ArrivalTime:    time.Now().Add(24*time.Hour + 4*time.Hour + 15*time.Minute),
			Duration:       "4h 15m",
			Price:          25000,
			Currency:       "RUB",
			AvailableSeats: 15,
			Aircraft:       "Boeing 737",
			Class:          "economy",
		},
		{
			ID:             "FL002",
			Airline:        "S7 Airlines",
			FlightNumber:   "S7123",
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartureTime:  time.Now().Add(24*time.Hour + 6*time.Hour),
			ArrivalTime:    time.Now().Add(24*time.Hour + 10*time.Hour + 15*time.Minute),
			Duration:       "4h 15m",
			Price:          22000,
			Currency:       "RUB",
			AvailableSeats: 8,
			Aircraft:       "Airbus A320",
			Class:          "economy",
		},
	}

	return flights, nil
}

// CacheSearchResults - кэширование результатов поиска
func (r *FlightRepository) CacheSearchResults(key string, flights []models.Flight) error {
	// В реальном проекте здесь будет кэширование в Redis
	return nil
}

// GetCachedSearchResults - получение кэшированных результатов
func (r *FlightRepository) GetCachedSearchResults(key string) ([]models.Flight, error) {
	// В реальном проекте здесь будет получение из Redis
	return nil, nil
}
