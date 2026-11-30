package service

import (
	"context"
	"time"

	"scheduler-service/internal/models"
	"scheduler-service/internal/repository"
)

type BookingService struct {
	DB    repository.Querier
	Avail *AvailabilityService
	Repo  repository.BookingRepository
}

// NewBookingService wires booking repo and availability service.
func NewBookingService(db repository.Querier, repo repository.BookingRepository, avail *AvailabilityService) *BookingService {
	return &BookingService{DB: db, Repo: repo, Avail: avail}
}

func (s *BookingService) ListBookings(ctx context.Context, userID string, from, to time.Time, filtered bool) ([]models.Booking, error) {
	return s.Repo.ListBookings(ctx, s.DB, userID, from, to, filtered)
}
