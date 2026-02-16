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

func (s *BlueOmsService) AddPaymentToOrder(ctx context.Context, paymentID, orderID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddPaymentToOrder(ctx, paymentID, orderID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddPaymentToOrder(ctx, paymentID, orderID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) RemovePaymentFromOrder(ctx context.Context, paymentID, orderID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemovePaymentFromOrder(ctx, paymentID, orderID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemovePaymentFromOrder(ctx, paymentID, orderID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) GetPaymentOrders(ctx context.Context, paymentID string, pagination models.Pagination, out *[]models.OrderGet) (uint, error) {
	total, err := s.Repo.GetPaymentOrders(ctx, paymentID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get orders: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueOmsService) GetAllOrdersForPayment(ctx context.Context, paymentID string, out *[]models.OrderGet) error {
	err := s.Repo.GetAllOrdersForPayment(ctx, paymentID, out)
	if err != nil {
		return fmt.Errorf("failed to get orders: %v", err)
	}
	return nil
}

func (s *BlueOmsService) GetAllOrderspaymentDoesNotHave(ctx context.Context, paymentID string, out *[]models.OrderGet) error {
	err := s.Repo.GetAllOrderspaymentDoesNotHave(ctx, paymentID, out)
	if err != nil {
		return fmt.Errorf("failed to get orders: %v", err)
	}
	return nil
}
