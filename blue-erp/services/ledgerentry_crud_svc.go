package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new ledgerentry
func (s *BlueErpService) CreateLedgerEntry(ctx context.Context, posted_ledgerentry *models.LedgerEntryPost, out *models.LedgerEntry) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateLedgerEntry(ctx, posted_ledgerentry, tx, out)
			if err != nil {
				return fmt.Errorf("ledgerentry creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateLedgerEntry(ctx, posted_ledgerentry, tx, out)
		if err != nil {
			return fmt.Errorf("ledgerentry creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a ledgerentry by ID
func (s *BlueErpService) GetOneLedgerEntry(ctx context.Context, id string, out *models.LedgerEntry) error {

	err := s.Repo.GetOneLedgerEntry(ctx, id, out)
	if err != nil {
		return fmt.Errorf("ledgerentry creation failed: %v", err)
	}

	return nil
}

// Get returns ledgerentrys with pagination and search
func (s *BlueErpService) GetLedgerEntrys(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.LedgerEntryGet) (uint, error) {

	totalCount, err := s.Repo.GetLedgerEntrys(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get ledgerentrys: %v", err)
	}
	return totalCount, nil
}

// Update modifies a LedgerEntrys by ID
func (s *BlueErpService) UpdateLedgerEntry(ctx context.Context, patch_ledgerentry *models.LedgerEntryPatch, id string, out *models.LedgerEntry) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateLedgerEntry(ctx, id, patch_ledgerentry, tx, out)
			if err != nil {
				return fmt.Errorf("ledgerentry update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateLedgerEntry(ctx, id, patch_ledgerentry, tx, out)
		if err != nil {
			return fmt.Errorf("ledgerentry update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a ledgerentry by ID
func (s *BlueErpService) DeleteLedgerEntry(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteLedgerEntry(ctx, id, tx); err != nil {
				return fmt.Errorf("ledgerentry deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteLedgerEntry(ctx, id, tx); err != nil {
			return fmt.Errorf("ledgerentry deletion failed: %v", err)
		}
		return nil
	})

}
