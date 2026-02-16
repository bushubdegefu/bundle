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

func (s *BlueOmsService) AddRefundToPayment(ctx context.Context, refundID, paymentID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddRefundToPayment(ctx, refundID, paymentID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddRefundToPayment(ctx, refundID, paymentID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) RemoveRefundFromPayment(ctx context.Context, refundID, paymentID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveRefundFromPayment(ctx, refundID, paymentID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveRefundFromPayment(ctx, refundID, paymentID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) GetRefundPayments(ctx context.Context, refundID string, pagination models.Pagination, out *[]models.PaymentGet) (uint, error) {
	total, err := s.Repo.GetRefundPayments(ctx, refundID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get payments: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueOmsService) GetAllPaymentsForRefund(ctx context.Context, refundID string, out *[]models.PaymentGet) error {
	err := s.Repo.GetAllPaymentsForRefund(ctx, refundID, out)
	if err != nil {
		return fmt.Errorf("failed to get payments: %v", err)
	}
	return nil
}

func (s *BlueOmsService) GetAllPaymentsrefundDoesNotHave(ctx context.Context, refundID string, out *[]models.PaymentGet) error {
	err := s.Repo.GetAllPaymentsrefundDoesNotHave(ctx, refundID, out)
	if err != nil {
		return fmt.Errorf("failed to get payments: %v", err)
	}
	return nil
}
