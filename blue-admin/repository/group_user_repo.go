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
// ##########  Relationship Services to User
// ##########################################################

// 1. Add Relationship
func (s *BlueAdminRepository) AddGroupToUser(ctx context.Context, groupID, userID string, tx any) error {
	gID, err := strconv.Atoi(groupID)
	if err != nil {
		return err
	}

	uID, err := strconv.Atoi(userID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("user_groups").
		Columns("group_id", "user_id").
		Values(gID, uID)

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
func (s *BlueAdminRepository) RemoveGroupFromUser(ctx context.Context, groupID, userID string, tx any) error {
	gID, err := strconv.Atoi(groupID)
	if err != nil {
		return err
	}

	uID, err := strconv.Atoi(userID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("user_groups").
		Where("group_id = ?", gID).
		Where("user_id = ?", uID)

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
func (s *BlueAdminRepository) GetGroupUsers(ctx context.Context, groupID string, pagination models.Pagination, out *[]models.UserGet) (uint, error) {
	gID, err := strconv.Atoi(groupID)
	if err != nil {
		return 0, fmt.Errorf("invalid group ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("u.*", "count(*) OVER() as total_count").
		From("users u").
		JoinArgs("LEFT JOIN user_groups ug ON u.id = ug.user_id").
		Where("ug.group_id = ?", gID)

	qb.OrderBy("u.id ASC").
		Limit(pagination.Size).
		Offset((pagination.Page - 1) * pagination.Size)

	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.UserGetPool.Get()
	defer models.UserGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.Email, &item.FirstName, &item.MiddleName, &item.LastName, &item.Username, &item.Password, &item.DateRegistered, &item.LastLogin, &item.Disabled, &item.UUID,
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

			err := rows.Scan(&item.ID, &item.Email, &item.FirstName, &item.MiddleName, &item.LastName, &item.Username, &item.Password, &item.DateRegistered, &item.LastLogin, &item.Disabled, &item.UUID,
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
func (s *BlueAdminRepository) GetAllUsersForGroup(ctx context.Context, groupID string, out *[]models.UserGet) error {
	gID, err := strconv.Atoi(groupID)
	if err != nil {
		return fmt.Errorf("invalid group ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("u.*").
		From("users u").
		Join("JOIN user_groups ug ON u.id = ug.user_id").
		Where("ug.group_id = ?", gID).
		OrderBy("u.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	item := models.UserGetPool.Get()
	defer models.UserGetPool.Put(item)

	finalitems := (*out)[:0]
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.Email, &item.FirstName, &item.MiddleName, &item.LastName, &item.Username, &item.Password, &item.DateRegistered, &item.LastLogin, &item.Disabled, &item.UUID,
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

			err := rows.Scan(&item.ID, &item.Email, &item.FirstName, &item.MiddleName, &item.LastName, &item.Username, &item.Password, &item.DateRegistered, &item.LastLogin, &item.Disabled, &item.UUID,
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
func (s *BlueAdminRepository) GetAllUsersgroupDoesNotHave(ctx context.Context, groupID string, out *[]models.UserGet) error {
	gID, err := strconv.Atoi(groupID)
	if err != nil {
		return fmt.Errorf("invalid group ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("u.*").
		From("users u").
		JoinArgs("LEFT JOIN user_groups ug ON u.id = ug.user_id AND ug.group_id = ?", gID).
		Where("ug.group_id IS NULL", nil).
		OrderBy("u.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	finalitems := (*out)[:0]

	item := models.UserGetPool.Get()
	defer models.UserGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.Email, &item.FirstName, &item.MiddleName, &item.LastName, &item.Username, &item.Password, &item.DateRegistered, &item.LastLogin, &item.Disabled, &item.UUID,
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

			err := rows.Scan(&item.ID, &item.Email, &item.FirstName, &item.MiddleName, &item.LastName, &item.Username, &item.Password, &item.DateRegistered, &item.LastLogin, &item.Disabled, &item.UUID,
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
