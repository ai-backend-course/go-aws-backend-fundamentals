package aws

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

type SQSClient struct {
	Client   *sqs.Client
	QueueURL string
}

func (s *SQSClient) SendMessage(ctx context.Context, body string) error {
	_, err := s.Client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(s.QueueURL), // Where to send
		MessageBody: aws.String(body),       // What to send
	})
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil

}
