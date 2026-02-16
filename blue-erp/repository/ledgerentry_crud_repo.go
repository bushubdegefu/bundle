package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/bushubdegefu/blue-bundle/blue-erp/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new ledgerentry
func (s *BlueErpRepository) CreateLedgerEntry(ctx context.Context, posted_ledgerentry *models.LedgerEntryPost, tx any, out *models.LedgerEntry) error {
	newID := s.SnowFlake.GenerateShort()
	if newID <= 0 {
		return fmt.Errorf("invalid Snowflake ID generated: %d", newID)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("ledger_entries").Columns("id", "journal_entry_id", "account_code", "debit", "credit").Values(newID, posted_ledgerentry.JournalEntryID, posted_ledgerentry.AccountCode, posted_ledgerentry.Debit, posted_ledgerentry.Credit)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.LedgerEntry
	err = row.Scan(&item.ID, &item.JournalEntryID, &item.AccountCode, &item.Debit, &item.Credit,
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

// GetOne fetches a ledgerentry by ID
func (s *BlueErpRepository) GetOneLedgerEntry(ctx context.Context, id string, out *models.LedgerEntry) error {
	cacheKey := "ledgerentry:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.LedgerEntry))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("ledger_entries").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.JournalEntryID, &out.AccountCode, &out.Debit, &out.Credit,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.JournalEntryID, &out.AccountCode, &out.Debit, &out.Credit,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetLedgerEntrys returns resources with high-perf native pool branch
func (s *BlueErpRepository) GetLedgerEntrys(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.LedgerEntryGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("le.id", "le.journal_entry_id", "le.account_code", "le.debit", "le.credit", "count(*) OVER() as total_count").From("ledger_entries le")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["account_code"]; ok && val != "" {
		qb = qb.Where("le.account_code"+likeExpr, val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.LedgerEntryGetItemPool.Get()
	defer models.LedgerEntryGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.JournalEntryID, &item.AccountCode, &item.Debit, &item.Credit,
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

		err := rows.Scan(&item.ID, &item.JournalEntryID, &item.AccountCode, &item.Debit, &item.Credit,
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

// Update modifies a LedgerEntry by ID
func (s *BlueErpRepository) UpdateLedgerEntry(ctx context.Context, id string, patch_ledgerentry *models.LedgerEntryPatch, tx any, out *models.LedgerEntry) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("ledger_entries")
	if patch_ledgerentry.JournalEntryID != nil {
		qb = qb.Set("journal_entry_id", *patch_ledgerentry.JournalEntryID)
	}
	if patch_ledgerentry.AccountCode != nil {
		qb = qb.Set("account_code", *patch_ledgerentry.AccountCode)
	}
	if patch_ledgerentry.Debit != nil {
		qb = qb.Set("debit", *patch_ledgerentry.Debit)
	}
	if patch_ledgerentry.Credit != nil {
		qb = qb.Set("credit", *patch_ledgerentry.Credit)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.JournalEntryID, &out.AccountCode, &out.Debit, &out.Credit,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("ledgerentry:" + id)
	}
	return err
}

// Delete removes a ledgerentry by ID
func (s *BlueErpRepository) DeleteLedgerEntry(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("ledger_entries").Where("id", id)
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
		s.Cache.Delete("ledgerentry:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var ledgerentryInsertColumns = []string{"id", "journal_entry_id", "account_code", "debit", "credit"}

func (s *BlueErpRepository) BatchCreateLedgerEntrys(ctx context.Context, posted_ledgerentrys []models.LedgerEntryPost, tx any) error {
	count := len(posted_ledgerentrys)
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
			pgx.Identifier{"ledger_entries"},
			ledgerentryInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_ledgerentrys[i]

				return []any{s.SnowFlake.GenerateShort(),
					p.JournalEntryID,
					p.AccountCode,
					p.Debit,
					p.Credit,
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
		p := &posted_ledgerentrys[i]
		startIdx := len(flat)
		flat = append(flat, s.SnowFlake.GenerateShort())
		flat = append(flat, p.JournalEntryID)
		flat = append(flat, p.AccountCode)
		flat = append(flat, p.Debit)
		flat = append(flat, p.Credit)
		rows[i] = flat[startIdx : startIdx+5]
	}

	qb.BatchInsert("ledger_entries", ledgerentryInsertColumns, rows...).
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
