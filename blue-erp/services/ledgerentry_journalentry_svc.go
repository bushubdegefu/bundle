package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to JournalEntry
// ##########################################################

func (s *BlueErpService) AddLedgerEntryToJournalEntry(ctx context.Context, ledgerentryID, journalentryID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddLedgerEntryToJournalEntry(ctx, ledgerentryID, journalentryID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddLedgerEntryToJournalEntry(ctx, ledgerentryID, journalentryID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueErpService) RemoveLedgerEntryFromJournalEntry(ctx context.Context, ledgerentryID, journalentryID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveLedgerEntryFromJournalEntry(ctx, ledgerentryID, journalentryID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveLedgerEntryFromJournalEntry(ctx, ledgerentryID, journalentryID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueErpService) GetLedgerEntryJournalEntrys(ctx context.Context, ledgerentryID string, pagination models.Pagination, out *[]models.JournalEntryGet) (uint, error) {
	total, err := s.Repo.GetLedgerEntryJournalEntrys(ctx, ledgerentryID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get journalentrys: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueErpService) GetAllJournalEntrysForLedgerEntry(ctx context.Context, ledgerentryID string, out *[]models.JournalEntryGet) error {
	err := s.Repo.GetAllJournalEntrysForLedgerEntry(ctx, ledgerentryID, out)
	if err != nil {
		return fmt.Errorf("failed to get journalentrys: %v", err)
	}
	return nil
}

func (s *BlueErpService) GetAllJournalEntrysledgerentryDoesNotHave(ctx context.Context, ledgerentryID string, out *[]models.JournalEntryGet) error {
	err := s.Repo.GetAllJournalEntrysledgerentryDoesNotHave(ctx, ledgerentryID, out)
	if err != nil {
		return fmt.Errorf("failed to get journalentrys: %v", err)
	}
	return nil
}
