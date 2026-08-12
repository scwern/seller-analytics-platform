package analytics

import (
	"context"
	"errors"
	"time"
)

var ErrInvalidRange = errors.New("invalid date range")

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }
func (s *Service) Summary(ctx context.Context, seller string, from, to time.Time) (Summary, error) {
	if seller == "" || from.After(to) {
		return Summary{}, ErrInvalidRange
	}
	return s.repo.Summary(ctx, seller, from, to)
}
func (s *Service) Sales(ctx context.Context, seller string, from, to time.Time) ([]DailySale, error) {
	if seller == "" || from.After(to) {
		return nil, ErrInvalidRange
	}
	return s.repo.Sales(ctx, seller, from, to)
}
func (s *Service) Stocks(ctx context.Context, seller string, cursor time.Time, limit int) (Page[StockItem], error) {
	if seller == "" || limit < 1 || limit > 200 {
		return Page[StockItem]{}, ErrInvalidRange
	}
	return s.repo.Stocks(ctx, seller, cursor, limit)
}
