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

// Create inserts a new scope
func (s *BlueAdminRepository) CreateScope(ctx context.Context, posted_scope *models.ScopePost, tx any, out *models.Scope) error {

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("scopes").Columns("name", "description", "active").Values(posted_scope.Name, posted_scope.Description, *posted_scope.Active)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.Scope
	err = row.Scan(&item.ID, &item.Name, &item.Description, &item.Active,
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

// GetOne fetches a scope by ID
func (s *BlueAdminRepository) GetOneScope(ctx context.Context, id string, out *models.Scope) error {
	cacheKey := "scope:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Scope))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("scopes").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.Name, &out.Description, &out.Active,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.Name, &out.Description, &out.Active,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetScopeByName fetches a scope by name
func (s *BlueAdminRepository) GetScopeByName(ctx context.Context, name string, out *models.Scope) error {
	// checking Cache if it exists
	cacheKey := "scope:" + name
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Scope))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("s.*").
		From("scopes s").
		Where("s.name= ?", name)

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

// GetScopes returns resources with high-perf native pool branch
func (s *BlueAdminRepository) GetScopes(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.ScopeGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("s.id", "s.name", "s.description", "s.active", "count(*) OVER() as total_count").From("scopes s")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["name"]; ok && val != "" {
		qb = qb.Where("s.name"+likeExpr, val)
	}
	if val, ok := searchTerm["description"]; ok && val != "" {
		qb = qb.Where("s.description"+likeExpr, val)
	}
	if val, ok := searchTerm["active"]; ok && val != "" {
		qb = qb.Where("s.active = ?", val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.ScopeGetItemPool.Get()
	defer models.ScopeGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Active,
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

		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Active,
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

// Update modifies a Scope by ID
func (s *BlueAdminRepository) UpdateScope(ctx context.Context, id string, patch_scope *models.ScopePatch, tx any, out *models.Scope) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("scopes")
	if patch_scope.Name != nil {
		qb = qb.Set("name", *patch_scope.Name)
	}
	if patch_scope.Description != nil {
		qb = qb.Set("description", *patch_scope.Description)
	}
	if patch_scope.Active != nil {
		qb = qb.Set("active", *patch_scope.Active)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.Name, &out.Description, &out.Active,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("scope:" + id)
	}
	return err
}

// Delete removes a scope by ID
func (s *BlueAdminRepository) DeleteScope(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("scopes").Where("id", id)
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
		s.Cache.Delete("scope:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var scopeInsertColumns = []string{"name", "description", "active"}

func (s *BlueAdminRepository) BatchCreateScopes(ctx context.Context, posted_scopes []models.ScopePost, tx any) error {
	count := len(posted_scopes)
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
			pgx.Identifier{"scopes"},
			scopeInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_scopes[i]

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
		p := &posted_scopes[i]
		startIdx := len(flat)

		flat = append(flat, p.Name)
		flat = append(flat, p.Description)
		flat = append(flat, (p.Active != nil && *p.Active))

		rows[i] = flat[startIdx : startIdx+3]
	}

	qb.BatchInsert("scopes", scopeInsertColumns, rows...).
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
