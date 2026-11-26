package repository

import (
	"context"
	"database/sql"
	"log"
)

type WeatherData struct {
	LocationName string  `json:"location_name"`
	Country      string  `json:"country"`
	Date         string  `json:"date"`
	Time         string  `json:"time"`
	Temp         float64 `json:"temp"`
	FeelsLike    float64 `json:"feels_like"`
	Humidity     int16   `json:"humidity"`
	Clouds       int16   `json:"clouds"`
}

type WeatherDataRepository interface {
	List(ctx context.Context) ([]WeatherData, error)
}

type postgresWeatherDataRepository struct {
	db *sql.DB
}

func NewWeatherDataRepository(db *sql.DB) WeatherDataRepository {
	return &postgresWeatherDataRepository{db: db}
}

func (r *postgresWeatherDataRepository) List(ctx context.Context) ([]WeatherData, error) {
	log.Println("-- reached weatherdata repo layer")

	rows, err := r.db.QueryContext(ctx, `
		SELECT location_name, country, date, time, temp, feels_like, humidity, clouds
		FROM weather_data
		ORDER BY datetime DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []WeatherData
	for rows.Next() {
		var item WeatherData
		if err := rows.Scan(
			&item.LocationName, &item.Country, &item.Date, &item.Time,
			&item.Temp, &item.FeelsLike, &item.Humidity, &item.Clouds,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
