package domain

import (
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TripModel struct {
	ID       primitive.ObjectID `json:"_id,omitempty"`
	UserID   string             `json:"user_id,omitempty"`
	Status   string             `json:"status,omitempty"`
	RideFare *RideFareModel     `json:"ride_fare,omitempty"`
}

type TripRepository interface {
	CreateTrip(ctx context.Context, trip *TripModel) (*TripModel, error)
}

type TripService interface {
	CreateTrip(ctx context.Context, trip *RideFareModel) (*TripModel, error)
}
