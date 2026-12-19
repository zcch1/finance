package business

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/spikycham/finance/logger"
	"github.com/spikycham/finance/network"
)

type Repository interface {
	InsertItem(ctx context.Context, item *Item) error
	QueryItemsByUserIDAndTime(ctx context.Context, userID uuid.UUID, startTime, endTime time.Time) ([]Item, error)
	QueryTotalAmount(ctx context.Context, userID uuid.UUID) (float64, error)
	QueryMonthlyExpenseTotals(ctx context.Context, userID uuid.UUID, year int) ([12]float64, error)
}

type Service struct {
	r Repository
}

func NewService(r Repository) *Service {
	return &Service{r: r}
}

func (s *Service) CreateRecordItem(ctx context.Context, item *Item) error {
	if err := s.r.InsertItem(ctx, item); err != nil {
		logger.Error("InsertItem failed", err)
		return network.ErrInternal
	}

	return nil
}

func (s *Service) GetTotalAmount(ctx context.Context, userID uuid.UUID) (float64, error) {
	total, err := s.r.QueryTotalAmount(ctx, userID)
	if err != nil {
		logger.Error("QueryTotalAmount failed", err)
		return 0, network.ErrInternal
	}

	return total, nil
}

func (s *Service) GetMonthlyExpenseTotals(ctx context.Context, userID uuid.UUID, year int) ([12]float64, error) {
	totals, err := s.r.QueryMonthlyExpenseTotals(ctx, userID, year)
	if err != nil {
		logger.Error("QueryMonthlyExpenseTotals failed", err)
		return totals, network.ErrInternal
	}

	return totals, nil
}

func (s *Service) GetDailyItems(ctx context.Context, userID uuid.UUID, year, month int) ([]Item, error) {
	startTime := time.Date(year, time.Month(month+1), 1, 0, 0, 0, 0, time.UTC)
	endTime := startTime.AddDate(0, 1, 0)

	items, err := s.r.QueryItemsByUserIDAndTime(ctx, userID, startTime, endTime)
	if err != nil {
		logger.Error("QueryItemsByUserIDAndTime failed", err)
		return nil, network.ErrInternal
	}

	return items, nil
}
