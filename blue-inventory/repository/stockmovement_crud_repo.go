package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new stockmovement
func (s *BlueInventoryRepository) CreateStockMovement(ctx context.Context, posted_stockmovement *models.StockMovementPost, tx any, out *models.StockMovement) error {
	newID := s.SnowFlake.GenerateShort()
	if newID <= 0 {
		return fmt.Errorf("invalid Snowflake ID generated: %d", newID)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("stock_movements").Columns("id", "stock_id", "reference_id", "movement_type", "quantity", "reference_type").Values(newID, posted_stockmovement.StockID, posted_stockmovement.ReferenceID, posted_stockmovement.MovementType, posted_stockmovement.Quantity, posted_stockmovement.ReferenceType)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.StockMovement
	err = row.Scan(&item.ID, &item.StockID, &item.MovementType, &item.Quantity, &item.ReferenceType, &item.ReferenceID,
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

// GetOne fetches a stockmovement by ID
func (s *BlueInventoryRepository) GetOneStockMovement(ctx context.Context, id string, out *models.StockMovement) error {
	cacheKey := "stockmovement:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.StockMovement))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("stock_movements").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.StockID, &out.MovementType, &out.Quantity, &out.ReferenceType, &out.ReferenceID,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.StockID, &out.MovementType, &out.Quantity, &out.ReferenceType, &out.ReferenceID,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetStockMovements returns resources with high-perf native pool branch
func (s *BlueInventoryRepository) GetStockMovements(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.StockMovementGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("sm.id", "sm.stock_id", "sm.reference_id", "sm.movement_type", "sm.quantity", "sm.reference_type", "count(*) OVER() as total_count").From("stock_movements sm")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["reference_type"]; ok && val != "" {
		qb = qb.Where("sm.reference_type"+likeExpr, val)
	}
	if val, ok := searchTerm["reference_id"]; ok && val != "" {
		qb = qb.Where("sm.reference_id"+likeExpr, val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.StockMovementGetItemPool.Get()
	defer models.StockMovementGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.StockID, &item.ReferenceID, &item.MovementType, &item.Quantity, &item.ReferenceType,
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

		err := rows.Scan(&item.ID, &item.StockID, &item.ReferenceID, &item.MovementType, &item.Quantity, &item.ReferenceType,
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

// Update modifies a StockMovement by ID
func (s *BlueInventoryRepository) UpdateStockMovement(ctx context.Context, id string, patch_stockmovement *models.StockMovementPatch, tx any, out *models.StockMovement) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("stock_movements")
	if patch_stockmovement.MovementType != nil {
		qb = qb.Set("movement_type", *patch_stockmovement.MovementType)
	}
	if patch_stockmovement.Quantity != nil {
		qb = qb.Set("quantity", *patch_stockmovement.Quantity)
	}
	if patch_stockmovement.ReferenceType != nil {
		qb = qb.Set("reference_type", *patch_stockmovement.ReferenceType)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.StockID, &out.ReferenceID, &out.MovementType, &out.Quantity, &out.ReferenceType,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("stockmovement:" + id)
	}
	return err
}

// Delete removes a stockmovement by ID
func (s *BlueInventoryRepository) DeleteStockMovement(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("stock_movements").Where("id", id)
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
		s.Cache.Delete("stockmovement:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var stockmovementInsertColumns = []string{"id", "stock_id", "reference_id", "movement_type", "quantity", "reference_type"}

func (s *BlueInventoryRepository) BatchCreateStockMovements(ctx context.Context, posted_stockmovements []models.StockMovementPost, tx any) error {
	count := len(posted_stockmovements)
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
			pgx.Identifier{"stock_movements"},
			stockmovementInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_stockmovements[i]

				return []any{s.SnowFlake.GenerateShort(),
					p.StockID,
					p.ReferenceID,
					p.MovementType,
					p.Quantity,
					p.ReferenceType,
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
		p := &posted_stockmovements[i]
		startIdx := len(flat)
		flat = append(flat, s.SnowFlake.GenerateShort())
		flat = append(flat, p.StockID)
		flat = append(flat, p.ReferenceID)
		flat = append(flat, p.MovementType)
		flat = append(flat, p.Quantity)
		flat = append(flat, p.ReferenceType)
		rows[i] = flat[startIdx : startIdx+6]
	}

	qb.BatchInsert("stock_movements", stockmovementInsertColumns, rows...).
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
