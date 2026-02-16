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

func (s *BlueAdminService) AddGroupToUser(ctx context.Context, groupID, userID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddGroupToUser(ctx, groupID, userID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddGroupToUser(ctx, groupID, userID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) RemoveGroupFromUser(ctx context.Context, groupID, userID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveGroupFromUser(ctx, groupID, userID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveGroupFromUser(ctx, groupID, userID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) GetGroupUsers(ctx context.Context, groupID string, pagination models.Pagination, out *[]models.UserGet) (uint, error) {
	total, err := s.Repo.GetGroupUsers(ctx, groupID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get users: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueAdminService) GetAllUsersForGroup(ctx context.Context, groupID string, out *[]models.UserGet) error {
	err := s.Repo.GetAllUsersForGroup(ctx, groupID, out)
	if err != nil {
		return fmt.Errorf("failed to get users: %v", err)
	}
	return nil
}

func (s *BlueAdminService) GetAllUsersgroupDoesNotHave(ctx context.Context, groupID string, out *[]models.UserGet) error {
	err := s.Repo.GetAllUsersgroupDoesNotHave(ctx, groupID, out)
	if err != nil {
		return fmt.Errorf("failed to get users: %v", err)
	}
	return nil
}
