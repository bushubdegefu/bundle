package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new customer
func (s *BlueErpService) CreateCustomer(ctx context.Context, posted_customer *models.CustomerPost, out *models.Customer) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateCustomer(ctx, posted_customer, tx, out)
			if err != nil {
				return fmt.Errorf("customer creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateCustomer(ctx, posted_customer, tx, out)
		if err != nil {
			return fmt.Errorf("customer creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a customer by ID
func (s *BlueErpService) GetOneCustomer(ctx context.Context, id string, out *models.Customer) error {

	err := s.Repo.GetOneCustomer(ctx, id, out)
	if err != nil {
		return fmt.Errorf("customer creation failed: %v", err)
	}

	return nil
}

// Get returns customers with pagination and search
func (s *BlueErpService) GetCustomers(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.CustomerGet) (uint, error) {

	totalCount, err := s.Repo.GetCustomers(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get customers: %v", err)
	}
	return totalCount, nil
}

// Update modifies a Customers by ID
func (s *BlueErpService) UpdateCustomer(ctx context.Context, patch_customer *models.CustomerPatch, id string, out *models.Customer) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateCustomer(ctx, id, patch_customer, tx, out)
			if err != nil {
				return fmt.Errorf("customer update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateCustomer(ctx, id, patch_customer, tx, out)
		if err != nil {
			return fmt.Errorf("customer update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a customer by ID
func (s *BlueErpService) DeleteCustomer(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteCustomer(ctx, id, tx); err != nil {
				return fmt.Errorf("customer deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteCustomer(ctx, id, tx); err != nil {
			return fmt.Errorf("customer deletion failed: %v", err)
		}
		return nil
	})

}
