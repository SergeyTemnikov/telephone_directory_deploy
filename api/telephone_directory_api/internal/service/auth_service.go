package service

import (
	"context"
	"errors"
	"phone_directory_api/internal/dto"
	"phone_directory_api/internal/lib/jwt"
	"phone_directory_api/internal/repository"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo repository.UserRepository
	JwtCfg   jwt.Config
}

func NewAuthService(userRepo repository.UserRepository, jwtCfg jwt.Config) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		JwtCfg:   jwtCfg,
	}
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (*jwt.TokenPair, error) {
	dbUser, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, errors.New("invalid_credentials")
		}
		return nil, err
	}

	dbRoles, err := s.userRepo.GetRoles(ctx, dbUser.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrRoleNotFound) {
			return nil, errors.New("invalid_credentials")
		}
		return nil, err
	}

	var roles []string
	for _, r := range dbRoles {
		roles = append(roles, r.Name)
	}

	if dbUser.PasswordHash == nil {
		return nil, errors.New("invalid_credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*dbUser.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid_credentials")
	}

	if !dbUser.ActiveStatus {
		return nil, errors.New("account_disabled")
	}

	tokens, err := jwt.GenerateTokens(
		s.JwtCfg,
		dbUser.UserID,
		dbUser.ActiveStatus,
		dbUser.EndDateOfAccess,
		roles,
	)
	if err != nil {
		return nil, err
	}

	return tokens, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*jwt.TokenPair, error) {
	userID, err := jwt.VerifyRefreshToken(s.JwtCfg, refreshToken)
	if err != nil {
		return nil, err
	}

	dbUser, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.New("user_not_found")
	}

	dbRoles, err := s.userRepo.GetRoles(ctx, dbUser.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrRoleNotFound) {
			return nil, errors.New("user have no roles")
		}
		return nil, err
	}

	var roles []string
	for _, r := range dbRoles {
		roles = append(roles, r.Name)
	}

	if !dbUser.ActiveStatus {
		return nil, errors.New("account_disabled")
	}
	if time.Now().After(dbUser.EndDateOfAccess) {
		return nil, errors.New("access_expired")
	}

	return jwt.GenerateTokens(s.JwtCfg, dbUser.UserID, dbUser.ActiveStatus, dbUser.EndDateOfAccess, roles)
}

func (s *AuthService) GetUserIDFromToken(token string) (int64, error) {
	return jwt.VerifyAccessToken(s.JwtCfg, token)
}
