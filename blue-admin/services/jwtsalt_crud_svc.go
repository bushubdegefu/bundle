package services

import (
	"context"
	"fmt"
	"strconv"

	"database/sql"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new jwtsalt
func (s *BlueAdminService) CreateJwtSalt(ctx context.Context, posted_jwtsalt *models.JwtSaltPost, out *models.JwtSalt) error {
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			err := s.Repo.CreateJwtSalt(ctx, posted_jwtsalt, tx, out)
			if err != nil {
				return fmt.Errorf("jwtsalt creation failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err := s.Repo.CreateJwtSalt(ctx, posted_jwtsalt, tx, out)
		if err != nil {
			return fmt.Errorf("jwtsalt creation failed: %v", err)
		}
		return nil
	})
}

// GetOne fetches a jwtsalt by ID
func (s *BlueAdminService) GetOneJwtSalt(ctx context.Context, id string, out *models.JwtSalt) error {

	err := s.Repo.GetOneJwtSalt(ctx, id, out)
	if err != nil {
		return fmt.Errorf("jwtsalt creation failed: %v", err)
	}

	return nil
}

// Get returns jwtsalts with pagination and search
func (s *BlueAdminService) GetJwtSalts(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.JwtSaltGet) (uint, error) {

	totalCount, err := s.Repo.GetJwtSalts(ctx, pagination, searchTerm, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get jwtsalts: %v", err)
	}
	return totalCount, nil
}

// Update modifies a JwtSalts by ID
func (s *BlueAdminService) UpdateJwtSalt(ctx context.Context, patch_jwtsalt *models.JwtSaltPatch, id string, out *models.JwtSalt) error {
	// update User

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {

			err = s.Repo.UpdateJwtSalt(ctx, id, patch_jwtsalt, tx, out)
			if err != nil {
				return fmt.Errorf("jwtsalt update failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		err = s.Repo.UpdateJwtSalt(ctx, id, patch_jwtsalt, tx, out)
		if err != nil {
			return fmt.Errorf("jwtsalt update failed: %v", err)
		}
		return nil
	})
}

// Delete removes a jwtsalt by ID
func (s *BlueAdminService) DeleteJwtSalt(ctx context.Context, id string) error {

	_, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("invalid ID: %v", err)
	}
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.DeleteJwtSalt(ctx, id, tx); err != nil {
				return fmt.Errorf("jwtsalt deletion failed: %v", err)
			}
			return nil
		})
	}

	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.DeleteJwtSalt(ctx, id, tx); err != nil {
			return fmt.Errorf("jwtsalt deletion failed: %v", err)
		}
		return nil
	})

}
