package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to LedgerEntry
// ##########################################################

func (s *BlueErpService) AddJournalEntryToLedgerEntry(ctx context.Context, journalentryID, ledgerentryID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddJournalEntryToLedgerEntry(ctx, journalentryID, ledgerentryID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddJournalEntryToLedgerEntry(ctx, journalentryID, ledgerentryID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueErpService) RemoveJournalEntryFromLedgerEntry(ctx context.Context, journalentryID, ledgerentryID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveJournalEntryFromLedgerEntry(ctx, journalentryID, ledgerentryID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveJournalEntryFromLedgerEntry(ctx, journalentryID, ledgerentryID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueErpService) GetJournalEntryLedgerEntrys(ctx context.Context, journalentryID string, pagination models.Pagination, out *[]models.LedgerEntryGet) (uint, error) {
	total, err := s.Repo.GetJournalEntryLedgerEntrys(ctx, journalentryID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get ledgerentrys: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueErpService) GetAllLedgerEntrysForJournalEntry(ctx context.Context, journalentryID string, out *[]models.LedgerEntryGet) error {
	err := s.Repo.GetAllLedgerEntrysForJournalEntry(ctx, journalentryID, out)
	if err != nil {
		return fmt.Errorf("failed to get ledgerentrys: %v", err)
	}
	return nil
}

func (s *BlueErpService) GetAllLedgerEntrysjournalentryDoesNotHave(ctx context.Context, journalentryID string, out *[]models.LedgerEntryGet) error {
	err := s.Repo.GetAllLedgerEntrysjournalentryDoesNotHave(ctx, journalentryID, out)
	if err != nil {
		return fmt.Errorf("failed to get ledgerentrys: %v", err)
	}
	return nil
}
