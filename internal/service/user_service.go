package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"backend/internal/models"
	"backend/internal/repository"
	"go.uber.org/zap"
)

type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.User, error)
	GetUserByID(ctx context.Context, id int64) (*models.User, error)
	UpdateUser(ctx context.Context, id int64, req models.UpdateUserRequest) (*models.User, error)
	DeleteUser(ctx context.Context, id int64) error
	ListUsers(ctx context.Context, page, pageSize int) (*models.UserListResponse, error)
}

type userService struct {
	repo   repository.UserRepository
	logger *zap.Logger
}

func NewUserService(repo repository.UserRepository, logger *zap.Logger) UserService {
	return &userService{
		repo:   repo,
		logger: logger,
	}
}

func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.User, error) {
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		s.logger.Error("invalid date format", zap.Error(err))
		return nil, errors.New("invalid date format, expected YYYY-MM-DD")
	}

	dbUser, err := s.repo.Create(ctx, req.Name, dob)
	if err != nil {
		s.logger.Error("failed to create user", zap.Error(err))
		return nil, err
	}

	user := &models.User{
		ID:   dbUser.ID,
		Name: dbUser.Name,
		DOB:  dbUser.Dob,
	}

	s.logger.Info("user created", zap.Int64("user_id", user.ID))
	return user, nil
}

func (s *userService) GetUserByID(ctx context.Context, id int64) (*models.User, error) {
	dbUser, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			s.logger.Warn("user not found", zap.Int64("user_id", id))
			return nil, errors.New("user not found")
		}
		s.logger.Error("failed to get user", zap.Error(err))
		return nil, err
	}

	user := &models.User{
		ID:   dbUser.ID,
		Name: dbUser.Name,
		DOB:  dbUser.Dob,
	}

	return user, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int64, req models.UpdateUserRequest) (*models.User, error) {
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		s.logger.Error("invalid date format", zap.Error(err))
		return nil, errors.New("invalid date format, expected YYYY-MM-DD")
	}

	dbUser, err := s.repo.Update(ctx, id, req.Name, dob)
	if err != nil {
		if err == sql.ErrNoRows {
			s.logger.Warn("user not found for update", zap.Int64("user_id", id))
			return nil, errors.New("user not found")
		}
		s.logger.Error("failed to update user", zap.Error(err))
		return nil, err
	}

	user := &models.User{
		ID:   dbUser.ID,
		Name: dbUser.Name,
		DOB:  dbUser.Dob,
	}

	s.logger.Info("user updated", zap.Int64("user_id", id))
	return user, nil
}

func (s *userService) DeleteUser(ctx context.Context, id int64) error {
	// Check if user exists first
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			s.logger.Warn("user not found for deletion", zap.Int64("user_id", id))
			return errors.New("user not found")
		}
		s.logger.Error("failed to check user existence", zap.Error(err))
		return err
	}

	err = s.repo.Delete(ctx, id)
	if err != nil {
		s.logger.Error("failed to delete user", zap.Error(err))
		return err
	}

	s.logger.Info("user deleted", zap.Int64("user_id", id))
	return nil
}

func (s *userService) ListUsers(ctx context.Context, page, pageSize int) (*models.UserListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	limit := int32(pageSize)
	offset := int32((page - 1) * pageSize)

	users, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		s.logger.Error("failed to list users", zap.Error(err))
		return nil, err
	}

	total, err := s.repo.Count(ctx)
	if err != nil {
		s.logger.Error("failed to count users", zap.Error(err))
		return nil, err
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	userResponses := make([]models.UserResponse, len(users))
	for i, u := range users {
		user := &models.User{
			ID:   u.ID,
			Name: u.Name,
			DOB:  u.Dob,
		}
		userResponses[i] = user.ToResponse(true)
	}

	return &models.UserListResponse{
		Users:      userResponses,
		Total:      int(total),
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

