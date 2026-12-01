package store

import (
	"context"
	"errors"

	"github.com/SupiDupiToll/fyndo/server/internal/auth"
	"github.com/SupiDupiToll/fyndo/server/internal/model"
	"github.com/jackc/pgx/v5"
)

type User struct {
	ID                 string          `json:"id" db:"id"`
	StackUserID        string          `json:"stackUserId" db:"stack_user_id"`
	Email              string          `json:"email" db:"email"`
	DisplayName        string          `json:"displayName" db:"display_name"`
	Role               string          `json:"role" db:"role"`
	SellerName         *string         `json:"sellerName" db:"seller_name"`
	SellerBalanceCents int             `json:"sellerBalanceCents" db:"seller_balance_cents"`
	PosSettings        model.JSON      `json:"posSettings" db:"pos_settings"`
	CreatedAt          model.Timestamp `json:"createdAt" db:"created_at"`
}

const userColumns = `id, "stackUserId" AS stack_user_id, email, "displayName" AS display_name,
	role, "sellerName" AS seller_name, "sellerBalanceCents" AS seller_balance_cents,
	"posSettings" AS pos_settings, "createdAt" AS created_at`

// SyncUser bildet die bisherige Logik aus `upsertUserFromStackUser` ab.
func (s *Store) SyncUser(ctx context.Context, claims auth.Claims, isAdminEmail func(string) bool) (User, error) {
	email := claims.Email
	if email == "" {
		return User{}, errors.New("token ohne email")
	}

	displayName := claims.Name
	if displayName == "" {
		displayName = email
	}

	var existingRole string
	err := s.pool.QueryRow(ctx, `SELECT role FROM "User" WHERE "stackUserId" = $1`, claims.Subject).Scan(&existingRole)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return User{}, err
	}

	role := "USER"
	switch {
	case existingRole == "SUPER_ADMIN" || existingRole == "SELLER":
		role = existingRole
	case isAdminEmail(email):
		role = "SUPER_ADMIN"
	}

	rows, err := s.pool.Query(ctx, `
		INSERT INTO "User" (id, "stackUserId", email, "displayName", role)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT ("stackUserId") DO UPDATE
			SET email = EXCLUDED.email,
			    "displayName" = EXCLUDED."displayName",
			    role = EXCLUDED.role
		RETURNING `+userColumns,
		newID(), claims.Subject, email, displayName, role)
	if err != nil {
		return User{}, err
	}
	defer rows.Close()

	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[User])
	if err != nil {
		return User{}, err
	}
	return user, nil
}

// GetUser laedt einen Nutzer per ID.
func (s *Store) GetUser(ctx context.Context, id string) (User, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+userColumns+` FROM "User" WHERE id = $1`, id)
	if err != nil {
		return User{}, err
	}
	defer rows.Close()
	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[User])
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return user, err
}

// FindUserByVendor sucht einen Verkaeufer anhand sellerName/displayName
// (case-insensitive), wie die Next-Routen es tun.
func (s *Store) FindUserByVendor(ctx context.Context, name string) (User, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+userColumns+` FROM "User"
		WHERE "sellerName" ILIKE $1 OR "displayName" ILIKE $1
		LIMIT 1`, name)
	if err != nil {
		return User{}, err
	}
	defer rows.Close()
	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[User])
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return user, err
}

// FindUserByVendorExact bildet `findFirst({ OR: [{sellerName}, {displayName}] })`
// ohne ILIKE nach (POS-Route nutzt exakte Gleichheit).
func (s *Store) FindUserByVendorExact(ctx context.Context, name string) (User, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+userColumns+` FROM "User"
		WHERE "sellerName" = $1 OR "displayName" = $1
		LIMIT 1`, name)
	if err != nil {
		return User{}, err
	}
	defer rows.Close()
	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[User])
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return user, err
}

func (s *Store) FindUserByEmail(ctx context.Context, email string) (User, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+userColumns+` FROM "User" WHERE email = $1`, email)
	if err != nil {
		return User{}, err
	}
	defer rows.Close()
	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[User])
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return user, err
}

// SellerEntry ist ein Verkaeufer inkl. Produktanzahl (Admin-Uebersicht).
type SellerEntry struct {
	User
	ProductCount int           `json:"-" db:"product_count"`
	Count        CountProducts `json:"_count" db:"-"`
}

// CountProducts bildet die Prisma-Relation `_count.products` ab.
type CountProducts struct {
	Products int `json:"products"`
}

func (s *Store) ListSellers(ctx context.Context) ([]SellerEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.id, u."stackUserId" AS stack_user_id, u.email, u."displayName" AS display_name,
		       u.role, u."sellerName" AS seller_name, u."sellerBalanceCents" AS seller_balance_cents,
		       u."posSettings" AS pos_settings, u."createdAt" AS created_at,
		       (SELECT count(*) FROM "Product" p WHERE p."sellerId" = u.id)::int AS product_count
		FROM "User" u
		WHERE u.role IN ('SELLER', 'SUPER_ADMIN')
		ORDER BY u."createdAt" DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sellers, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[SellerEntry])
	if err != nil {
		return nil, err
	}
	for index := range sellers {
		sellers[index].Count = CountProducts{Products: sellers[index].ProductCount}
	}
	return sellers, nil
}

// CreateSeller legt einen Nutzer an (Rolle SELLER).
func (s *Store) CreateSeller(ctx context.Context, stackUserID, email, displayName, sellerName string) (User, error) {
	rows, err := s.pool.Query(ctx, `
		INSERT INTO "User" (id, "stackUserId", email, "displayName", role, "sellerName")
		VALUES ($1, $2, $3, $4, 'SELLER', $5)
		RETURNING `+userColumns,
		newID(), stackUserID, email, displayName, sellerName)
	if err != nil {
		return User{}, err
	}
	defer rows.Close()
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[User])
}

// PromoteSeller macht einen bestehenden Nutzer zum Verkaeufer.
func (s *Store) PromoteSeller(ctx context.Context, id, sellerName string) (User, error) {
	rows, err := s.pool.Query(ctx, `
		UPDATE "User" SET role = 'SELLER', "sellerName" = $2
		WHERE id = $1
		RETURNING `+userColumns, id, sellerName)
	if err != nil {
		return User{}, err
	}
	defer rows.Close()
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByNameLax[User])
}

func (s *Store) UpdatePosSettings(ctx context.Context, id string, settings any) error {
	_, err := s.pool.Exec(ctx, `UPDATE "User" SET "posSettings" = $2 WHERE id = $1`, id, settings)
	return err
}

func (s *Store) AddSellerBalance(ctx context.Context, id string, cents int) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE "User" SET "sellerBalanceCents" = "sellerBalanceCents" + $2 WHERE id = $1`, id, cents)
	return err
}
