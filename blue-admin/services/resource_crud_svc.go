package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new resource
func (s *BlueAdminService) CreateResource(ctx context.Context, posted_resource *models.ResourcePost, out *models.Resource) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateResource(ctx, posted_resource, tx, out)
			if err != nil {
				return fmt.Errorf("resource creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateResource(ctx, posted_resource, tx, out)
		if err != nil {
			return fmt.Errorf("resource creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a resource by ID
func (s *BlueAdminService) GetOneResource(ctx context.Context, id string, out *models.Resource) error {

	err := s.Repo.GetOneResource(ctx, id, out)
	if err != nil {
		return fmt.Errorf("resource creation failed: %v", err)
	}

	return nil
}

// Get returns resources with pagination and search
func (s *BlueAdminService) GetResources(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.ResourceGet) (uint, error) {

	totalCount, err := s.Repo.GetResources(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get resources: %v", err)
	}
	return totalCount, nil
}

// Update modifies a Resources by ID
func (s *BlueAdminService) UpdateResource(ctx context.Context, patch_resource *models.ResourcePatch, id string, out *models.Resource) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateResource(ctx, id, patch_resource, tx, out)
			if err != nil {
				return fmt.Errorf("resource update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateResource(ctx, id, patch_resource, tx, out)
		if err != nil {
			return fmt.Errorf("resource update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a resource by ID
func (s *BlueAdminService) DeleteResource(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteResource(ctx, id, tx); err != nil {
				return fmt.Errorf("resource deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteResource(ctx, id, tx); err != nil {
			return fmt.Errorf("resource deletion failed: %v", err)
		}
		return nil
	})

}
