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
// ##########  Relationship Services to JournalEntry
// ##########################################################

// 1. Add Relationship
func (s *BlueErpRepository) AddLedgerEntryToJournalEntry(ctx context.Context, ledgerentryID, journalentryID string, tx any) error {
	leID, err := strconv.Atoi(ledgerentryID)
	if err != nil {
		return err
	}

	jeID, err := strconv.Atoi(journalentryID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("journal_entrys").
		Set("ledgerentry_id", leID).
		Where("id = ?", jeID)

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
func (s *BlueErpRepository) RemoveLedgerEntryFromJournalEntry(ctx context.Context, ledgerentryID, journalentryID string, tx any) error {

	jeID, err := strconv.Atoi(journalentryID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("journal_entrys").
		Set("ledgerentry_id", nil).
		Where("id = ?", jeID)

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
func (s *BlueErpRepository) GetLedgerEntryJournalEntrys(ctx context.Context, ledgerentryID string, pagination models.Pagination, out *[]models.JournalEntryGet) (uint, error) {
	leID, err := strconv.Atoi(ledgerentryID)
	if err != nil {
		return 0, fmt.Errorf("invalid ledgerentry ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("je.*", "count(*) OVER() as total_count").
		From("journal_entrys je").
		Where("je.ledgerentry_id = ?", leID)

	qb.OrderBy("je.id ASC").
		Limit(pagination.Size).
		Offset((pagination.Page - 1) * pagination.Size)

	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.JournalEntryGetPool.Get()
	defer models.JournalEntryGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.ReferenceNumber, &item.InvoiceID, &item.DocumentType, &item.Status,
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

			err := rows.Scan(&item.ID, &item.ReferenceNumber, &item.InvoiceID, &item.DocumentType, &item.Status,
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
func (s *BlueErpRepository) GetAllJournalEntrysForLedgerEntry(ctx context.Context, ledgerentryID string, out *[]models.JournalEntryGet) error {
	leID, err := strconv.Atoi(ledgerentryID)
	if err != nil {
		return fmt.Errorf("invalid ledgerentry ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("je.*").
		From("journal_entrys je").
		Where("je.ledgerentry_id = ? ", leID).
		OrderBy("je.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	item := models.JournalEntryGetPool.Get()
	defer models.JournalEntryGetPool.Put(item)

	finalitems := (*out)[:0]
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.ReferenceNumber, &item.InvoiceID, &item.DocumentType, &item.Status,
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

			err := rows.Scan(&item.ID, &item.ReferenceNumber, &item.InvoiceID, &item.DocumentType, &item.Status,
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
func (s *BlueErpRepository) GetAllJournalEntrysledgerentryDoesNotHave(ctx context.Context, ledgerentryID string, out *[]models.JournalEntryGet) error {
	leID, err := strconv.Atoi(ledgerentryID)
	if err != nil {
		return fmt.Errorf("invalid ledgerentry ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("je.*").
		From("journal_entrys je").
		Where("(je.ledgerentry_id IS NULL OR je.ledgerentry_id <> ?)", leID).
		OrderBy("je.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	finalitems := (*out)[:0]

	item := models.JournalEntryGetPool.Get()
	defer models.JournalEntryGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.ReferenceNumber, &item.InvoiceID, &item.DocumentType, &item.Status,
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

			err := rows.Scan(&item.ID, &item.ReferenceNumber, &item.InvoiceID, &item.DocumentType, &item.Status,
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
