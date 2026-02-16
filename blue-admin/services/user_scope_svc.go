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

func (s *BlueAdminService) AddUserToScope(ctx context.Context, userID, scopeID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddUserToScope(ctx, userID, scopeID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddUserToScope(ctx, userID, scopeID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) RemoveUserFromScope(ctx context.Context, userID, scopeID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveUserFromScope(ctx, userID, scopeID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveUserFromScope(ctx, userID, scopeID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) GetUserScopes(ctx context.Context, userID string, pagination models.Pagination, out *[]models.ScopeGet) (uint, error) {
	total, err := s.Repo.GetUserScopes(ctx, userID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get scopes: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueAdminService) GetAllScopesForUser(ctx context.Context, userID string, out *[]models.ScopeGet) error {
	err := s.Repo.GetAllScopesForUser(ctx, userID, out)
	if err != nil {
		return fmt.Errorf("failed to get scopes: %v", err)
	}
	return nil
}

func (s *BlueAdminService) GetAllScopesuserDoesNotHave(ctx context.Context, userID string, out *[]models.ScopeGet) error {
	err := s.Repo.GetAllScopesuserDoesNotHave(ctx, userID, out)
	if err != nil {
		return fmt.Errorf("failed to get scopes: %v", err)
	}
	return nil
}
