package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to Payment
// ##########################################################

func (s *BlueOmsService) AddOrderToPayment(ctx context.Context, orderID, paymentID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddOrderToPayment(ctx, orderID, paymentID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddOrderToPayment(ctx, orderID, paymentID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) RemoveOrderFromPayment(ctx context.Context, orderID, paymentID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveOrderFromPayment(ctx, orderID, paymentID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveOrderFromPayment(ctx, orderID, paymentID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) GetOrderPayments(ctx context.Context, orderID string, pagination models.Pagination, out *[]models.PaymentGet) (uint, error) {
	total, err := s.Repo.GetOrderPayments(ctx, orderID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get payments: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueOmsService) GetAllPaymentsForOrder(ctx context.Context, orderID string, out *[]models.PaymentGet) error {
	err := s.Repo.GetAllPaymentsForOrder(ctx, orderID, out)
	if err != nil {
		return fmt.Errorf("failed to get payments: %v", err)
	}
	return nil
}

func (s *BlueOmsService) GetAllPaymentsorderDoesNotHave(ctx context.Context, orderID string, out *[]models.PaymentGet) error {
	err := s.Repo.GetAllPaymentsorderDoesNotHave(ctx, orderID, out)
	if err != nil {
		return fmt.Errorf("failed to get payments: %v", err)
	}
	return nil
}
