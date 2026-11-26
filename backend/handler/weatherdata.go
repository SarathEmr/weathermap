package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"weathermap/repository"
)

type WeatherDataController interface {
	GetWeatherData(context.Context) ([]repository.WeatherData, error)
}

type WeatherDataHandler struct {
	controller    WeatherDataController
	allowedOrigin string
}

func NewWeatherDataHandler(controller WeatherDataController, allowedOrigin string) *WeatherDataHandler {
	return &WeatherDataHandler{controller: controller, allowedOrigin: allowedOrigin}
}

func (h *WeatherDataHandler) GetWeatherData(w http.ResponseWriter, r *http.Request) {
	log.Println("-- reached /weatherdata api handler")

	if h.allowedOrigin != "" {
		w.Header().Set("Access-Control-Allow-Origin", h.allowedOrigin)
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	data, err := h.controller.GetWeatherData(r.Context())
	if err != nil {
		http.Error(w, "failed to fetch weather data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
}
