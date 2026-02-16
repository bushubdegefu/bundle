package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new group
func (s *BlueAdminService) CreateGroup(ctx context.Context, posted_group *models.GroupPost, out *models.Group) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateGroup(ctx, posted_group, tx, out)
			if err != nil {
				return fmt.Errorf("group creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateGroup(ctx, posted_group, tx, out)
		if err != nil {
			return fmt.Errorf("group creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a group by ID
func (s *BlueAdminService) GetOneGroup(ctx context.Context, id string, out *models.Group) error {

	err := s.Repo.GetOneGroup(ctx, id, out)
	if err != nil {
		return fmt.Errorf("group creation failed: %v", err)
	}

	return nil
}

// Get returns groups with pagination and search
func (s *BlueAdminService) GetGroups(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.GroupGet) (uint, error) {

	totalCount, err := s.Repo.GetGroups(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get groups: %v", err)
	}
	return totalCount, nil
}

// Update modifies a Groups by ID
func (s *BlueAdminService) UpdateGroup(ctx context.Context, patch_group *models.GroupPatch, id string, out *models.Group) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateGroup(ctx, id, patch_group, tx, out)
			if err != nil {
				return fmt.Errorf("group update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateGroup(ctx, id, patch_group, tx, out)
		if err != nil {
			return fmt.Errorf("group update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a group by ID
func (s *BlueAdminService) DeleteGroup(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteGroup(ctx, id, tx); err != nil {
				return fmt.Errorf("group deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteGroup(ctx, id, tx); err != nil {
			return fmt.Errorf("group deletion failed: %v", err)
		}
		return nil
	})

}
