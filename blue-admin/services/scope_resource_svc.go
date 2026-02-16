package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to Resource
// ##########################################################

func (s *BlueAdminService) AddScopeToResource(ctx context.Context, scopeID, resourceID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddScopeToResource(ctx, scopeID, resourceID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddScopeToResource(ctx, scopeID, resourceID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) RemoveScopeFromResource(ctx context.Context, scopeID, resourceID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveScopeFromResource(ctx, scopeID, resourceID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveScopeFromResource(ctx, scopeID, resourceID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) GetScopeResources(ctx context.Context, scopeID string, pagination models.Pagination, out *[]models.ResourceGet) (uint, error) {
	total, err := s.Repo.GetScopeResources(ctx, scopeID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get resources: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueAdminService) GetAllResourcesForScope(ctx context.Context, scopeID string, out *[]models.ResourceGet) error {
	err := s.Repo.GetAllResourcesForScope(ctx, scopeID, out)
	if err != nil {
		return fmt.Errorf("failed to get resources: %v", err)
	}
	return nil
}

func (s *BlueAdminService) GetAllResourcesscopeDoesNotHave(ctx context.Context, scopeID string, out *[]models.ResourceGet) error {
	err := s.Repo.GetAllResourcesscopeDoesNotHave(ctx, scopeID, out)
	if err != nil {
		return fmt.Errorf("failed to get resources: %v", err)
	}
	return nil
}
