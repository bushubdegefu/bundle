package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new warehouse
func (s *BlueInventoryService) CreateWarehouse(ctx context.Context, posted_warehouse *models.WarehousePost, out *models.Warehouse) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateWarehouse(ctx, posted_warehouse, tx, out)
			if err != nil {
				return fmt.Errorf("warehouse creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateWarehouse(ctx, posted_warehouse, tx, out)
		if err != nil {
			return fmt.Errorf("warehouse creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a warehouse by ID
func (s *BlueInventoryService) GetOneWarehouse(ctx context.Context, id string, out *models.Warehouse) error {

	err := s.Repo.GetOneWarehouse(ctx, id, out)
	if err != nil {
		return fmt.Errorf("warehouse creation failed: %v", err)
	}

	return nil
}

// Get returns warehouses with pagination and search
func (s *BlueInventoryService) GetWarehouses(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.WarehouseGet) (uint, error) {

	totalCount, err := s.Repo.GetWarehouses(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get warehouses: %v", err)
	}
	return totalCount, nil
}

// Update modifies a Warehouses by ID
func (s *BlueInventoryService) UpdateWarehouse(ctx context.Context, patch_warehouse *models.WarehousePatch, id string, out *models.Warehouse) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateWarehouse(ctx, id, patch_warehouse, tx, out)
			if err != nil {
				return fmt.Errorf("warehouse update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateWarehouse(ctx, id, patch_warehouse, tx, out)
		if err != nil {
			return fmt.Errorf("warehouse update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a warehouse by ID
func (s *BlueInventoryService) DeleteWarehouse(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteWarehouse(ctx, id, tx); err != nil {
				return fmt.Errorf("warehouse deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteWarehouse(ctx, id, tx); err != nil {
			return fmt.Errorf("warehouse deletion failed: %v", err)
		}
		return nil
	})

}
