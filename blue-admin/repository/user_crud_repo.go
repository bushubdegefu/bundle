package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bushubdegefu/blue-bundle/blue-admin/models"
	"github.com/bushubdegefu/blue-bundle/common"
	"github.com/bushubdegefu/blue-bundle/querybuilder"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Create inserts a new user
func (s *BlueAdminRepository) CreateUser(ctx context.Context, posted_user *models.UserPost, tx any, out *models.User) error {
	hashedPassword, _ := models.HashPassword(*posted_user.Password)
	user_uuid, _ := uuid.NewV7()

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Insert("users").Columns("email", "first_name", "middle_name", "last_name", "username", "password", "date_registered", "disabled", "uuid").Values(posted_user.Email, posted_user.FirstName, posted_user.MiddleName, posted_user.LastName, posted_user.Username, hashedPassword, posted_user.DateRegistered, *posted_user.Disabled, user_uuid.String())

	qb.SetExpr("created_at", "CURRENT_TIMESTAMP").Suffix("RETURNING *")
	query, args, err := qb.ToSql()
	if err != nil {
		return err
	}

	row := s.execQueryRow(ctx, tx, query, args...)

	var item models.User
	err = row.Scan(&item.ID, &item.Email, &item.FirstName, &item.MiddleName, &item.LastName, &item.Username, &item.Password, &item.DateRegistered, &item.LastLogin, &item.Disabled, &item.UUID,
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

// GetOne fetches a user by ID
func (s *BlueAdminRepository) GetOneUser(ctx context.Context, id string, out *models.User) error {
	cacheKey := "user:" + id
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.User))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("*").From("users").Where("id = ?", id)
	query, args, _ := qb.ToSql()

	var err error
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(&out.ID, &out.Email, &out.FirstName, &out.MiddleName, &out.LastName, &out.Username, &out.Password, &out.DateRegistered, &out.LastLogin, &out.Disabled, &out.UUID,
			&out.UpdatedAt, &out.CreatedAt,
		)
	} else {
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(&out.ID, &out.Email, &out.FirstName, &out.MiddleName, &out.LastName, &out.Username, &out.Password, &out.DateRegistered, &out.LastLogin, &out.Disabled, &out.UUID,
			&out.UpdatedAt, &out.CreatedAt,
		)
	}

	if err == nil {
		s.Cache.Set(cacheKey, out)
	}
	return err
}

// GetUserByUsername fetches a user by username
func (s *BlueAdminRepository) GetUserByUsername(ctx context.Context, username string, out *models.User) error {
	// checking Cache if it exists
	cacheKey := "user:" + username
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.User))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("u.*").
		From("users u").
		Where("u.username= ?", username)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.Email,
			&out.FirstName,
			&out.MiddleName,
			&out.LastName,
			&out.Username,
			&out.Password,
			&out.DateRegistered,
			&out.LastLogin,
			&out.Disabled,
			&out.UUID,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.Email,
			&out.FirstName,
			&out.MiddleName,
			&out.LastName,
			&out.Username,
			&out.Password,
			&out.DateRegistered,
			&out.LastLogin,
			&out.Disabled,
			&out.UUID,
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

// GetUserByEmail fetches a user by email
func (s *BlueAdminRepository) GetUserByEmail(ctx context.Context, email string, out *models.User) error {
	// checking Cache if it exists
	cacheKey := "user:" + email
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.User))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("u.*").
		From("users u").
		Where("u.email= ?", email)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.Email,
			&out.FirstName,
			&out.MiddleName,
			&out.LastName,
			&out.Username,
			&out.Password,
			&out.DateRegistered,
			&out.LastLogin,
			&out.Disabled,
			&out.UUID,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.Email,
			&out.FirstName,
			&out.MiddleName,
			&out.LastName,
			&out.Username,
			&out.Password,
			&out.DateRegistered,
			&out.LastLogin,
			&out.Disabled,
			&out.UUID,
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

