package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to Order
// ##########################################################

func (s *BlueOmsService) AddRefundToOrder(ctx context.Context, refundID, orderID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddRefundToOrder(ctx, refundID, orderID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddRefundToOrder(ctx, refundID, orderID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) RemoveRefundFromOrder(ctx context.Context, refundID, orderID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveRefundFromOrder(ctx, refundID, orderID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveRefundFromOrder(ctx, refundID, orderID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) GetRefundOrders(ctx context.Context, refundID string, pagination models.Pagination, out *[]models.OrderGet) (uint, error) {
	total, err := s.Repo.GetRefundOrders(ctx, refundID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get orders: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueOmsService) GetAllOrdersForRefund(ctx context.Context, refundID string, out *[]models.OrderGet) error {
	err := s.Repo.GetAllOrdersForRefund(ctx, refundID, out)
	if err != nil {
		return fmt.Errorf("failed to get orders: %v", err)
	}
	return nil
}

func (s *BlueOmsService) GetAllOrdersrefundDoesNotHave(ctx context.Context, refundID string, out *[]models.OrderGet) error {
	err := s.Repo.GetAllOrdersrefundDoesNotHave(ctx, refundID, out)
	if err != nil {
		return fmt.Errorf("failed to get orders: %v", err)
	}
	return nil
}
