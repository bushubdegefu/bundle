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

func (s *BlueOmsService) AddShipmentToOrder(ctx context.Context, shipmentID, orderID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddShipmentToOrder(ctx, shipmentID, orderID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddShipmentToOrder(ctx, shipmentID, orderID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) RemoveShipmentFromOrder(ctx context.Context, shipmentID, orderID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveShipmentFromOrder(ctx, shipmentID, orderID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveShipmentFromOrder(ctx, shipmentID, orderID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) GetShipmentOrders(ctx context.Context, shipmentID string, pagination models.Pagination, out *[]models.OrderGet) (uint, error) {
	total, err := s.Repo.GetShipmentOrders(ctx, shipmentID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get orders: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueOmsService) GetAllOrdersForShipment(ctx context.Context, shipmentID string, out *[]models.OrderGet) error {
	err := s.Repo.GetAllOrdersForShipment(ctx, shipmentID, out)
	if err != nil {
		return fmt.Errorf("failed to get orders: %v", err)
	}
	return nil
}

func (s *BlueOmsService) GetAllOrdersshipmentDoesNotHave(ctx context.Context, shipmentID string, out *[]models.OrderGet) error {
	err := s.Repo.GetAllOrdersshipmentDoesNotHave(ctx, shipmentID, out)
	if err != nil {
		return fmt.Errorf("failed to get orders: %v", err)
	}
	return nil
}
