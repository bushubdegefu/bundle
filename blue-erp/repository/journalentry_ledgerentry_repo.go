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
// ##########  Relationship Services to LedgerEntry
// ##########################################################

// 1. Add Relationship
func (s *BlueErpRepository) AddJournalEntryToLedgerEntry(ctx context.Context, journalentryID, ledgerentryID string, tx any) error {
	jeID, err := strconv.Atoi(journalentryID)
	if err != nil {
		return err
	}

	leID, err := strconv.Atoi(ledgerentryID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("ledger_entries").
		Set("journal_entry_id", jeID).
		Where("id = ?", leID)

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
func (s *BlueErpRepository) RemoveJournalEntryFromLedgerEntry(ctx context.Context, journalentryID, ledgerentryID string, tx any) error {

	leID, err := strconv.Atoi(ledgerentryID)
	if err != nil {
		return err
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("ledger_entries").
		Set("journal_entry_id", nil).
		Where("id = ?", leID)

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
func (s *BlueErpRepository) GetJournalEntryLedgerEntrys(ctx context.Context, journalentryID string, pagination models.Pagination, out *[]models.LedgerEntryGet) (uint, error) {
	jeID, err := strconv.Atoi(journalentryID)
	if err != nil {
		return 0, fmt.Errorf("invalid journalentry ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("le.*", "count(*) OVER() as total_count").
		From("ledger_entries le").
		Where("le.journal_entry_id = ?", jeID)

	qb.OrderBy("le.id ASC").
		Limit(pagination.Size).
		Offset((pagination.Page - 1) * pagination.Size)

	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.LedgerEntryGetPool.Get()
	defer models.LedgerEntryGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.JournalEntryID, &item.AccountCode, &item.Debit, &item.Credit,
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

			err := rows.Scan(&item.ID, &item.JournalEntryID, &item.AccountCode, &item.Debit, &item.Credit,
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
func (s *BlueErpRepository) GetAllLedgerEntrysForJournalEntry(ctx context.Context, journalentryID string, out *[]models.LedgerEntryGet) error {
	jeID, err := strconv.Atoi(journalentryID)
	if err != nil {
		return fmt.Errorf("invalid journalentry ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("le.*").
		From("ledger_entries le").
		Where("le.journal_entry_id = ? ", jeID).
		OrderBy("le.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	item := models.LedgerEntryGetPool.Get()
	defer models.LedgerEntryGetPool.Put(item)

	finalitems := (*out)[:0]
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			err := rows.Scan(&item.ID, &item.JournalEntryID, &item.AccountCode, &item.Debit, &item.Credit,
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

			err := rows.Scan(&item.ID, &item.JournalEntryID, &item.AccountCode, &item.Debit, &item.Credit,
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
func (s *BlueErpRepository) GetAllLedgerEntrysjournalentryDoesNotHave(ctx context.Context, journalentryID string, out *[]models.LedgerEntryGet) error {
	jeID, err := strconv.Atoi(journalentryID)
	if err != nil {
		return fmt.Errorf("invalid journalentry ID: %v", err)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()
	qb.Select("le.*").
		From("ledger_entries le").
		Where("(le.journal_entry_id IS NULL OR le.journal_entry_id <> ?)", jeID).
		OrderBy("le.id ASC")

	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	finalitems := (*out)[:0]

	item := models.LedgerEntryGetPool.Get()
	defer models.LedgerEntryGetPool.Put(item)

	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.JournalEntryID, &item.AccountCode, &item.Debit, &item.Credit,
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

			err := rows.Scan(&item.ID, &item.JournalEntryID, &item.AccountCode, &item.Debit, &item.Credit,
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
