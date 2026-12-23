package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/soinvest/soinvest/backend/internal/domain"
	"github.com/soinvest/soinvest/backend/internal/domain/user"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

const userCols = `
	id, email, password_hash, name, role,
	phone, telegram, birth_date, company_name, about,
	approval_status, rejection_note, reviewed_at, created_at`

func (r *UserRepo) Create(ctx context.Context, u *user.User) error {
	if err := ensureRoles(u); err != nil {
		return err
	}
	q := Querier(ctx, r.db)
	_, err := q.ExecContext(ctx, `
		INSERT INTO users (
			id, email, password_hash, name, role,
			phone, telegram, birth_date, company_name, about,
			approval_status, rejection_note, reviewed_at, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
		u.ID, u.Email, u.PasswordHash, u.Name, u.Role,
		u.Phone, u.Telegram, u.BirthDate, u.CompanyName, u.About,
		u.ApprovalStatus, u.RejectionNote, u.ReviewedAt, u.CreatedAt,
	)
	if err != nil {
		return err
	}
	return r.replaceRoles(ctx, u.ID, u.Roles)
}

func (r *UserRepo) Update(ctx context.Context, u *user.User) error {
	if err := ensureRoles(u); err != nil {
		return err
	}
	q := Querier(ctx, r.db)
	_, err := q.ExecContext(ctx, `
		UPDATE users SET
			email=$2, password_hash=$3, name=$4, role=$5,
			phone=$6, telegram=$7, birth_date=$8,
			company_name=$9, about=$10, approval_status=$11, rejection_note=$12, reviewed_at=$13
		WHERE id=$1`,
		u.ID, u.Email, u.PasswordHash, u.Name, u.Role,
		u.Phone, u.Telegram, u.BirthDate,
		u.CompanyName, u.About, u.ApprovalStatus, u.RejectionNote, u.ReviewedAt,
	)
	if err != nil {
		return err
	}
	return r.replaceRoles(ctx, u.ID, u.Roles)
}

func ensureRoles(u *user.User) error {
	if len(u.Roles) == 0 && u.Role.Valid() {
		u.Roles = []user.Role{u.Role}
	}
	roles, active, err := user.NormalizeRoles(u.Roles, u.Role)
	if err != nil {
		return err
	}
	u.Roles = roles
	u.Role = active
	return nil
}

func (r *UserRepo) replaceRoles(ctx context.Context, userID uuid.UUID, roles []user.Role) error {
	q := Querier(ctx, r.db)
	if _, err := q.ExecContext(ctx, `DELETE FROM user_roles WHERE user_id=$1`, userID); err != nil {
		return err
	}
	for _, role := range roles {
		if _, err := q.ExecContext(ctx, `
			INSERT INTO user_roles (user_id, role) VALUES ($1,$2)
			ON CONFLICT DO NOTHING`, userID, role); err != nil {
			return err
		}
	}
	return nil
}

func (r *UserRepo) loadRoles(ctx context.Context, userID uuid.UUID) ([]user.Role, error) {
	rows, err := Querier(ctx, r.db).QueryContext(ctx, `
		SELECT role FROM user_roles WHERE user_id=$1 ORDER BY role`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []user.Role
	for rows.Next() {
		var role user.Role
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		out = append(out, role)
	}
	return out, rows.Err()
}

func (r *UserRepo) attachRoles(ctx context.Context, users ...*user.User) error {
	for _, u := range users {
		if u == nil {
			continue
		}
		roles, err := r.loadRoles(ctx, u.ID)
		if err != nil {
			return err
		}
		if len(roles) == 0 && u.Role.Valid() {
			roles = []user.Role{u.Role}
		}
		u.Roles = roles
		if !u.HasRole(u.Role) && len(roles) > 0 {
			u.Role = roles[0]
		}
	}
	return nil
}

func (r *UserRepo) Delete(ctx context.Context, id uuid.UUID) error {
	q := Querier(ctx, r.db)
	res, err := q.ExecContext(ctx, `DELETE FROM users WHERE id=$1`, id)
	if err != nil {
		return domain.Invalid("Нельзя удалить пользователя: есть связанные данные (лоты, вклады или выплаты)")
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *UserRepo) ListByRole(ctx context.Context, role user.Role) ([]*user.User, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `
		SELECT `+userCols+` FROM users u
		WHERE EXISTS (
		  SELECT 1 FROM user_roles ur
		  WHERE ur.user_id = u.id AND ur.role=$1
		)
		ORDER BY u.created_at ASC`, role)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*user.User
	for rows.Next() {
		u, err := scanUserRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.attachRoles(ctx, out...); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *UserRepo) ListAll(ctx context.Context) ([]*user.User, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `SELECT `+userCols+` FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*user.User
	for rows.Next() {
		u, err := scanUserRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.attachRoles(ctx, out...); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	q := Querier(ctx, r.db)
	row := q.QueryRowContext(ctx, `SELECT `+userCols+` FROM users WHERE email=$1`, email)
	u, err := scanUser(row)
	if err != nil {
		return nil, err
	}
	if err := r.attachRoles(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepo) FindByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	q := Querier(ctx, r.db)
	row := q.QueryRowContext(ctx, `SELECT `+userCols+` FROM users WHERE id=$1`, id)
	u, err := scanUser(row)
	if err != nil {
		return nil, err
	}
	if err := r.attachRoles(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepo) ListByApprovalStatus(ctx context.Context, status user.ApprovalStatus) ([]*user.User, error) {
	q := Querier(ctx, r.db)
	rows, err := q.QueryContext(ctx, `
		SELECT `+userCols+` FROM users u
		WHERE u.approval_status=$1
		  AND EXISTS (
		    SELECT 1 FROM user_roles ur
		    WHERE ur.user_id = u.id AND ur.role IN ('organizer','investor')
		  )
		  AND NOT EXISTS (
		    SELECT 1 FROM user_roles ur
		    WHERE ur.user_id = u.id AND ur.role IN ('club','admin')
		  )
		ORDER BY u.created_at ASC`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*user.User
	for rows.Next() {
		u, err := scanUserRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.attachRoles(ctx, out...); err != nil {
		return nil, err
	}
	return out, nil
}

func scanUser(row *sql.Row) (*user.User, error) {
	u, err := scanUserVals(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return u, err
}

func scanUserRow(rows *sql.Rows) (*user.User, error) {
	return scanUserVals(rows.Scan)
}

func scanUserVals(scan func(dest ...any) error) (*user.User, error) {
	var u user.User
	var birth, reviewed sql.NullTime
	var created time.Time
	err := scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Role,
		&u.Phone, &u.Telegram, &birth, &u.CompanyName, &u.About,
		&u.ApprovalStatus, &u.RejectionNote, &reviewed, &created,
	)
	if err != nil {
		return nil, err
	}
	if birth.Valid {
		t := birth.Time
		u.BirthDate = &t
	}
	if reviewed.Valid {
		t := reviewed.Time
		u.ReviewedAt = &t
	}
	u.CreatedAt = created
	return &u, nil
}
