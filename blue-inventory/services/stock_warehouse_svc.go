package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to Warehouse
// ##########################################################

func (s *BlueInventoryService) AddStockToWarehouse(ctx context.Context, stockID, warehouseID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddStockToWarehouse(ctx, stockID, warehouseID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddStockToWarehouse(ctx, stockID, warehouseID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueInventoryService) RemoveStockFromWarehouse(ctx context.Context, stockID, warehouseID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveStockFromWarehouse(ctx, stockID, warehouseID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveStockFromWarehouse(ctx, stockID, warehouseID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueInventoryService) GetStockWarehouses(ctx context.Context, stockID string, pagination models.Pagination, out *[]models.WarehouseGet) (uint, error) {
	total, err := s.Repo.GetStockWarehouses(ctx, stockID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get warehouses: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueInventoryService) GetAllWarehousesForStock(ctx context.Context, stockID string, out *[]models.WarehouseGet) error {
	err := s.Repo.GetAllWarehousesForStock(ctx, stockID, out)
	if err != nil {
		return fmt.Errorf("failed to get warehouses: %v", err)
	}
	return nil
}

func (s *BlueInventoryService) GetAllWarehousesstockDoesNotHave(ctx context.Context, stockID string, out *[]models.WarehouseGet) error {
	err := s.Repo.GetAllWarehousesstockDoesNotHave(ctx, stockID, out)
	if err != nil {
		return fmt.Errorf("failed to get warehouses: %v", err)
	}
	return nil
}
