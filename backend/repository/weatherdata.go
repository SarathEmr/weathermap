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
	Datetime     string  `json:"datetime"`
	Temp         float64 `json:"temp"`
	FeelsLike    float64 `json:"feels_like"`
	Humidity     int16   `json:"humidity"`
	Clouds       int16   `json:"clouds"`
}

type WeatherDataRepository interface {
	List(ctx context.Context) ([]WeatherData, error)
	ListRecent(ctx context.Context, hours int) ([]WeatherData, error)
}

type DBPool interface {
	Load() *sql.DB
}

type postgresWeatherDataRepository struct {
	dbPool DBPool
}

func NewWeatherDataRepository(dbPool DBPool) WeatherDataRepository {
	return &postgresWeatherDataRepository{dbPool: dbPool}
}

func (r *postgresWeatherDataRepository) List(ctx context.Context) ([]WeatherData, error) {
	log.Println("-- reached weatherdata repo layer")

	rows, err := r.dbPool.Load().QueryContext(ctx, `
		SELECT location_name, country, date, time, datetime, temp, feels_like, humidity, clouds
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
			&item.LocationName, &item.Country, &item.Date, &item.Time, &item.Datetime,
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

func (r *postgresWeatherDataRepository) ListRecent(ctx context.Context, hours int) ([]WeatherData, error) {
	log.Printf("-- listing weather data from the last %d hours", hours)

	rows, err := r.dbPool.Load().QueryContext(ctx, `
		SELECT location_name, country, date, time, datetime, temp, feels_like, humidity, clouds
		FROM weather_data
		WHERE datetime >= NOW() - ($1 * INTERVAL '1 hour')
		ORDER BY datetime DESC`, hours)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []WeatherData
	for rows.Next() {
		var item WeatherData
		if err := rows.Scan(
			&item.LocationName, &item.Country, &item.Date, &item.Time, &item.Datetime,
			&item.Temp, &item.FeelsLike, &item.Humidity, &item.Clouds,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	log.Println("-- pulling data from db is successful")

	return result, nil
}
