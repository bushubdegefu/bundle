package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new customer
func (s *BlueErpRepository) CreateCustomer(ctx context.Context, posted_customer *models.CustomerPost, tx any, out *models.Customer) error {
	customer_uuid, _ := uuid.NewV7()
	newID := s.SnowFlake.GenerateShort()
	if newID <= 0 {
		return fmt.Errorf("invalid Snowflake ID generated: %d", newID)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("customers").Columns("id", "uuid", "name", "email", "phone").Values(newID, customer_uuid.String(), posted_customer.Name, posted_customer.Email, posted_customer.Phone)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.Customer
	err = row.Scan(&item.ID, &item.UUID, &item.Name, &item.Email, &item.Phone,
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

// GetOne fetches a customer by ID
func (s *BlueErpRepository) GetOneCustomer(ctx context.Context, id string, out *models.Customer) error {
	cacheKey := "customer:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Customer))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("customers").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.UUID, &out.Name, &out.Email, &out.Phone,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.UUID, &out.Name, &out.Email, &out.Phone,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetCustomerByEmail fetches a customer by email
func (s *BlueErpRepository) GetCustomerByEmail(ctx context.Context, email string, out *models.Customer) error {
	// checking Cache if it exists
	cacheKey := "customer:" + email
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Customer))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("c.*").
		From("customers c").
		Where("c.email= ?", email)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.UUID,
			&out.Name,
			&out.Email,
			&out.Phone,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.UUID,
			&out.Name,
			&out.Email,
			&out.Phone,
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

// GetCustomerByUuid fetches a customer by uuid
func (s *BlueErpRepository) GetCustomerByUuid(ctx context.Context, uuid string, out *models.Customer) error {
	// checking Cache if it exists
	cacheKey := "customer:" + uuid
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.Customer))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("c.*").
		From("customers c").
		Where("c.uuid= ?", uuid)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.UUID,
			&out.Name,
			&out.Email,
			&out.Phone,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.UUID,
			&out.Name,
			&out.Email,
			&out.Phone,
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

// GetCustomers returns resources with high-perf native pool branch
func (s *BlueErpRepository) GetCustomers(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.CustomerGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("c.id", "c.uuid", "c.name", "c.email", "c.phone", "count(*) OVER() as total_count").From("customers c")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["name"]; ok && val != "" {
		qb = qb.Where("c.name"+likeExpr, val)
	}
	if val, ok := searchTerm["email"]; ok && val != "" {
		qb = qb.Where("c.email"+likeExpr, val)
	}
	if val, ok := searchTerm["phone"]; ok && val != "" {
		qb = qb.Where("c.phone"+likeExpr, val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.CustomerGetItemPool.Get()
	defer models.CustomerGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.UUID, &item.Name, &item.Email, &item.Phone,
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

		err := rows.Scan(&item.ID, &item.UUID, &item.Name, &item.Email, &item.Phone,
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

// Update modifies a Customer by ID
func (s *BlueErpRepository) UpdateCustomer(ctx context.Context, id string, patch_customer *models.CustomerPatch, tx any, out *models.Customer) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("customers")
	if patch_customer.Name != nil {
		qb = qb.Set("name", *patch_customer.Name)
	}
	if patch_customer.Email != nil {
		qb = qb.Set("email", *patch_customer.Email)
	}
	if patch_customer.Phone != nil {
		qb = qb.Set("phone", *patch_customer.Phone)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.UUID, &out.Name, &out.Email, &out.Phone,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("customer:" + id)
	}
	return err
}

// Delete removes a customer by ID
func (s *BlueErpRepository) DeleteCustomer(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("customers").Where("id", id)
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
		s.Cache.Delete("customer:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var customerInsertColumns = []string{"id", "uuid", "name", "email", "phone"}

func (s *BlueErpRepository) BatchCreateCustomers(ctx context.Context, posted_customers []models.CustomerPost, tx any) error {
	count := len(posted_customers)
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
			pgx.Identifier{"customers"},
			customerInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_customers[i]
				u, _ := uuid.NewV7()
				uStr := u.String()

				return []any{s.SnowFlake.GenerateShort(),
					uStr,

					p.Name,
					p.Email,
					p.Phone,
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
		p := &posted_customers[i]
		startIdx := len(flat)
		u, _ := uuid.NewV7()
		uStr := u.String()
		flat = append(flat, s.SnowFlake.GenerateShort())
		flat = append(flat, uStr)

		flat = append(flat, p.Name)
		flat = append(flat, p.Email)
		flat = append(flat, p.Phone)
		rows[i] = flat[startIdx : startIdx+5]
	}

	qb.BatchInsert("customers", customerInsertColumns, rows...).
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
