package service

import (
	"context"
	"testing"

	"tka/apps/backend/internal/domain"
)

type schoolRepositoryStub struct {
	createInput domain.CreateSchoolRequest
}

func (s *schoolRepositoryStub) Create(_ context.Context, input domain.CreateSchoolRequest, _ string) (*domain.School, error) {
	s.createInput = input
	return &domain.School{Name: input.Name}, nil
}

func (s *schoolRepositoryStub) ListForUser(context.Context, string) ([]domain.School, error) {
	return nil, nil
}

func (s *schoolRepositoryStub) AddMember(context.Context, string, string, domain.AddSchoolMemberRequest) (*domain.SchoolMembership, error) {
	return nil, nil
}

func (s *schoolRepositoryStub) ListMembers(context.Context, string, string) ([]domain.SchoolMembership, error) {
	return nil, nil
}

func (s *schoolRepositoryStub) CanManage(context.Context, string, string) bool {
	return true
}

func TestSchoolServiceCreateNormalizesInput(t *testing.T) {
	repository := &schoolRepositoryStub{}
	service := NewSchoolService(repository)

	_, err := service.Create(context.Background(), "operator-id", domain.CreateSchoolRequest{
		Name:  "  SD Contoh  ",
		NPSN:  " 12345678 ",
		Email: " ADMIN@EXAMPLE.COM ",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if repository.createInput.Name != "SD Contoh" ||
		repository.createInput.NPSN != "12345678" ||
		repository.createInput.Email != "admin@example.com" {
		t.Fatalf("input was not normalized: %+v", repository.createInput)
	}
}

func TestSchoolServiceRejectsInvalidMemberRole(t *testing.T) {
	service := NewSchoolService(&schoolRepositoryStub{})

	_, err := service.AddMember(context.Background(), "operator-id", "school-id", domain.AddSchoolMemberRequest{
		UserID: "user-id",
		Role:   domain.SchoolRoleOperator,
	})
	if err != domain.ErrInvalidSchoolRequest {
		t.Fatalf("AddMember() error = %v, want %v", err, domain.ErrInvalidSchoolRequest)
	}
}
