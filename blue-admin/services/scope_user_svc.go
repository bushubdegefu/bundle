package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to User
// ##########################################################

func (s *BlueAdminService) AddScopeToUser(ctx context.Context, scopeID, userID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddScopeToUser(ctx, scopeID, userID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddScopeToUser(ctx, scopeID, userID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) RemoveScopeFromUser(ctx context.Context, scopeID, userID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveScopeFromUser(ctx, scopeID, userID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveScopeFromUser(ctx, scopeID, userID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) GetScopeUsers(ctx context.Context, scopeID string, pagination models.Pagination, out *[]models.UserGet) (uint, error) {
	total, err := s.Repo.GetScopeUsers(ctx, scopeID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get users: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueAdminService) GetAllUsersForScope(ctx context.Context, scopeID string, out *[]models.UserGet) error {
	err := s.Repo.GetAllUsersForScope(ctx, scopeID, out)
	if err != nil {
		return fmt.Errorf("failed to get users: %v", err)
	}
	return nil
}

func (s *BlueAdminService) GetAllUsersscopeDoesNotHave(ctx context.Context, scopeID string, out *[]models.UserGet) error {
	err := s.Repo.GetAllUsersscopeDoesNotHave(ctx, scopeID, out)
	if err != nil {
		return fmt.Errorf("failed to get users: %v", err)
	}
	return nil
}
