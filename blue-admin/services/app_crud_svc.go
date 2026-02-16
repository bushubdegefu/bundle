package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new app
func (s *BlueAdminService) CreateApp(ctx context.Context, posted_app *models.AppPost, out *models.App) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateApp(ctx, posted_app, tx, out)
			if err != nil {
				return fmt.Errorf("app creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateApp(ctx, posted_app, tx, out)
		if err != nil {
			return fmt.Errorf("app creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a app by ID
func (s *BlueAdminService) GetOneApp(ctx context.Context, id string, out *models.App) error {

	err := s.Repo.GetOneApp(ctx, id, out)
	if err != nil {
		return fmt.Errorf("app creation failed: %v", err)
	}

	return nil
}

// Get returns apps with pagination and search
func (s *BlueAdminService) GetApps(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.AppGet) (uint, error) {

	totalCount, err := s.Repo.GetApps(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get apps: %v", err)
	}
	return totalCount, nil
}

// Update modifies a Apps by ID
func (s *BlueAdminService) UpdateApp(ctx context.Context, patch_app *models.AppPatch, id string, out *models.App) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateApp(ctx, id, patch_app, tx, out)
			if err != nil {
				return fmt.Errorf("app update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateApp(ctx, id, patch_app, tx, out)
		if err != nil {
			return fmt.Errorf("app update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a app by ID
func (s *BlueAdminService) DeleteApp(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteApp(ctx, id, tx); err != nil {
				return fmt.Errorf("app deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteApp(ctx, id, tx); err != nil {
			return fmt.Errorf("app deletion failed: %v", err)
		}
		return nil
	})

}
