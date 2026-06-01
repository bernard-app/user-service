package storage

import (
	"bernard-user-service/internal/domain/entity"
	"bernard-user-service/internal/usecase"
	"context"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Storage) CreateUser(ctx context.Context, user *entity.User) (*entity.User, error) {
	const op = "storage.CreateUser"

	tx := s.getEngine(ctx)
	
	query, args, err := sq.
		Insert("users").
		Columns("id", "email", "username", "status").
		Values(user.ID, user.Email, user.Username, user.Status).
		Suffix("RETURNING id, email, username, status, created_at, updated_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: cannot build query: %w", op, err)
	}

	var createdUser entity.User
	
	err = tx.QueryRow(ctx, query, args...).Scan(&createdUser.ID, &createdUser.Email, &createdUser.Username, &createdUser.Status, &createdUser.CreatedAt, &createdUser.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, fmt.Errorf("%s: %w", op, usecase.ErrUserExists)
		}
		
		return nil, fmt.Errorf("%s: cannot query row: %w", op, err)
	}

	return &createdUser, nil
}

func (s *Storage) UpdateUserName(ctx context.Context, username string, userID uuid.UUID) (*entity.User, error) {
	const op = "storage.UpdateUser"

	tx := s.getEngine(ctx)

	builder := sq.Update("users")
	
	builder = builder.Set("username", username)

	query, args, err := builder.
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": userID}).
		Suffix("RETURNING id, email, username, status, created_at, updated_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: cannot build query: %w", op, err)
	}

	var updatedUser entity.User

	err = tx.QueryRow(ctx, query, args...).Scan(&updatedUser.ID, &updatedUser.Email, &updatedUser.Username, &updatedUser.Status, &updatedUser.CreatedAt, &updatedUser.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return nil, fmt.Errorf("%s: %w", op, usecase.ErrUserNotFound)
		}
		
		return nil, fmt.Errorf("%s: cannot query row: %w", op, err)
	}

	return &updatedUser, nil
}

func (s *Storage) UpdateUserStatus(ctx context.Context, status string, userID uuid.UUID) (*entity.User, error) {
	const op = "storage.UpdateUserStatus"

	tx := s.getEngine(ctx)

	query, args, err := sq.
		Update("users").
		Set("status", status).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": userID}).
		Suffix("RETURNING id, email, username, status, created_at, updated_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: cannot build query: %w", op, err)
	}

	var user entity.User
	
	err = tx.QueryRow(ctx, query, args...).Scan(&user.ID, &user.Email, &user.Username, &user.Status, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return nil, fmt.Errorf("%s: %w", op, usecase.ErrUserNotFound)
		}
		
		return nil, fmt.Errorf("%s: cannot query row: %w", op, err)
	}
	
	return &user, nil
}

func (s *Storage) SoftDelete(ctx context.Context, userID uuid.UUID) error {
	const op = "storage.SoftDelete"

	tx := s.getEngine(ctx)
	
	query, args, err := sq.
		Update("users").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": userID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: cannot build query: %w", op, err)
	}

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return fmt.Errorf("%s: %w", op, usecase.ErrUserNotFound)
		}
		
		return fmt.Errorf("%s: cannot exec query: %w", op, err)
	}

	return nil
}

func (s *Storage) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	const op = "storage.DeleteUser"

	tx := s.getEngine(ctx)

	query, args, err := sq.
		Delete("users").
		Where(sq.Eq{"id": userID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: cannot build query: %w", op, err)
	}

	_, err = tx.Exec(ctx, query, args...)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return fmt.Errorf("%s: %w", op, usecase.ErrUserNotFound)
		}
		
		return fmt.Errorf("%s: cannot exec query: %w", op, err)
	}

	return nil
}

func (s *Storage) GetUser(ctx context.Context, userID uuid.UUID) (*entity.User, error) {
	const op = "storage.GetUser"

	tx := s.getEngine(ctx)

	query, args, err := sq.
		Select("u.id", "u.email", "u.username", "u.status", "u.created_at", "u.updated_at", "s.theme", "s.timezone", "s.lang").
		From("users u").
		Join("settings s ON u.id = s.user_id").
		Where(sq.Eq{"u.id": userID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: cannot build query: %w", op, err)
	}

	var user entity.User
	var settings entity.Settings

	err = tx.QueryRow(ctx, query, args...).Scan(&user.ID, &user.Email, &user.Username, &user.Status, &user.CreatedAt, &user.UpdatedAt, &settings.Theme, &settings.TimeZone, &settings.Language)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return nil, fmt.Errorf("%s: %w", op, usecase.ErrUserNotFound)
		}
		
		return nil, fmt.Errorf("%s: cannot query row: %w", op, err)
	}

	user.Settings = &settings

	return &user, nil
}

func (s *Storage) GetUsersList(ctx context.Context, limit, offset uint64) ([]*entity.User, error) {
	const op = "storage.GetUsersList"

	tx := s.getEngine(ctx)

	query, args, err := sq.
		Select("id, email, username, status, created_at, updated_at, deleted_at").
		From("users").
		Limit(limit).
		Offset(offset).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: cannot build query: %w", op, err)
	}

	var users []*entity.User

	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: cannot query: %w", op, err)
	}

	defer rows.Close()

	for rows.Next() {
		var user entity.User

		err = rows.Scan(&user.ID, &user.Email, &user.Username, &user.Status, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: cannot query row: %w", op, err)
		}

		users = append(users, &user)
	}

	return users, nil
} 

func (s *Storage) GetDeletedUsers(ctx context.Context, limit, offset uint64) ([]*entity.User, error) {
	const op = "storage.GetDeletedUsers"

	tx := s.getEngine(ctx)

	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	
	query, args, err := sq.
		Select("id", "email", "username", "status", "deleted_at").
		From("users").
		Where(sq.And{
			sq.NotEq{"deleted_at": nil},
			sq.Lt{"deleted_at": thirtyDaysAgo},
		}).
		Limit(limit).
		Offset(offset).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: cannot get deleted users: %w", op, err)
	}

	var users []*entity.User

	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: cannot query rows: %w", op, err)
	}

	defer rows.Close()

	for rows.Next() {
		var user entity.User

		err = rows.Scan(&user.ID, &user.Email, &user.Username, &user.Status, &user.DeletedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: cannot scan user: %w", op, err)
		}

		users = append(users, &user)
	}

	return users, nil
}