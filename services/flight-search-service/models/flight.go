package models

import "time"

// Flight - модель рейса
type Flight struct {
	ID             string    `json:"id" gorm:"primaryKey"`
	Airline        string    `json:"airline"`
	FlightNumber   string    `json:"flight_number"`
	Origin         string    `json:"origin"`
	Destination    string    `json:"destination"`
	DepartureTime  time.Time `json:"departure_time"`
	ArrivalTime    time.Time `json:"arrival_time"`
	Duration       string    `json:"duration"`
	Price          float64   `json:"price"`
	Currency       string    `json:"currency"`
	AvailableSeats int       `json:"available_seats"`
	Aircraft       string    `json:"aircraft"`
	Class          string    `json:"class"`
}

// Airport - модель аэропорта
type Airport struct {
	Code    string `json:"code" gorm:"primaryKey"`
	Name    string `json:"name"`
	City    string `json:"city"`
	Country string `json:"country"`
}

// Airline - модель авиакомпании
type Airline struct {
	Code    string `json:"code" gorm:"primaryKey"`
	Name    string `json:"name"`
	Country string `json:"country"`
}

// FareRule - правила тарифа
type FareRule struct {
	ID              string  `json:"id" gorm:"primaryKey"`
	FareID          string  `json:"fare_id"`
	Refundable      bool    `json:"refundable"`
	Changeable      bool    `json:"changeable"`
	BaggageIncluded string  `json:"baggage_included"`
	CancellationFee float64 `json:"cancellation_fee"`
	ChangeFee       float64 `json:"change_fee"`
	ValidityPeriod  string  `json:"validity_period"`
}

// SearchRequest - запрос поиска
type SearchRequest struct {
	Origin        string `json:"origin"`
	Destination   string `json:"destination"`
	DepartureDate string `json:"departure_date"`
	ReturnDate    string `json:"return_date"`
	Passengers    int    `json:"passengers"`
	Class         string `json:"class"`
}

// SearchResponse - ответ поиска
type SearchResponse struct {
	Flights      []Flight      `json:"flights"`
	SearchParams SearchRequest `json:"search_params"`
}
