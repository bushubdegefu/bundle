package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new journalentry
func (s *BlueErpService) CreateJournalEntry(ctx context.Context, posted_journalentry *models.JournalEntryPost, out *models.JournalEntry) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateJournalEntry(ctx, posted_journalentry, tx, out)
			if err != nil {
				return fmt.Errorf("journalentry creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateJournalEntry(ctx, posted_journalentry, tx, out)
		if err != nil {
			return fmt.Errorf("journalentry creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a journalentry by ID
func (s *BlueErpService) GetOneJournalEntry(ctx context.Context, id string, out *models.JournalEntry) error {

	err := s.Repo.GetOneJournalEntry(ctx, id, out)
	if err != nil {
		return fmt.Errorf("journalentry creation failed: %v", err)
	}

	return nil
}

// Get returns journalentrys with pagination and search
func (s *BlueErpService) GetJournalEntrys(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.JournalEntryGet) (uint, error) {

	totalCount, err := s.Repo.GetJournalEntrys(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get journalentrys: %v", err)
	}
	return totalCount, nil
}

// Update modifies a JournalEntrys by ID
func (s *BlueErpService) UpdateJournalEntry(ctx context.Context, patch_journalentry *models.JournalEntryPatch, id string, out *models.JournalEntry) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateJournalEntry(ctx, id, patch_journalentry, tx, out)
			if err != nil {
				return fmt.Errorf("journalentry update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateJournalEntry(ctx, id, patch_journalentry, tx, out)
		if err != nil {
			return fmt.Errorf("journalentry update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a journalentry by ID
func (s *BlueErpService) DeleteJournalEntry(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteJournalEntry(ctx, id, tx); err != nil {
				return fmt.Errorf("journalentry deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteJournalEntry(ctx, id, tx); err != nil {
			return fmt.Errorf("journalentry deletion failed: %v", err)
		}
		return nil
	})

}
