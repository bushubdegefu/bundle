package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new orderitem
func (s *BlueOmsRepository) CreateOrderItem(ctx context.Context, posted_orderitem *models.OrderItemPost, tx any, out *models.OrderItem) error {
	newID := s.SnowFlake.GenerateShort()
	if newID <= 0 {
		return fmt.Errorf("invalid Snowflake ID generated: %d", newID)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("order_items").Columns("id", "order_id", "product_id", "sku", "name_snapshot", "quantity", "unit_price", "tax_amount", "discount_amount", "total_amount").Values(newID, posted_orderitem.OrderID, posted_orderitem.ProductID, posted_orderitem.SKU, posted_orderitem.NameSnapshot, posted_orderitem.Quantity, posted_orderitem.UnitPrice, posted_orderitem.TaxAmount, posted_orderitem.DiscountAmount, posted_orderitem.TotalAmount)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.OrderItem
	err = row.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.SKU, &item.NameSnapshot, &item.Quantity, &item.UnitPrice, &item.TaxAmount, &item.DiscountAmount, &item.TotalAmount,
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

// GetOne fetches a orderitem by ID
func (s *BlueOmsRepository) GetOneOrderItem(ctx context.Context, id string, out *models.OrderItem) error {
	cacheKey := "orderitem:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.OrderItem))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("order_items").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.OrderID, &out.ProductID, &out.SKU, &out.NameSnapshot, &out.Quantity, &out.UnitPrice, &out.TaxAmount, &out.DiscountAmount, &out.TotalAmount,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.OrderID, &out.ProductID, &out.SKU, &out.NameSnapshot, &out.Quantity, &out.UnitPrice, &out.TaxAmount, &out.DiscountAmount, &out.TotalAmount,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetOrderItems returns resources with high-perf native pool branch
func (s *BlueOmsRepository) GetOrderItems(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.OrderItemGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("oi.id", "oi.order_id", "oi.product_id", "oi.sku", "oi.name_snapshot", "oi.quantity", "oi.unit_price", "oi.tax_amount", "oi.discount_amount", "oi.total_amount", "count(*) OVER() as total_count").From("order_items oi")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["order_id"]; ok && val != "" {
		qb = qb.Where("oi.order_id"+likeExpr, val)
	}
	if val, ok := searchTerm["product_id"]; ok && val != "" {
		qb = qb.Where("oi.product_id"+likeExpr, val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.OrderItemGetItemPool.Get()
	defer models.OrderItemGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.SKU, &item.NameSnapshot, &item.Quantity, &item.UnitPrice, &item.TaxAmount, &item.DiscountAmount, &item.TotalAmount,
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

		err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.SKU, &item.NameSnapshot, &item.Quantity, &item.UnitPrice, &item.TaxAmount, &item.DiscountAmount, &item.TotalAmount,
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

// Update modifies a OrderItem by ID
func (s *BlueOmsRepository) UpdateOrderItem(ctx context.Context, id string, patch_orderitem *models.OrderItemPatch, tx any, out *models.OrderItem) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("order_items")
	if patch_orderitem.OrderID != nil {
		qb = qb.Set("order_id", *patch_orderitem.OrderID)
	}
	if patch_orderitem.ProductID != nil {
		qb = qb.Set("product_id", *patch_orderitem.ProductID)
	}
	if patch_orderitem.SKU != nil {
		qb = qb.Set("sku", *patch_orderitem.SKU)
	}
	if patch_orderitem.NameSnapshot != nil {
		qb = qb.Set("name_snapshot", *patch_orderitem.NameSnapshot)
	}
	if patch_orderitem.Quantity != nil {
		qb = qb.Set("quantity", *patch_orderitem.Quantity)
	}
	if patch_orderitem.UnitPrice != nil {
		qb = qb.Set("unit_price", *patch_orderitem.UnitPrice)
	}
	if patch_orderitem.TaxAmount != nil {
		qb = qb.Set("tax_amount", *patch_orderitem.TaxAmount)
	}
	if patch_orderitem.DiscountAmount != nil {
		qb = qb.Set("discount_amount", *patch_orderitem.DiscountAmount)
	}
	if patch_orderitem.TotalAmount != nil {
		qb = qb.Set("total_amount", *patch_orderitem.TotalAmount)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.OrderID, &out.ProductID, &out.SKU, &out.NameSnapshot, &out.Quantity, &out.UnitPrice, &out.TaxAmount, &out.DiscountAmount, &out.TotalAmount,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("orderitem:" + id)
	}
	return err
}

// Delete removes a orderitem by ID
func (s *BlueOmsRepository) DeleteOrderItem(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("order_items").Where("id", id)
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
		s.Cache.Delete("orderitem:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var orderitemInsertColumns = []string{"id", "order_id", "product_id", "sku", "name_snapshot", "quantity", "unit_price", "tax_amount", "discount_amount", "total_amount"}

func (s *BlueOmsRepository) BatchCreateOrderItems(ctx context.Context, posted_orderitems []models.OrderItemPost, tx any) error {
	count := len(posted_orderitems)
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
			pgx.Identifier{"order_items"},
			orderitemInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_orderitems[i]

				return []any{s.SnowFlake.GenerateShort(),
					p.OrderID,
					p.ProductID,
					p.SKU,
					p.NameSnapshot,
					p.Quantity,
					p.UnitPrice,
					p.TaxAmount,
					p.DiscountAmount,
					p.TotalAmount,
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
		p := &posted_orderitems[i]
		startIdx := len(flat)
		flat = append(flat, s.SnowFlake.GenerateShort())
		flat = append(flat, p.OrderID)
		flat = append(flat, p.ProductID)
		flat = append(flat, p.SKU)
		flat = append(flat, p.NameSnapshot)
		flat = append(flat, p.Quantity)
		flat = append(flat, p.UnitPrice)
		flat = append(flat, p.TaxAmount)
		flat = append(flat, p.DiscountAmount)
		flat = append(flat, p.TotalAmount)
		rows[i] = flat[startIdx : startIdx+10]
	}

	qb.BatchInsert("order_items", orderitemInsertColumns, rows...).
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
