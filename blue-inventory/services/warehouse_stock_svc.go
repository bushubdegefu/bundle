package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to Stock
// ##########################################################

func (s *BlueInventoryService) AddWarehouseToStock(ctx context.Context, warehouseID, stockID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddWarehouseToStock(ctx, warehouseID, stockID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddWarehouseToStock(ctx, warehouseID, stockID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueInventoryService) RemoveWarehouseFromStock(ctx context.Context, warehouseID, stockID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveWarehouseFromStock(ctx, warehouseID, stockID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveWarehouseFromStock(ctx, warehouseID, stockID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueInventoryService) GetWarehouseStocks(ctx context.Context, warehouseID string, pagination models.Pagination, out *[]models.StockGet) (uint, error) {
	total, err := s.Repo.GetWarehouseStocks(ctx, warehouseID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get stocks: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueInventoryService) GetAllStocksForWarehouse(ctx context.Context, warehouseID string, out *[]models.StockGet) error {
	err := s.Repo.GetAllStocksForWarehouse(ctx, warehouseID, out)
	if err != nil {
		return fmt.Errorf("failed to get stocks: %v", err)
	}
	return nil
}

func (s *BlueInventoryService) GetAllStockswarehouseDoesNotHave(ctx context.Context, warehouseID string, out *[]models.StockGet) error {
	err := s.Repo.GetAllStockswarehouseDoesNotHave(ctx, warehouseID, out)
	if err != nil {
		return fmt.Errorf("failed to get stocks: %v", err)
	}
	return nil
}
