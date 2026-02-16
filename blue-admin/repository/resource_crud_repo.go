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

// Create inserts a new resource
func (s *BlueAdminRepository) CreateResource(ctx context.Context, posted_resource *models.ResourcePost, tx any, out *models.Resource) error {

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("resources").Columns("name", "route_path", "method", "description").Values(posted_resource.Name, posted_resource.RoutePath, posted_resource.Method, posted_resource.Description)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.Resource
	err = row.Scan(&item.ID, &item.Name, &item.RoutePath, &item.Method, &item.Description, &item.ScopeID,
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

// GetOne fetches a resource by ID
func (s *BlueAdminRepository) GetOneResource(ctx context.Context, id string, out *models.Resource) error {
	cacheKey := "resource:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Resource))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("resources").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.Name, &out.RoutePath, &out.Method, &out.Description, &out.ScopeID,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.Name, &out.RoutePath, &out.Method, &out.Description, &out.ScopeID,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetResourceByName fetches a resource by name
func (s *BlueAdminRepository) GetResourceByName(ctx context.Context, name string, out *models.Resource) error {
	// checking Cache if it exists
	cacheKey := "resource:" + name
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Resource))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("r.*").
		From("resources r").
		Where("r.name= ?", name)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.Name,
			&out.RoutePath,
			&out.Method,
			&out.Description,
			&out.ScopeID,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.Name,
			&out.RoutePath,
			&out.Method,
			&out.Description,
			&out.ScopeID,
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

// GetResources returns resources with high-perf native pool branch
func (s *BlueAdminRepository) GetResources(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.ResourceGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("r.id", "r.name", "r.route_path", "r.method", "r.description", "r.scope_id", "count(*) OVER() as total_count").From("resources r")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["name"]; ok && val != "" {
		qb = qb.Where("r.name"+likeExpr, val)
	}
	if val, ok := searchTerm["description"]; ok && val != "" {
		qb = qb.Where("r.description"+likeExpr, val)
	}
	if val, ok := searchTerm["method"]; ok && val != "" {
		qb = qb.Where("r.method"+likeExpr, val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.ResourceGetItemPool.Get()
	defer models.ResourceGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.Name, &item.RoutePath, &item.Method, &item.Description, &item.ScopeID,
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

		err := rows.Scan(&item.ID, &item.Name, &item.RoutePath, &item.Method, &item.Description, &item.ScopeID,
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

// Update modifies a Resource by ID
func (s *BlueAdminRepository) UpdateResource(ctx context.Context, id string, patch_resource *models.ResourcePatch, tx any, out *models.Resource) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("resources")
	if patch_resource.Name != nil {
		qb = qb.Set("name", *patch_resource.Name)
	}
	if patch_resource.RoutePath != nil {
		qb = qb.Set("route_path", *patch_resource.RoutePath)
	}
	if patch_resource.Method != nil {
		qb = qb.Set("method", *patch_resource.Method)
	}
	if patch_resource.Description != nil {
		qb = qb.Set("description", *patch_resource.Description)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.Name, &out.RoutePath, &out.Method, &out.Description, &out.ScopeID,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("resource:" + id)
	}
	return err
}

// Delete removes a resource by ID
func (s *BlueAdminRepository) DeleteResource(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("resources").Where("id", id)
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
		s.Cache.Delete("resource:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var resourceInsertColumns = []string{"name", "route_path", "method", "description"}

func (s *BlueAdminRepository) BatchCreateResources(ctx context.Context, posted_resources []models.ResourcePost, tx any) error {
	count := len(posted_resources)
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
			pgx.Identifier{"resources"},
			resourceInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_resources[i]

				return []any{
					p.Name,
					p.RoutePath,
					p.Method,
					p.Description,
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
		p := &posted_resources[i]
		startIdx := len(flat)

		flat = append(flat, p.Name)
		flat = append(flat, p.RoutePath)
		flat = append(flat, p.Method)
		flat = append(flat, p.Description)
		rows[i] = flat[startIdx : startIdx+4]
	}

	qb.BatchInsert("resources", resourceInsertColumns, rows...).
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
