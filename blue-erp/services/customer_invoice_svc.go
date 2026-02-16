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

func (s *BlueErpService) AddCustomerToInvoice(ctx context.Context, customerID, invoiceID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddCustomerToInvoice(ctx, customerID, invoiceID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddCustomerToInvoice(ctx, customerID, invoiceID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueErpService) RemoveCustomerFromInvoice(ctx context.Context, customerID, invoiceID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveCustomerFromInvoice(ctx, customerID, invoiceID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveCustomerFromInvoice(ctx, customerID, invoiceID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueErpService) GetCustomerInvoices(ctx context.Context, customerID string, pagination models.Pagination, out *[]models.InvoiceGet) (uint, error) {
	total, err := s.Repo.GetCustomerInvoices(ctx, customerID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get invoices: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueErpService) GetAllInvoicesForCustomer(ctx context.Context, customerID string, out *[]models.InvoiceGet) error {
	err := s.Repo.GetAllInvoicesForCustomer(ctx, customerID, out)
	if err != nil {
		return fmt.Errorf("failed to get invoices: %v", err)
	}
	return nil
}

func (s *BlueErpService) GetAllInvoicescustomerDoesNotHave(ctx context.Context, customerID string, out *[]models.InvoiceGet) error {
	err := s.Repo.GetAllInvoicescustomerDoesNotHave(ctx, customerID, out)
	if err != nil {
		return fmt.Errorf("failed to get invoices: %v", err)
	}
	return nil
}
