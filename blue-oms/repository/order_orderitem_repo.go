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
// ##########  Relationship Services to OrderItem
// ##########################################################

// 1. Add Relationship
func (s *BlueOmsRepository) AddOrderToOrderItem(ctx context.Context, orderID, orderitemID string, tx any) error {
	oID, err := strconv.Atoi(orderID)
	if err != nil {
		return err
	}

	oiID, err := strconv.Atoi(orderitemID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("order_items").
		Set("order_id", oID).
		Where("id = ?", oiID)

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
func (s *BlueOmsRepository) RemoveOrderFromOrderItem(ctx context.Context, orderID, orderitemID string, tx any) error {

	oiID, err := strconv.Atoi(orderitemID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("order_items").
		Set("order_id", nil).
		Where("id = ?", oiID)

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
func (s *BlueOmsRepository) GetOrderOrderItems(ctx context.Context, orderID string, pagination models.Pagination, out *[]models.OrderItemGet) (uint, error) {
	oID, err := strconv.Atoi(orderID)
	if err != nil {
		return 0, fmt.Errorf("invalid order ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("oi.*", "count(*) OVER() as total_count").
		From("order_items oi").
		Where("oi.order_id = ?", oID)

	qb.OrderBy("oi.id ASC").
		Limit(pagination.Size).
		Offset((pagination.Page - 1) * pagination.Size)

	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.OrderItemGetPool.Get()
	defer models.OrderItemGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.SKU, &item.NameSnapshot, &item.Quantity, &item.UnitPrice, &item.TaxAmount, &item.DiscountAmount, &item.TotalAmount,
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

			err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.SKU, &item.NameSnapshot, &item.Quantity, &item.UnitPrice, &item.TaxAmount, &item.DiscountAmount, &item.TotalAmount,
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
func (s *BlueOmsRepository) GetAllOrderItemsForOrder(ctx context.Context, orderID string, out *[]models.OrderItemGet) error {
	oID, err := strconv.Atoi(orderID)
	if err != nil {
		return fmt.Errorf("invalid order ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("oi.*").
		From("order_items oi").
		Where("oi.order_id = ? ", oID).
		OrderBy("oi.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	item := models.OrderItemGetPool.Get()
	defer models.OrderItemGetPool.Put(item)

	finalitems := (*out)[:0]
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.SKU, &item.NameSnapshot, &item.Quantity, &item.UnitPrice, &item.TaxAmount, &item.DiscountAmount, &item.TotalAmount,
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

			err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.SKU, &item.NameSnapshot, &item.Quantity, &item.UnitPrice, &item.TaxAmount, &item.DiscountAmount, &item.TotalAmount,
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
func (s *BlueOmsRepository) GetAllOrderItemsorderDoesNotHave(ctx context.Context, orderID string, out *[]models.OrderItemGet) error {
	oID, err := strconv.Atoi(orderID)
	if err != nil {
		return fmt.Errorf("invalid order ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("oi.*").
		From("order_items oi").
		Where("(oi.order_id IS NULL OR oi.order_id <> ?)", oID).
		OrderBy("oi.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	finalitems := (*out)[:0]

	item := models.OrderItemGetPool.Get()
	defer models.OrderItemGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.SKU, &item.NameSnapshot, &item.Quantity, &item.UnitPrice, &item.TaxAmount, &item.DiscountAmount, &item.TotalAmount,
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

			err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.SKU, &item.NameSnapshot, &item.Quantity, &item.UnitPrice, &item.TaxAmount, &item.DiscountAmount, &item.TotalAmount,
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
