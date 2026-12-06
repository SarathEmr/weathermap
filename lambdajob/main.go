package main

import (
	"context"
	"log"

	"github.com/aws/aws-lambda-go/lambda"
)

func handler(ctx context.Context) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	db, err := newDBPool(ctx, cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	return fetchData(ctx, db, cfg)
}

func main() {
	log.Println("Starting weather fetch Lambda")
	lambda.Start(handler)
}
