package services

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to Group
// ##########################################################

func (s *BlueAdminService) AddScopeToGroup(ctx context.Context, scopeID, groupID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddScopeToGroup(ctx, scopeID, groupID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddScopeToGroup(ctx, scopeID, groupID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) RemoveScopeFromGroup(ctx context.Context, scopeID, groupID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveScopeFromGroup(ctx, scopeID, groupID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveScopeFromGroup(ctx, scopeID, groupID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) GetScopeGroups(ctx context.Context, scopeID string, pagination models.Pagination, out *[]models.GroupGet) (uint, error) {
	total, err := s.Repo.GetScopeGroups(ctx, scopeID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get groups: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueAdminService) GetAllGroupsForScope(ctx context.Context, scopeID string, out *[]models.GroupGet) error {
	err := s.Repo.GetAllGroupsForScope(ctx, scopeID, out)
	if err != nil {
		return fmt.Errorf("failed to get groups: %v", err)
	}
	return nil
}

func (s *BlueAdminService) GetAllGroupsscopeDoesNotHave(ctx context.Context, scopeID string, out *[]models.GroupGet) error {
	err := s.Repo.GetAllGroupsscopeDoesNotHave(ctx, scopeID, out)
	if err != nil {
		return fmt.Errorf("failed to get groups: %v", err)
	}
	return nil
}
