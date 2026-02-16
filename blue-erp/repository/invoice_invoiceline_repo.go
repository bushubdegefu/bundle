package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/jackc/pgx/v5"
	"strconv"
)

// ##########################################################
// ##########  Relationship Services to InvoiceLine
// ##########################################################

// 1. Add Relationship
func (s *BlueErpRepository) AddInvoiceToInvoiceLine(ctx context.Context, invoiceID, invoicelineID string, tx any) error {
	iID, err := strconv.Atoi(invoiceID)
	if err != nil {
		return err
	}

	ilID, err := strconv.Atoi(invoicelineID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("invoice_lines").
		Set("invoice_id", iID).
		Where("id = ?", ilID)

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
func (s *BlueErpRepository) RemoveInvoiceFromInvoiceLine(ctx context.Context, invoiceID, invoicelineID string, tx any) error {

	ilID, err := strconv.Atoi(invoicelineID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("invoice_lines").
		Set("invoice_id", nil).
		Where("id = ?", ilID)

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
func (s *BlueErpRepository) GetInvoiceInvoiceLines(ctx context.Context, invoiceID string, pagination models.Pagination, out *[]models.InvoiceLineGet) (uint, error) {
	iID, err := strconv.Atoi(invoiceID)
	if err != nil {
		return 0, fmt.Errorf("invalid invoice ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("il.*", "count(*) OVER() as total_count").
		From("invoice_lines il").
		Where("il.invoice_id = ?", iID)

	qb.OrderBy("il.id ASC").
		Limit(pagination.Size).
		Offset((pagination.Page - 1) * pagination.Size)

	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.InvoiceLineGetPool.Get()
	defer models.InvoiceLineGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.InvoiceID, &item.Description, &item.Quantity, &item.UnitPrice,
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

			err := rows.Scan(&item.ID, &item.InvoiceID, &item.Description, &item.Quantity, &item.UnitPrice,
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
func (s *BlueErpRepository) GetAllInvoiceLinesForInvoice(ctx context.Context, invoiceID string, out *[]models.InvoiceLineGet) error {
	iID, err := strconv.Atoi(invoiceID)
	if err != nil {
		return fmt.Errorf("invalid invoice ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("il.*").
		From("invoice_lines il").
		Where("il.invoice_id = ? ", iID).
		OrderBy("il.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	item := models.InvoiceLineGetPool.Get()
	defer models.InvoiceLineGetPool.Put(item)

	finalitems := (*out)[:0]
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.InvoiceID, &item.Description, &item.Quantity, &item.UnitPrice,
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

			err := rows.Scan(&item.ID, &item.InvoiceID, &item.Description, &item.Quantity, &item.UnitPrice,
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
func (s *BlueErpRepository) GetAllInvoiceLinesinvoiceDoesNotHave(ctx context.Context, invoiceID string, out *[]models.InvoiceLineGet) error {
	iID, err := strconv.Atoi(invoiceID)
	if err != nil {
		return fmt.Errorf("invalid invoice ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("il.*").
		From("invoice_lines il").
		Where("(il.invoice_id IS NULL OR il.invoice_id <> ?)", iID).
		OrderBy("il.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	finalitems := (*out)[:0]

	item := models.InvoiceLineGetPool.Get()
	defer models.InvoiceLineGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.InvoiceID, &item.Description, &item.Quantity, &item.UnitPrice,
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

			err := rows.Scan(&item.ID, &item.InvoiceID, &item.Description, &item.Quantity, &item.UnitPrice,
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
