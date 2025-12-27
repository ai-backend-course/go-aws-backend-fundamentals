package service

import (
	"context"
	"fmt"
)

type RequestService struct {
	DB    DynamoDBWriter
	Queue QueueSender
}

type DynamoDBWriter interface {
	PutItem(ctx context.Context, id, name string) error
}

type QueueSender interface {
	SendMessage(ctx context.Context, body string) error
}

func (s *RequestService) HandleRequest(ctx context.Context, id, name string) error {
	if err := s.DB.PutItem(ctx, id, name); err != nil {
		return err
	}

	message := fmt.Sprintf("request %s created", id)
	return s.Queue.SendMessage(ctx, message)
}
