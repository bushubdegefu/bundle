package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/jackc/pgx/v5"
	"strconv"
)

// ##########################################################
// ##########  Relationship Services to Group
// ##########################################################

// 1. Add Relationship
func (s *BlueAdminRepository) AddScopeToGroup(ctx context.Context, scopeID, groupID string, tx any) error {
	sID, err := strconv.Atoi(scopeID)
	if err != nil {
		return err
	}

	gID, err := strconv.Atoi(groupID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("group_scopes").
		Columns("scope_id", "group_id").
		Values(sID, gID)

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	switch t := tx.(type) {
	case pgx.Tx:
		_, err = t.Exec(ctx, query, args...)
	case *sql.Tx:
		_, err = t.ExecContext(ctx, query, args...)
	default:
		if s.NativePool != nil {
			_, err = s.NativePool.Exec(ctx, query, args...)
		} else {
			_, err = s.SQLC.ExecContext(ctx, query, args...)
		}
	}
	return err
}

// 2. Remove Relationship
func (s *BlueAdminRepository) RemoveScopeFromGroup(ctx context.Context, scopeID, groupID string, tx any) error {
	sID, err := strconv.Atoi(scopeID)
	if err != nil {
		return err
	}

	gID, err := strconv.Atoi(groupID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("group_scopes").
		Where("scope_id = ?", sID).
		Where("group_id = ?", gID)

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	switch t := tx.(type) {
	case pgx.Tx:
		_, err = t.Exec(ctx, query, args...)
	case *sql.Tx:
		_, err = t.ExecContext(ctx, query, args...)
	default:
		if s.NativePool != nil {
			_, err = s.NativePool.Exec(ctx, query, args...)
		} else {
			_, err = s.SQLC.ExecContext(ctx, query, args...)
		}
	}
	return err
}

// 3. Get Relationship (Paginated)
func (s *BlueAdminRepository) GetScopeGroups(ctx context.Context, scopeID string, pagination models.Pagination, out *[]models.GroupGet) (uint, error) {
	sID, err := strconv.Atoi(scopeID)
	if err != nil {
		return 0, fmt.Errorf("invalid scope ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("g.*", "count(*) OVER() as total_count").
		From("groups g").
		JoinArgs("LEFT JOIN group_scopes gs ON g.id = gs.group_id").
		Where("gs.scope_id = ?", sID)

	qb.OrderBy("g.id ASC").
		Limit(pagination.Size).
		Offset((pagination.Page - 1) * pagination.Size)

	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.GroupGetPool.Get()
	defer models.GroupGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Active, &item.AppID,
				&item.UpdatedAt, &item.CreatedAt, &totalCount,
			)
			finalitems = append(finalitems, *item)
			if err != nil {
				item.Reset()
				return 0, err
			}
			item.Reset()
		}
	} else {
		rows, err := s.SQLC.QueryContext(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Active, &item.AppID,
				&item.UpdatedAt, &item.CreatedAt, &totalCount,
			)
			finalitems = append(finalitems, *item)
			if err != nil {
				item.Reset()
				return 0, err
			}
			item.Reset()
		}
	}

	*out = finalitems
	return uint(totalCount), nil
}

// 4. Get All (No Pagination)
func (s *BlueAdminRepository) GetAllGroupsForScope(ctx context.Context, scopeID string, out *[]models.GroupGet) error {
	sID, err := strconv.Atoi(scopeID)
	if err != nil {
		return fmt.Errorf("invalid scope ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("g.*").
		From("groups g").
		Join("JOIN group_scopes gs ON g.id = gs.group_id").
		Where("gs.scope_id = ?", sID).
		OrderBy("g.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	item := models.GroupGetPool.Get()
	defer models.GroupGetPool.Put(item)

	finalitems := (*out)[:0]
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Active, &item.AppID,
				&item.UpdatedAt, &item.CreatedAt,
			)
			finalitems = append(finalitems, *item)
			if err != nil {
				item.Reset()
				return err
			}
			item.Reset()
		}
	} else {
		rows, err := s.SQLC.QueryContext(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Active, &item.AppID,
				&item.UpdatedAt, &item.CreatedAt,
			)
			finalitems = append(finalitems, *item)
			if err != nil {
				item.Reset()
				return err
			}
			item.Reset()
		}
	}
	*out = finalitems
	return nil
}

// 5. Get Missing Relationships
func (s *BlueAdminRepository) GetAllGroupsscopeDoesNotHave(ctx context.Context, scopeID string, out *[]models.GroupGet) error {
	sID, err := strconv.Atoi(scopeID)
	if err != nil {
		return fmt.Errorf("invalid scope ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("g.*").
		From("groups g").
		JoinArgs("LEFT JOIN group_scopes gs ON g.id = gs.group_id AND gs.scope_id = ?", sID).
		Where("gs.scope_id IS NULL", nil).
		OrderBy("g.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	finalitems := (*out)[:0]

	item := models.GroupGetPool.Get()
	defer models.GroupGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Active, &item.AppID,
				&item.UpdatedAt, &item.CreatedAt,
			)

			finalitems = append(finalitems, *item)
			if err != nil {
				item.Reset()
				return err
			}
			item.Reset()
		}
	} else {
		rows, err := s.SQLC.QueryContext(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Active, &item.AppID,
				&item.UpdatedAt, &item.CreatedAt,
			)
			finalitems = append(finalitems, *item)
			if err != nil {
				item.Reset()
				return err
			}
			item.Reset()
		}
	}
	*out = finalitems
	return nil
}
