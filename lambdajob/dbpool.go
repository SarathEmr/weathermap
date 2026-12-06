package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/feature/rds/auth"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func newDBPool(ctx context.Context, cfg Config) (*sql.DB, error) {
	dsn := cfg.DatabaseURL
	log.Println("Environment is", cfg.Environment)
	log.Printf("\nDb host %s, db user %s, db name %s, api url %s \n",
		cfg.RDSHost, cfg.DatabaseUser, cfg.RDSDatabase, cfg.OpenWeatherURL)

	if cfg.Environment != "dev" {
		awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.AWSRegion))
		if err != nil {
			return nil, fmt.Errorf("load AWS configuration: %w", err)
		}

		if cfg.AWSRoleARN != "" {
			stsClient := sts.NewFromConfig(awsCfg)
			awsCfg.Credentials = stscreds.NewAssumeRoleProvider(stsClient, cfg.AWSRoleARN)
		}

		rdsEndpoint := cfg.RDSHost + ":" + cfg.RDSPort
		token, err := auth.BuildAuthToken(ctx, rdsEndpoint, cfg.AWSRegion, cfg.DatabaseUser, awsCfg.Credentials)
		if err != nil {
			return nil, fmt.Errorf("generate RDS IAM authentication token: %w", err)
		}
		log.Println("Generated token for db access")

		dsn = (&url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(cfg.DatabaseUser, token),
			Host:     rdsEndpoint,
			Path:     "/" + cfg.RDSDatabase,
			RawQuery: "sslmode=require",
		}).String()
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database pool: %w", err)
	}

	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(10 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("database unavailable: %w", err)
	}

	log.Println("Database ping successful")

	return db, nil
}
