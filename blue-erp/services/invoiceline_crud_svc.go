package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new invoiceline
func (s *BlueErpService) CreateInvoiceLine(ctx context.Context, posted_invoiceline *models.InvoiceLinePost, out *models.InvoiceLine) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateInvoiceLine(ctx, posted_invoiceline, tx, out)
			if err != nil {
				return fmt.Errorf("invoiceline creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateInvoiceLine(ctx, posted_invoiceline, tx, out)
		if err != nil {
			return fmt.Errorf("invoiceline creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a invoiceline by ID
func (s *BlueErpService) GetOneInvoiceLine(ctx context.Context, id string, out *models.InvoiceLine) error {

	err := s.Repo.GetOneInvoiceLine(ctx, id, out)
	if err != nil {
		return fmt.Errorf("invoiceline creation failed: %v", err)
	}

	return nil
}

// Get returns invoicelines with pagination and search
func (s *BlueErpService) GetInvoiceLines(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.InvoiceLineGet) (uint, error) {

	totalCount, err := s.Repo.GetInvoiceLines(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get invoicelines: %v", err)
	}
	return totalCount, nil
}

// Update modifies a InvoiceLines by ID
func (s *BlueErpService) UpdateInvoiceLine(ctx context.Context, patch_invoiceline *models.InvoiceLinePatch, id string, out *models.InvoiceLine) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateInvoiceLine(ctx, id, patch_invoiceline, tx, out)
			if err != nil {
				return fmt.Errorf("invoiceline update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateInvoiceLine(ctx, id, patch_invoiceline, tx, out)
		if err != nil {
			return fmt.Errorf("invoiceline update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a invoiceline by ID
func (s *BlueErpService) DeleteInvoiceLine(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteInvoiceLine(ctx, id, tx); err != nil {
				return fmt.Errorf("invoiceline deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteInvoiceLine(ctx, id, tx); err != nil {
			return fmt.Errorf("invoiceline deletion failed: %v", err)
		}
		return nil
	})

}
