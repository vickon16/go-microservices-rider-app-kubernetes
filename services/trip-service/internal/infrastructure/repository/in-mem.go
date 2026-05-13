package repository

import (
	"context"
	"ride-sharing/services/trip-service/internal/domain"
)

type inmemRepository struct {
	trips     map[string]*domain.TripModel
	rideFares map[string]*domain.RideFareModel
}

func NewInMemRepository() *inmemRepository {
	return &inmemRepository{
		trips:     make(map[string]*domain.TripModel),
		rideFares: make(map[string]*domain.RideFareModel),
	}
}

func (repo *inmemRepository) CreateTrip(ctx context.Context, trip *domain.TripModel) (*domain.TripModel, error) {
	repo.trips[trip.ID.Hex()] = trip
	return trip, nil
}

func (repo *inmemRepository) CreateRideFare(ctx context.Context, rideFare *domain.RideFareModel) (*domain.RideFareModel, error) {
	return rideFare, nil
}
