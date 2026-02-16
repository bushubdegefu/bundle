package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new group
func (s *BlueAdminRepository) CreateGroup(ctx context.Context, posted_group *models.GroupPost, tx any, out *models.Group) error {

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("groups").Columns("name", "description", "active").Values(posted_group.Name, posted_group.Description, *posted_group.Active)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.Group
	err = row.Scan(&item.ID, &item.Name, &item.Description, &item.Active, &item.AppID,
		&item.UpdatedAt, &item.CreatedAt,
	)
	if err != nil {
		return err
	}
	if out != nil {
		*out = item
	}
	return nil
}

// GetOne fetches a group by ID
func (s *BlueAdminRepository) GetOneGroup(ctx context.Context, id string, out *models.Group) error {
	cacheKey := "group:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Group))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("groups").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.Name, &out.Description, &out.Active, &out.AppID,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.Name, &out.Description, &out.Active, &out.AppID,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetGroupByName fetches a group by name
func (s *BlueAdminRepository) GetGroupByName(ctx context.Context, name string, out *models.Group) error {
	// checking Cache if it exists
	cacheKey := "group:" + name
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Group))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("g.*").
		From("groups g").
		Where("g.name= ?", name)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.Name,
			&out.Description,
			&out.Active,
			&out.AppID,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.Name,
			&out.Description,
			&out.Active,
			&out.AppID,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	}

	if err != nil {
		return err
	}

	if out != nil {
		cachedCopy := *out
		s.Cache.Set(cacheKey, &cachedCopy)
	}

	return nil
}

// GetGroups returns resources with high-perf native pool branch
func (s *BlueAdminRepository) GetGroups(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.GroupGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("g.id", "g.name", "g.description", "g.active", "g.app_id", "count(*) OVER() as total_count").From("groups g")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["name"]; ok && val != "" {
		qb = qb.Where("g.name"+likeExpr, val)
	}
	if val, ok := searchTerm["description"]; ok && val != "" {
		qb = qb.Where("g.description"+likeExpr, val)
	}
	if val, ok := searchTerm["active"]; ok && val != "" {
		qb = qb.Where("g.active = ?", val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.GroupGetItemPool.Get()
	defer models.GroupGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Active, &item.AppID,
				&totalCount,
			)
			finalitems = append(finalitems, *item)
			if err != nil {
				item.Reset()
				return 0, err
			}
			item.Reset()
		}
		*out = finalitems
		return uint(totalCount), nil
	}

	// FALLBACK BRANCH (Standard SQL)
	rows, err := s.SQLC.QueryContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	for rows.Next() {

		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Active, &item.AppID,
			&totalCount,
		)
		finalitems = append(finalitems, *item)
		if err != nil {
			item.Reset()
			return 0, err
		}
		item.Reset()
	}
	*out = finalitems
	return uint(totalCount), nil
}

// Update modifies a Group by ID
func (s *BlueAdminRepository) UpdateGroup(ctx context.Context, id string, patch_group *models.GroupPatch, tx any, out *models.Group) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("groups")
	if patch_group.Name != nil {
		qb = qb.Set("name", *patch_group.Name)
	}
	if patch_group.Description != nil {
		qb = qb.Set("description", *patch_group.Description)
	}
	if patch_group.Active != nil {
		qb = qb.Set("active", *patch_group.Active)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.Name, &out.Description, &out.Active, &out.AppID,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("group:" + id)
	}
	return err
}

// Delete removes a group by ID
func (s *BlueAdminRepository) DeleteGroup(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("groups").Where("id", id)
	query, args, _ := qb.ToSql()

	var err error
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

	if err == nil {
		s.Cache.Delete("group:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var groupInsertColumns = []string{"name", "description", "active"}

func (s *BlueAdminRepository) BatchCreateGroups(ctx context.Context, posted_groups []models.GroupPost, tx any) error {
	count := len(posted_groups)
	if count == 0 {
		return nil
	}
	if count > 1000 {
		return fmt.Errorf("batch size exceeds maximum limit of 1000")
	}

	// --- PATH A: NATIVE POSTGRES (CopyFrom) ---
	if s.NativePool != nil && tx == nil {
		_, err := s.NativePool.CopyFrom(
			ctx,
			pgx.Identifier{"groups"},
			groupInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_groups[i]

				return []any{
					p.Name,
					p.Description,
					(p.Active != nil && *p.Active),
				}, nil
			}),
		)
		return err
	}

	// --- PATH B: FALLBACK ---
	flatPtr := common.FlatArgPool.Get().(*[]any)
	flat := (*flatPtr)[:0]
	defer func() {
		*flatPtr = flat
		common.FlatArgPool.Put(flatPtr)
	}()

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	rows := make([][]any, count)
	for i := 0; i < count; i++ {
		p := &posted_groups[i]
		startIdx := len(flat)

		flat = append(flat, p.Name)
		flat = append(flat, p.Description)
		flat = append(flat, (p.Active != nil && *p.Active))

		rows[i] = flat[startIdx : startIdx+3]
	}

	qb.BatchInsert("groups", groupInsertColumns, rows...).
		SetExpr("created_at", "CURRENT_TIMESTAMP")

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
		_, err = s.SQLC.ExecContext(ctx, query, args...)
	}
	return err
}
