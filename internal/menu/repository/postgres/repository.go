package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sebarray/sebarraytech/internal/menu/entity"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) CreateStore(ctx context.Context, store *entity.Store) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO menu_stores (
			id, user_id, public_id, name, whatsapp_phone, payment_alias,
			cover_image_upload_id, theme_preset, accent_color, active, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, store.ID, store.UserID, store.PublicID, store.Name, store.WhatsappPhone, store.PaymentAlias,
		nullableString(store.CoverImageID), store.ThemePreset, store.AccentColor, store.Active, store.CreatedAt, store.UpdatedAt)
	return err
}

func (r *Repository) ListStoresByUser(ctx context.Context, userID string) ([]entity.Store, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, public_id, name, whatsapp_phone, payment_alias,
			COALESCE(cover_image_upload_id::text, ''), theme_preset, accent_color,
			active, created_at, updated_at
		FROM menu_stores
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanStores(rows)
}

func (r *Repository) ListAllStores(ctx context.Context) ([]entity.Store, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, public_id, name, whatsapp_phone, payment_alias,
			COALESCE(cover_image_upload_id::text, ''), theme_preset, accent_color,
			active, created_at, updated_at
		FROM menu_stores
		ORDER BY created_at DESC
		LIMIT 200
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanStores(rows)
}

func (r *Repository) GetStoreByIDForUser(ctx context.Context, storeID string, userID string) (*entity.Store, error) {
	var store entity.Store
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, public_id, name, whatsapp_phone, payment_alias,
			COALESCE(cover_image_upload_id::text, ''), theme_preset, accent_color,
			active, created_at, updated_at
		FROM menu_stores
		WHERE id = $1 AND user_id = $2
	`, storeID, userID).Scan(&store.ID, &store.UserID, &store.PublicID, &store.Name, &store.WhatsappPhone, &store.PaymentAlias,
		&store.CoverImageID, &store.ThemePreset, &store.AccentColor, &store.Active, &store.CreatedAt, &store.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &store, nil
}

func (r *Repository) UpdateStoreSettings(ctx context.Context, store *entity.Store, userID string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE menu_stores
		SET payment_alias = $3,
			cover_image_upload_id = $4,
			theme_preset = $5,
			accent_color = $6,
			updated_at = $7
		WHERE id = $1 AND user_id = $2
	`, store.ID, userID, store.PaymentAlias, nullableString(store.CoverImageID), store.ThemePreset, store.AccentColor, store.UpdatedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrNotFound
	}
	return nil
}

func (r *Repository) DeleteStore(ctx context.Context, storeID string, userID string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM menu_stores
		WHERE id = $1 AND user_id = $2
	`, storeID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrNotFound
	}
	return nil
}

func (r *Repository) CreateCategory(ctx context.Context, category *entity.Category) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO menu_categories (id, store_id, name, sort_order, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, category.ID, category.StoreID, category.Name, category.SortOrder, category.CreatedAt)
	return err
}

func (r *Repository) ListCategoriesByStoreForUser(ctx context.Context, storeID string, userID string) ([]entity.Category, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT mc.id, mc.store_id, mc.name, mc.sort_order, mc.created_at
		FROM menu_categories mc
		INNER JOIN menu_stores ms ON ms.id = mc.store_id
		WHERE mc.store_id = $1 AND ms.user_id = $2
		ORDER BY mc.sort_order ASC, mc.created_at ASC
	`, storeID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanCategories(rows)
}

