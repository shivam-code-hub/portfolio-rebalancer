package mocks

import (
	"context"

	"portfolio-rebalancer/internal/queue"

	"github.com/stretchr/testify/mock"
)

type MockRebalancePublisher struct {
	mock.Mock
}

func (m *MockRebalancePublisher) Publish(ctx context.Context, event queue.RebalanceRequestedEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}
