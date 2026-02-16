package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to Shipment
// ##########################################################

func (s *BlueOmsService) AddOrderToShipment(ctx context.Context, orderID, shipmentID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddOrderToShipment(ctx, orderID, shipmentID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddOrderToShipment(ctx, orderID, shipmentID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) RemoveOrderFromShipment(ctx context.Context, orderID, shipmentID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveOrderFromShipment(ctx, orderID, shipmentID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveOrderFromShipment(ctx, orderID, shipmentID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueOmsService) GetOrderShipments(ctx context.Context, orderID string, pagination models.Pagination, out *[]models.ShipmentGet) (uint, error) {
	total, err := s.Repo.GetOrderShipments(ctx, orderID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get shipments: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueOmsService) GetAllShipmentsForOrder(ctx context.Context, orderID string, out *[]models.ShipmentGet) error {
	err := s.Repo.GetAllShipmentsForOrder(ctx, orderID, out)
	if err != nil {
		return fmt.Errorf("failed to get shipments: %v", err)
	}
	return nil
}

func (s *BlueOmsService) GetAllShipmentsorderDoesNotHave(ctx context.Context, orderID string, out *[]models.ShipmentGet) error {
	err := s.Repo.GetAllShipmentsorderDoesNotHave(ctx, orderID, out)
	if err != nil {
		return fmt.Errorf("failed to get shipments: %v", err)
	}
	return nil
}
