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

func (s *BlueOmsService) AddPaymentToRefund(ctx context.Context, paymentID, refundID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddPaymentToRefund(ctx, paymentID, refundID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddPaymentToRefund(ctx, paymentID, refundID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) RemovePaymentFromRefund(ctx context.Context, paymentID, refundID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemovePaymentFromRefund(ctx, paymentID, refundID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemovePaymentFromRefund(ctx, paymentID, refundID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) GetPaymentRefunds(ctx context.Context, paymentID string, pagination models.Pagination, out *[]models.RefundGet) (uint, error) {
	total, err := s.Repo.GetPaymentRefunds(ctx, paymentID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get refunds: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueOmsService) GetAllRefundsForPayment(ctx context.Context, paymentID string, out *[]models.RefundGet) error {
	err := s.Repo.GetAllRefundsForPayment(ctx, paymentID, out)
	if err != nil {
		return fmt.Errorf("failed to get refunds: %v", err)
	}
	return nil
}

func (s *BlueOmsService) GetAllRefundspaymentDoesNotHave(ctx context.Context, paymentID string, out *[]models.RefundGet) error {
	err := s.Repo.GetAllRefundspaymentDoesNotHave(ctx, paymentID, out)
	if err != nil {
		return fmt.Errorf("failed to get refunds: %v", err)
	}
	return nil
}
