package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type WeatherResponse struct {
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

func (s *server) fetchData() {
	apiKey := s.config.OpenWeatherKey
	baseURL := s.config.OpenWeatherURL

	cities := []string{"trivandrum"} // "ahmedabad", "mumbai", "kolkata", "delhi", "pune",
	// "hyderabad", "madurai", "coimbatore", "calicut", "bengaluru", "goa", "shimoga", "munnar",
	// "srinagar", "leh", "manali", "dehradun", "agra",

	// add 30 more cities/towns here

	// "jaipur", "lucknow", "patna", "bhopal", "nagpur", "surat", "rajkot", "vadodara", "indore",
	// "jodhpur", "udaipur", "ranchi", "bhubaneswar", "cuttack", "guwahati", "shillong", "imphal",
	// "aizawl", "gangtok", "siliguri", "varanasi", "prayagraj", "gwalior", "jabalpur", "tirupati",
	// "vijayawada", "visakhapatnam", "warangal", "mysuru", "palakkad",
	// "hubli-dharwad",

	for _, city := range cities {
		url := fmt.Sprintf("%s?q=%s,in&units=metric&appid=%s", baseURL, city, apiKey)
		resp, err := http.Get(url)
		if err != nil {
			fmt.Printf("Error fetching %s: %v\n", city, err)
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			fmt.Printf("Error reading response for %s: %v\n", city, err)
			continue
		}

		var weather WeatherResponse
		if err := json.Unmarshal(body, &weather); err != nil {
			fmt.Printf("Error parsing response for %s: %v\n", city, err)
			continue
		}
		if weather.Cod != 200 {
			fmt.Printf("City: %s | cod=%d (failed)\n", city, weather.Cod)
			continue
		}

		observedAt := time.Unix(weather.Dt, 0).UTC()
		_, err = s.db.load().ExecContext(context.Background(), `
			INSERT INTO weather_data (id, location_name, location_id, country, date, time, datetime, temp, feels_like, humidity, clouds)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			weather.Name, weather.ID, weather.Sys.Country,
			observedAt.Format("2006-01-02"), observedAt.Format("15:04:05+00"), observedAt,
			weather.Main.Temp, weather.Main.FeelsLike, weather.Main.Humidity, weather.Clouds.All)
		if err != nil {
			fmt.Printf("Error saving weather for %s: %v\n", city, err)
			continue
		}

		fmt.Printf("Write to weather_data table is successful, with City: %s | Temp: %.2f°C | Humidity: %d%% | Status: OK\n",
			weather.Name, weather.Main.Temp, weather.Main.Humidity)
	}
}
