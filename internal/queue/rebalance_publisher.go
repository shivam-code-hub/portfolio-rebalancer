package queue

import (
	"context"
	"encoding/json"
)

type RebalancePublisher interface {
	Publish(ctx context.Context, event RebalanceRequestedEvent) error
}

type natsRebalancePublisher struct {
	client *NATSClient
}

func NewRebalancePublisher(client *NATSClient) RebalancePublisher {
	return &natsRebalancePublisher{client: client}
}

func (p *natsRebalancePublisher) Publish(ctx context.Context, event RebalanceRequestedEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	_, err = p.client.JetStream.Publish(ctx, p.client.Subject, payload)
	return err
}
