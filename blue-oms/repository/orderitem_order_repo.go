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
func (s *BlueOmsRepository) AddOrderItemToOrder(ctx context.Context, orderitemID, orderID string, tx any) error {
	oiID, err := strconv.Atoi(orderitemID)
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
		Set("orderitem_id", oiID).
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
func (s *BlueOmsRepository) RemoveOrderItemFromOrder(ctx context.Context, orderitemID, orderID string, tx any) error {

	oID, err := strconv.Atoi(orderID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("orders").
		Set("orderitem_id", nil).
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
func (s *BlueOmsRepository) GetOrderItemOrders(ctx context.Context, orderitemID string, pagination models.Pagination, out *[]models.OrderGet) (uint, error) {
	oiID, err := strconv.Atoi(orderitemID)
	if err != nil {
		return 0, fmt.Errorf("invalid orderitem ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("o.*", "count(*) OVER() as total_count").
		From("orders o").
		Where("o.orderitem_id = ?", oiID)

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
func (s *BlueOmsRepository) GetAllOrdersForOrderItem(ctx context.Context, orderitemID string, out *[]models.OrderGet) error {
	oiID, err := strconv.Atoi(orderitemID)
	if err != nil {
		return fmt.Errorf("invalid orderitem ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("o.*").
		From("orders o").
		Where("o.orderitem_id = ? ", oiID).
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
func (s *BlueOmsRepository) GetAllOrdersorderitemDoesNotHave(ctx context.Context, orderitemID string, out *[]models.OrderGet) error {
	oiID, err := strconv.Atoi(orderitemID)
	if err != nil {
		return fmt.Errorf("invalid orderitem ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("o.*").
		From("orders o").
		Where("(o.orderitem_id IS NULL OR o.orderitem_id <> ?)", oiID).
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
