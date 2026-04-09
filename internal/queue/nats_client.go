package queue

import (
	"context"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type NATSClient struct {
	Conn       *nats.Conn
	JetStream  jetstream.JetStream
	StreamName string
	Subject    string
	Consumer   string
	Replicas   int
}

func NewNATSClient(url, streamName, subject, consumer string, replicas int) (*NATSClient, error) {
	conn, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}

	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, err
	}

	return &NATSClient{
		Conn:       conn,
		JetStream:  js,
		StreamName: streamName,
		Subject:    subject,
		Consumer:   consumer,
		Replicas:   replicas,
	}, nil
}

func (c *NATSClient) Close() {
	if c.Conn != nil {
		c.Conn.Close()
	}
}

func (c *NATSClient) EnsureStream(ctx context.Context) error {
	_, err := c.JetStream.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:      c.StreamName,
		Subjects:  []string{c.Subject},
		Storage:   jetstream.FileStorage,
		Retention: jetstream.WorkQueuePolicy,
		MaxAge:    7 * 24 * time.Hour,
		MaxMsgs:   1000000,
		MaxBytes:  10 * 1024 * 1024 * 1024,
		Discard:   jetstream.DiscardOld,
		Replicas:  c.Replicas,
	})
	return err
}
