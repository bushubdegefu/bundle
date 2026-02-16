package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to Product
// ##########################################################

func (s *BlueInventoryService) AddStockToProduct(ctx context.Context, stockID, productID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddStockToProduct(ctx, stockID, productID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddStockToProduct(ctx, stockID, productID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueInventoryService) RemoveStockFromProduct(ctx context.Context, stockID, productID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveStockFromProduct(ctx, stockID, productID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveStockFromProduct(ctx, stockID, productID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueInventoryService) GetStockProducts(ctx context.Context, stockID string, pagination models.Pagination, out *[]models.ProductGet) (uint, error) {
	total, err := s.Repo.GetStockProducts(ctx, stockID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get products: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueInventoryService) GetAllProductsForStock(ctx context.Context, stockID string, out *[]models.ProductGet) error {
	err := s.Repo.GetAllProductsForStock(ctx, stockID, out)
	if err != nil {
		return fmt.Errorf("failed to get products: %v", err)
	}
	return nil
}

func (s *BlueInventoryService) GetAllProductsstockDoesNotHave(ctx context.Context, stockID string, out *[]models.ProductGet) error {
	err := s.Repo.GetAllProductsstockDoesNotHave(ctx, stockID, out)
	if err != nil {
		return fmt.Errorf("failed to get products: %v", err)
	}
	return nil
}
