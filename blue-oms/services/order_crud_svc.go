package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new order
func (s *BlueOmsService) CreateOrder(ctx context.Context, posted_order *models.OrderPost, out *models.Order) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateOrder(ctx, posted_order, tx, out)
			if err != nil {
				return fmt.Errorf("order creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateOrder(ctx, posted_order, tx, out)
		if err != nil {
			return fmt.Errorf("order creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a order by ID
func (s *BlueOmsService) GetOneOrder(ctx context.Context, id string, out *models.Order) error {

	err := s.Repo.GetOneOrder(ctx, id, out)
	if err != nil {
		return fmt.Errorf("order creation failed: %v", err)
	}

	return nil
}

// Get returns orders with pagination and search
func (s *BlueOmsService) GetOrders(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.OrderGet) (uint, error) {

	totalCount, err := s.Repo.GetOrders(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get orders: %v", err)
	}
	return totalCount, nil
}

// Update modifies a Orders by ID
func (s *BlueOmsService) UpdateOrder(ctx context.Context, patch_order *models.OrderPatch, id string, out *models.Order) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateOrder(ctx, id, patch_order, tx, out)
			if err != nil {
				return fmt.Errorf("order update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateOrder(ctx, id, patch_order, tx, out)
		if err != nil {
			return fmt.Errorf("order update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a order by ID
func (s *BlueOmsService) DeleteOrder(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteOrder(ctx, id, tx); err != nil {
				return fmt.Errorf("order deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteOrder(ctx, id, tx); err != nil {
			return fmt.Errorf("order deletion failed: %v", err)
		}
		return nil
	})

}
