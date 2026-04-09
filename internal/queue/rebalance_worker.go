package queue

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"portfolio-rebalancer/internal/dto"
	"portfolio-rebalancer/internal/model"
)

type RebalanceProcessor interface {
	ProcessRebalance(ctx context.Context, userID string, requestID string, newAllocation model.AllocationMap) error
	GetJobByRequestID(ctx context.Context, requestID string) (*dto.RebalanceJobResponse, error)
}

type RebalanceWorker struct {
	client    *NATSClient
	processor RebalanceProcessor
}

func NewRebalanceWorker(client *NATSClient, processor RebalanceProcessor) *RebalanceWorker {
	return &RebalanceWorker{
		client:    client,
		processor: processor,
	}
}

func (w *RebalanceWorker) Start(ctx context.Context) error {
	stream, err := w.client.JetStream.Stream(ctx, w.client.StreamName)
	if err != nil {
		return err
	}

	consumer, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Durable:       w.client.Consumer,
		AckPolicy:     jetstream.AckExplicitPolicy,
		AckWait:       30 * time.Second,
		MaxDeliver:    5,
		FilterSubject: w.client.Subject,
	})
	if err != nil {
		return err
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Println("rebalance worker stopped")
				return
			default:
			}

			msgBatch, err := consumer.Fetch(10, jetstream.FetchMaxWait(2*time.Second))
			if err != nil {
				if errors.Is(err, context.DeadlineExceeded) {
					continue
				}
				log.Printf("worker fetch error: %v", err)
				time.Sleep(2 * time.Second)
				continue
			}

			for msg := range msgBatch.Messages() {
				if err := w.handleMessage(ctx, msg); err != nil {
					log.Printf("worker message handling error: %v", err)
				}
			}
		}
	}()

	return nil
}

func (w *RebalanceWorker) handleMessage(ctx context.Context, msg jetstream.Msg) error {
	var event RebalanceRequestedEvent
	if err := json.Unmarshal(msg.Data(), &event); err != nil {
		_ = msg.Term()
		return err
	}

	job, err := w.processor.GetJobByRequestID(ctx, event.RequestID)
	if err != nil {
		meta, metaErr := msg.Metadata()
		if metaErr == nil && meta.NumDelivered >= 5 {
			_ = msg.Term()
		} else {
			_ = msg.NakWithDelay(2 * time.Second)
		}
		return err
	}

	if job == nil {
		// Unknown job — terminate, nothing we can do
		_ = msg.Term()
		return nil
	}
	// PENDING   → normal path, process it
	// PROCESSING → a previous delivery started but didn't ack; we allow reprocessing
	//              because ProcessRebalance is idempotent for this case.
	// COMPLETED / FAILED → already done, just ack and drop
	if job.Status != string(model.RebalanceJobPending) && job.Status != string(model.RebalanceJobProcessing) {
		return msg.Ack()
	}

	if err := w.processor.ProcessRebalance(ctx, event.UserID, event.RequestID, event.NewAllocation); err != nil {
		meta, metaErr := msg.Metadata()
		if metaErr == nil && meta.NumDelivered >= 5 {
			_ = msg.Term()
			return err
		}

		_ = msg.NakWithDelay(2 * time.Second)
		return err
	}

	return msg.Ack()
}
