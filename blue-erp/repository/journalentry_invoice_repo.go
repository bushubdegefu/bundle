package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/jackc/pgx/v5"
)

// ##########################################################
// ##########  Relationship Services to Invoice
// ##########################################################

// 1. Add Relationship
func (s *BlueErpRepository) AddJournalEntryToInvoice(ctx context.Context, journalentryID, invoiceID string, tx any) error {
	jeID, err := strconv.Atoi(journalentryID)
	if err != nil {
		return err
	}

	iID, err := strconv.Atoi(invoiceID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("invoices").
		Set("journal_entry_id", jeID).
		Where("id = ?", iID)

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
func (s *BlueErpRepository) RemoveJournalEntryFromInvoice(ctx context.Context, journalentryID, invoiceID string, tx any) error {

	iID, err := strconv.Atoi(invoiceID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("invoices").
		Set("journal_entry_id", nil).
		Where("id = ?", iID)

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
func (s *BlueErpRepository) GetJournalEntryInvoices(ctx context.Context, journalentryID string, pagination models.Pagination, out *[]models.InvoiceGet) (uint, error) {
	jeID, err := strconv.Atoi(journalentryID)
	if err != nil {
		return 0, fmt.Errorf("invalid journalentry ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("i.*", "count(*) OVER() as total_count").
		From("invoices i").
		Where("i.journal_entry_id = ?", jeID)

	qb.OrderBy("i.id ASC").
		Limit(pagination.Size).
		Offset((pagination.Page - 1) * pagination.Size)

	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.InvoiceGetPool.Get()
	defer models.InvoiceGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.InvoiceNumber, &item.CustomerID, &item.TotalAmount, &item.Status,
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

			err := rows.Scan(&item.ID, &item.InvoiceNumber, &item.CustomerID, &item.TotalAmount, &item.Status,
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
func (s *BlueErpRepository) GetAllInvoicesForJournalEntry(ctx context.Context, journalentryID string, out *[]models.InvoiceGet) error {
	jeID, err := strconv.Atoi(journalentryID)
	if err != nil {
		return fmt.Errorf("invalid journalentry ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("i.*").
		From("invoices i").
		Where("i.journal_entry_id = ? ", jeID).
		OrderBy("i.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	item := models.InvoiceGetPool.Get()
	defer models.InvoiceGetPool.Put(item)

	finalitems := (*out)[:0]
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.InvoiceNumber, &item.CustomerID, &item.TotalAmount, &item.Status,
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

			err := rows.Scan(&item.ID, &item.InvoiceNumber, &item.CustomerID, &item.TotalAmount, &item.Status,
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
func (s *BlueErpRepository) GetAllInvoicesjournalentryDoesNotHave(ctx context.Context, journalentryID string, out *[]models.InvoiceGet) error {
	jeID, err := strconv.Atoi(journalentryID)
	if err != nil {
		return fmt.Errorf("invalid journalentry ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("i.*").
		From("invoices i").
		Where("(i.journal_entry_id IS NULL OR i.journal_entry_id <> ?)", jeID).
		OrderBy("i.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	finalitems := (*out)[:0]

	item := models.InvoiceGetPool.Get()
	defer models.InvoiceGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.InvoiceNumber, &item.CustomerID, &item.TotalAmount, &item.Status,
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

			err := rows.Scan(&item.ID, &item.InvoiceNumber, &item.CustomerID, &item.TotalAmount, &item.Status,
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
