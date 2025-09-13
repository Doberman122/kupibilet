package service

import (
	"kupibitlet/services/flight-search-service/models"
	"kupibitlet/services/flight-search-service/repository"

	"github.com/redis/go-redis/v9"
)

type FlightService struct {
	flightRepo *repository.FlightRepository
	rdb        *redis.Client
}

func NewFlightService(flightRepo *repository.FlightRepository, rdb *redis.Client) *FlightService {
	return &FlightService{
		flightRepo: flightRepo,
		rdb:        rdb,
	}
}

// SearchFlights - поиск рейсов
func (s *FlightService) SearchFlights(req *models.SearchRequest) (*models.SearchResponse, error) {
	// Проверяем кэш
	cacheKey := s.generateCacheKey(req)
	if cachedFlights, err := s.flightRepo.GetCachedSearchResults(cacheKey); err == nil && cachedFlights != nil {
		return &models.SearchResponse{
			Flights:      cachedFlights,
			SearchParams: *req,
		}, nil
	}

	// Выполняем поиск
	flights, err := s.flightRepo.SearchFlights(req)
	if err != nil {
		return nil, err
	}

	// Кэшируем результаты
	s.flightRepo.CacheSearchResults(cacheKey, flights)

	return &models.SearchResponse{
		Flights:      flights,
		SearchParams: *req,
	}, nil
}

// GetAirports - получение аэропортов
func (s *FlightService) GetAirports() ([]models.Airport, error) {
	return s.flightRepo.GetAirports()
}

// GetAirlines - получение авиакомпаний
func (s *FlightService) GetAirlines() ([]models.Airline, error) {
	return s.flightRepo.GetAirlines()
}

// GetFareRules - получение правил тарифа
func (s *FlightService) GetFareRules(fareID string) (*models.FareRule, error) {
	return s.flightRepo.GetFareRules(fareID)
}

// generateCacheKey - генерация ключа кэша
func (s *FlightService) generateCacheKey(req *models.SearchRequest) string {
	return req.Origin + "_" + req.Destination + "_" + req.DepartureDate + "_" + req.ReturnDate
}
