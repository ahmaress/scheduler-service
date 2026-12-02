package app

import "time"

type AvailabilityRule struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	DayOfWeek      int       `json:"day_of_week"`
	StartTime      string    `json:"start_time"`
	EndTime        string    `json:"end_time"`
	SlotLengthMins int       `json:"slot_length_minutes"`
	Title          string    `json:"title,omitempty"`
	Available      bool      `json:"available"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
	UpdatedAt      time.Time `json:"updated_at,omitempty"`
}
