package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to Invoice
// ##########################################################

func (s *BlueErpService) AddJournalEntryToInvoice(ctx context.Context, journalentryID, invoiceID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddJournalEntryToInvoice(ctx, journalentryID, invoiceID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddJournalEntryToInvoice(ctx, journalentryID, invoiceID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueErpService) RemoveJournalEntryFromInvoice(ctx context.Context, journalentryID, invoiceID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveJournalEntryFromInvoice(ctx, journalentryID, invoiceID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveJournalEntryFromInvoice(ctx, journalentryID, invoiceID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueErpService) GetJournalEntryInvoices(ctx context.Context, journalentryID string, pagination models.Pagination, out *[]models.InvoiceGet) (uint, error) {
	total, err := s.Repo.GetJournalEntryInvoices(ctx, journalentryID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get invoices: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueErpService) GetAllInvoicesForJournalEntry(ctx context.Context, journalentryID string, out *[]models.InvoiceGet) error {
	err := s.Repo.GetAllInvoicesForJournalEntry(ctx, journalentryID, out)
	if err != nil {
		return fmt.Errorf("failed to get invoices: %v", err)
	}
	return nil
}

func (s *BlueErpService) GetAllInvoicesjournalentryDoesNotHave(ctx context.Context, journalentryID string, out *[]models.InvoiceGet) error {
	err := s.Repo.GetAllInvoicesjournalentryDoesNotHave(ctx, journalentryID, out)
	if err != nil {
		return fmt.Errorf("failed to get invoices: %v", err)
	}
	return nil
}
