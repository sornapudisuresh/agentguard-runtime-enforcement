package vault

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/agentguard/runtime-enforcement/backend/internal/repository"
)

var (
	ErrInvalidRequest       = errors.New("name and type are required")
	ErrInvalidCredentialType  = errors.New("invalid credential type")
	ErrCredentialInactive     = errors.New("credential is inactive")
	ErrCredentialInvalid      = errors.New("invalid credential")
	ErrOrganizationRequired   = errors.New("organization is required")
	ErrOrganizationNotFound   = errors.New("organization not found")
	ErrAlreadyInactive        = errors.New("credential already inactive")
)

type Service struct {
	repo     *repository.CredentialRepository
	authRepo *repository.AuthRepository
	crypto   *Crypto
}

func NewService(repo *repository.CredentialRepository, authRepo *repository.AuthRepository, crypto *Crypto) *Service {
	return &Service{repo: repo, authRepo: authRepo, crypto: crypto}
}

func (s *Service) Create(ctx context.Context, req models.CreateCredentialRequest, orgID string, actorID *string) (models.CreateCredentialResponse, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Type = strings.TrimSpace(req.Type)

	if req.Name == "" || req.Type == "" {
		return models.CreateCredentialResponse{}, ErrInvalidRequest
	}
	if _, ok := models.ValidCredentialTypes[req.Type]; !ok {
		return models.CreateCredentialResponse{}, ErrInvalidCredentialType
	}
	if orgID == "" {
		return models.CreateCredentialResponse{}, ErrOrganizationRequired
	}

	prefix, value, err := GenerateValue(req.Type)
	if err != nil {
		return models.CreateCredentialResponse{}, err
	}

	encrypted, err := s.crypto.Encrypt(value)
	if err != nil {
		return models.CreateCredentialResponse{}, err
	}

	cred, err := s.repo.Create(ctx, repository.CreateCredentialParams{
		OrganizationID: orgID,
		Name:           req.Name,
		Type:           req.Type,
		Prefix:         prefix,
		ValueHash:      HashValue(value),
		ValueEncrypted: encrypted,
		CreatedBy:      actorID,
	})
	if err != nil {
		return models.CreateCredentialResponse{}, err
	}

	if err := s.repo.LogUsage(ctx, cred.ID, orgID, models.UsageActionCreated, actorID, "", req.Metadata); err != nil {
		return models.CreateCredentialResponse{}, err
	}

	return models.CreateCredentialResponse{Credential: cred, Value: value}, nil
}

func (s *Service) Get(ctx context.Context, orgID, id string) (models.Credential, error) {
	return s.repo.GetByID(ctx, orgID, id)
}

func (s *Service) List(ctx context.Context, orgID string) ([]models.Credential, error) {
	return s.repo.ListByOrganization(ctx, orgID)
}

func (s *Service) Rotate(ctx context.Context, orgID, id string, actorID *string, metadata map[string]any) (models.RotateCredentialResponse, error) {
	cred, err := s.repo.GetByID(ctx, orgID, id)
	if err != nil {
		return models.RotateCredentialResponse{}, err
	}
	if cred.Status != models.CredentialStatusActive {
		return models.RotateCredentialResponse{}, ErrCredentialInactive
	}

	prefix, value, err := GenerateValue(cred.Type)
	if err != nil {
		return models.RotateCredentialResponse{}, err
	}

	encrypted, err := s.crypto.Encrypt(value)
	if err != nil {
		return models.RotateCredentialResponse{}, err
	}

	updated, err := s.repo.Rotate(ctx, orgID, id, prefix, HashValue(value), encrypted)
	if err != nil {
		return models.RotateCredentialResponse{}, err
	}

	if err := s.repo.LogUsage(ctx, id, orgID, models.UsageActionRotated, actorID, "", metadata); err != nil {
		return models.RotateCredentialResponse{}, err
	}

	return models.RotateCredentialResponse{Credential: updated, Value: value}, nil
}

func (s *Service) Deactivate(ctx context.Context, orgID, id string, actorID *string, metadata map[string]any) (models.Credential, error) {
	cred, err := s.repo.Deactivate(ctx, orgID, id)
	if err != nil {
		return cred, err
	}
	if err := s.repo.LogUsage(ctx, id, orgID, models.UsageActionDeactivated, actorID, "", metadata); err != nil {
		return cred, err
	}
	return cred, nil
}

func (s *Service) Use(ctx context.Context, orgID, id string, actorID *string, req models.UseCredentialRequest) (models.Credential, error) {
	cred, err := s.repo.GetByID(ctx, orgID, id)
	if err != nil {
		return cred, err
	}
	if cred.Status != models.CredentialStatusActive {
		return cred, ErrCredentialInactive
	}

	count, err := s.repo.IncrementUsage(ctx, orgID, id)
	if err != nil {
		return cred, err
	}
	cred.UsageCount = count

	action := models.UsageActionUsed
	if err := s.repo.LogUsage(ctx, id, orgID, action, actorID, req.Purpose, req.Metadata); err != nil {
		return cred, err
	}

	return s.repo.GetByID(ctx, orgID, id)
}

func (s *Service) Verify(ctx context.Context, req models.VerifyCredentialRequest, actorID *string) (models.Credential, error) {
	if strings.TrimSpace(req.Value) == "" {
		return models.Credential{}, ErrCredentialInvalid
	}

	cred, err := s.repo.GetByHash(ctx, HashValue(req.Value))
	if err != nil {
		if errors.Is(err, repository.ErrCredentialNotFound) {
			return models.Credential{}, ErrCredentialInvalid
		}
		return models.Credential{}, err
	}
	if cred.Status != models.CredentialStatusActive {
		return models.Credential{}, ErrCredentialInactive
	}

	count, err := s.repo.IncrementUsage(ctx, cred.OrganizationID, cred.ID)
	if err != nil {
		return cred, err
	}
	cred.UsageCount = count

	if err := s.repo.LogUsage(ctx, cred.ID, cred.OrganizationID, models.UsageActionVerified, actorID, req.Purpose, req.Metadata); err != nil {
		return cred, err
	}

	return s.repo.GetByID(ctx, cred.OrganizationID, cred.ID)
}

func (s *Service) UsageHistory(ctx context.Context, orgID, id string) ([]models.CredentialUsage, error) {
	if _, err := s.repo.GetByID(ctx, orgID, id); err != nil {
		return nil, err
	}
	return s.repo.ListUsage(ctx, orgID, id, 100)
}

func (s *Service) ResolveOrganization(ctx context.Context, slug, jwtOrgID string) (string, error) {
	if jwtOrgID != "" {
		return jwtOrgID, nil
	}
	if slug == "" {
		return "", ErrOrganizationRequired
	}
	orgID, err := s.authRepo.GetOrganizationIDBySlug(ctx, slug)
	if errors.Is(err, repository.ErrNotFound) {
		return "", fmt.Errorf("%w: %q", ErrOrganizationNotFound, slug)
	}
	return orgID, err
}
