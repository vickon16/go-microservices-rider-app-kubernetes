package domain

import (
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RideFareModel struct {
	ID                primitive.ObjectID `json:"_id,omitempty"`
	UserID            string             `json:"user_id,omitempty"`
	PackageSlug       string             `json:"package_slug,omitempty"`
	TotalPriceInCents float64            `json:"total_price_in_cents,omitempty"`
}

type RideFareRepository interface {
	CreateRideFare(ctx context.Context, rideFare *RideFareModel) (*RideFareModel, error)
}
