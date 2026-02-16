package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to StockMovement
// ##########################################################

func (s *BlueInventoryService) AddStockToStockMovement(ctx context.Context, stockID, stockmovementID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddStockToStockMovement(ctx, stockID, stockmovementID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddStockToStockMovement(ctx, stockID, stockmovementID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueInventoryService) RemoveStockFromStockMovement(ctx context.Context, stockID, stockmovementID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveStockFromStockMovement(ctx, stockID, stockmovementID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveStockFromStockMovement(ctx, stockID, stockmovementID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueInventoryService) GetStockStockMovements(ctx context.Context, stockID string, pagination models.Pagination, out *[]models.StockMovementGet) (uint, error) {
	total, err := s.Repo.GetStockStockMovements(ctx, stockID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get stockmovements: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueInventoryService) GetAllStockMovementsForStock(ctx context.Context, stockID string, out *[]models.StockMovementGet) error {
	err := s.Repo.GetAllStockMovementsForStock(ctx, stockID, out)
	if err != nil {
		return fmt.Errorf("failed to get stockmovements: %v", err)
	}
	return nil
}

func (s *BlueInventoryService) GetAllStockMovementsstockDoesNotHave(ctx context.Context, stockID string, out *[]models.StockMovementGet) error {
	err := s.Repo.GetAllStockMovementsstockDoesNotHave(ctx, stockID, out)
	if err != nil {
		return fmt.Errorf("failed to get stockmovements: %v", err)
	}
	return nil
}
