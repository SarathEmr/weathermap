package controller

import (
	"context"

	"weathermap/repository"
)

type WeatherDataController struct {
	repository repository.WeatherDataRepository
}

func NewWeatherDataController(repo repository.WeatherDataRepository) *WeatherDataController {
	return &WeatherDataController{repository: repo}
}

func (c *WeatherDataController) GetWeatherData(ctx context.Context) ([]repository.WeatherData, error) {
	return c.repository.List(ctx)
}

func (c *WeatherDataController) GetRecentWeatherData(ctx context.Context, hours int) ([]repository.WeatherData, error) {
	return c.repository.ListRecent(ctx, hours)
}
