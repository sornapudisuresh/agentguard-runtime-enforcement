package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/agentguard/runtime-enforcement/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var ErrOrganizationExists = errors.New("organization already exists")

type Service struct {
	repo   *repository.AuthRepository
	tokens *TokenManager
}

func NewService(repo *repository.AuthRepository, tokens *TokenManager) *Service {
	return &Service{repo: repo, tokens: tokens}
}

type SignupInput struct {
	OrganizationName string   `json:"organization_name"`
	OrganizationSlug string   `json:"organization_slug"`
	Email            string   `json:"email"`
	Password         string   `json:"password"`
	Roles            []string `json:"roles"`
}

type LoginInput struct {
	OrganizationSlug string `json:"organization_slug"`
	Email            string `json:"email"`
	Password         string `json:"password"`
}

type RefreshInput struct {
	RefreshToken string `json:"refresh_token"`
}

func (s *Service) Signup(ctx context.Context, input SignupInput) (models.AuthResponse, error) {
	input.Email = strings.TrimSpace(strings.ToLower(input.Email))
	input.OrganizationSlug = strings.TrimSpace(strings.ToLower(input.OrganizationSlug))
	input.OrganizationName = strings.TrimSpace(input.OrganizationName)

	if err := validateSignup(input); err != nil {
		return models.AuthResponse{}, err
	}

	org, err := s.repo.CreateOrganization(ctx, input.OrganizationName, input.OrganizationSlug)
	if err != nil {
		if isUniqueViolation(err) {
			return models.AuthResponse{}, ErrOrganizationExists
		}
		return models.AuthResponse{}, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.AuthResponse{}, err
	}

	user, err := s.repo.CreateUser(ctx, org.ID, input.Email, string(hash))
	if err != nil {
		return models.AuthResponse{}, err
	}

	roles := input.Roles
	if len(roles) == 0 {
		roles = []string{models.RoleAdmin}
	}
	for _, role := range roles {
		if err := s.repo.AssignRole(ctx, user.ID, org.ID, role); err != nil {
			return models.AuthResponse{}, err
		}
	}

	user.Roles, err = s.repo.GetUserRoles(ctx, user.ID, org.ID)
	if err != nil {
		return models.AuthResponse{}, err
	}

	tokens, err := s.issueTokens(ctx, user)
	return models.AuthResponse{Tokens: tokens, User: user}, err
}

func (s *Service) Login(ctx context.Context, input LoginInput) (models.AuthResponse, error) {
	input.Email = strings.TrimSpace(strings.ToLower(input.Email))
	input.OrganizationSlug = strings.TrimSpace(strings.ToLower(input.OrganizationSlug))

	if input.Email == "" || input.Password == "" || input.OrganizationSlug == "" {
		return models.AuthResponse{}, ErrInvalidCredentials
	}

	org, err := s.repo.GetOrganizationBySlug(ctx, input.OrganizationSlug)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return models.AuthResponse{}, ErrInvalidCredentials
		}
		return models.AuthResponse{}, err
	}

	user, passwordHash, err := s.repo.GetUserByEmail(ctx, org.ID, input.Email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return models.AuthResponse{}, ErrInvalidCredentials
		}
		return models.AuthResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Password)); err != nil {
		return models.AuthResponse{}, ErrInvalidCredentials
	}

	user.Roles, err = s.repo.GetUserRoles(ctx, user.ID, org.ID)
	if err != nil {
		return models.AuthResponse{}, err
	}

	tokens, err := s.issueTokens(ctx, user)
	return models.AuthResponse{Tokens: tokens, User: user}, err
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (models.AuthResponse, error) {
	if refreshToken == "" {
		return models.AuthResponse{}, ErrInvalidToken
	}

	hash := HashRefreshToken(refreshToken)
	userID, expiresAt, revoked, err := s.repo.GetRefreshToken(ctx, hash)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return models.AuthResponse{}, ErrInvalidToken
		}
		return models.AuthResponse{}, err
	}
	if revoked || time.Now().After(expiresAt) {
		return models.AuthResponse{}, ErrInvalidToken
	}

	if err := s.repo.RevokeRefreshToken(ctx, hash); err != nil {
		return models.AuthResponse{}, err
	}

	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return models.AuthResponse{}, err
	}

	user.Roles, err = s.repo.GetUserRoles(ctx, user.ID, user.OrganizationID)
	if err != nil {
		return models.AuthResponse{}, err
	}

	tokens, err := s.issueTokens(ctx, user)
	return models.AuthResponse{Tokens: tokens, User: user}, err
}

func (s *Service) Me(ctx context.Context, userID string) (models.User, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return user, err
	}
	user.Roles, err = s.repo.GetUserRoles(ctx, user.ID, user.OrganizationID)
	return user, err
}

func (s *Service) issueTokens(ctx context.Context, user models.User) (models.TokenPair, error) {
	accessToken, expiresAt, err := s.tokens.GenerateAccessToken(user.ID, user.OrganizationID, user.Email, user.Roles)
	if err != nil {
		return models.TokenPair{}, err
	}

	rawRefresh, hash, refreshExpires, err := s.tokens.GenerateRefreshToken()
	if err != nil {
		return models.TokenPair{}, err
	}

	if err := s.repo.StoreRefreshToken(ctx, user.ID, hash, refreshExpires); err != nil {
		return models.TokenPair{}, err
	}

	return models.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		ExpiresIn:    int64(time.Until(expiresAt).Seconds()),
		TokenType:    "Bearer",
	}, nil
}

func validateSignup(input SignupInput) error {
	if input.OrganizationName == "" || input.OrganizationSlug == "" {
		return errors.New("organization_name and organization_slug are required")
	}
	if input.Email == "" {
		return errors.New("email is required")
	}
	if len(input.Password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	for _, role := range input.Roles {
		if _, ok := models.ValidRoles[role]; !ok {
			return repository.ErrInvalidRole
		}
	}
	return nil
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "duplicate key") || strings.Contains(msg, "unique constraint")
}
