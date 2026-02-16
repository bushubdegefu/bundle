package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-inventory/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new product
func (s *BlueInventoryRepository) CreateProduct(ctx context.Context, posted_product *models.ProductPost, tx any, out *models.Product) error {
	newID := s.SnowFlake.GenerateShort()
	if newID <= 0 {
		return fmt.Errorf("invalid Snowflake ID generated: %d", newID)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("products").Columns("id", "sku", "name", "description", "safety_stock", "active").Values(newID, posted_product.SKU, posted_product.Name, posted_product.Description, posted_product.SafetyStock, *posted_product.Active)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.Product
	err = row.Scan(&item.ID, &item.SKU, &item.Name, &item.Description, &item.SafetyStock, &item.Active,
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

// GetOne fetches a product by ID
func (s *BlueInventoryRepository) GetOneProduct(ctx context.Context, id string, out *models.Product) error {
	cacheKey := "product:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Product))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("products").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.SKU, &out.Name, &out.Description, &out.SafetyStock, &out.Active,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.SKU, &out.Name, &out.Description, &out.SafetyStock, &out.Active,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetProductBySku fetches a product by sku
func (s *BlueInventoryRepository) GetProductBySku(ctx context.Context, sku string, out *models.Product) error {
	// checking Cache if it exists
	cacheKey := "product:" + sku
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Product))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("p.*").
		From("products p").
		Where("p.sku= ?", sku)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.SKU,
			&out.Name,
			&out.Description,
			&out.SafetyStock,
			&out.Active,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.SKU,
			&out.Name,
			&out.Description,
			&out.SafetyStock,
			&out.Active,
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

// GetProducts returns resources with high-perf native pool branch
func (s *BlueInventoryRepository) GetProducts(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.ProductGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("p.id", "p.sku", "p.name", "p.description", "p.safety_stock", "p.active", "count(*) OVER() as total_count").From("products p")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["sku"]; ok && val != "" {
		qb = qb.Where("p.sku"+likeExpr, val)
	}
	if val, ok := searchTerm["name"]; ok && val != "" {
		qb = qb.Where("p.name"+likeExpr, val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.ProductGetItemPool.Get()
	defer models.ProductGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.SKU, &item.Name, &item.Description, &item.SafetyStock, &item.Active,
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

		err := rows.Scan(&item.ID, &item.SKU, &item.Name, &item.Description, &item.SafetyStock, &item.Active,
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

// Update modifies a Product by ID
func (s *BlueInventoryRepository) UpdateProduct(ctx context.Context, id string, patch_product *models.ProductPatch, tx any, out *models.Product) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("products")
	if patch_product.SKU != nil {
		qb = qb.Set("sku", *patch_product.SKU)
	}
	if patch_product.Name != nil {
		qb = qb.Set("name", *patch_product.Name)
	}
	if patch_product.Description != nil {
		qb = qb.Set("description", *patch_product.Description)
	}
	if patch_product.SafetyStock != nil {
		qb = qb.Set("safety_stock", *patch_product.SafetyStock)
	}
	if patch_product.Active != nil {
		qb = qb.Set("active", *patch_product.Active)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.SKU, &out.Name, &out.Description, &out.SafetyStock, &out.Active,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("product:" + id)
	}
	return err
}

// Delete removes a product by ID
func (s *BlueInventoryRepository) DeleteProduct(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("products").Where("id", id)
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
		s.Cache.Delete("product:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var productInsertColumns = []string{"id", "sku", "name", "description", "safety_stock", "active"}

func (s *BlueInventoryRepository) BatchCreateProducts(ctx context.Context, posted_products []models.ProductPost, tx any) error {
	count := len(posted_products)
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
			pgx.Identifier{"products"},
			productInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_products[i]

				return []any{s.SnowFlake.GenerateShort(),
					p.SKU,
					p.Name,
					p.Description,
					p.SafetyStock,
					(p.Active != nil && *p.Active),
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
		p := &posted_products[i]
		startIdx := len(flat)
		flat = append(flat, s.SnowFlake.GenerateShort())
		flat = append(flat, p.SKU)
		flat = append(flat, p.Name)
		flat = append(flat, p.Description)
		flat = append(flat, p.SafetyStock)
		flat = append(flat, (p.Active != nil && *p.Active))

		rows[i] = flat[startIdx : startIdx+6]
	}

	qb.BatchInsert("products", productInsertColumns, rows...).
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
