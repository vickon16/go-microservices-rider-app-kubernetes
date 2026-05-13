package service

import (
	"context"
	"ride-sharing/services/trip-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type appService struct {
	repo domain.TripRepository
}

func NewService(repo domain.TripRepository) *appService {
	return &appService{repo: repo}
}

func (s *appService) CreateTrip(ctx context.Context, fare *domain.RideFareModel) (*domain.TripModel, error) {
	newTrip := &domain.TripModel{
		ID:       primitive.NewObjectID(),
		UserID:   fare.UserID,
		Status:   "PENDING",
		RideFare: fare,
	}
	return s.repo.CreateTrip(ctx, newTrip)
}
