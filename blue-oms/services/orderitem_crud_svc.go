package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new orderitem
func (s *BlueOmsService) CreateOrderItem(ctx context.Context, posted_orderitem *models.OrderItemPost, out *models.OrderItem) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateOrderItem(ctx, posted_orderitem, tx, out)
			if err != nil {
				return fmt.Errorf("orderitem creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateOrderItem(ctx, posted_orderitem, tx, out)
		if err != nil {
			return fmt.Errorf("orderitem creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a orderitem by ID
func (s *BlueOmsService) GetOneOrderItem(ctx context.Context, id string, out *models.OrderItem) error {

	err := s.Repo.GetOneOrderItem(ctx, id, out)
	if err != nil {
		return fmt.Errorf("orderitem creation failed: %v", err)
	}

	return nil
}

// Get returns orderitems with pagination and search
func (s *BlueOmsService) GetOrderItems(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.OrderItemGet) (uint, error) {

	totalCount, err := s.Repo.GetOrderItems(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get orderitems: %v", err)
	}
	return totalCount, nil
}

// Update modifies a OrderItems by ID
func (s *BlueOmsService) UpdateOrderItem(ctx context.Context, patch_orderitem *models.OrderItemPatch, id string, out *models.OrderItem) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateOrderItem(ctx, id, patch_orderitem, tx, out)
			if err != nil {
				return fmt.Errorf("orderitem update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateOrderItem(ctx, id, patch_orderitem, tx, out)
		if err != nil {
			return fmt.Errorf("orderitem update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a orderitem by ID
func (s *BlueOmsService) DeleteOrderItem(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteOrderItem(ctx, id, tx); err != nil {
				return fmt.Errorf("orderitem deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteOrderItem(ctx, id, tx); err != nil {
			return fmt.Errorf("orderitem deletion failed: %v", err)
		}
		return nil
	})

}
