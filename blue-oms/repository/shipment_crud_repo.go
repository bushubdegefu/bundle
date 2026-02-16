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

// Create inserts a new shipment
func (s *BlueOmsRepository) CreateShipment(ctx context.Context, posted_shipment *models.ShipmentPost, tx any, out *models.Shipment) error {
	newID := s.SnowFlake.GenerateShort()
	if newID <= 0 {
		return fmt.Errorf("invalid Snowflake ID generated: %d", newID)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("shipments").Columns("id", "order_id", "warehouse_id", "carrier", "tracking_number", "status").Values(newID, posted_shipment.OrderID, posted_shipment.WarehouseID, posted_shipment.Carrier, posted_shipment.TrackingNumber, posted_shipment.Status)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.Shipment
	err = row.Scan(&item.ID, &item.OrderID, &item.WarehouseID, &item.Carrier, &item.TrackingNumber, &item.Status,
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

// GetOne fetches a shipment by ID
func (s *BlueOmsRepository) GetOneShipment(ctx context.Context, id string, out *models.Shipment) error {
	cacheKey := "shipment:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Shipment))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("shipments").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.OrderID, &out.WarehouseID, &out.Carrier, &out.TrackingNumber, &out.Status,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.OrderID, &out.WarehouseID, &out.Carrier, &out.TrackingNumber, &out.Status,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetShipmentByTracking_number fetches a shipment by tracking_number
func (s *BlueOmsRepository) GetShipmentByTracking_number(ctx context.Context, tracking_number string, out *models.Shipment) error {
	// checking Cache if it exists
	cacheKey := "shipment:" + tracking_number
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Shipment))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("s.*").
		From("shipments s").
		Where("s.tracking_number= ?", tracking_number)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.OrderID,
			&out.WarehouseID,
			&out.Carrier,
			&out.TrackingNumber,
			&out.Status,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.OrderID,
			&out.WarehouseID,
			&out.Carrier,
			&out.TrackingNumber,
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

// GetShipments returns resources with high-perf native pool branch
func (s *BlueOmsRepository) GetShipments(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.ShipmentGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("s.id", "s.order_id", "s.warehouse_id", "s.carrier", "s.tracking_number", "s.status", "count(*) OVER() as total_count").From("shipments s")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["order_id"]; ok && val != "" {
		qb = qb.Where("s.order_id"+likeExpr, val)
	}
	if val, ok := searchTerm["tracking_number"]; ok && val != "" {
		qb = qb.Where("s.tracking_number"+likeExpr, val)
	}
	if val, ok := searchTerm["status"]; ok && val != "" {
		qb = qb.Where("s.status"+likeExpr, val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.ShipmentGetItemPool.Get()
	defer models.ShipmentGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.OrderID, &item.WarehouseID, &item.Carrier, &item.TrackingNumber, &item.Status,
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

		err := rows.Scan(&item.ID, &item.OrderID, &item.WarehouseID, &item.Carrier, &item.TrackingNumber, &item.Status,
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

// Update modifies a Shipment by ID
func (s *BlueOmsRepository) UpdateShipment(ctx context.Context, id string, patch_shipment *models.ShipmentPatch, tx any, out *models.Shipment) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("shipments")
	if patch_shipment.Carrier != nil {
		qb = qb.Set("carrier", *patch_shipment.Carrier)
	}
	if patch_shipment.Status != nil {
		qb = qb.Set("status", *patch_shipment.Status)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.OrderID, &out.WarehouseID, &out.Carrier, &out.TrackingNumber, &out.Status,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("shipment:" + id)
	}
	return err
}

// Delete removes a shipment by ID
func (s *BlueOmsRepository) DeleteShipment(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("shipments").Where("id", id)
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
		s.Cache.Delete("shipment:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var shipmentInsertColumns = []string{"id", "order_id", "warehouse_id", "carrier", "tracking_number", "status"}

func (s *BlueOmsRepository) BatchCreateShipments(ctx context.Context, posted_shipments []models.ShipmentPost, tx any) error {
	count := len(posted_shipments)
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
			pgx.Identifier{"shipments"},
			shipmentInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_shipments[i]

				return []any{s.SnowFlake.GenerateShort(),
					p.OrderID,
					p.WarehouseID,
					p.Carrier,
					p.TrackingNumber,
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
		p := &posted_shipments[i]
		startIdx := len(flat)
		flat = append(flat, s.SnowFlake.GenerateShort())
		flat = append(flat, p.OrderID)
		flat = append(flat, p.WarehouseID)
		flat = append(flat, p.Carrier)
		flat = append(flat, p.TrackingNumber)
		flat = append(flat, p.Status)
		rows[i] = flat[startIdx : startIdx+6]
	}

	qb.BatchInsert("shipments", shipmentInsertColumns, rows...).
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
