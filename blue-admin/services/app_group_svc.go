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

func (s *BlueAdminService) AddAppToGroup(ctx context.Context, appID, groupID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.AddAppToGroup(ctx, appID, groupID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.AddAppToGroup(ctx, appID, groupID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) RemoveAppFromGroup(ctx context.Context, appID, groupID string) error {
	// If using Postgres Native Pool, use Native Transaction
	if s.Repo.NativePool != nil {
		return s.WithNativeTransaction(ctx, func(tx pgx.Tx) error {
			if err := s.Repo.RemoveAppFromGroup(ctx, appID, groupID, tx); err != nil {
				return fmt.Errorf("failed to associate add relation: %v", err)
			}
			return nil
		})
	}

	// Fallback to Standard SQLC Transaction
	return s.WithSqlcTransaction(ctx, func(tx *sql.Tx) error {
		if err := s.Repo.RemoveAppFromGroup(ctx, appID, groupID, tx); err != nil {
			return fmt.Errorf("failed to associate add relation: %v", err)
		}
		return nil
	})
}

func (s *BlueAdminService) GetAppGroups(ctx context.Context, appID string, pagination models.Pagination, out *[]models.GroupGet) (uint, error) {
	total, err := s.Repo.GetAppGroups(ctx, appID, pagination, out)
	if err != nil {
		return 0, fmt.Errorf("failed to get groups: %v", err)
	}
	return uint(total), nil
}

// #########################
// No Pagination Services###
// #########################

func (s *BlueAdminService) GetAllGroupsForApp(ctx context.Context, appID string, out *[]models.GroupGet) error {
	err := s.Repo.GetAllGroupsForApp(ctx, appID, out)
	if err != nil {
		return fmt.Errorf("failed to get groups: %v", err)
	}
	return nil
}

func (s *BlueAdminService) GetAllGroupsappDoesNotHave(ctx context.Context, appID string, out *[]models.GroupGet) error {
	err := s.Repo.GetAllGroupsappDoesNotHave(ctx, appID, out)
	if err != nil {
		return fmt.Errorf("failed to get groups: %v", err)
	}
	return nil
}
