package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to StockMovement
// ##########################################################

// 1. Add Relationship
func (s *BlueInventoryRepository) AddStockToStockMovement(ctx context.Context, stockID, stockmovementID string, tx any) error {
	sID, err := strconv.Atoi(stockID)
	if err != nil {
		return err
	}

	smID, err := strconv.Atoi(stockmovementID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("stock_movements").
		Set("stock_id", sID).
		Where("id = ?", smID)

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
func (s *BlueInventoryRepository) RemoveStockFromStockMovement(ctx context.Context, stockID, stockmovementID string, tx any) error {

	smID, err := strconv.Atoi(stockmovementID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("stock_movements").
		Set("stock_id", nil).
		Where("id = ?", smID)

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
func (s *BlueInventoryRepository) GetStockStockMovements(ctx context.Context, stockID string, pagination models.Pagination, out *[]models.StockMovementGet) (uint, error) {
	sID, err := strconv.Atoi(stockID)
	if err != nil {
		return 0, fmt.Errorf("invalid stock ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("sm.*", "count(*) OVER() as total_count").
		From("stock_movements sm").
		Where("sm.stock_id = ?", sID)

	qb.OrderBy("sm.id ASC").
		Limit(pagination.Size).
		Offset((pagination.Page - 1) * pagination.Size)

	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.StockMovementGetPool.Get()
	defer models.StockMovementGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.StockID, &item.MovementType, &item.Quantity, &item.ReferenceType, &item.ReferenceID,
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

			err := rows.Scan(&item.ID, &item.StockID, &item.ReferenceID, &item.MovementType, &item.Quantity, &item.ReferenceType,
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
func (s *BlueInventoryRepository) GetAllStockMovementsForStock(ctx context.Context, stockID string, out *[]models.StockMovementGet) error {
	sID, err := strconv.Atoi(stockID)
	if err != nil {
		return fmt.Errorf("invalid stock ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("sm.*").
		From("stock_movements sm").
		Where("sm.stock_id = ? ", sID).
		OrderBy("sm.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	item := models.StockMovementGetPool.Get()
	defer models.StockMovementGetPool.Put(item)

	finalitems := (*out)[:0]
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.StockID, &item.ReferenceID, &item.MovementType, &item.Quantity, &item.ReferenceType,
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

			err := rows.Scan(&item.ID, &item.StockID, &item.ReferenceID, &item.MovementType, &item.Quantity, &item.ReferenceType,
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
func (s *BlueInventoryRepository) GetAllStockMovementsstockDoesNotHave(ctx context.Context, stockID string, out *[]models.StockMovementGet) error {
	sID, err := strconv.Atoi(stockID)
	if err != nil {
		return fmt.Errorf("invalid stock ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("sm.*").
		From("stock_movements sm").
		Where("(sm.stock_id IS NULL OR sm.stock_id <> ?)", sID).
		OrderBy("sm.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	finalitems := (*out)[:0]

	item := models.StockMovementGetPool.Get()
	defer models.StockMovementGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.StockID, &item.ReferenceID, &item.MovementType, &item.Quantity, &item.ReferenceType,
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

			err := rows.Scan(&item.ID, &item.StockID, &item.ReferenceID, &item.MovementType, &item.Quantity, &item.ReferenceType,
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