func (r *Repository) GetCategoryByIDForStoreForUser(ctx context.Context, categoryID string, storeID string, userID string) (*entity.Category, error) {
	var category entity.Category
	err := r.pool.QueryRow(ctx, `
		SELECT mc.id, mc.store_id, mc.name, mc.sort_order, mc.created_at
		FROM menu_categories mc
		INNER JOIN menu_stores ms ON ms.id = mc.store_id
		WHERE mc.id = $1 AND mc.store_id = $2 AND ms.user_id = $3
	`, categoryID, storeID, userID).Scan(&category.ID, &category.StoreID, &category.Name, &category.SortOrder, &category.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *Repository) DeleteCategory(ctx context.Context, categoryID string, userID string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM menu_categories mc
		USING menu_stores ms
		WHERE mc.id = $1
			AND mc.store_id = ms.id
			AND ms.user_id = $2
	`, categoryID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrNotFound
	}
	return nil
}

func (r *Repository) CreateItem(ctx context.Context, item *entity.Item) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO menu_items (
			id, store_id, category_id, name, description, price_cents,
			promo_label, image_upload_id, active, sort_order, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, item.ID, item.StoreID, nullableString(item.CategoryID), item.Name, item.Description, item.PriceCents,
		item.PromoLabel, nullableString(item.ImageUploadID), item.Active, item.SortOrder, item.CreatedAt, item.UpdatedAt)
	return err
}

func (r *Repository) ListItemsByStoreForUser(ctx context.Context, storeID string, userID string) ([]entity.Item, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT mi.id, mi.store_id, COALESCE(mi.category_id::text, ''), COALESCE(mc.name, ''),
			mi.name, mi.description, mi.price_cents, mi.promo_label,
			COALESCE(mi.image_upload_id::text, ''), mi.active, mi.sort_order, mi.created_at, mi.updated_at
		FROM menu_items mi
		INNER JOIN menu_stores ms ON ms.id = mi.store_id
		LEFT JOIN menu_categories mc ON mc.id = mi.category_id
		WHERE mi.store_id = $1 AND ms.user_id = $2
		ORDER BY COALESCE(mc.sort_order, 2147483647) ASC, mi.sort_order ASC, mi.created_at ASC
	`, storeID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanItems(rows)
}

func (r *Repository) UpdateItem(ctx context.Context, item *entity.Item, userID string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE menu_items mi
		SET category_id = $4,
			name = $5,
			description = $6,
			price_cents = $7,
			promo_label = $8,
			image_upload_id = $9,
			active = $10,
			sort_order = $11,
			updated_at = $12
		FROM menu_stores ms
		WHERE mi.id = $1
			AND mi.store_id = $2
			AND mi.store_id = ms.id
			AND ms.user_id = $3
	`, item.ID, item.StoreID, userID, nullableString(item.CategoryID), item.Name, item.Description, item.PriceCents,
		item.PromoLabel, nullableString(item.ImageUploadID), item.Active, item.SortOrder, item.UpdatedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrNotFound
	}
	return nil
}

func (r *Repository) DeleteItem(ctx context.Context, itemID string, userID string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM menu_items mi
		USING menu_stores ms
		WHERE mi.id = $1
			AND mi.store_id = ms.id
			AND ms.user_id = $2
	`, itemID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrNotFound
	}
	return nil
}

func (r *Repository) CreateEmployee(ctx context.Context, employee *entity.Employee) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO menu_employees (id, owner_user_id, username, password_hash, active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, employee.ID, employee.OwnerUserID, employee.Username, employee.PasswordHash, employee.Active, employee.CreatedAt, employee.UpdatedAt)
	if uniqueViolation(err) {
		return entity.ErrUsernameInUse
	}
	return err
}

