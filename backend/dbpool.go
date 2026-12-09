package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"sync/atomic"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/feature/rds/auth"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type dbPool struct{ current atomic.Value }

func newDBPool(ctx context.Context, cfg Config) (*dbPool, error) {
	p := &dbPool{}
	log.Printf("database environment: %s", cfg.Environment)
	db, err := openDB(ctx, cfg)
	if err != nil {
		return nil, err
	}
	p.current.Store(db)
	if cfg.Environment != EnvironmentDev {
		go p.refresh(ctx, cfg)
	}
	return p, nil
}

func (p *dbPool) Load() *sql.DB { return p.current.Load().(*sql.DB) }

func (p *dbPool) refresh(ctx context.Context, cfg Config) {
	ticker := time.NewTicker(12 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		db, err := openDB(ctx, cfg)
		if err != nil {
			log.Printf("ERROR database pool refresh failed: %v", err)
			continue
		}
		old := p.Load()
		p.current.Store(db)
		if err := old.Close(); err != nil {
			log.Printf("ERROR closing old database pool: %v", err)
		}
		log.Println("database pool refresh successful")
	}
}

func openDB(ctx context.Context, cfg Config) (*sql.DB, error) {
	dsn := cfg.DatabaseURL
	if cfg.Environment != EnvironmentDev {
		awsCfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.AWSRegion))
		if err != nil {
			log.Printf("ERROR loading AWS configuration: %v", err)
			return nil, err
		}

		if cfg.AWSRoleARN != "" {
			stsClient := sts.NewFromConfig(awsCfg)
			awsCfg.Credentials = stscreds.NewAssumeRoleProvider(stsClient, cfg.AWSRoleARN)
		}

		rdsEndpoint := cfg.RDSHost + ":" + cfg.RDSPort
		log.Printf("--- RDS IAM connection: host=%s port=%s database=%s user=%s region=%s", cfg.RDSHost, cfg.RDSPort, cfg.RDSDatabase, cfg.DatabaseUser, cfg.AWSRegion)

		token, err := auth.BuildAuthToken(ctx, rdsEndpoint, cfg.AWSRegion, cfg.DatabaseUser, awsCfg.Credentials)
		if err != nil {
			log.Printf("ERROR generating RDS IAM authentication token: %v", err)
			return nil, err
		}

		log.Printf("--- generated  token for RDS access")

		// data source name, i.e. connection string :
		dsn = (&url.URL{Scheme: "postgres", User: url.UserPassword(cfg.DatabaseUser, token), Host: cfg.RDSHost + ":" + cfg.RDSPort, Path: "/" + cfg.RDSDatabase, RawQuery: "sslmode=require"}).String()
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Printf("ERROR opening database connection: %v", err)
		return nil, err
	}
	log.Printf("--- created db conn object")

	pingCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	err = nil
	retryCount := 5

	for i := range retryCount {
		err = db.PingContext(pingCtx)
		if err == nil {
			log.Println("--- db ping successful")
			return db, nil
		}

		if pingCtx.Err() != nil {
			// the overall time limit / context cancellation has reached
			break
		}
		if i < retryCount-1 {
			time.Sleep(2 * time.Second)
		}
	}

	db.Close()
	log.Printf("ERROR database ping failed: %v", err)
	return nil, fmt.Errorf("database unavailable: %w", err)
}
