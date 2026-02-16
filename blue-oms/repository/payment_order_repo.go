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
// ##########  Relationship Services to Order
// ##########################################################

// 1. Add Relationship
func (s *BlueOmsRepository) AddPaymentToOrder(ctx context.Context, paymentID, orderID string, tx any) error {
	pID, err := strconv.Atoi(paymentID)
	if err != nil {
		return err
	}

	oID, err := strconv.Atoi(orderID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("orders").
		Set("payment_id", pID).
		Where("id = ?", oID)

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
func (s *BlueOmsRepository) RemovePaymentFromOrder(ctx context.Context, paymentID, orderID string, tx any) error {

	oID, err := strconv.Atoi(orderID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("orders").
		Set("payment_id", nil).
		Where("id = ?", oID)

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
func (s *BlueOmsRepository) GetPaymentOrders(ctx context.Context, paymentID string, pagination models.Pagination, out *[]models.OrderGet) (uint, error) {
	pID, err := strconv.Atoi(paymentID)
	if err != nil {
		return 0, fmt.Errorf("invalid payment ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("o.*", "count(*) OVER() as total_count").
		From("orders o").
		Where("o.payment_id = ?", pID)

	qb.OrderBy("o.id ASC").
		Limit(pagination.Size).
		Offset((pagination.Page - 1) * pagination.Size)

	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.OrderGetPool.Get()
	defer models.OrderGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.OrderNumber, &item.CustomerID, &item.Status, &item.PaymentStatus, &item.FulfillmentStatus, &item.Currency, &item.SubtotalAmount, &item.TaxAmount, &item.ShippingAmount, &item.DiscountAmount, &item.TotalAmount,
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

			err := rows.Scan(&item.ID, &item.OrderNumber, &item.CustomerID, &item.Status, &item.PaymentStatus, &item.FulfillmentStatus, &item.Currency, &item.SubtotalAmount, &item.TaxAmount, &item.ShippingAmount, &item.DiscountAmount, &item.TotalAmount,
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
func (s *BlueOmsRepository) GetAllOrdersForPayment(ctx context.Context, paymentID string, out *[]models.OrderGet) error {
	pID, err := strconv.Atoi(paymentID)
	if err != nil {
		return fmt.Errorf("invalid payment ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("o.*").
		From("orders o").
		Where("o.payment_id = ? ", pID).
		OrderBy("o.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	item := models.OrderGetPool.Get()
	defer models.OrderGetPool.Put(item)

	finalitems := (*out)[:0]
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.OrderNumber, &item.CustomerID, &item.Status, &item.PaymentStatus, &item.FulfillmentStatus, &item.Currency, &item.SubtotalAmount, &item.TaxAmount, &item.ShippingAmount, &item.DiscountAmount, &item.TotalAmount,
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

			err := rows.Scan(&item.ID, &item.OrderNumber, &item.CustomerID, &item.Status, &item.PaymentStatus, &item.FulfillmentStatus, &item.Currency, &item.SubtotalAmount, &item.TaxAmount, &item.ShippingAmount, &item.DiscountAmount, &item.TotalAmount,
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
func (s *BlueOmsRepository) GetAllOrderspaymentDoesNotHave(ctx context.Context, paymentID string, out *[]models.OrderGet) error {
	pID, err := strconv.Atoi(paymentID)
	if err != nil {
		return fmt.Errorf("invalid payment ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("o.*").
		From("orders o").
		Where("(o.payment_id IS NULL OR o.payment_id <> ?)", pID).
		OrderBy("o.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	finalitems := (*out)[:0]

	item := models.OrderGetPool.Get()
	defer models.OrderGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.OrderNumber, &item.CustomerID, &item.Status, &item.PaymentStatus, &item.FulfillmentStatus, &item.Currency, &item.SubtotalAmount, &item.TaxAmount, &item.ShippingAmount, &item.DiscountAmount, &item.TotalAmount,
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

			err := rows.Scan(&item.ID, &item.OrderNumber, &item.CustomerID, &item.Status, &item.PaymentStatus, &item.FulfillmentStatus, &item.Currency, &item.SubtotalAmount, &item.TaxAmount, &item.ShippingAmount, &item.DiscountAmount, &item.TotalAmount,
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
