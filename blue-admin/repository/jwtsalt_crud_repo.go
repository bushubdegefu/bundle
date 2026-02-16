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

// Create inserts a new jwtsalt
func (s *BlueAdminRepository) CreateJwtSalt(ctx context.Context, posted_jwtsalt *models.JwtSaltPost, tx any, out *models.JwtSalt) error {

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("jwt_salts").Columns("salt_a", "salt_b").Values(posted_jwtsalt.SaltA, posted_jwtsalt.SaltB)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.JwtSalt
	err = row.Scan(&item.ID, &item.SaltA, &item.SaltB,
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

// GetOne fetches a jwtsalt by ID
func (s *BlueAdminRepository) GetOneJwtSalt(ctx context.Context, id string, out *models.JwtSalt) error {
	cacheKey := "jwtsalt:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.JwtSalt))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("jwt_salts").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.SaltA, &out.SaltB,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.SaltA, &out.SaltB,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetJwtSalts returns resources with high-perf native pool branch
func (s *BlueAdminRepository) GetJwtSalts(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.JwtSaltGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("js.id", "js.salt_a", "js.salt_b", "count(*) OVER() as total_count").From("jwt_salts js")

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.JwtSaltGetItemPool.Get()
	defer models.JwtSaltGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.SaltA, &item.SaltB,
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

		err := rows.Scan(&item.ID, &item.SaltA, &item.SaltB,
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

// Update modifies a JwtSalt by ID
func (s *BlueAdminRepository) UpdateJwtSalt(ctx context.Context, id string, patch_jwtsalt *models.JwtSaltPatch, tx any, out *models.JwtSalt) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("jwt_salts")
	if patch_jwtsalt.SaltA != nil {
		qb = qb.Set("salt_a", *patch_jwtsalt.SaltA)
	}
	if patch_jwtsalt.SaltB != nil {
		qb = qb.Set("salt_b", *patch_jwtsalt.SaltB)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.SaltA, &out.SaltB,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("jwtsalt:" + id)
	}
	return err
}

// Delete removes a jwtsalt by ID
func (s *BlueAdminRepository) DeleteJwtSalt(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("jwt_salts").Where("id", id)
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
		s.Cache.Delete("jwtsalt:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var jwtsaltInsertColumns = []string{"salt_a", "salt_b"}

func (s *BlueAdminRepository) BatchCreateJwtSalts(ctx context.Context, posted_jwtsalts []models.JwtSaltPost, tx any) error {
	count := len(posted_jwtsalts)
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
			pgx.Identifier{"jwt_salts"},
			jwtsaltInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_jwtsalts[i]

				return []any{
					p.SaltA,
					p.SaltB,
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
		p := &posted_jwtsalts[i]
		startIdx := len(flat)

		flat = append(flat, p.SaltA)
		flat = append(flat, p.SaltB)
		rows[i] = flat[startIdx : startIdx+2]
	}

	qb.BatchInsert("jwt_salts", jwtsaltInsertColumns, rows...).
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
