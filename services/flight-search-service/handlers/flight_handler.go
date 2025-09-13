package handlers

import (
	"net/http"
	"strconv"

	"kupibitlet/services/flight-search-service/models"
	"kupibitlet/services/flight-search-service/service"

	"github.com/gin-gonic/gin"
)

type FlightHandler struct {
	flightService *service.FlightService
}

func NewFlightHandler(flightService *service.FlightService) *FlightHandler {
	return &FlightHandler{
		flightService: flightService,
	}
}

// SearchFlights - поиск рейсов
func (h *FlightHandler) SearchFlights(c *gin.Context) {
	origin := c.Query("origin")
	destination := c.Query("destination")
	departureDate := c.Query("departure_date")
	returnDate := c.Query("return_date")
	passengersStr := c.DefaultQuery("passengers", "1")
	class := c.DefaultQuery("class", "economy")

	if origin == "" || destination == "" || departureDate == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required parameters"})
		return
	}

	passengers, err := strconv.Atoi(passengersStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid passengers parameter"})
		return
	}

	req := &models.SearchRequest{
		Origin:        origin,
		Destination:   destination,
		DepartureDate: departureDate,
		ReturnDate:    returnDate,
		Passengers:    passengers,
		Class:         class,
	}

	response, err := h.flightService.SearchFlights(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search flights"})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetAirports - получение аэропортов
func (h *FlightHandler) GetAirports(c *gin.Context) {
	airports, err := h.flightService.GetAirports()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch airports"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"airports": airports})
}

// GetAirlines - получение авиакомпаний
func (h *FlightHandler) GetAirlines(c *gin.Context) {
	airlines, err := h.flightService.GetAirlines()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch airlines"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"airlines": airlines})
}

// GetFareRules - получение правил тарифа
func (h *FlightHandler) GetFareRules(c *gin.Context) {
	fareID := c.Param("id")
	if fareID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Fare ID is required"})
		return
	}

	rules, err := h.flightService.GetFareRules(fareID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Fare rules not found"})
		return
	}

	c.JSON(http.StatusOK, rules)
}
