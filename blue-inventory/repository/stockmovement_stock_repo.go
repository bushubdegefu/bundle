package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/jackc/pgx/v5"
	"strconv"
)

// ##########################################################
// ##########  Relationship Services to Stock
// ##########################################################

// 1. Add Relationship
func (s *BlueInventoryRepository) AddStockMovementToStock(ctx context.Context, stockmovementID, stockID string, tx any) error {
	smID, err := strconv.Atoi(stockmovementID)
	if err != nil {
		return err
	}

	sID, err := strconv.Atoi(stockID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("stocks").
		Set("stockmovement_id", smID).
		Where("id = ?", sID)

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
func (s *BlueInventoryRepository) RemoveStockMovementFromStock(ctx context.Context, stockmovementID, stockID string, tx any) error {

	sID, err := strconv.Atoi(stockID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("stocks").
		Set("stockmovement_id", nil).
		Where("id = ?", sID)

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
func (s *BlueInventoryRepository) GetStockMovementStocks(ctx context.Context, stockmovementID string, pagination models.Pagination, out *[]models.StockGet) (uint, error) {
	smID, err := strconv.Atoi(stockmovementID)
	if err != nil {
		return 0, fmt.Errorf("invalid stockmovement ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("s.*", "count(*) OVER() as total_count").
		From("stocks s").
		Where("s.stockmovement_id = ?", smID)

	qb.OrderBy("s.id ASC").
		Limit(pagination.Size).
		Offset((pagination.Page - 1) * pagination.Size)

	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.StockGetPool.Get()
	defer models.StockGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.ProductID, &item.WarehouseID, &item.AvailableQuantity, &item.ReservedQuantity,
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

			err := rows.Scan(&item.ID, &item.ProductID, &item.WarehouseID, &item.AvailableQuantity, &item.ReservedQuantity,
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
func (s *BlueInventoryRepository) GetAllStocksForStockMovement(ctx context.Context, stockmovementID string, out *[]models.StockGet) error {
	smID, err := strconv.Atoi(stockmovementID)
	if err != nil {
		return fmt.Errorf("invalid stockmovement ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("s.*").
		From("stocks s").
		Where("s.stockmovement_id = ? ", smID).
		OrderBy("s.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	item := models.StockGetPool.Get()
	defer models.StockGetPool.Put(item)

	finalitems := (*out)[:0]
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.ProductID, &item.WarehouseID, &item.AvailableQuantity, &item.ReservedQuantity,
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

			err := rows.Scan(&item.ID, &item.ProductID, &item.WarehouseID, &item.AvailableQuantity, &item.ReservedQuantity,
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
func (s *BlueInventoryRepository) GetAllStocksstockmovementDoesNotHave(ctx context.Context, stockmovementID string, out *[]models.StockGet) error {
	smID, err := strconv.Atoi(stockmovementID)
	if err != nil {
		return fmt.Errorf("invalid stockmovement ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("s.*").
		From("stocks s").
		Where("(s.stockmovement_id IS NULL OR s.stockmovement_id <> ?)", smID).
		OrderBy("s.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	finalitems := (*out)[:0]

	item := models.StockGetPool.Get()
	defer models.StockGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.ProductID, &item.WarehouseID, &item.AvailableQuantity, &item.ReservedQuantity,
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

			err := rows.Scan(&item.ID, &item.ProductID, &item.WarehouseID, &item.AvailableQuantity, &item.ReservedQuantity,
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
