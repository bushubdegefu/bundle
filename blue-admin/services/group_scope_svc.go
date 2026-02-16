package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to Scope
// ##########################################################

func (s *BlueAdminService) AddGroupToScope(ctx context.Context, groupID, scopeID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddGroupToScope(ctx, groupID, scopeID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddGroupToScope(ctx, groupID, scopeID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) RemoveGroupFromScope(ctx context.Context, groupID, scopeID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveGroupFromScope(ctx, groupID, scopeID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveGroupFromScope(ctx, groupID, scopeID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) GetGroupScopes(ctx context.Context, groupID string, pagination models.Pagination, out *[]models.ScopeGet) (uint, error) {
	total, err := s.Repo.GetGroupScopes(ctx, groupID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get scopes: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueAdminService) GetAllScopesForGroup(ctx context.Context, groupID string, out *[]models.ScopeGet) error {
	err := s.Repo.GetAllScopesForGroup(ctx, groupID, out)
	if err != nil {
		return fmt.Errorf("failed to get scopes: %v", err)
	}
	return nil
}

func (s *BlueAdminService) GetAllScopesgroupDoesNotHave(ctx context.Context, groupID string, out *[]models.ScopeGet) error {
	err := s.Repo.GetAllScopesgroupDoesNotHave(ctx, groupID, out)
	if err != nil {
		return fmt.Errorf("failed to get scopes: %v", err)
	}
	return nil
}
