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

// Create inserts a new payment
func (s *BlueOmsRepository) CreatePayment(ctx context.Context, posted_payment *models.PaymentPost, tx any, out *models.Payment) error {
	newID := s.SnowFlake.GenerateShort()
	if newID <= 0 {
		return fmt.Errorf("invalid Snowflake ID generated: %d", newID)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("payments").Columns("id", "order_id", "provider", "provider_payment_id", "amount", "status").Values(newID, posted_payment.OrderID, posted_payment.Provider, posted_payment.ProviderPaymentID, posted_payment.Amount, posted_payment.Status)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.Payment
	err = row.Scan(&item.ID, &item.OrderID, &item.Provider, &item.ProviderPaymentID, &item.Amount, &item.Status,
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

// GetOne fetches a payment by ID
func (s *BlueOmsRepository) GetOnePayment(ctx context.Context, id string, out *models.Payment) error {
	cacheKey := "payment:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Payment))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("payments").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.OrderID, &out.Provider, &out.ProviderPaymentID, &out.Amount, &out.Status,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.OrderID, &out.Provider, &out.ProviderPaymentID, &out.Amount, &out.Status,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetPaymentByProvider_payment_id fetches a payment by provider_payment_id
func (s *BlueOmsRepository) GetPaymentByProvider_payment_id(ctx context.Context, provider_payment_id string, out *models.Payment) error {
	// checking Cache if it exists
	cacheKey := "payment:" + provider_payment_id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Payment))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("p.*").
		From("payments p").
		Where("p.provider_payment_id= ?", provider_payment_id)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.OrderID,
			&out.Provider,
			&out.ProviderPaymentID,
			&out.Amount,
			&out.Status,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.OrderID,
			&out.Provider,
			&out.ProviderPaymentID,
			&out.Amount,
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

// GetPayments returns resources with high-perf native pool branch
func (s *BlueOmsRepository) GetPayments(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.PaymentGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("p.id", "p.order_id", "p.provider", "p.provider_payment_id", "p.amount", "p.status", "count(*) OVER() as total_count").From("payments p")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["order_id"]; ok && val != "" {
		qb = qb.Where("p.order_id"+likeExpr, val)
	}
	if val, ok := searchTerm["provider"]; ok && val != "" {
		qb = qb.Where("p.provider"+likeExpr, val)
	}
	if val, ok := searchTerm["status"]; ok && val != "" {
		qb = qb.Where("p.status"+likeExpr, val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.PaymentGetItemPool.Get()
	defer models.PaymentGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.OrderID, &item.Provider, &item.ProviderPaymentID, &item.Amount, &item.Status,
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

		err := rows.Scan(&item.ID, &item.OrderID, &item.Provider, &item.ProviderPaymentID, &item.Amount, &item.Status,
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

// Update modifies a Payment by ID
func (s *BlueOmsRepository) UpdatePayment(ctx context.Context, id string, patch_payment *models.PaymentPatch, tx any, out *models.Payment) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("payments")
	if patch_payment.Provider != nil {
		qb = qb.Set("provider", *patch_payment.Provider)
	}
	if patch_payment.Amount != nil {
		qb = qb.Set("amount", *patch_payment.Amount)
	}
	if patch_payment.Status != nil {
		qb = qb.Set("status", *patch_payment.Status)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.OrderID, &out.Provider, &out.ProviderPaymentID, &out.Amount, &out.Status,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("payment:" + id)
	}
	return err
}

// Delete removes a payment by ID
func (s *BlueOmsRepository) DeletePayment(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("payments").Where("id", id)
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
		s.Cache.Delete("payment:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var paymentInsertColumns = []string{"id", "order_id", "provider", "provider_payment_id", "amount", "status"}

func (s *BlueOmsRepository) BatchCreatePayments(ctx context.Context, posted_payments []models.PaymentPost, tx any) error {
	count := len(posted_payments)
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
			pgx.Identifier{"payments"},
			paymentInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_payments[i]

				return []any{s.SnowFlake.GenerateShort(),
					p.OrderID,
					p.Provider,
					p.ProviderPaymentID,
					p.Amount,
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
		p := &posted_payments[i]
		startIdx := len(flat)
		flat = append(flat, s.SnowFlake.GenerateShort())
		flat = append(flat, p.OrderID)
		flat = append(flat, p.Provider)
		flat = append(flat, p.ProviderPaymentID)
		flat = append(flat, p.Amount)
		flat = append(flat, p.Status)
		rows[i] = flat[startIdx : startIdx+6]
	}

	qb.BatchInsert("payments", paymentInsertColumns, rows...).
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
