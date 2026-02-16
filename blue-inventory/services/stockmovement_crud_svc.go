package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new stockmovement
func (s *BlueInventoryService) CreateStockMovement(ctx context.Context, posted_stockmovement *models.StockMovementPost, out *models.StockMovement) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateStockMovement(ctx, posted_stockmovement, tx, out)
			if err != nil {
				return fmt.Errorf("stockmovement creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateStockMovement(ctx, posted_stockmovement, tx, out)
		if err != nil {
			return fmt.Errorf("stockmovement creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a stockmovement by ID
func (s *BlueInventoryService) GetOneStockMovement(ctx context.Context, id string, out *models.StockMovement) error {

	err := s.Repo.GetOneStockMovement(ctx, id, out)
	if err != nil {
		return fmt.Errorf("stockmovement creation failed: %v", err)
	}

	return nil
}

// Get returns stockmovements with pagination and search
func (s *BlueInventoryService) GetStockMovements(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.StockMovementGet) (uint, error) {

	totalCount, err := s.Repo.GetStockMovements(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get stockmovements: %v", err)
	}
	return totalCount, nil
}

// Update modifies a StockMovements by ID
func (s *BlueInventoryService) UpdateStockMovement(ctx context.Context, patch_stockmovement *models.StockMovementPatch, id string, out *models.StockMovement) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateStockMovement(ctx, id, patch_stockmovement, tx, out)
			if err != nil {
				return fmt.Errorf("stockmovement update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateStockMovement(ctx, id, patch_stockmovement, tx, out)
		if err != nil {
			return fmt.Errorf("stockmovement update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a stockmovement by ID
func (s *BlueInventoryService) DeleteStockMovement(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteStockMovement(ctx, id, tx); err != nil {
				return fmt.Errorf("stockmovement deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteStockMovement(ctx, id, tx); err != nil {
			return fmt.Errorf("stockmovement deletion failed: %v", err)
		}
		return nil
	})

}
