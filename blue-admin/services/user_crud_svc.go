package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new user
func (s *BlueAdminService) CreateUser(ctx context.Context, posted_user *models.UserPost, out *models.User) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateUser(ctx, posted_user, tx, out)
			if err != nil {
				return fmt.Errorf("user creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateUser(ctx, posted_user, tx, out)
		if err != nil {
			return fmt.Errorf("user creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a user by ID
func (s *BlueAdminService) GetOneUser(ctx context.Context, id string, out *models.User) error {

	err := s.Repo.GetOneUser(ctx, id, out)
	if err != nil {
		return fmt.Errorf("user creation failed: %v", err)
	}

	return nil
}

// Get returns users with pagination and search
func (s *BlueAdminService) GetUsers(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.UserGet) (uint, error) {

	totalCount, err := s.Repo.GetUsers(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get users: %v", err)
	}
	return totalCount, nil
}

// Update modifies a Users by ID
func (s *BlueAdminService) UpdateUser(ctx context.Context, patch_user *models.UserPatch, id string, out *models.User) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateUser(ctx, id, patch_user, tx, out)
			if err != nil {
				return fmt.Errorf("user update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateUser(ctx, id, patch_user, tx, out)
		if err != nil {
			return fmt.Errorf("user update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a user by ID
func (s *BlueAdminService) DeleteUser(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteUser(ctx, id, tx); err != nil {
				return fmt.Errorf("user deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteUser(ctx, id, tx); err != nil {
			return fmt.Errorf("user deletion failed: %v", err)
		}
		return nil
	})

}
