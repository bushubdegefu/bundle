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

func (s *BlueErpService) AddInvoiceToJournalEntry(ctx context.Context, invoiceID, journalentryID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddInvoiceToJournalEntry(ctx, invoiceID, journalentryID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddInvoiceToJournalEntry(ctx, invoiceID, journalentryID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueErpService) RemoveInvoiceFromJournalEntry(ctx context.Context, invoiceID, journalentryID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveInvoiceFromJournalEntry(ctx, invoiceID, journalentryID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveInvoiceFromJournalEntry(ctx, invoiceID, journalentryID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueErpService) GetInvoiceJournalEntrys(ctx context.Context, invoiceID string, pagination models.Pagination, out *[]models.JournalEntryGet) (uint, error) {
	total, err := s.Repo.GetInvoiceJournalEntrys(ctx, invoiceID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get journalentrys: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueErpService) GetAllJournalEntrysForInvoice(ctx context.Context, invoiceID string, out *[]models.JournalEntryGet) error {
	err := s.Repo.GetAllJournalEntrysForInvoice(ctx, invoiceID, out)
	if err != nil {
		return fmt.Errorf("failed to get journalentrys: %v", err)
	}
	return nil
}

func (s *BlueErpService) GetAllJournalEntrysinvoiceDoesNotHave(ctx context.Context, invoiceID string, out *[]models.JournalEntryGet) error {
	err := s.Repo.GetAllJournalEntrysinvoiceDoesNotHave(ctx, invoiceID, out)
	if err != nil {
		return fmt.Errorf("failed to get journalentrys: %v", err)
	}
	return nil
}
