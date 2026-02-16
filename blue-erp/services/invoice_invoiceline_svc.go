package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to InvoiceLine
// ##########################################################

func (s *BlueErpService) AddInvoiceToInvoiceLine(ctx context.Context, invoiceID, invoicelineID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddInvoiceToInvoiceLine(ctx, invoiceID, invoicelineID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddInvoiceToInvoiceLine(ctx, invoiceID, invoicelineID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueErpService) RemoveInvoiceFromInvoiceLine(ctx context.Context, invoiceID, invoicelineID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveInvoiceFromInvoiceLine(ctx, invoiceID, invoicelineID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveInvoiceFromInvoiceLine(ctx, invoiceID, invoicelineID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueErpService) GetInvoiceInvoiceLines(ctx context.Context, invoiceID string, pagination models.Pagination, out *[]models.InvoiceLineGet) (uint, error) {
	total, err := s.Repo.GetInvoiceInvoiceLines(ctx, invoiceID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get invoicelines: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueErpService) GetAllInvoiceLinesForInvoice(ctx context.Context, invoiceID string, out *[]models.InvoiceLineGet) error {
	err := s.Repo.GetAllInvoiceLinesForInvoice(ctx, invoiceID, out)
	if err != nil {
		return fmt.Errorf("failed to get invoicelines: %v", err)
	}
	return nil
}

func (s *BlueErpService) GetAllInvoiceLinesinvoiceDoesNotHave(ctx context.Context, invoiceID string, out *[]models.InvoiceLineGet) error {
	err := s.Repo.GetAllInvoiceLinesinvoiceDoesNotHave(ctx, invoiceID, out)
	if err != nil {
		return fmt.Errorf("failed to get invoicelines: %v", err)
	}
	return nil
}
