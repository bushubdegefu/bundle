package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to Order
// ##########################################################

func (s *BlueOmsService) AddOrderItemToOrder(ctx context.Context, orderitemID, orderID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddOrderItemToOrder(ctx, orderitemID, orderID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddOrderItemToOrder(ctx, orderitemID, orderID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) RemoveOrderItemFromOrder(ctx context.Context, orderitemID, orderID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveOrderItemFromOrder(ctx, orderitemID, orderID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveOrderItemFromOrder(ctx, orderitemID, orderID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) GetOrderItemOrders(ctx context.Context, orderitemID string, pagination models.Pagination, out *[]models.OrderGet) (uint, error) {
	total, err := s.Repo.GetOrderItemOrders(ctx, orderitemID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get orders: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueOmsService) GetAllOrdersForOrderItem(ctx context.Context, orderitemID string, out *[]models.OrderGet) error {
	err := s.Repo.GetAllOrdersForOrderItem(ctx, orderitemID, out)
	if err != nil {
		return fmt.Errorf("failed to get orders: %v", err)
	}
	return nil
}

func (s *BlueOmsService) GetAllOrdersorderitemDoesNotHave(ctx context.Context, orderitemID string, out *[]models.OrderGet) error {
	err := s.Repo.GetAllOrdersorderitemDoesNotHave(ctx, orderitemID, out)
	if err != nil {
		return fmt.Errorf("failed to get orders: %v", err)
	}
	return nil
}
