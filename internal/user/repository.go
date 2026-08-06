package user

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)


type Repository interface {
	Create (ctx context.Context, u *User) error
	GetByID(ctx context.Context, id int64)(*User, error)
}


type postgresRepo struct{
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) Repository {
	return &postgresRepo{db: db}
}

func (r *postgresRepo) Create(ctx context.Context, u *User) error{
	err := r.db.QueryRow(ctx,`INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id`,u.Name,  u.Email,).Scan(&u.ID)

		if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			return ErrEmailTaken
		}
		return err // anything else — connection issues, syntax errors — bubble up as-is
	}
	return nil
}

func (r *postgresRepo) GetByID(ctx context.Context, id int64) (*User, error) {
	u := &User{}
	err := r.db.QueryRow(ctx,
		`SELECT id, name, email FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Name, &u.Email)
	return u, err
}
