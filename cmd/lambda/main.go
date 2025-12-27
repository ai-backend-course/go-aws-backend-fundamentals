package main

import (
	"context"

	"tiny-aws-go-demo/internal/aws"
	"tiny-aws-go-demo/internal/handler"
	"tiny-aws-go-demo/internal/service"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

func main() {
	cfg, _ := config.LoadDefaultConfig(context.Background())

	dbClient := aws.DynamoDBClient{
		Client: dynamodb.NewFromConfig(cfg),
		Table:  "requests",
	}

	sqsClient := aws.SQSClient{
		Client:   sqs.NewFromConfig(cfg),
		QueueURL: "https://sqs.us-east-1.amazonaws.com/123456789012/my-queue",
	}

	reqService := &service.RequestService{
		DB:    &dbClient,
		Queue: &sqsClient,
	}

	reqHandler := &handler.RequestHandler{
		Service: reqService,
	}

	lambda.Start(reqHandler.Handle)
}
