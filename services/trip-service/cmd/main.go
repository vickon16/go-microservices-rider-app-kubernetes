package main

import (
	"context"
	"log"
	"ride-sharing/services/trip-service/internal/domain"
	"ride-sharing/services/trip-service/internal/infrastructure/repository"
	"ride-sharing/services/trip-service/internal/service"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func main() {
	ctx := context.Background()

	inmemRepository := repository.NewInMemRepository()
	appService := service.NewService(inmemRepository)

	fare := &domain.RideFareModel{
		ID:                primitive.NewObjectID(),
		UserID:            "user-123",
		PackageSlug:       "ECONOMY",
		TotalPriceInCents: 1000.00,
	}

	trip, err := appService.CreateTrip(ctx, fare)
	if err != nil {
		log.Println("Error", err)
	}

	log.Println("Trip", trip)

	// keep the program running for no
	for {
		time.Sleep(1 * time.Second)
	}

}
