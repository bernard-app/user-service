package storage

import (
	"bernard-user-service/internal/domain/entity"
	"bernard-user-service/internal/usecase"
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Storage) CreateSettings(ctx context.Context, settings *entity.Settings, userID uuid.UUID) (*entity.Settings, error) {
	const op = "storage.CreateSettngs"

	tx := s.getEngine(ctx)

	query, args, err := sq.
		Insert("settings").
		Columns("user_id", "timezone").
		Values(userID, settings.TimeZone).
		Suffix("RETURNING theme, timezone, lang").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: cannot build query: %w", op, err)
	}
	
	var createdSettings entity.Settings

	err = tx.QueryRow(ctx, query, args...).Scan(&createdSettings.Theme, &createdSettings.TimeZone, &createdSettings.Language)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, usecase.ErrSettingsExists
		}
		
		return nil, fmt.Errorf("%s: cannot query row: %w", op, err)
	}

	return &createdSettings, nil
} 

func (s *Storage) UpdateSettings(ctx context.Context, settings *entity.UpdateSettings, userID uuid.UUID) (*entity.Settings, error) {
	const op = "storage.UpdateSettings"

	tx := s.getEngine(ctx)

	builder := sq.Update("settings")

	if settings.Theme != nil {
		builder = builder.Set("theme", settings.Theme)
	}

	if settings.TimeZone != nil {
		builder = builder.Set("timezone", settings.TimeZone)
	}

	if settings.Language != nil {
		builder = builder.Set("lang", settings.Language)
	}

	query, args, err := builder.
		Where(sq.Eq{"user_id": userID}).
		Suffix("RETURNING theme, timezone, lang").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: cannot build query: %w", op, err)
	}

	var updatedSettings entity.Settings

	err = tx.QueryRow(ctx, query, args...).Scan(&updatedSettings.Theme, &updatedSettings.TimeZone, &updatedSettings.Language)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return nil, usecase.ErrSettingsNotFound
		}
		
		return nil, fmt.Errorf("%s: cannot query row: %w", op, err)
	}

	return &updatedSettings, nil
}

func (s *Storage) GetSettings(ctx context.Context, userID uuid.UUID) (*entity.Settings, error) {
	const op = "storage.GetSettings"

	tx := s.getEngine(ctx)

	query, args, err := sq.
		Select("theme", "timezone", "lang").
		From("settings").
		Where(sq.Eq{"user_id": userID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: cannot build query: %w", op, err)
	}

	var settings entity.Settings

	err = tx.QueryRow(ctx, query, args...).Scan(&settings.Theme, &settings.TimeZone, &settings.Language)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return nil, usecase.ErrSettingsNotFound
		}
		
		return nil, fmt.Errorf("%s: cannot query row: %w", op, err)
	}

	return &settings, nil
}

