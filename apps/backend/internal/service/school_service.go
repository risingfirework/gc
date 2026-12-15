package service

import (
	"context"
	"strings"

	"tka/apps/backend/internal/domain"
)

type SchoolServiceImpl struct {
	repository domain.SchoolRepository
}

func NewSchoolService(repository domain.SchoolRepository) *SchoolServiceImpl {
	return &SchoolServiceImpl{repository: repository}
}

func (s *SchoolServiceImpl) Create(ctx context.Context, actorID string, input domain.CreateSchoolRequest) (*domain.School, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.NPSN = strings.TrimSpace(input.NPSN)
	input.Address = strings.TrimSpace(input.Address)
	input.Phone = strings.TrimSpace(input.Phone)
	input.Email = strings.TrimSpace(strings.ToLower(input.Email))
	if input.Name == "" {
		return nil, domain.ErrInvalidSchoolRequest
	}
	return s.repository.Create(ctx, input, actorID)
}

func (s *SchoolServiceImpl) List(ctx context.Context, actorID string) ([]domain.School, error) {
	return s.repository.ListForUser(ctx, actorID)
}

func (s *SchoolServiceImpl) AddMember(ctx context.Context, actorID, schoolID string, input domain.AddSchoolMemberRequest) (*domain.SchoolMembership, error) {
	input.UserID = strings.TrimSpace(input.UserID)
	input.Role = strings.TrimSpace(strings.ToLower(input.Role))
	switch input.Role {
	case domain.SchoolRoleTeacher, domain.SchoolRolePrincipal, domain.SchoolRoleStudent:
	default:
		return nil, domain.ErrInvalidSchoolRequest
	}
	if input.UserID == "" || schoolID == "" {
		return nil, domain.ErrInvalidSchoolRequest
	}
	return s.repository.AddMember(ctx, actorID, schoolID, input)
}

func (s *SchoolServiceImpl) ListMembers(ctx context.Context, actorID, schoolID string) ([]domain.SchoolMembership, error) {
	if strings.TrimSpace(schoolID) == "" {
		return nil, domain.ErrInvalidSchoolRequest
	}
	return s.repository.ListMembers(ctx, actorID, schoolID)
}

func (s *SchoolServiceImpl) ListAuditLogs(ctx context.Context, actorID, schoolID string, limit int) ([]domain.AuditLogEntry, error) {
	if strings.TrimSpace(schoolID) == "" {
		return nil, domain.ErrInvalidSchoolRequest
	}
	return s.repository.ListAuditLogs(ctx, actorID, schoolID, limit)
}

func (s *SchoolServiceImpl) CanManage(ctx context.Context, actorID, schoolID string) (bool, error) {
	return s.repository.CanManage(ctx, actorID, schoolID)
}
