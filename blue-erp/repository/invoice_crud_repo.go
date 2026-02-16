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

// Create inserts a new invoice
func (s *BlueErpRepository) CreateInvoice(ctx context.Context, posted_invoice *models.InvoicePost, tx any, out *models.Invoice) error {
	newID := s.SnowFlake.GenerateShort()
	if newID <= 0 {
		return fmt.Errorf("invalid Snowflake ID generated: %d", newID)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("invoices").Columns("id", "invoice_number", "customer_id", "total_amount", "status").Values(newID, posted_invoice.InvoiceNumber, posted_invoice.CustomerID, posted_invoice.TotalAmount, posted_invoice.Status)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.Invoice
	err = row.Scan(&item.ID, &item.InvoiceNumber, &item.CustomerID, &item.TotalAmount, &item.Status,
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

// GetOne fetches a invoice by ID
func (s *BlueErpRepository) GetOneInvoice(ctx context.Context, id string, out *models.Invoice) error {
	cacheKey := "invoice:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Invoice))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("invoices").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.InvoiceNumber, &out.CustomerID, &out.TotalAmount, &out.Status,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.InvoiceNumber, &out.CustomerID, &out.TotalAmount, &out.Status,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetInvoiceByInvoice_number fetches a invoice by invoice_number
func (s *BlueErpRepository) GetInvoiceByInvoice_number(ctx context.Context, invoice_number string, out *models.Invoice) error {
	// checking Cache if it exists
	cacheKey := "invoice:" + invoice_number
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Invoice))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("i.*").
		From("invoices i").
		Where("i.invoice_number= ?", invoice_number)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.InvoiceNumber,
			&out.CustomerID,
			&out.TotalAmount,
			&out.Status,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.InvoiceNumber,
			&out.CustomerID,
			&out.TotalAmount,
			&out.Status,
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

// GetInvoices returns resources with high-perf native pool branch
func (s *BlueErpRepository) GetInvoices(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.InvoiceGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("i.id", "i.invoice_number", "i.customer_id", "i.total_amount", "i.status", "count(*) OVER() as total_count").From("invoices i")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["invoice_number"]; ok && val != "" {
		qb = qb.Where("i.invoice_number"+likeExpr, val)
	}
	if val, ok := searchTerm["status"]; ok && val != "" {
		qb = qb.Where("i.status"+likeExpr, val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.InvoiceGetItemPool.Get()
	defer models.InvoiceGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.InvoiceNumber, &item.CustomerID, &item.TotalAmount, &item.Status,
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

		err := rows.Scan(&item.ID, &item.InvoiceNumber, &item.CustomerID, &item.TotalAmount, &item.Status,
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

// Update modifies a Invoice by ID
func (s *BlueErpRepository) UpdateInvoice(ctx context.Context, id string, patch_invoice *models.InvoicePatch, tx any, out *models.Invoice) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("invoices")
	if patch_invoice.TotalAmount != nil {
		qb = qb.Set("total_amount", *patch_invoice.TotalAmount)
	}
	if patch_invoice.Status != nil {
		qb = qb.Set("status", *patch_invoice.Status)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.InvoiceNumber, &out.CustomerID, &out.TotalAmount, &out.Status,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("invoice:" + id)
	}
	return err
}

// Delete removes a invoice by ID
func (s *BlueErpRepository) DeleteInvoice(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("invoices").Where("id", id)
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
		s.Cache.Delete("invoice:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var invoiceInsertColumns = []string{"id", "invoice_number", "customer_id", "total_amount", "status"}

func (s *BlueErpRepository) BatchCreateInvoices(ctx context.Context, posted_invoices []models.InvoicePost, tx any) error {
	count := len(posted_invoices)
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
			pgx.Identifier{"invoices"},
			invoiceInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_invoices[i]

				return []any{s.SnowFlake.GenerateShort(),
					p.InvoiceNumber,
					p.CustomerID,
					p.TotalAmount,
					p.Status,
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
		p := &posted_invoices[i]
		startIdx := len(flat)
		flat = append(flat, s.SnowFlake.GenerateShort())
		flat = append(flat, p.InvoiceNumber)
		flat = append(flat, p.CustomerID)
		flat = append(flat, p.TotalAmount)
		flat = append(flat, p.Status)
		rows[i] = flat[startIdx : startIdx+5]
	}

	qb.BatchInsert("invoices", invoiceInsertColumns, rows...).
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
