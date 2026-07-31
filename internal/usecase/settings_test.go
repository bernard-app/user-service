package usecase_test

import (
	"bernard-user-service/internal/domain/entity"
	"bernard-user-service/internal/usecase"
	mocks "bernard-user-service/internal/usecase/mocks"
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestUseCase_UpdateSEttings(t *testing.T) {
	type args struct {
		ctx context.Context
		update *entity.UpdateSettings
		userID uuid.UUID
	}

	newTheme := 1
	
	update := &entity.UpdateSettings{
		Theme: &newTheme,
	}
	
	tests := []struct {
		name string
		args args
		mockSetup func(m *mocks.MockStorage, a args)
		want *entity.Settings
		wantErr bool
	}{
		{
			name: "success",
			args: args{
				ctx: context.Background(),
				update: update,
				userID: uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("UpdateSettings", a.ctx, a.update, a.userID).Return(&entity.Settings{Theme: 1}, nil).Once()
			},
			want: &entity.Settings{
				Theme: 1,
			},
			wantErr: false,
		},
		{
			name: "error not found",
			args: args{
				ctx: context.Background(),
				update: update,
				userID: uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("UpdateSettings", a.ctx, a.update, a.userID).Return(nil, usecase.ErrSettingsNotFound).Once()
			},
			want: nil,
			wantErr: true,
		},
		{
			name: "db error",
			args: args{
				ctx: context.Background(),
				update: update,
				userID: uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("UpdateSettings", a.ctx, a.update, a.userID).Return(nil, errors.New("db error")).Once()
			},
			want: nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		log := slog.New(slog.NewJSONHandler(io.Discard, nil))
		mockStorage := mocks.NewMockStorage(t)

		if tt.mockSetup != nil {
			tt.mockSetup(mockStorage, tt.args)
		}

		u := usecase.UseCase{
			Log: log,
			DB: mockStorage,
		}

		got, err := u.UpdateSettings(tt.args.ctx, tt.args.update, tt.args.userID)

		if tt.wantErr {
			require.Error(t, err)
			require.Empty(t, got)
		} else {
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		}
	}
}

func TestUseCase_GetSettings(t *testing.T) {
	type args struct {
		ctx context.Context
		userID uuid.UUID
	}
	
	tests := []struct {
		name string
		args args
		mockSetup func(m *mocks.MockStorage, a args)
		want *entity.Settings
		wantErr bool
	}{
		{
			name: "success",
			args: args{
				ctx: context.Background(),
				userID: uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("GetSettings", a.ctx, a.userID).Return(&entity.Settings{Theme: 1}, nil).Once()
			},
			want: &entity.Settings{
				Theme: 1,
			},
			wantErr: false,
		},
		{
			name: "error not found",
			args: args{
				ctx: context.Background(),
				userID: uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("GetSettings", a.ctx, a.userID).Return(nil, usecase.ErrSettingsNotFound).Once()
			},
			want: nil,
			wantErr: true,
		},
		{
			name: "db error",
			args: args{
				ctx: context.Background(),
				userID: uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("GetSettings", a.ctx, a.userID).Return(nil, errors.New("db error")).Once()
			},
			want: nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		log := slog.New(slog.NewJSONHandler(io.Discard, nil))
		mockStorage := mocks.NewMockStorage(t)

		if tt.mockSetup != nil {
			tt.mockSetup(mockStorage, tt.args)
		}

		u := usecase.UseCase{
			Log: log,
			DB: mockStorage,
		}

		got, err := u.GetSettings(tt.args.ctx, tt.args.userID)

		if tt.wantErr {
			require.Error(t, err)
			require.Empty(t, got)
		} else {
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		}
	}
}