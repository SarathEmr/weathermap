package main

import (
	"fmt"
	"os"
)

type Config struct {
	Environment    string
	DatabaseURL    string
	RDSHost        string
	RDSPort        string
	RDSDatabase    string
	DatabaseUser   string
	AWSRegion      string
	AWSRoleARN     string
	OpenWeatherURL string
	OpenWeatherKey string
}

func loadConfig() (Config, error) {
	c := Config{
		Environment:    os.Getenv("APP_ENV"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		RDSHost:        os.Getenv("RDS_HOST"),
		RDSPort:        os.Getenv("RDS_PORT"),
		RDSDatabase:    os.Getenv("RDS_DATABASE"),
		DatabaseUser:   os.Getenv("POSTGRES_USER"),
		AWSRegion:      os.Getenv("AWS_REGION"),
		AWSRoleARN:     os.Getenv("AWS_ASSUME_ROLE_ARN"),
		OpenWeatherURL: os.Getenv("OPENWEATHER_URL"),
		OpenWeatherKey: os.Getenv("OPENWEATHER_API_KEY"),
	}

	if c.Environment == "" {
		c.Environment = "dev"
	}
	if c.RDSPort == "" {
		c.RDSPort = "5432"
	}
	if c.OpenWeatherURL == "" {
		c.OpenWeatherURL = "https://api.openweathermap.org/data/2.5/weather"
	}
	if c.OpenWeatherKey == "" {
		return Config{}, fmt.Errorf("required environment variable OPENWEATHER_API_KEY is not set")
	}

	if c.Environment == "dev" {
		if c.DatabaseURL == "" {
			return Config{}, fmt.Errorf("required environment variable DATABASE_URL is not set")
		}
		return c, nil
	}

	for name, value := range map[string]string{
		"RDS_HOST":      c.RDSHost,
		"RDS_DATABASE":  c.RDSDatabase,
		"POSTGRES_USER": c.DatabaseUser,
		"AWS_REGION":    c.AWSRegion,
	} {
		if value == "" {
			return Config{}, fmt.Errorf("required environment variable %s is not set", name)
		}
	}

	return c, nil
}
