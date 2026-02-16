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

func (s *BlueAdminService) AddUserToGroup(ctx context.Context, userID, groupID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddUserToGroup(ctx, userID, groupID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddUserToGroup(ctx, userID, groupID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) RemoveUserFromGroup(ctx context.Context, userID, groupID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveUserFromGroup(ctx, userID, groupID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveUserFromGroup(ctx, userID, groupID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) GetUserGroups(ctx context.Context, userID string, pagination models.Pagination, out *[]models.GroupGet) (uint, error) {
	total, err := s.Repo.GetUserGroups(ctx, userID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get groups: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueAdminService) GetAllGroupsForUser(ctx context.Context, userID string, out *[]models.GroupGet) error {
	err := s.Repo.GetAllGroupsForUser(ctx, userID, out)
	if err != nil {
		return fmt.Errorf("failed to get groups: %v", err)
	}
	return nil
}

func (s *BlueAdminService) GetAllGroupsuserDoesNotHave(ctx context.Context, userID string, out *[]models.GroupGet) error {
	err := s.Repo.GetAllGroupsuserDoesNotHave(ctx, userID, out)
	if err != nil {
		return fmt.Errorf("failed to get groups: %v", err)
	}
	return nil
}
