package main

import (
	"encoding/json"
	"net/http"
	"ride-sharing/shared/contracts"
)

func writeJson(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	response := contracts.APIResponse{
		Data: data,
	}

	return json.NewEncoder(w).Encode(response)
}
