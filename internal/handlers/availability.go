package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"scheduler-service/internal/models"
	"scheduler-service/internal/service"
)

type AvailabilityHandlers struct {
	DB      *pgxpool.Pool
	AvailSv *service.AvailabilityService
	BookSv  *service.BookingService
}

// POST /users/:id/availability
func (h *AvailabilityHandlers) SetAvailability(c *gin.Context) {
	userID := c.Param("id")
	var payload []models.AvailabilityRule
	if err := c.BindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	saved, err := h.AvailSv.SetAvailability(c.Request.Context(), userID, payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Only include created_at_utc in response
	type CreatedAvailability struct {
		ID             string    `json:"id"`
		UserID         string    `json:"user_id"`
		Type           string    `json:"type,omitempty"`
		Event          string    `json:"event,omitempty"`
		DaysOfWeek     []int     `json:"days_of_week"`
		StartTime      string    `json:"start_time"`
		EndTime        string    `json:"end_time"`
		SlotLengthMins int       `json:"slot_length_minutes"`
		Title          string    `json:"title,omitempty"`
		Available      bool      `json:"available"`
		IsRecurring    bool      `json:"is_recurring"`
		CreatedAtUTC   time.Time `json:"created_at_utc"`
	}
	var filtered []CreatedAvailability
	for _, rule := range saved {
		filtered = append(filtered, CreatedAvailability{
			ID:             rule.ID,
			UserID:         rule.UserID,
			Type:           rule.Type,
			Event:          rule.Event,
			DaysOfWeek:     rule.DaysOfWeek,
			StartTime:      rule.StartTime,
			EndTime:        rule.EndTime,
			SlotLengthMins: rule.SlotLengthMins,
			Title:          rule.Title,
			Available:      rule.Available,
			IsRecurring:    rule.IsRecurring,
			CreatedAtUTC:   rule.CreatedAt,
		})
	}
	c.JSON(http.StatusCreated, filtered)
}
