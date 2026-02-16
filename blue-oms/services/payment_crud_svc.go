package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new payment
func (s *BlueOmsService) CreatePayment(ctx context.Context, posted_payment *models.PaymentPost, out *models.Payment) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreatePayment(ctx, posted_payment, tx, out)
			if err != nil {
				return fmt.Errorf("payment creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreatePayment(ctx, posted_payment, tx, out)
		if err != nil {
			return fmt.Errorf("payment creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a payment by ID
func (s *BlueOmsService) GetOnePayment(ctx context.Context, id string, out *models.Payment) error {

	err := s.Repo.GetOnePayment(ctx, id, out)
	if err != nil {
		return fmt.Errorf("payment creation failed: %v", err)
	}

	return nil
}

// Get returns payments with pagination and search
func (s *BlueOmsService) GetPayments(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.PaymentGet) (uint, error) {

	totalCount, err := s.Repo.GetPayments(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get payments: %v", err)
	}
	return totalCount, nil
}

// Update modifies a Payments by ID
func (s *BlueOmsService) UpdatePayment(ctx context.Context, patch_payment *models.PaymentPatch, id string, out *models.Payment) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdatePayment(ctx, id, patch_payment, tx, out)
			if err != nil {
				return fmt.Errorf("payment update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdatePayment(ctx, id, patch_payment, tx, out)
		if err != nil {
			return fmt.Errorf("payment update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a payment by ID
func (s *BlueOmsService) DeletePayment(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeletePayment(ctx, id, tx); err != nil {
				return fmt.Errorf("payment deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeletePayment(ctx, id, tx); err != nil {
			return fmt.Errorf("payment deletion failed: %v", err)
		}
		return nil
	})

}
