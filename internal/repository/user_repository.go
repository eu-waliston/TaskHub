package repository

import (
	"context"
	"errors"
	"taskhub/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByID(ctx context.Context, id int) (*models.User, error)
	GetUserByUUID(ctx context.Context, uuid string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	DeleteUser(ctx context.Context, id int) error
}

type userRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) CreateUser(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (name, email, password, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id, uuid, created_at, updated_at
	`
	
	return r.db.QueryRow(ctx, query, user.Name, user.Email, user.Password, user.Role).
		Scan(&user.ID, &user.UUID, &user.CreatedAt, &user.UpdatedAt)
}

func (r *userRepository) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	query := `
		SELECT id, uuid, name, email, password, role, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	
	user := &models.User{}
	err := r.db.QueryRow(ctx, query, id).
		Scan(&user.ID, &user.UUID, &user.Name, &user.Email, &user.Password, 
			&user.Role, &user.CreatedAt, &user.UpdatedAt)
	
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	
	return user, err
}

func (r *userRepository) GetUserByUUID(ctx context.Context, uuid string) (*models.User, error) {
	query := `
		SELECT id, uuid, name, email, password, role, created_at, updated_at
		FROM users
		WHERE uuid = $1
	`
	
	user := &models.User{}
	err := r.db.QueryRow(ctx, query, uuid).
		Scan(&user.ID, &user.UUID, &user.Name, &user.Email, &user.Password, 
			&user.Role, &user.CreatedAt, &user.UpdatedAt)
	
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	
	return user, err
}

func (r *userRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT id, uuid, name, email, password, role, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	
	user := &models.User{}
	err := r.db.QueryRow(ctx, query, email).
		Scan(&user.ID, &user.UUID, &user.Name, &user.Email, &user.Password, 
			&user.Role, &user.CreatedAt, &user.UpdatedAt)
	
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	
	return user, err
}

func (r *userRepository) UpdateUser(ctx context.Context, user *models.User) error {
	query := `
		UPDATE users
		SET name = $1, email = $2, password = $3, role = $4, updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
		RETURNING updated_at
	`
	
	return r.db.QueryRow(ctx, query, user.Name, user.Email, user.Password, user.Role, user.ID).
		Scan(&user.UpdatedAt)
}

func (r *userRepository) DeleteUser(ctx context.Context, id int) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}