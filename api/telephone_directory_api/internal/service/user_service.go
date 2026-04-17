package service

import (
	"context"
	"fmt"
	"phone_directory_api/internal/domain"
	"phone_directory_api/internal/dto"
	"phone_directory_api/internal/model"
	"phone_directory_api/internal/repository"

	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) Create(ctx context.Context, req dto.CreateUserRequest) (*domain.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	endDate, err := time.Parse("2006-01-02", req.EndDateOfAccess)
	if err != nil {
		return nil, err
	}

	dbUser := &model.DBUser{
		Email:           req.Email,
		PasswordHash:    stringPtr(string(hash)),
		EndDateOfAccess: endDate,
		ActiveStatus:    true,
	}

	savedUser, err := s.userRepo.Create(ctx, dbUser)
	if err != nil {
		return nil, err
	}

	for _, roleID := range req.RoleIDs {
		if err := s.userRepo.AssignRole(ctx, savedUser.UserID, roleID); err != nil {
			return nil, err
		}
	}

	dbRoles, err := s.userRepo.GetRoles(ctx, savedUser.UserID)
	if err != nil {
		return nil, err
	}

	return s.toDomain(savedUser, dbRoles), nil
}

func (s *UserService) GetAll(ctx context.Context) ([]*domain.User, error) {
	dbUsers, err := s.userRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	users := make([]*domain.User, 0, len(dbUsers))
	for _, dbUser := range dbUsers {
		roles, err := s.userRepo.GetRoles(ctx, dbUser.UserID)
		if err != nil {
			roles = []model.DBRole{}
		}
		users = append(users, s.toDomain(dbUser, roles))
	}

	return users, nil
}

func (s *UserService) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	dbUser, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	roles, err := s.userRepo.GetRoles(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.toDomain(dbUser, roles), nil
}

// internal/service/user_service.go

func (s *UserService) Update(ctx context.Context, id int64, req dto.UpdateUserRequest) (*domain.User, error) {
	current, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Email != nil {
		current.Email = *req.Email
	}
	if req.EndDateOfAccess != nil {
		endDate, err := time.Parse("2006-01-02", *req.EndDateOfAccess)
		if err != nil {
			return nil, err
		}
		current.EndDateOfAccess = endDate
	}

	if req.Password != nil && *req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("hash password: %w", err)
		}
		current.PasswordHash = stringPtr(string(hash))
	}

	if err := s.userRepo.Update(ctx, current); err != nil {
		return nil, err
	}

	roles, _ := s.userRepo.GetRoles(ctx, id)
	return s.toDomain(current, roles), nil
}

func (s *UserService) Delete(ctx context.Context, id int64) error {
	return s.userRepo.Delete(ctx, id)
}

func (s *UserService) RemoveRole(ctx context.Context, userID, roleID int64) error {
	return s.userRepo.RemoveRole(ctx, userID, roleID)
}

func (s *UserService) AssignRole(ctx context.Context, req dto.AssignRoleRequest) error {
	err := s.userRepo.AssignRole(ctx, req.UserId, req.RoleId)
	if err != nil {
		return err
	}
	return nil
}

func (s *UserService) SetActiveStatus(ctx context.Context, userID int64, active bool) error {
	err := s.userRepo.SetActiveStatus(ctx, userID, active)
	if err != nil {
		return err
	}
	return nil
}

func (s *UserService) DeactivateExpiredUsers(ctx context.Context) (int64, error) {
	now := time.Now()
	return s.userRepo.DeactivateExpiredUsers(ctx, now)
}

func (s *UserService) GetAllRoles(ctx context.Context) ([]domain.Role, error) {
	dbRoles, err := s.userRepo.GetAllRoles(ctx)
	if err != nil {
		return nil, err
	}

	roles := make([]domain.Role, len(dbRoles))
	for i, r := range dbRoles {
		roles[i] = domain.Role{
			ID:   r.RoleID,
			Name: r.Name,
		}
	}

	return roles, nil
}

func (s *UserService) toDomain(db *model.DBUser, dbRoles []model.DBRole) *domain.User {
	roles := make([]domain.Role, len(dbRoles))
	for i, r := range dbRoles {
		roles[i] = domain.Role{ID: r.RoleID, Name: r.Name}
	}

	return &domain.User{
		ID:              db.UserID,
		Email:           db.Email,
		EndDateOfAccess: db.EndDateOfAccess,
		IsActive:        db.ActiveStatus,
		Roles:           roles,
	}
}

func stringPtr(s string) *string {
	return &s
}
