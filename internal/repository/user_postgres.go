package repository

import (
	"context"
	"crud/internal/domain"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	db *pgxpool.Pool
}

func NewUserRepo(db *pgxpool.Pool) *UserRepo {
	return &UserRepo{db: db}
}
func (r *UserRepo) Create(ctx context.Context, user *domain.User) error {
	query := `
	INSERT INTO users (email, name, password)
	VALUES ($1, $2, $3)
	RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query, user.Email, user.Name, user.Password).Scan(&user.Id, &user.Created_at)
	if err != nil {
		return fmt.Errorf("failed to create user")
	}
	return nil
}

func (r *UserRepo) Read(ctx context.Context) ([]domain.User, error) {
	query := `
		SELECT id, email, name, password, created_at FROM users
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to read users: %w", err)
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		err := rows.Scan(&u.Id, &u.Email, &u.Name, &u.Password, &u.Created_at)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return users, nil
}

func (r *UserRepo) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM users WHERE id = $1`

	tag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *UserRepo) Update(ctx context.Context, user *domain.User) error {
	query := `
		UPDATE users SET email = $1, name = $2, password = $3
		WHERE id = $4
	`
	tag, err := r.db.Exec(ctx, query, user.Email, user.Name, user.Password, user.Id)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// basical CRUD system
