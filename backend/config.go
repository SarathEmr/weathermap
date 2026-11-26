package main

import (
	"fmt"
	"os"
)

type Config struct {
	Environment       Environment
	Port              string
	DatabaseURL       string
	RDSHost           string
	RDSPort           string
	RDSDatabase       string
	DatabaseUser      string
	AWSRegion         string
	AWSRoleARN        string
	OpenWeatherURL    string
	OpenWeatherKey    string
	CORSAllowedOrigin string
}

type Environment string

const (
	EnvironmentDev    Environment = "dev"
	EnvironmentDevStg Environment = "dev-stg"
	EnvironmentStg    Environment = "stg"
	EnvironmentProd   Environment = "prod"
)

func loadConfig() (Config, error) {
	c := Config{
		Port:              os.Getenv("APP_PORT"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		RDSHost:           os.Getenv("RDS_HOST"),
		RDSPort:           os.Getenv("RDS_PORT"),
		RDSDatabase:       os.Getenv("RDS_DATABASE"),
		DatabaseUser:      os.Getenv("POSTGRES_USER"),
		AWSRegion:         os.Getenv("AWS_REGION"),
		AWSRoleARN:        os.Getenv("AWS_ASSUME_ROLE_ARN"),
		OpenWeatherURL:    os.Getenv("OPENWEATHER_URL"),
		OpenWeatherKey:    os.Getenv("OPENWEATHER_API_KEY"),
		CORSAllowedOrigin: os.Getenv("CORS_ALLOWED_ORIGIN"),
	}
	c.Environment = Environment(os.Getenv("APP_ENV"))
	if c.Environment == "" {
		c.Environment = EnvironmentDev
	}
	if c.Environment != EnvironmentDev && c.Environment != EnvironmentDevStg && c.Environment != EnvironmentStg && c.Environment != EnvironmentProd {
		return Config{}, fmt.Errorf("APP_ENV must be one of: dev, dev-stg, stg, prod")
	}
	if c.Port == "" {
		c.Port = "3000"
	}
	if c.OpenWeatherURL == "" {
		c.OpenWeatherURL = "https://api.openweathermap.org/data/2.5/weather"
	}
	if c.CORSAllowedOrigin == "" {
		c.CORSAllowedOrigin = "http://localhost"
	}
	required := map[string]string{"OPENWEATHER_API_KEY": c.OpenWeatherKey}
	if c.Environment == EnvironmentDev {
		required["DATABASE_URL"] = c.DatabaseURL
	} else {
		required["RDS_HOST"] = c.RDSHost
		required["RDS_DATABASE"] = c.RDSDatabase
		required["POSTGRES_USER"] = c.DatabaseUser
		required["AWS_REGION"] = c.AWSRegion
		// the app already has credentials for the role "wm-for-rds".
		// required["AWS_ASSUME_ROLE_ARN"] = c.AWSRoleARN
		if c.RDSPort == "" {
			c.RDSPort = "5432"
		}
	}
	for name, value := range required {
		if value == "" {
			return Config{}, fmt.Errorf("required environment variable %s is not set", name)
		}
	}
	return c, nil
}
