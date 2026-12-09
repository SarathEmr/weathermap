package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

type weatherResponse struct {
	Cod  int    `json:"cod"`
	ID   int    `json:"id"`
	Name string `json:"name"`
	Dt   int64  `json:"dt"`
	Main struct {
		Temp      float64 `json:"temp"`
		FeelsLike float64 `json:"feels_like"`
		Humidity  int     `json:"humidity"`
	} `json:"main"`
	Sys struct {
		Country string `json:"country"`
	} `json:"sys"`
	Clouds struct {
		All int8 `json:"all"`
	} `json:"clouds"`
}

var cities = []string{"Trivandrum", "Palakkad", "Munnar", "Calicut",
	"Chennai", "Coimbatore", "Madurai", "Rameswaram",
	"Bengaluru", "Mysuru"}

func fetchData(ctx context.Context, db *sql.DB, cfg Config) error {
	client := &http.Client{Timeout: 5 * time.Second}

	for _, city := range cities {
		weather, err := fetchWeather(ctx, client, cfg, city)
		if err != nil {
			return err
		}

		observedAt := time.Unix(weather.Dt, 0).UTC()
		_, err = db.ExecContext(ctx, `
			INSERT INTO weather_data (id, location_name, location_id, country, date, time, datetime, temp, feels_like, humidity, clouds)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			weather.Name, weather.ID, weather.Sys.Country,
			observedAt.Format("2006-01-02"), observedAt.Format("15:04:05+00"), observedAt,
			weather.Main.Temp, weather.Main.FeelsLike, weather.Main.Humidity, weather.Clouds.All)
		if err != nil {
			return fmt.Errorf("save weather for %s: %w", city, err)
		}
	}
	log.Printf("Finished writing weather data to database")

	return nil
}

func fetchWeather(ctx context.Context, client *http.Client, cfg Config, city string) (weatherResponse, error) {
	requestURL, err := url.Parse(cfg.OpenWeatherURL)
	if err != nil {
		return weatherResponse{}, fmt.Errorf("parse OpenWeather URL: %w", err)
	}
	query := requestURL.Query()
	query.Set("q", city+",in")
	query.Set("units", "metric")
	query.Set("appid", cfg.OpenWeatherKey)
	requestURL.RawQuery = query.Encode()

	log.Printf("weather request URL: %s", requestURL.String())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return weatherResponse{}, fmt.Errorf("create weather request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return weatherResponse{}, fmt.Errorf("fetch weather for %s: %w", city, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return weatherResponse{}, fmt.Errorf("read weather response for %s: %w", city, err)
	}

	var weather weatherResponse
	if err := json.Unmarshal(body, &weather); err != nil {
		return weatherResponse{}, fmt.Errorf("parse weather response for %s: %w", city, err)
	}
	if weather.Cod != 200 {
		return weatherResponse{}, fmt.Errorf("weather API returned cod=%d for %s", weather.Cod, city)
	}

	return weather, nil
}
