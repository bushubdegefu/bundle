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

// Create inserts a new refund
func (s *BlueOmsRepository) CreateRefund(ctx context.Context, posted_refund *models.RefundPost, tx any, out *models.Refund) error {
	newID := s.SnowFlake.GenerateShort()
	if newID <= 0 {
		return fmt.Errorf("invalid Snowflake ID generated: %d", newID)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("refunds").Columns("id", "order_id", "payment_id", "amount", "reason", "status").Values(newID, posted_refund.OrderID, posted_refund.PaymentID, posted_refund.Amount, posted_refund.Reason, posted_refund.Status)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.Refund
	err = row.Scan(&item.ID, &item.OrderID, &item.PaymentID, &item.Amount, &item.Reason, &item.Status,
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

// GetOne fetches a refund by ID
func (s *BlueOmsRepository) GetOneRefund(ctx context.Context, id string, out *models.Refund) error {
	cacheKey := "refund:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Refund))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("refunds").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.OrderID, &out.PaymentID, &out.Amount, &out.Reason, &out.Status,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.OrderID, &out.PaymentID, &out.Amount, &out.Reason, &out.Status,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetRefunds returns resources with high-perf native pool branch
func (s *BlueOmsRepository) GetRefunds(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.RefundGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("r.id", "r.order_id", "r.payment_id", "r.amount", "r.reason", "r.status", "count(*) OVER() as total_count").From("refunds r")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["order_id"]; ok && val != "" {
		qb = qb.Where("r.order_id"+likeExpr, val)
	}
	if val, ok := searchTerm["status"]; ok && val != "" {
		qb = qb.Where("r.status"+likeExpr, val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.RefundGetItemPool.Get()
	defer models.RefundGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.OrderID, &item.PaymentID, &item.Amount, &item.Reason, &item.Status,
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

		err := rows.Scan(&item.ID, &item.OrderID, &item.PaymentID, &item.Amount, &item.Reason, &item.Status,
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

// Update modifies a Refund by ID
func (s *BlueOmsRepository) UpdateRefund(ctx context.Context, id string, patch_refund *models.RefundPatch, tx any, out *models.Refund) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("refunds")
	if patch_refund.PaymentID != nil {
		qb = qb.Set("payment_id", *patch_refund.PaymentID)
	}
	if patch_refund.Amount != nil {
		qb = qb.Set("amount", *patch_refund.Amount)
	}
	if patch_refund.Reason != nil {
		qb = qb.Set("reason", *patch_refund.Reason)
	}
	if patch_refund.Status != nil {
		qb = qb.Set("status", *patch_refund.Status)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.OrderID, &out.PaymentID, &out.Amount, &out.Reason, &out.Status,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("refund:" + id)
	}
	return err
}

// Delete removes a refund by ID
func (s *BlueOmsRepository) DeleteRefund(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("refunds").Where("id", id)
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
		s.Cache.Delete("refund:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var refundInsertColumns = []string{"id", "order_id", "payment_id", "amount", "reason", "status"}

func (s *BlueOmsRepository) BatchCreateRefunds(ctx context.Context, posted_refunds []models.RefundPost, tx any) error {
	count := len(posted_refunds)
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
			pgx.Identifier{"refunds"},
			refundInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_refunds[i]

				return []any{s.SnowFlake.GenerateShort(),
					p.OrderID,
					p.PaymentID,
					p.Amount,
					p.Reason,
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
		p := &posted_refunds[i]
		startIdx := len(flat)
		flat = append(flat, s.SnowFlake.GenerateShort())
		flat = append(flat, p.OrderID)
		flat = append(flat, p.PaymentID)
		flat = append(flat, p.Amount)
		flat = append(flat, p.Reason)
		flat = append(flat, p.Status)
		rows[i] = flat[startIdx : startIdx+6]
	}

	qb.BatchInsert("refunds", refundInsertColumns, rows...).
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
