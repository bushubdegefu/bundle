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

func (s *BlueInventoryService) AddProductToStock(ctx context.Context, productID, stockID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddProductToStock(ctx, productID, stockID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddProductToStock(ctx, productID, stockID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueInventoryService) RemoveProductFromStock(ctx context.Context, productID, stockID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveProductFromStock(ctx, productID, stockID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveProductFromStock(ctx, productID, stockID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueInventoryService) GetProductStocks(ctx context.Context, productID string, pagination models.Pagination, out *[]models.StockGet) (uint, error) {
	total, err := s.Repo.GetProductStocks(ctx, productID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get stocks: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueInventoryService) GetAllStocksForProduct(ctx context.Context, productID string, out *[]models.StockGet) error {
	err := s.Repo.GetAllStocksForProduct(ctx, productID, out)
	if err != nil {
		return fmt.Errorf("failed to get stocks: %v", err)
	}
	return nil
}

func (s *BlueInventoryService) GetAllStocksproductDoesNotHave(ctx context.Context, productID string, out *[]models.StockGet) error {
	err := s.Repo.GetAllStocksproductDoesNotHave(ctx, productID, out)
	if err != nil {
		return fmt.Errorf("failed to get stocks: %v", err)
	}
	return nil
}
