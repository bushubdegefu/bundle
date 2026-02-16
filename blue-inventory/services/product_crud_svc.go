package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new product
func (s *BlueInventoryService) CreateProduct(ctx context.Context, posted_product *models.ProductPost, out *models.Product) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateProduct(ctx, posted_product, tx, out)
			if err != nil {
				return fmt.Errorf("product creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateProduct(ctx, posted_product, tx, out)
		if err != nil {
			return fmt.Errorf("product creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a product by ID
func (s *BlueInventoryService) GetOneProduct(ctx context.Context, id string, out *models.Product) error {

	err := s.Repo.GetOneProduct(ctx, id, out)
	if err != nil {
		return fmt.Errorf("product creation failed: %v", err)
	}

	return nil
}

// Get returns products with pagination and search
func (s *BlueInventoryService) GetProducts(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.ProductGet) (uint, error) {

	totalCount, err := s.Repo.GetProducts(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get products: %v", err)
	}
	return totalCount, nil
}

// Update modifies a Products by ID
func (s *BlueInventoryService) UpdateProduct(ctx context.Context, patch_product *models.ProductPatch, id string, out *models.Product) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateProduct(ctx, id, patch_product, tx, out)
			if err != nil {
				return fmt.Errorf("product update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateProduct(ctx, id, patch_product, tx, out)
		if err != nil {
			return fmt.Errorf("product update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a product by ID
func (s *BlueInventoryService) DeleteProduct(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteProduct(ctx, id, tx); err != nil {
				return fmt.Errorf("product deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteProduct(ctx, id, tx); err != nil {
			return fmt.Errorf("product deletion failed: %v", err)
		}
		return nil
	})

}
