package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to OrderItem
// ##########################################################

func (s *BlueOmsService) AddOrderToOrderItem(ctx context.Context, orderID, orderitemID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddOrderToOrderItem(ctx, orderID, orderitemID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddOrderToOrderItem(ctx, orderID, orderitemID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) RemoveOrderFromOrderItem(ctx context.Context, orderID, orderitemID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveOrderFromOrderItem(ctx, orderID, orderitemID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveOrderFromOrderItem(ctx, orderID, orderitemID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) GetOrderOrderItems(ctx context.Context, orderID string, pagination models.Pagination, out *[]models.OrderItemGet) (uint, error) {
	total, err := s.Repo.GetOrderOrderItems(ctx, orderID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get orderitems: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueOmsService) GetAllOrderItemsForOrder(ctx context.Context, orderID string, out *[]models.OrderItemGet) error {
	err := s.Repo.GetAllOrderItemsForOrder(ctx, orderID, out)
	if err != nil {
		return fmt.Errorf("failed to get orderitems: %v", err)
	}
	return nil
}

func (s *BlueOmsService) GetAllOrderItemsorderDoesNotHave(ctx context.Context, orderID string, out *[]models.OrderItemGet) error {
	err := s.Repo.GetAllOrderItemsorderDoesNotHave(ctx, orderID, out)
	if err != nil {
		return fmt.Errorf("failed to get orderitems: %v", err)
	}
	return nil
}
