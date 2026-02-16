package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new scope
func (s *BlueAdminService) CreateScope(ctx context.Context, posted_scope *models.ScopePost, out *models.Scope) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateScope(ctx, posted_scope, tx, out)
			if err != nil {
				return fmt.Errorf("scope creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateScope(ctx, posted_scope, tx, out)
		if err != nil {
			return fmt.Errorf("scope creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a scope by ID
func (s *BlueAdminService) GetOneScope(ctx context.Context, id string, out *models.Scope) error {

	err := s.Repo.GetOneScope(ctx, id, out)
	if err != nil {
		return fmt.Errorf("scope creation failed: %v", err)
	}

	return nil
}

// Get returns scopes with pagination and search
func (s *BlueAdminService) GetScopes(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.ScopeGet) (uint, error) {

	totalCount, err := s.Repo.GetScopes(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get scopes: %v", err)
	}
	return totalCount, nil
}

// Update modifies a Scopes by ID
func (s *BlueAdminService) UpdateScope(ctx context.Context, patch_scope *models.ScopePatch, id string, out *models.Scope) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateScope(ctx, id, patch_scope, tx, out)
			if err != nil {
				return fmt.Errorf("scope update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateScope(ctx, id, patch_scope, tx, out)
		if err != nil {
			return fmt.Errorf("scope update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a scope by ID
func (s *BlueAdminService) DeleteScope(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteScope(ctx, id, tx); err != nil {
				return fmt.Errorf("scope deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteScope(ctx, id, tx); err != nil {
			return fmt.Errorf("scope deletion failed: %v", err)
		}
		return nil
	})

}
