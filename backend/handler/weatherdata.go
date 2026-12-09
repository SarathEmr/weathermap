package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"weathermap/repository"
)

type WeatherDataController interface {
	GetWeatherData(context.Context) ([]repository.WeatherData, error)
	GetRecentWeatherData(context.Context, int) ([]repository.WeatherData, error)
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

	var (
		data []repository.WeatherData
		err  error
	)
	if r.URL.Path == "/weatherdata/recent" {
		hours := 24
		if value := r.URL.Query().Get("hours"); value != "" {
			hours, err = strconv.Atoi(value)
			if err != nil || hours <= 0 {
				http.Error(w, "hours must be a positive integer", http.StatusBadRequest)
				return
			}
		}
		data, err = h.controller.GetRecentWeatherData(r.Context(), hours)
	} else {
		data, err = h.controller.GetWeatherData(r.Context())
	}
	if err != nil {
		http.Error(w, "failed to fetch weather data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
}