func (r *Repository) ListEmployeesByOwner(ctx context.Context, ownerUserID string) ([]entity.Employee, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, owner_user_id, username, password_hash, active, created_at, updated_at
		FROM menu_employees
		WHERE owner_user_id = $1
		ORDER BY created_at DESC
	`, ownerUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	employees := []entity.Employee{}
	for rows.Next() {
		employee, err := scanEmployee(rows)
		if err != nil {
			return nil, err
		}
		employees = append(employees, *employee)
	}
	return employees, rows.Err()
}

func (r *Repository) GetEmployeeByUsername(ctx context.Context, username string) (*entity.Employee, error) {
	var employee entity.Employee
	err := r.pool.QueryRow(ctx, `
		SELECT id, owner_user_id, username, password_hash, active, created_at, updated_at
		FROM menu_employees
		WHERE username = $1 AND active = true
	`, username).Scan(&employee.ID, &employee.OwnerUserID, &employee.Username, &employee.PasswordHash, &employee.Active, &employee.CreatedAt, &employee.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &employee, nil
}

func (r *Repository) CreateEmployeeSession(ctx context.Context, session *entity.EmployeeSession) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO menu_employee_sessions (id, employee_id, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, session.ID, session.EmployeeID, session.TokenHash, session.ExpiresAt, session.CreatedAt)
	return err
}

func (r *Repository) GetEmployeeByTokenHash(ctx context.Context, tokenHash string) (*entity.Employee, error) {
	var employee entity.Employee
	err := r.pool.QueryRow(ctx, `
		SELECT me.id, me.owner_user_id, me.username, me.password_hash, me.active, me.created_at, me.updated_at
		FROM menu_employee_sessions mes
		INNER JOIN menu_employees me ON me.id = mes.employee_id
		WHERE mes.token_hash = $1
			AND mes.expires_at > now()
			AND me.active = true
	`, tokenHash).Scan(&employee.ID, &employee.OwnerUserID, &employee.Username, &employee.PasswordHash, &employee.Active, &employee.CreatedAt, &employee.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrUnauthorized
	}
	if err != nil {
		return nil, err
	}
	return &employee, nil
}

func (r *Repository) GetPublicMenu(ctx context.Context, publicID string) (*entity.PublicMenu, error) {
	var store entity.Store
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, public_id, name, whatsapp_phone, payment_alias,
			COALESCE(cover_image_upload_id::text, ''), theme_preset, accent_color,
			active, created_at, updated_at
		FROM menu_stores
		WHERE public_id = $1 AND active = true
	`, publicID).Scan(&store.ID, &store.UserID, &store.PublicID, &store.Name, &store.WhatsappPhone, &store.PaymentAlias,
		&store.CoverImageID, &store.ThemePreset, &store.AccentColor, &store.Active, &store.CreatedAt, &store.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	categories, err := r.listCategories(ctx, store.ID)
	if err != nil {
		return nil, err
	}
	items, err := r.listItems(ctx, store.ID)
	if err != nil {
		return nil, err
	}

	return &entity.PublicMenu{Store: store, Categories: categories, Items: items}, nil
}

func (r *Repository) listCategories(ctx context.Context, storeID string) ([]entity.Category, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, store_id, name, sort_order, created_at
		FROM menu_categories
		WHERE store_id = $1
		ORDER BY sort_order ASC, created_at ASC
	`, storeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanCategories(rows)
}

func (r *Repository) listItems(ctx context.Context, storeID string) ([]entity.Item, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT mi.id, mi.store_id, COALESCE(mi.category_id::text, ''), COALESCE(mc.name, ''),
			mi.name, mi.description, mi.price_cents, mi.promo_label,
			COALESCE(mi.image_upload_id::text, ''), mi.active, mi.sort_order, mi.created_at, mi.updated_at
		FROM menu_items mi
		LEFT JOIN menu_categories mc ON mc.id = mi.category_id
		WHERE mi.store_id = $1 AND mi.active = true
		ORDER BY COALESCE(mc.sort_order, 2147483647) ASC, mi.sort_order ASC, mi.created_at ASC
	`, storeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanItems(rows)
}

func scanItems(rows pgx.Rows) ([]entity.Item, error) {
	items := []entity.Item{}
	for rows.Next() {
		var item entity.Item
		if err := rows.Scan(&item.ID, &item.StoreID, &item.CategoryID, &item.CategoryName, &item.Name, &item.Description, &item.PriceCents, &item.PromoLabel, &item.ImageUploadID, &item.Active, &item.SortOrder, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanCategories(rows pgx.Rows) ([]entity.Category, error) {
	categories := []entity.Category{}
	for rows.Next() {
		var category entity.Category
		if err := rows.Scan(&category.ID, &category.StoreID, &category.Name, &category.SortOrder, &category.CreatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}

type employeeScanner interface {
	Scan(dest ...any) error
}

func scanEmployee(scanner employeeScanner) (*entity.Employee, error) {
	var employee entity.Employee
	if err := scanner.Scan(&employee.ID, &employee.OwnerUserID, &employee.Username, &employee.PasswordHash, &employee.Active, &employee.CreatedAt, &employee.UpdatedAt); err != nil {
		return nil, err
	}
	return &employee, nil
}

func scanStores(rows pgx.Rows) ([]entity.Store, error) {
	stores := []entity.Store{}
	for rows.Next() {
		var store entity.Store
		if err := rows.Scan(&store.ID, &store.UserID, &store.PublicID, &store.Name, &store.WhatsappPhone, &store.PaymentAlias,
			&store.CoverImageID, &store.ThemePreset, &store.AccentColor, &store.Active, &store.CreatedAt, &store.UpdatedAt); err != nil {
			return nil, err
		}
		stores = append(stores, store)
	}
	return stores, rows.Err()
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func uniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