// GetUserByUuid fetches a user by uuid
func (s *BlueAdminRepository) GetUserByUuid(ctx context.Context, uuid string, out *models.User) error {
	// checking Cache if it exists
	cacheKey := "user:" + uuid
	if cached, found := s.Cache.Get(cacheKey); found {
		*out = *(cached.(*models.User))
		return nil
	}

	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("u.*").
		From("users u").
		Where("u.uuid= ?", uuid)

	query, args, err := qb.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL: %v", err)
	}

	// NATIVE POOL BRANCH
	if s.NativePool != nil {
		err = s.NativePool.QueryRow(ctx, query, args...).Scan(
			&out.ID,
			&out.Email,
			&out.FirstName,
			&out.MiddleName,
			&out.LastName,
			&out.Username,
			&out.Password,
			&out.DateRegistered,
			&out.LastLogin,
			&out.Disabled,
			&out.UUID,
			&out.UpdatedAt,
			&out.CreatedAt,
		)
	} else {
		// FALLBACK BRANCH
		err = s.SQLC.QueryRowContext(ctx, query, args...).Scan(
			&out.ID,
			&out.Email,
			&out.FirstName,
			&out.MiddleName,
			&out.LastName,
			&out.Username,
			&out.Password,
			&out.DateRegistered,
			&out.LastLogin,
			&out.Disabled,
			&out.UUID,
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

// GetUsers returns resources with high-perf native pool branch
func (s *BlueAdminRepository) GetUsers(ctx context.Context, pagination models.Pagination, searchTerm map[string]string, out *[]models.UserGet) (uint, error) {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Select("u.id", "u.email", "u.first_name", "u.middle_name", "u.last_name", "u.username", "u.password", "u.date_registered", "u.last_login", "u.disabled", "u.uuid", "count(*) OVER() as total_count").From("users u")

	likeExpr := " ILIKE CONCAT('%', ?::text, '%')"
	if !isPG {
		likeExpr = " LIKE '%' || ? || '%'"
	}
	if val, ok := searchTerm["username"]; ok && val != "" {
		qb = qb.Where("u.username"+likeExpr, val)
	}
	if val, ok := searchTerm["email"]; ok && val != "" {
		qb = qb.Where("u.email"+likeExpr, val)
	}
	if val, ok := searchTerm["first_name"]; ok && val != "" {
		qb = qb.Where("u.first_name"+likeExpr, val)
	}
	if val, ok := searchTerm["last_name"]; ok && val != "" {
		qb = qb.Where("u.last_name"+likeExpr, val)
	}
	if val, ok := searchTerm["disabled"]; ok && val != "" {
		qb = qb.Where("u.disabled = ?", val)
	}

	qb = qb.OrderBy("id DESC").Limit(pagination.Size).Offset((pagination.Page - 1) * pagination.Size)
	query, args, err := qb.ToSql()
	if err != nil {
		return 0, err
	}

	finalitems := (*out)[:0]
	var totalCount int64

	item := models.UserGetItemPool.Get()
	defer models.UserGetItemPool.Put(item)

	// NATIVE POOL BRANCH: This is the logic that fixes the 11GB allocation
	if s.NativePool != nil {
		rows, err := s.NativePool.Query(ctx, query, args...)
		if err != nil {
			return 0, err
		}
		defer rows.Close()
		for rows.Next() {

			err := rows.Scan(&item.ID, &item.Email, &item.FirstName, &item.MiddleName, &item.LastName, &item.Username, &item.Password, &item.DateRegistered, &item.LastLogin, &item.Disabled, &item.UUID,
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

		err := rows.Scan(&item.ID, &item.Email, &item.FirstName, &item.MiddleName, &item.LastName, &item.Username, &item.Password, &item.DateRegistered, &item.LastLogin, &item.Disabled, &item.UUID,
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

// Update modifies a User by ID
func (s *BlueAdminRepository) UpdateUser(ctx context.Context, id string, patch_user *models.UserPatch, tx any, out *models.User) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Update("users")
	if patch_user.Email != nil {
		qb = qb.Set("email", *patch_user.Email)
	}
	if patch_user.FirstName != nil {
		qb = qb.Set("first_name", *patch_user.FirstName)
	}
	if patch_user.MiddleName != nil {
		qb = qb.Set("middle_name", *patch_user.MiddleName)
	}
	if patch_user.LastName != nil {
		qb = qb.Set("last_name", *patch_user.LastName)
	}
	if patch_user.Username != nil {
		qb = qb.Set("username", *patch_user.Username)
	}
	if patch_user.Password != nil {
		hashed, _ := models.HashPassword(*patch_user.Password)
		qb = qb.Set("password", hashed)
	}
	if patch_user.DateRegistered != nil {
		qb = qb.Set("date_registered", *patch_user.DateRegistered)
	}
	if patch_user.Disabled != nil {
		qb = qb.Set("disabled", *patch_user.Disabled)
	}

	qb.SetExpr("updated_at", "CURRENT_TIMESTAMP").Where("id = ?", id).Suffix("RETURNING *")
	query, args, _ := qb.ToSql()

	row := s.execQueryRow(ctx, tx, query, args...)
	err := row.Scan(&out.ID, &out.Email, &out.FirstName, &out.MiddleName, &out.LastName, &out.Username, &out.Password, &out.DateRegistered, &out.LastLogin, &out.Disabled, &out.UUID,
		&out.UpdatedAt, &out.CreatedAt,
	)

	if err == nil {
		s.Cache.Delete("user:" + id)
	}
	return err
}

// Delete removes a user by ID
func (s *BlueAdminRepository) DeleteUser(ctx context.Context, id string, tx any) error {
	isPG := s.DB.Dialector.Name() == "postgres"
	qb := querybuilder.GetBuilder(isPG)
	defer qb.Release()

	qb.Delete("users").Where("id", id)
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
		s.Cache.Delete("user:" + id)
	}
	return err
}

// Pre-defined at package level to avoid heap allocation per call.
var userInsertColumns = []string{"email", "first_name", "middle_name", "last_name", "username", "password", "date_registered", "disabled", "uuid"}

func (s *BlueAdminRepository) BatchCreateUsers(ctx context.Context, posted_users []models.UserPost, tx any) error {
	count := len(posted_users)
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
			pgx.Identifier{"users"},
			userInsertColumns,
			pgx.CopyFromSlice(count, func(i int) ([]any, error) {
				p := &posted_users[i]
				u, _ := uuid.NewV7()
				uStr := u.String()
				hashedPassword, _ := models.HashPassword(*p.Password)

				return []any{
					p.Email,
					p.FirstName,
					p.MiddleName,
					p.LastName,
					p.Username,
					hashedPassword,

					p.DateRegistered,
					(p.Disabled != nil && *p.Disabled),

					uStr,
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
		p := &posted_users[i]
		startIdx := len(flat)
		u, _ := uuid.NewV7()
		uStr := u.String()
		hashedPassword, _ := models.HashPassword(*p.Password)
		flat = append(flat, p.Email)
		flat = append(flat, p.FirstName)
		flat = append(flat, p.MiddleName)
		flat = append(flat, p.LastName)
		flat = append(flat, p.Username)
		flat = append(flat, hashedPassword)

		flat = append(flat, p.DateRegistered)
		flat = append(flat, (p.Disabled != nil && *p.Disabled))

		flat = append(flat, uStr)

		rows[i] = flat[startIdx : startIdx+9]
	}

	qb.BatchInsert("users", userInsertColumns, rows...).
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
