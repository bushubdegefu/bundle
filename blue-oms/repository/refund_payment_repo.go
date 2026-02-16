package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-oms/models"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/jackc/pgx/v5"
	"strconv"
)

// ##########################################################
// ##########  Relationship Services to Payment
// ##########################################################

// 1. Add Relationship
func (s *BlueOmsRepository) AddRefundToPayment(ctx context.Context, refundID, paymentID string, tx any) error {
	rID, err := strconv.Atoi(refundID)
	if err != nil {
		return err
	}

	pID, err := strconv.Atoi(paymentID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("payments").
		Set("refund_id", rID).
		Where("id = ?", pID)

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
		if s.NativePool != nil {
			_, err = s.NativePool.Exec(ctx, query, args...)
		} else {
			_, err = s.SQLC.ExecContext(ctx, query, args...)
		}
	}
	return err
}

// 2. Remove Relationship
func (s *BlueOmsRepository) RemoveRefundFromPayment(ctx context.Context, refundID, paymentID string, tx any) error {

	pID, err := strconv.Atoi(paymentID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("payments").
		Set("refund_id", nil).
		Where("id = ?", pID)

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
		if s.NativePool != nil {
			_, err = s.NativePool.Exec(ctx, query, args...)
		} else {
			_, err = s.SQLC.ExecContext(ctx, query, args...)
		}
	}
	return err
}

// 3. Get Relationship (Paginated)
func (s *BlueOmsRepository) GetRefundPayments(ctx context.Context, refundID string, pagination models.Pagination, out *[]models.PaymentGet) (uint, error) {
	rID, err := strconv.Atoi(refundID)
	if err != nil {
		return 0, fmt.Errorf("invalid refund ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("p.*", "count(*) OVER() as total_count").
		From("payments p").
		Where("p.refund_id = ?", rID)

	qb.OrderBy("p.id ASC").
		Limit(pagination.Size).
		Offset((pagination.Page - 1) * pagination.Size)

	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.PaymentGetPool.Get()
	defer models.PaymentGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.OrderID, &item.Provider, &item.ProviderPaymentID, &item.Amount, &item.Status,
				&item.UpdatedAt, &item.CreatedAt, &totalCount,
			)
			finalitems = append(finalitems, *item)
			if err != nil {
				item.Reset()
				return 0, err
			}
			item.Reset()
		}
	} else {
		rows, err := s.SQLC.QueryContext(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.OrderID, &item.Provider, &item.ProviderPaymentID, &item.Amount, &item.Status,
				&item.UpdatedAt, &item.CreatedAt, &totalCount,
			)
			finalitems = append(finalitems, *item)
			if err != nil {
				item.Reset()
				return 0, err
			}
			item.Reset()
		}
	}

	*out = finalitems
	return uint(totalCount), nil
}

// 4. Get All (No Pagination)
func (s *BlueOmsRepository) GetAllPaymentsForRefund(ctx context.Context, refundID string, out *[]models.PaymentGet) error {
	rID, err := strconv.Atoi(refundID)
	if err != nil {
		return fmt.Errorf("invalid refund ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("p.*").
		From("payments p").
		Where("p.refund_id = ? ", rID).
		OrderBy("p.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	item := models.PaymentGetPool.Get()
	defer models.PaymentGetPool.Put(item)

	finalitems := (*out)[:0]
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.OrderID, &item.Provider, &item.ProviderPaymentID, &item.Amount, &item.Status,
				&item.UpdatedAt, &item.CreatedAt,
			)
			finalitems = append(finalitems, *item)
			if err != nil {
				item.Reset()
				return err
			}
			item.Reset()
		}
	} else {
		rows, err := s.SQLC.QueryContext(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.OrderID, &item.Provider, &item.ProviderPaymentID, &item.Amount, &item.Status,
				&item.UpdatedAt, &item.CreatedAt,
			)
			finalitems = append(finalitems, *item)
			if err != nil {
				item.Reset()
				return err
			}
			item.Reset()
		}
	}
	*out = finalitems
	return nil
}

// 5. Get Missing Relationships
func (s *BlueOmsRepository) GetAllPaymentsrefundDoesNotHave(ctx context.Context, refundID string, out *[]models.PaymentGet) error {
	rID, err := strconv.Atoi(refundID)
	if err != nil {
		return fmt.Errorf("invalid refund ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("p.*").
		From("payments p").
		Where("(p.refund_id IS NULL OR p.refund_id <> ?)", rID).
		OrderBy("p.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	finalitems := (*out)[:0]

	item := models.PaymentGetPool.Get()
	defer models.PaymentGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.OrderID, &item.Provider, &item.ProviderPaymentID, &item.Amount, &item.Status,
				&item.UpdatedAt, &item.CreatedAt,
			)

			finalitems = append(finalitems, *item)
			if err != nil {
				item.Reset()
				return err
			}
			item.Reset()
		}
	} else {
		rows, err := s.SQLC.QueryContext(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.OrderID, &item.Provider, &item.ProviderPaymentID, &item.Amount, &item.Status,
				&item.UpdatedAt, &item.CreatedAt,
			)
			finalitems = append(finalitems, *item)
			if err != nil {
				item.Reset()
				return err
			}
			item.Reset()
		}
	}
	*out = finalitems
	return nil
}
