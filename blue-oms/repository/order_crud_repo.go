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

// Create inserts a new order
func (s *BlueOmsRepository) CreateOrder(ctx context.Context, posted_order *models.OrderPost, tx any, out *models.Order) error {
	newID := s.SnowFlake.GenerateShort()
	if newID <= 0 {
		return fmt.Errorf("invalid Snowflake ID generated: %d", newID)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("orders").Columns("id", "order_number", "customer_id", "status", "payment_status", "fulfillment_status", "currency", "subtotal_amount", "tax_amount", "shipping_amount", "discount_amount", "total_amount").Values(newID, posted_order.OrderNumber, posted_order.CustomerID, posted_order.Status, posted_order.PaymentStatus, posted_order.FulfillmentStatus, posted_order.Currency, posted_order.SubtotalAmount, posted_order.TaxAmount, posted_order.ShippingAmount, posted_order.DiscountAmount, posted_order.TotalAmount)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.Order
	err = row.Scan(&item.ID, &item.OrderNumber, &item.CustomerID, &item.Status, &item.PaymentStatus, &item.FulfillmentStatus, &item.Currency, &item.SubtotalAmount, &item.TaxAmount, &item.ShippingAmount, &item.DiscountAmount, &item.TotalAmount,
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

// GetOne fetches a order by ID
func (s *BlueOmsRepository) GetOneOrder(ctx context.Context, id string, out *models.Order) error {
	cacheKey := "order:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Order))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("orders").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.OrderNumber, &out.CustomerID, &out.Status, &out.PaymentStatus, &out.FulfillmentStatus, &out.Currency, &out.SubtotalAmount, &out.TaxAmount, &out.ShippingAmount, &out.DiscountAmount, &out.TotalAmount,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.OrderNumber, &out.CustomerID, &out.Status, &out.PaymentStatus, &out.FulfillmentStatus, &out.Currency, &out.SubtotalAmount, &out.TaxAmount, &out.ShippingAmount, &out.DiscountAmount, &out.TotalAmount,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetOrderByOrder_number fetches a order by order_number
func (s *BlueOmsRepository) GetOrderByOrder_number(ctx context.Context, order_number string, out *models.Order) error {
	// checking Cache if it exists
	cacheKey := "order:" + order_number
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Order))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("o.*").
		From("orders o").
		Where("o.order_number= ?", order_number)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.OrderNumber,
			&out.CustomerID,
			&out.Status,
			&out.PaymentStatus,
			&out.FulfillmentStatus,
			&out.Currency,
			&out.SubtotalAmount,
			&out.TaxAmount,
			&out.ShippingAmount,
			&out.DiscountAmount,
			&out.TotalAmount,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.OrderNumber,
			&out.CustomerID,
			&out.Status,
			&out.PaymentStatus,
			&out.FulfillmentStatus,
			&out.Currency,
			&out.SubtotalAmount,
			&out.TaxAmount,
			&out.ShippingAmount,
			&out.DiscountAmount,
			&out.TotalAmount,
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

// GetOrders returns resources with high-perf native pool branch
func (s *BlueOmsRepository) GetOrders(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.OrderGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("o.id", "o.order_number", "o.customer_id", "o.status", "o.payment_status", "o.fulfillment_status", "o.currency", "o.subtotal_amount", "o.tax_amount", "o.shipping_amount", "o.discount_amount", "o.total_amount", "count(*) OVER() as total_count").From("orders o")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["order_number"]; ok && val != "" {
		qb = qb.Where("o.order_number"+likeExpr, val)
	}
	if val, ok := searchTerm["status"]; ok && val != "" {
		qb = qb.Where("o.status"+likeExpr, val)
	}
	if val, ok := searchTerm["payment_status"]; ok && val != "" {
		qb = qb.Where("o.payment_status"+likeExpr, val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.OrderGetItemPool.Get()
	defer models.OrderGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.OrderNumber, &item.CustomerID, &item.Status, &item.PaymentStatus, &item.FulfillmentStatus, &item.Currency, &item.SubtotalAmount, &item.TaxAmount, &item.ShippingAmount, &item.DiscountAmount, &item.TotalAmount,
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

		err := rows.Scan(&item.ID, &item.OrderNumber, &item.CustomerID, &item.Status, &item.PaymentStatus, &item.FulfillmentStatus, &item.Currency, &item.SubtotalAmount, &item.TaxAmount, &item.ShippingAmount, &item.DiscountAmount, &item.TotalAmount,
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

// Update modifies a Order by ID
func (s *BlueOmsRepository) UpdateOrder(ctx context.Context, id string, patch_order *models.OrderPatch, tx any, out *models.Order) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("orders")
	if patch_order.Status != nil {
		qb = qb.Set("status", *patch_order.Status)
	}
	if patch_order.PaymentStatus != nil {
		qb = qb.Set("payment_status", *patch_order.PaymentStatus)
	}
	if patch_order.FulfillmentStatus != nil {
		qb = qb.Set("fulfillment_status", *patch_order.FulfillmentStatus)
	}
	if patch_order.Currency != nil {
		qb = qb.Set("currency", *patch_order.Currency)
	}
	if patch_order.SubtotalAmount != nil {
		qb = qb.Set("subtotal_amount", *patch_order.SubtotalAmount)
	}
	if patch_order.TaxAmount != nil {
		qb = qb.Set("tax_amount", *patch_order.TaxAmount)
	}
	if patch_order.ShippingAmount != nil {
		qb = qb.Set("shipping_amount", *patch_order.ShippingAmount)
	}
	if patch_order.DiscountAmount != nil {
		qb = qb.Set("discount_amount", *patch_order.DiscountAmount)
	}
	if patch_order.TotalAmount != nil {
		qb = qb.Set("total_amount", *patch_order.TotalAmount)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.OrderNumber, &out.CustomerID, &out.Status, &out.PaymentStatus, &out.FulfillmentStatus, &out.Currency, &out.SubtotalAmount, &out.TaxAmount, &out.ShippingAmount, &out.DiscountAmount, &out.TotalAmount,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("order:" + id)
	}
	return err
}

// Delete removes a order by ID
func (s *BlueOmsRepository) DeleteOrder(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("orders").Where("id", id)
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
		s.Cache.Delete("order:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var orderInsertColumns = []string{"id", "order_number", "customer_id", "status", "payment_status", "fulfillment_status", "currency", "subtotal_amount", "tax_amount", "shipping_amount", "discount_amount", "total_amount"}

func (s *BlueOmsRepository) BatchCreateOrders(ctx context.Context, posted_orders []models.OrderPost, tx any) error {
	count := len(posted_orders)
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
			pgx.Identifier{"orders"},
			orderInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_orders[i]

				return []any{s.SnowFlake.GenerateShort(),
					p.OrderNumber,
					p.CustomerID,
					p.Status,
					p.PaymentStatus,
					p.FulfillmentStatus,
					p.Currency,
					p.SubtotalAmount,
					p.TaxAmount,
					p.ShippingAmount,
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
		p := &posted_orders[i]
		startIdx := len(flat)
		flat = append(flat, s.SnowFlake.GenerateShort())
		flat = append(flat, p.OrderNumber)
		flat = append(flat, p.CustomerID)
		flat = append(flat, p.Status)
		flat = append(flat, p.PaymentStatus)
		flat = append(flat, p.FulfillmentStatus)
		flat = append(flat, p.Currency)
		flat = append(flat, p.SubtotalAmount)
		flat = append(flat, p.TaxAmount)
		flat = append(flat, p.ShippingAmount)
		flat = append(flat, p.DiscountAmount)
		flat = append(flat, p.TotalAmount)
		rows[i] = flat[startIdx : startIdx+12]
	}

	qb.BatchInsert("orders", orderInsertColumns, rows...).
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
