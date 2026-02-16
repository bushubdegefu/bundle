package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new stock
func (s *BlueInventoryService) CreateStock(ctx context.Context, posted_stock *models.StockPost, out *models.Stock) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateStock(ctx, posted_stock, tx, out)
			if err != nil {
				return fmt.Errorf("stock creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateStock(ctx, posted_stock, tx, out)
		if err != nil {
			return fmt.Errorf("stock creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a stock by ID
func (s *BlueInventoryService) GetOneStock(ctx context.Context, id string, out *models.Stock) error {

	err := s.Repo.GetOneStock(ctx, id, out)
	if err != nil {
		return fmt.Errorf("stock creation failed: %v", err)
	}

	return nil
}

// Get returns stocks with pagination and search
func (s *BlueInventoryService) GetStocks(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.StockGet) (uint, error) {

	totalCount, err := s.Repo.GetStocks(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get stocks: %v", err)
	}
	return totalCount, nil
}

// Update modifies a Stocks by ID
func (s *BlueInventoryService) UpdateStock(ctx context.Context, patch_stock *models.StockPatch, id string, out *models.Stock) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateStock(ctx, id, patch_stock, tx, out)
			if err != nil {
				return fmt.Errorf("stock update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateStock(ctx, id, patch_stock, tx, out)
		if err != nil {
			return fmt.Errorf("stock update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a stock by ID
func (s *BlueInventoryService) DeleteStock(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteStock(ctx, id, tx); err != nil {
				return fmt.Errorf("stock deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteStock(ctx, id, tx); err != nil {
			return fmt.Errorf("stock deletion failed: %v", err)
		}
		return nil
	})

}
