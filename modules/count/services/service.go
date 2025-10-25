package count_services

import (
	"context"

	"log/slog"
)

type CountService interface {
	Increment(ctx context.Context) (counts Counts)
	Get(ctx context.Context) (counts Counts)
}

type Counts struct {
	Amount int
}

func NewCount(log *slog.Logger) Count {
	return Count{
		Log: log,
	}
}

type Count struct {
	Log *slog.Logger
}

var globalStore = 0

func (cs Count) Increment(ctx context.Context) (counts Counts) {
	globalStore++

	counts.Amount = globalStore

	return counts
}

func (cs Count) Get(ctx context.Context) (counts Counts) {
	counts.Amount = globalStore

	return counts
}
