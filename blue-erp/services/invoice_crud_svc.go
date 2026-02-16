package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new invoice
func (s *BlueErpService) CreateInvoice(ctx context.Context, posted_invoice *models.InvoicePost, out *models.Invoice) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateInvoice(ctx, posted_invoice, tx, out)
			if err != nil {
				return fmt.Errorf("invoice creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateInvoice(ctx, posted_invoice, tx, out)
		if err != nil {
			return fmt.Errorf("invoice creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a invoice by ID
func (s *BlueErpService) GetOneInvoice(ctx context.Context, id string, out *models.Invoice) error {

	err := s.Repo.GetOneInvoice(ctx, id, out)
	if err != nil {
		return fmt.Errorf("invoice creation failed: %v", err)
	}

	return nil
}

// Get returns invoices with pagination and search
func (s *BlueErpService) GetInvoices(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.InvoiceGet) (uint, error) {

	totalCount, err := s.Repo.GetInvoices(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get invoices: %v", err)
	}
	return totalCount, nil
}

// Update modifies a Invoices by ID
func (s *BlueErpService) UpdateInvoice(ctx context.Context, patch_invoice *models.InvoicePatch, id string, out *models.Invoice) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateInvoice(ctx, id, patch_invoice, tx, out)
			if err != nil {
				return fmt.Errorf("invoice update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateInvoice(ctx, id, patch_invoice, tx, out)
		if err != nil {
			return fmt.Errorf("invoice update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a invoice by ID
func (s *BlueErpService) DeleteInvoice(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteInvoice(ctx, id, tx); err != nil {
				return fmt.Errorf("invoice deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteInvoice(ctx, id, tx); err != nil {
			return fmt.Errorf("invoice deletion failed: %v", err)
		}
		return nil
	})

}
