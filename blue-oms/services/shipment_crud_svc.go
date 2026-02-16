package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new shipment
func (s *BlueOmsService) CreateShipment(ctx context.Context, posted_shipment *models.ShipmentPost, out *models.Shipment) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateShipment(ctx, posted_shipment, tx, out)
			if err != nil {
				return fmt.Errorf("shipment creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateShipment(ctx, posted_shipment, tx, out)
		if err != nil {
			return fmt.Errorf("shipment creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a shipment by ID
func (s *BlueOmsService) GetOneShipment(ctx context.Context, id string, out *models.Shipment) error {

	err := s.Repo.GetOneShipment(ctx, id, out)
	if err != nil {
		return fmt.Errorf("shipment creation failed: %v", err)
	}

	return nil
}

// Get returns shipments with pagination and search
func (s *BlueOmsService) GetShipments(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.ShipmentGet) (uint, error) {

	totalCount, err := s.Repo.GetShipments(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get shipments: %v", err)
	}
	return totalCount, nil
}

// Update modifies a Shipments by ID
func (s *BlueOmsService) UpdateShipment(ctx context.Context, patch_shipment *models.ShipmentPatch, id string, out *models.Shipment) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateShipment(ctx, id, patch_shipment, tx, out)
			if err != nil {
				return fmt.Errorf("shipment update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateShipment(ctx, id, patch_shipment, tx, out)
		if err != nil {
			return fmt.Errorf("shipment update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a shipment by ID
func (s *BlueOmsService) DeleteShipment(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteShipment(ctx, id, tx); err != nil {
				return fmt.Errorf("shipment deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteShipment(ctx, id, tx); err != nil {
			return fmt.Errorf("shipment deletion failed: %v", err)
		}
		return nil
	})

}
