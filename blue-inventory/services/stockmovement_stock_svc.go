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

func (s *BlueInventoryService) AddStockMovementToStock(ctx context.Context, stockmovementID, stockID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddStockMovementToStock(ctx, stockmovementID, stockID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddStockMovementToStock(ctx, stockmovementID, stockID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueInventoryService) RemoveStockMovementFromStock(ctx context.Context, stockmovementID, stockID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveStockMovementFromStock(ctx, stockmovementID, stockID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveStockMovementFromStock(ctx, stockmovementID, stockID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueInventoryService) GetStockMovementStocks(ctx context.Context, stockmovementID string, pagination models.Pagination, out *[]models.StockGet) (uint, error) {
	total, err := s.Repo.GetStockMovementStocks(ctx, stockmovementID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get stocks: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueInventoryService) GetAllStocksForStockMovement(ctx context.Context, stockmovementID string, out *[]models.StockGet) error {
	err := s.Repo.GetAllStocksForStockMovement(ctx, stockmovementID, out)
	if err != nil {
		return fmt.Errorf("failed to get stocks: %v", err)
	}
	return nil
}

func (s *BlueInventoryService) GetAllStocksstockmovementDoesNotHave(ctx context.Context, stockmovementID string, out *[]models.StockGet) error {
	err := s.Repo.GetAllStocksstockmovementDoesNotHave(ctx, stockmovementID, out)
	if err != nil {
		return fmt.Errorf("failed to get stocks: %v", err)
	}
	return nil
}
