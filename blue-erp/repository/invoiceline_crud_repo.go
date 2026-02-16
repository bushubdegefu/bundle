package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new invoiceline
func (s *BlueErpRepository) CreateInvoiceLine(ctx context.Context, posted_invoiceline *models.InvoiceLinePost, tx any, out *models.InvoiceLine) error {
	newID := s.SnowFlake.GenerateShort()
	if newID <= 0 {
		return fmt.Errorf("invalid Snowflake ID generated: %d", newID)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("invoice_lines").Columns("id", "invoice_id", "description", "quantity", "unit_price").Values(newID, posted_invoiceline.InvoiceID, posted_invoiceline.Description, posted_invoiceline.Quantity, posted_invoiceline.UnitPrice)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.InvoiceLine
	err = row.Scan(&item.ID, &item.InvoiceID, &item.Description, &item.Quantity, &item.UnitPrice,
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

// GetOne fetches a invoiceline by ID
func (s *BlueErpRepository) GetOneInvoiceLine(ctx context.Context, id string, out *models.InvoiceLine) error {
	cacheKey := "invoiceline:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.InvoiceLine))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("invoice_lines").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.InvoiceID, &out.Description, &out.Quantity, &out.UnitPrice,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.InvoiceID, &out.Description, &out.Quantity, &out.UnitPrice,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetInvoiceLines returns resources with high-perf native pool branch
func (s *BlueErpRepository) GetInvoiceLines(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.InvoiceLineGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("il.id", "il.invoice_id", "il.description", "il.quantity", "il.unit_price", "count(*) OVER() as total_count").From("invoice_lines il")

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.InvoiceLineGetItemPool.Get()
	defer models.InvoiceLineGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.InvoiceID, &item.Description, &item.Quantity, &item.UnitPrice,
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

		err := rows.Scan(&item.ID, &item.InvoiceID, &item.Description, &item.Quantity, &item.UnitPrice,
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

// Update modifies a InvoiceLine by ID
func (s *BlueErpRepository) UpdateInvoiceLine(ctx context.Context, id string, patch_invoiceline *models.InvoiceLinePatch, tx any, out *models.InvoiceLine) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("invoice_lines")
	if patch_invoiceline.InvoiceID != nil {
		qb = qb.Set("invoice_id", *patch_invoiceline.InvoiceID)
	}
	if patch_invoiceline.Description != nil {
		qb = qb.Set("description", *patch_invoiceline.Description)
	}
	if patch_invoiceline.Quantity != nil {
		qb = qb.Set("quantity", *patch_invoiceline.Quantity)
	}
	if patch_invoiceline.UnitPrice != nil {
		qb = qb.Set("unit_price", *patch_invoiceline.UnitPrice)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.InvoiceID, &out.Description, &out.Quantity, &out.UnitPrice,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("invoiceline:" + id)
	}
	return err
}

// Delete removes a invoiceline by ID
func (s *BlueErpRepository) DeleteInvoiceLine(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("invoice_lines").Where("id", id)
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
		s.Cache.Delete("invoiceline:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var invoicelineInsertColumns = []string{"id", "invoice_id", "description", "quantity", "unit_price"}

func (s *BlueErpRepository) BatchCreateInvoiceLines(ctx context.Context, posted_invoicelines []models.InvoiceLinePost, tx any) error {
	count := len(posted_invoicelines)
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
			pgx.Identifier{"invoice_lines"},
			invoicelineInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_invoicelines[i]

				return []any{s.SnowFlake.GenerateShort(),
					p.InvoiceID,
					p.Description,
					p.Quantity,
					p.UnitPrice,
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
		p := &posted_invoicelines[i]
		startIdx := len(flat)
		flat = append(flat, s.SnowFlake.GenerateShort())
		flat = append(flat, p.InvoiceID)
		flat = append(flat, p.Description)
		flat = append(flat, p.Quantity)
		flat = append(flat, p.UnitPrice)
		rows[i] = flat[startIdx : startIdx+5]
	}

	qb.BatchInsert("invoice_lines", invoicelineInsertColumns, rows...).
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
