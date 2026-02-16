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

// Create inserts a new stock
func (s *BlueInventoryRepository) CreateStock(ctx context.Context, posted_stock *models.StockPost, tx any, out *models.Stock) error {
	newID := s.SnowFlake.GenerateShort()
	if newID <= 0 {
		return fmt.Errorf("invalid Snowflake ID generated: %d", newID)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("stocks").Columns("id", "product_id", "warehouse_id", "available_quantity", "reserved_quantity").Values(newID, posted_stock.ProductID, posted_stock.WarehouseID, posted_stock.AvailableQuantity, posted_stock.ReservedQuantity)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.Stock
	err = row.Scan(&item.ID, &item.ProductID, &item.WarehouseID, &item.AvailableQuantity, &item.ReservedQuantity,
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

// GetOne fetches a stock by ID
func (s *BlueInventoryRepository) GetOneStock(ctx context.Context, id string, out *models.Stock) error {
	cacheKey := "stock:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Stock))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("stocks").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.ProductID, &out.WarehouseID, &out.AvailableQuantity, &out.ReservedQuantity,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.ProductID, &out.WarehouseID, &out.AvailableQuantity, &out.ReservedQuantity,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetStocks returns resources with high-perf native pool branch
func (s *BlueInventoryRepository) GetStocks(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.StockGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("s.id", "s.product_id", "s.warehouse_id", "s.available_quantity", "s.reserved_quantity", "count(*) OVER() as total_count").From("stocks s")

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.StockGetItemPool.Get()
	defer models.StockGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.ProductID, &item.WarehouseID, &item.AvailableQuantity, &item.ReservedQuantity,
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

		err := rows.Scan(&item.ID, &item.ProductID, &item.WarehouseID, &item.AvailableQuantity, &item.ReservedQuantity,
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

// Update modifies a Stock by ID
func (s *BlueInventoryRepository) UpdateStock(ctx context.Context, id string, patch_stock *models.StockPatch, tx any, out *models.Stock) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("stocks")
	if patch_stock.AvailableQuantity != nil {
		qb = qb.Set("available_quantity", *patch_stock.AvailableQuantity)
	}
	if patch_stock.ReservedQuantity != nil {
		qb = qb.Set("reserved_quantity", *patch_stock.ReservedQuantity)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.ProductID, &out.WarehouseID, &out.AvailableQuantity, &out.ReservedQuantity,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("stock:" + id)
	}
	return err
}

// Delete removes a stock by ID
func (s *BlueInventoryRepository) DeleteStock(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("stocks").Where("id", id)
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
		s.Cache.Delete("stock:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var stockInsertColumns = []string{"id", "product_id", "warehouse_id", "available_quantity", "reserved_quantity"}

func (s *BlueInventoryRepository) BatchCreateStocks(ctx context.Context, posted_stocks []models.StockPost, tx any) error {
	count := len(posted_stocks)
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
			pgx.Identifier{"stocks"},
			stockInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_stocks[i]

				return []any{s.SnowFlake.GenerateShort(),
					p.ProductID,
					p.WarehouseID,
					p.AvailableQuantity,
					p.ReservedQuantity,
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
		p := &posted_stocks[i]
		startIdx := len(flat)
		flat = append(flat, s.SnowFlake.GenerateShort())
		flat = append(flat, p.ProductID)
		flat = append(flat, p.WarehouseID)
		flat = append(flat, p.AvailableQuantity)
		flat = append(flat, p.ReservedQuantity)
		rows[i] = flat[startIdx : startIdx+5]
	}

	qb.BatchInsert("stocks", stockInsertColumns, rows...).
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
