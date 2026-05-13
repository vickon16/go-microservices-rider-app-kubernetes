package main

import (
	"encoding/json"
	"net/http"
	"ride-sharing/shared/types"
)

func handleTripPreview(w http.ResponseWriter, r *http.Request) {

	// Todo: call the trip service
	var reqBody types.PreviewTripRequest

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "failed to parse JSON data", http.StatusBadRequest)
		return
	}

	defer r.Body.Close()

	if reqBody.UserID == "" {
		http.Error(w, "user ID is required", http.StatusBadRequest)
		return
	}

	// if reqBody.Pickup.Latitude == 0 || reqBody.Pickup.Longitude == 0 || reqBody.Destination.Latitude == 0 || reqBody.Destination.Longitude == 0 {
	// 	http.Error(w, "pickup and destination coordinates are required", http.StatusBadRequest)
	// 	return
	// }

	writeJson(w, http.StatusOK, reqBody)

}
