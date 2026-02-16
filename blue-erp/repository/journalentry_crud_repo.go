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

// Create inserts a new journalentry
func (s *BlueErpRepository) CreateJournalEntry(ctx context.Context, posted_journalentry *models.JournalEntryPost, tx any, out *models.JournalEntry) error {
	newID := s.SnowFlake.GenerateShort()
	if newID <= 0 {
		return fmt.Errorf("invalid Snowflake ID generated: %d", newID)
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("journal_entries").Columns("id", "reference_number", "invoice_id", "document_type", "status").Values(newID, posted_journalentry.ReferenceNumber, posted_journalentry.InvoiceID, posted_journalentry.DocumentType, posted_journalentry.Status)

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.JournalEntry
	err = row.Scan(&item.ID, &item.ReferenceNumber, &item.InvoiceID, &item.DocumentType, &item.Status,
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

// GetOne fetches a journalentry by ID
func (s *BlueErpRepository) GetOneJournalEntry(ctx context.Context, id string, out *models.JournalEntry) error {
	cacheKey := "journalentry:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.JournalEntry))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("journal_entries").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.ReferenceNumber, &out.InvoiceID, &out.DocumentType, &out.Status,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.ReferenceNumber, &out.InvoiceID, &out.DocumentType, &out.Status,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetJournalEntryByReference_number fetches a journalentry by reference_number
func (s *BlueErpRepository) GetJournalEntryByReference_number(ctx context.Context, reference_number string, out *models.JournalEntry) error {
	// checking Cache if it exists
	cacheKey := "journalentry:" + reference_number
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.JournalEntry))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("je.*").
		From("journal_entries je").
		Where("je.reference_number= ?", reference_number)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.ReferenceNumber,
			&out.InvoiceID,
			&out.DocumentType,
			&out.Status,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.ReferenceNumber,
			&out.InvoiceID,
			&out.DocumentType,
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

// GetJournalEntrys returns resources with high-perf native pool branch
func (s *BlueErpRepository) GetJournalEntrys(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.JournalEntryGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("je.id", "je.reference_number", "je.invoice_id", "je.document_type", "je.status", "count(*) OVER() as total_count").From("journal_entries je")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["reference_number"]; ok && val != "" {
		qb = qb.Where("je.reference_number"+likeExpr, val)
	}
	if val, ok := searchTerm["status"]; ok && val != "" {
		qb = qb.Where("je.status"+likeExpr, val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.JournalEntryGetItemPool.Get()
	defer models.JournalEntryGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.ReferenceNumber, &item.InvoiceID, &item.DocumentType, &item.Status,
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

		err := rows.Scan(&item.ID, &item.ReferenceNumber, &item.InvoiceID, &item.DocumentType, &item.Status,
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

// Update modifies a JournalEntry by ID
func (s *BlueErpRepository) UpdateJournalEntry(ctx context.Context, id string, patch_journalentry *models.JournalEntryPatch, tx any, out *models.JournalEntry) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("journal_entries")
	if patch_journalentry.ReferenceNumber != nil {
		qb = qb.Set("reference_number", *patch_journalentry.ReferenceNumber)
	}
	if patch_journalentry.InvoiceID != nil {
		qb = qb.Set("invoice_id", *patch_journalentry.InvoiceID)
	}
	if patch_journalentry.DocumentType != nil {
		qb = qb.Set("document_type", *patch_journalentry.DocumentType)
	}
	if patch_journalentry.Status != nil {
		qb = qb.Set("status", *patch_journalentry.Status)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.ReferenceNumber, &out.InvoiceID, &out.DocumentType, &out.Status,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("journal_entries:" + id)
	}
	return err
}

// Delete removes a journalentry by ID
func (s *BlueErpRepository) DeleteJournalEntry(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("journal_entries").Where("id", id)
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
		s.Cache.Delete("journalentry:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var journalentryInsertColumns = []string{"id", "reference_number", "invoice_id", "document_type", "status"}

func (s *BlueErpRepository) BatchCreateJournalEntrys(ctx context.Context, posted_journalentrys []models.JournalEntryPost, tx any) error {
	count := len(posted_journalentrys)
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
			pgx.Identifier{"journal_entries"},
			journalentryInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_journalentrys[i]

				return []any{s.SnowFlake.GenerateShort(),
					p.ReferenceNumber,
					p.InvoiceID,
					p.DocumentType,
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
		p := &posted_journalentrys[i]
		startIdx := len(flat)
		flat = append(flat, s.SnowFlake.GenerateShort())
		flat = append(flat, p.ReferenceNumber)
		flat = append(flat, p.InvoiceID)
		flat = append(flat, p.DocumentType)
		flat = append(flat, p.Status)
		rows[i] = flat[startIdx : startIdx+5]
	}

	qb.BatchInsert("journal_entries", journalentryInsertColumns, rows...).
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
