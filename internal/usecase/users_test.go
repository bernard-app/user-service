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
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUseCase_CreateUserProfile(t *testing.T) {
	type args struct {
		ctx      context.Context
		user     *entity.User
		settings *entity.Settings
	}

	user := &entity.User{
		Username: "test_user",
	}

	settings := &entity.Settings{
		Theme: 1,
	}

	userID := uuid.New()

	tests := []struct {
		name      string
		args      args
		mockSetup func(ms *mocks.MockStorage, mtx *mocks.MockTxManager, a args)
		want      *entity.User
		wantErr   bool
	}{
		{
			name: "success",
			args: args{
				ctx:      context.Background(),
				user:     user,
				settings: settings,
			},
			mockSetup: func(ms *mocks.MockStorage, mtx *mocks.MockTxManager, a args) {
				mtx.On("ReadWrite", a.ctx, mock.Anything).
					Return(func(ctx context.Context, fn func(ctx context.Context) error) error {
						return fn(ctx)
					}).Once()
				createdUser := &entity.User{Username: "test_user", ID: userID}
				ms.On("CreateUser", mock.Anything, a.user).Return(createdUser, nil).Once()
				ms.On("CreateSettings", mock.Anything, a.settings, createdUser.ID).Return(&entity.Settings{Theme: 1}, nil).Once()
			},
			want: &entity.User{
				Username: "test_user",
				ID:       userID,
				Settings: settings,
			},
			wantErr: false,
		},
		{
			name: "error user already exists",
			args: args{
				ctx:      context.Background(),
				user:     user,
				settings: settings,
			},
			mockSetup: func(ms *mocks.MockStorage, mtx *mocks.MockTxManager, a args) {
				mtx.On("ReadWrite", a.ctx, mock.Anything).
					Return(func(ctx context.Context, fn func(ctx context.Context) error) error {
						return fn(ctx)
					}).Once()
				ms.On("CreateUser", mock.Anything, a.user).Return(nil, usecase.ErrUserExists).Once()
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "error creating user",
			args: args{
				ctx:      context.Background(),
				user:     user,
				settings: settings,
			},
			mockSetup: func(ms *mocks.MockStorage, mtx *mocks.MockTxManager, a args) {
				mtx.On("ReadWrite", a.ctx, mock.Anything).
					Return(func(ctx context.Context, fn func(ctx context.Context) error) error {
						return fn(ctx)
					}).Once()
				ms.On("CreateUser", mock.Anything, a.user).Return(nil, errors.New("db error")).Once()
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "error settings already exist",
			args: args{
				ctx:      context.Background(),
				user:     user,
				settings: settings,
			},
			mockSetup: func(ms *mocks.MockStorage, mtx *mocks.MockTxManager, a args) {
				mtx.On("ReadWrite", a.ctx, mock.Anything).
					Return(func(ctx context.Context, fn func(ctx context.Context) error) error {
						return fn(ctx)
					}).Once()
				createdUser := &entity.User{Username: "test_user", ID: userID}
				ms.On("CreateUser", mock.Anything, a.user).Return(createdUser, nil).Once()
				ms.On("CreateSettings", mock.Anything, a.settings, createdUser.ID).Return(nil, usecase.ErrSettingsExists).Once()
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "error creating settings",
			args: args{
				ctx:      context.Background(),
				user:     user,
				settings: settings,
			},
			mockSetup: func(ms *mocks.MockStorage, mtx *mocks.MockTxManager, a args) {
				mtx.On("ReadWrite", a.ctx, mock.Anything).
					Return(func(ctx context.Context, fn func(ctx context.Context) error) error {
						return fn(ctx)
					}).Once()
				createdUser := &entity.User{Username: "test_user", ID: userID}
				ms.On("CreateUser", mock.Anything, a.user).Return(createdUser, nil).Once()
				ms.On("CreateSettings", mock.Anything, a.settings, createdUser.ID).Return(nil, errors.New("db error")).Once()
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		log := slog.New(slog.NewJSONHandler(io.Discard, nil))
		mockStorage := mocks.NewMockStorage(t)
		mockTx := mocks.NewMockTxManager(t)

		if tt.mockSetup != nil {
			tt.mockSetup(mockStorage, mockTx, tt.args)
		}

		u := usecase.UseCase{
			Log: log,
			DB:  mockStorage,
			TX:  mockTx,
		}

		got, err := u.CreateUserProfile(tt.args.ctx, tt.args.user, tt.args.settings)

		if tt.wantErr {
			require.Error(t, err)
			require.Empty(t, got)
		} else {
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		}
	}
}

func TestUseCase_UpdateUser(t *testing.T) {
	type args struct {
		ctx      context.Context
		username string
		userID   uuid.UUID
	}

	newUsername := "username"

	tests := []struct {
		name      string
		args      args
		mockSetup func(m *mocks.MockStorage, a args)
		want      *entity.User
		wantErr   bool
	}{
		{
			name: "success",
			args: args{
				ctx:      context.Background(),
				username: "test",
				userID:   uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("UpdateUserName", a.ctx, a.username, a.userID).Return(&entity.User{Username: newUsername}, nil).Once()
			},
			want: &entity.User{
				Username: newUsername,
			},
			wantErr: false,
		},
		{
			name: "db error",
			args: args{
				ctx:      context.Background(),
				username: newUsername,
				userID:   uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("UpdateUserName", a.ctx, a.username, a.userID).Return(nil, errors.New("db error")).Once()
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "error user not found",
			args: args{
				ctx:      context.Background(),
				username: newUsername,
				userID:   uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("UpdateUserName", a.ctx, a.username, a.userID).Return(nil, usecase.ErrUserNotFound).Once()
			},
			want:    nil,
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
			DB:  mockStorage,
		}

		got, err := u.UpdateUser(tt.args.ctx, tt.args.username, tt.args.userID)

		if tt.wantErr {
			require.Error(t, err)
			require.Empty(t, got)
		} else {
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		}
	}
}

func TestUseCase_UpdateUserStatus(t *testing.T) {
	type args struct {
		ctx    context.Context
		status string
		userID uuid.UUID
	}

	newStatus := "admin"

	tests := []struct {
		name      string
		args      args
		mockSetup func(m *mocks.MockStorage, a args)
		want      *entity.User
		wantErr   bool
	}{
		{
			name: "success",
			args: args{
				ctx:    context.Background(),
				status: newStatus,
				userID: uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("UpdateUserStatus", a.ctx, a.status, a.userID).Return(&entity.User{Status: newStatus}, nil).Once()
			},
			want: &entity.User{
				Status: newStatus,
			},
			wantErr: false,
		},
		{
			name: "db error",
			args: args{
				ctx:    context.Background(),
				status: newStatus,
				userID: uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("UpdateUserStatus", a.ctx, a.status, a.userID).Return(nil, errors.New("db error")).Once()
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "error user not found",
			args: args{
				ctx:    context.Background(),
				status: newStatus,
				userID: uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("UpdateUserStatus", a.ctx, a.status, a.userID).Return(nil, usecase.ErrUserNotFound).Once()
			},
			want:    nil,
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
			DB:  mockStorage,
		}

		got, err := u.UpdateUserStatus(tt.args.ctx, tt.args.status, tt.args.userID)

		if tt.wantErr {
			require.Error(t, err)
			require.Empty(t, got)
		} else {
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		}
	}
}

func TestUseCase_SoftDeleteUser(t *testing.T) {
	type args struct {
		ctx    context.Context
		userID uuid.UUID
	}

	tests := []struct {
		name      string
		args      args
		mockSetup func(m *mocks.MockStorage, a args)
		wantErr   bool
	}{
		{
			name: "success",
			args: args{
				ctx:    context.Background(),
				userID: uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("SoftDelete", a.ctx, a.userID).Return(nil).Once()
			},
			wantErr: false,
		},
		{
			name: "db error",
			args: args{
				ctx:    context.Background(),
				userID: uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("SoftDelete", a.ctx, a.userID).Return(errors.New("db error")).Once()
			},
			wantErr: true,
		},
		{
			name: "error user not found",
			args: args{
				ctx:    context.Background(),
				userID: uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("SoftDelete", a.ctx, a.userID).Return(usecase.ErrUserNotFound).Once()
			},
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
			DB:  mockStorage,
		}

		err := u.SoftDeleteUser(tt.args.ctx, tt.args.userID)

		if tt.wantErr {
			require.Error(t, err)
		} else {
			require.NoError(t, err)
		}
	}
}

func TestUseCase_GetUser(t *testing.T) {
	type args struct {
		ctx    context.Context
		userID uuid.UUID
	}

	testUserID := uuid.New()

	tests := []struct {
		name      string
		args      args
		mockSetup func(m *mocks.MockStorage, a args)
		want      *entity.User
		wantErr   bool
	}{
		{
			name: "success",
			args: args{
				ctx:    context.Background(),
				userID: testUserID,
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("GetUser", a.ctx, a.userID).Return(&entity.User{ID: a.userID}, nil).Once()
			},
			want: &entity.User{
				ID: testUserID,
			},
			wantErr: false,
		},
		{
			name: "db error",
			args: args{
				ctx:    context.Background(),
				userID: uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("GetUser", a.ctx, a.userID).Return(nil, errors.New("db error")).Once()
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "error user not found",
			args: args{
				ctx:    context.Background(),
				userID: uuid.New(),
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("GetUser", a.ctx, a.userID).Return(nil, usecase.ErrUserNotFound).Once()
			},
			want:    nil,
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
			DB:  mockStorage,
		}

		got, err := u.GetUser(tt.args.ctx, tt.args.userID)

		if tt.wantErr {
			require.Error(t, err)
			require.Empty(t, got)
		} else {
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		}
	}
}

func TestUseCase_GetUsersList(t *testing.T) {
	type args struct {
		ctx    context.Context
		limit  uint64
		offset uint64
	}

	tests := []struct {
		name      string
		args      args
		mockSetup func(m *mocks.MockStorage, a args)
		want      []*entity.User
		wantErr   bool
	}{
		{
			name: "success",
			args: args{
				ctx:    context.Background(),
				limit:  1,
				offset: 1,
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("GetUsersList", a.ctx, a.limit, a.offset).Return([]*entity.User{{Username: "1"}}, nil).Once()
			},
			want: []*entity.User{
				{
					Username: "1",
				},
			},
			wantErr: false,
		},
		{
			name: "db error",
			args: args{
				ctx:    context.Background(),
				limit:  1,
				offset: 1,
			},
			mockSetup: func(m *mocks.MockStorage, a args) {
				m.On("GetUsersList", a.ctx, a.limit, a.offset).Return(nil, errors.New("db error")).Once()
			},
			want:    nil,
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
			DB:  mockStorage,
		}

		got, err := u.GetUsersList(tt.args.ctx, tt.args.limit, tt.args.offset)

		if tt.wantErr {
			require.Error(t, err)
			require.Empty(t, got)
		} else {
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		}
	}
}
