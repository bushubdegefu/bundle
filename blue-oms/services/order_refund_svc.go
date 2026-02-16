package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to Refund
// ##########################################################

func (s *BlueOmsService) AddOrderToRefund(ctx context.Context, orderID, refundID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddOrderToRefund(ctx, orderID, refundID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddOrderToRefund(ctx, orderID, refundID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) RemoveOrderFromRefund(ctx context.Context, orderID, refundID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveOrderFromRefund(ctx, orderID, refundID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveOrderFromRefund(ctx, orderID, refundID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) GetOrderRefunds(ctx context.Context, orderID string, pagination models.Pagination, out *[]models.RefundGet) (uint, error) {
	total, err := s.Repo.GetOrderRefunds(ctx, orderID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get refunds: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueOmsService) GetAllRefundsForOrder(ctx context.Context, orderID string, out *[]models.RefundGet) error {
	err := s.Repo.GetAllRefundsForOrder(ctx, orderID, out)
	if err != nil {
		return fmt.Errorf("failed to get refunds: %v", err)
	}
	return nil
}

func (s *BlueOmsService) GetAllRefundsorderDoesNotHave(ctx context.Context, orderID string, out *[]models.RefundGet) error {
	err := s.Repo.GetAllRefundsorderDoesNotHave(ctx, orderID, out)
	if err != nil {
		return fmt.Errorf("failed to get refunds: %v", err)
	}
	return nil
}
