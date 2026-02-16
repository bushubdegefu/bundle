package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new refund
func (s *BlueOmsService) CreateRefund(ctx context.Context, posted_refund *models.RefundPost, out *models.Refund) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateRefund(ctx, posted_refund, tx, out)
			if err != nil {
				return fmt.Errorf("refund creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateRefund(ctx, posted_refund, tx, out)
		if err != nil {
			return fmt.Errorf("refund creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a refund by ID
func (s *BlueOmsService) GetOneRefund(ctx context.Context, id string, out *models.Refund) error {

	err := s.Repo.GetOneRefund(ctx, id, out)
	if err != nil {
		return fmt.Errorf("refund creation failed: %v", err)
	}

	return nil
}

// Get returns refunds with pagination and search
func (s *BlueOmsService) GetRefunds(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.RefundGet) (uint, error) {

	totalCount, err := s.Repo.GetRefunds(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get refunds: %v", err)
	}
	return totalCount, nil
}

// Update modifies a Refunds by ID
func (s *BlueOmsService) UpdateRefund(ctx context.Context, patch_refund *models.RefundPatch, id string, out *models.Refund) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateRefund(ctx, id, patch_refund, tx, out)
			if err != nil {
				return fmt.Errorf("refund update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateRefund(ctx, id, patch_refund, tx, out)
		if err != nil {
			return fmt.Errorf("refund update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a refund by ID
func (s *BlueOmsService) DeleteRefund(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteRefund(ctx, id, tx); err != nil {
				return fmt.Errorf("refund deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteRefund(ctx, id, tx); err != nil {
			return fmt.Errorf("refund deletion failed: %v", err)
		}
		return nil
	})

}
