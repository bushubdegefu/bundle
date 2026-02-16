package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new app
func (s *BlueAdminRepository) CreateApp(ctx context.Context, posted_app *models.AppPost, tx any, out *models.App) error {
	app_uuid, _ := uuid.NewV7()

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("apps").Columns("name", "uuid", "redirect_url", "swagger_url", "redirect_on", "active", "description").Values(posted_app.Name, app_uuid.String(), posted_app.RedirectURL, posted_app.SwaggerURL, *posted_app.RedirectON, *posted_app.Active, posted_app.Description)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.App
	err = row.Scan(&item.ID, &item.Name, &item.UUID, &item.RedirectURL, &item.SwaggerURL, &item.RedirectON, &item.Active, &item.Description,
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

// GetOne fetches a app by ID
func (s *BlueAdminRepository) GetOneApp(ctx context.Context, id string, out *models.App) error {
	cacheKey := "app:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.App))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("apps").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.Name, &out.UUID, &out.RedirectURL, &out.SwaggerURL, &out.RedirectON, &out.Active, &out.Description,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.Name, &out.UUID, &out.RedirectURL, &out.SwaggerURL, &out.RedirectON, &out.Active, &out.Description,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetAppByName fetches a app by name
func (s *BlueAdminRepository) GetAppByName(ctx context.Context, name string, out *models.App) error {
	// checking Cache if it exists
	cacheKey := "app:" + name
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.App))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("a.*").
		From("apps a").
		Where("a.name= ?", name)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.Name,
			&out.UUID,
			&out.RedirectURL,
			&out.SwaggerURL,
			&out.RedirectON,
			&out.Active,
			&out.Description,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.Name,
			&out.UUID,
			&out.RedirectURL,
			&out.SwaggerURL,
			&out.RedirectON,
			&out.Active,
			&out.Description,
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

// GetAppByUuid fetches a app by uuid
func (s *BlueAdminRepository) GetAppByUuid(ctx context.Context, uuid string, out *models.App) error {
	// checking Cache if it exists
	cacheKey := "app:" + uuid
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.App))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("a.*").
		From("apps a").
		Where("a.uuid= ?", uuid)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.Name,
			&out.UUID,
			&out.RedirectURL,
			&out.SwaggerURL,
			&out.RedirectON,
			&out.Active,
			&out.Description,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.Name,
			&out.UUID,
			&out.RedirectURL,
			&out.SwaggerURL,
			&out.RedirectON,
			&out.Active,
			&out.Description,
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

// GetApps returns resources with high-perf native pool branch
func (s *BlueAdminRepository) GetApps(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.AppGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("a.id", "a.name", "a.uuid", "a.redirect_url", "a.swagger_url", "a.redirect_on", "a.active", "a.description", "count(*) OVER() as total_count").From("apps a")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["name"]; ok && val != "" {
		qb = qb.Where("a.name"+likeExpr, val)
	}
	if val, ok := searchTerm["description"]; ok && val != "" {
		qb = qb.Where("a.description"+likeExpr, val)
	}
	if val, ok := searchTerm["active"]; ok && val != "" {
		qb = qb.Where("a.active = ?", val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.AppGetItemPool.Get()
	defer models.AppGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.Name, &item.UUID, &item.RedirectURL, &item.SwaggerURL, &item.RedirectON, &item.Active, &item.Description,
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

		err := rows.Scan(&item.ID, &item.Name, &item.UUID, &item.RedirectURL, &item.SwaggerURL, &item.RedirectON, &item.Active, &item.Description,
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

// Update modifies a App by ID
func (s *BlueAdminRepository) UpdateApp(ctx context.Context, id string, patch_app *models.AppPatch, tx any, out *models.App) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("apps")
	if patch_app.Name != nil {
		qb = qb.Set("name", *patch_app.Name)
	}
	if patch_app.RedirectURL != nil {
		qb = qb.Set("redirect_url", *patch_app.RedirectURL)
	}
	if patch_app.SwaggerURL != nil {
		qb = qb.Set("swagger_url", *patch_app.SwaggerURL)
	}
	if patch_app.RedirectON != nil {
		qb = qb.Set("redirect_on", *patch_app.RedirectON)
	}
	if patch_app.Active != nil {
		qb = qb.Set("active", *patch_app.Active)
	}
	if patch_app.Description != nil {
		qb = qb.Set("description", *patch_app.Description)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.Name, &out.UUID, &out.RedirectURL, &out.SwaggerURL, &out.RedirectON, &out.Active, &out.Description,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("app:" + id)
	}
	return err
}

// Delete removes a app by ID
func (s *BlueAdminRepository) DeleteApp(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("apps").Where("id", id)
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
		s.Cache.Delete("app:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var appInsertColumns = []string{"name", "uuid", "redirect_url", "swagger_url", "redirect_on", "active", "description"}

func (s *BlueAdminRepository) BatchCreateApps(ctx context.Context, posted_apps []models.AppPost, tx any) error {
	count := len(posted_apps)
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
			pgx.Identifier{"apps"},
			appInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_apps[i]
				u, _ := uuid.NewV7()
				uStr := u.String()

				return []any{
					p.Name,
					uStr,

					p.RedirectURL,
					p.SwaggerURL,
					(p.RedirectON != nil && *p.RedirectON),

					(p.Active != nil && *p.Active),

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
		p := &posted_apps[i]
		startIdx := len(flat)
		u, _ := uuid.NewV7()
		uStr := u.String()
		flat = append(flat, p.Name)
		flat = append(flat, uStr)

		flat = append(flat, p.RedirectURL)
		flat = append(flat, p.SwaggerURL)
		flat = append(flat, (p.RedirectON != nil && *p.RedirectON))

		flat = append(flat, (p.Active != nil && *p.Active))

		flat = append(flat, p.Description)
		rows[i] = flat[startIdx : startIdx+7]
	}

	qb.BatchInsert("apps", appInsertColumns, rows...).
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
