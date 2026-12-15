package domain

import (
	"context"
	"errors"
	"time"
)

const (
	SchoolRoleOperator  = "operator"
	SchoolRoleTeacher   = "teacher"
	SchoolRolePrincipal = "principal"
	SchoolRoleStudent   = "student"
)

var (
	ErrSchoolNotFound       = errors.New("sekolah tidak ditemukan")
	ErrSchoolAccessDenied   = errors.New("akses sekolah ditolak")
	ErrSchoolMemberExists   = errors.New("pengguna sudah menjadi anggota sekolah")
	ErrSchoolExists         = errors.New("NPSN sekolah sudah digunakan")
	ErrInvalidSchoolRequest = errors.New("data sekolah tidak valid")
)

type School struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	NPSN      string    `json:"npsn,omitempty"`
	Address   string    `json:"address"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SchoolMembership struct {
	ID        string    `json:"id"`
	SchoolID  string    `json:"school_id"`
	UserID    string    `json:"user_id"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateSchoolRequest struct {
	Name    string `json:"name"`
	NPSN    string `json:"npsn"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
}

type AddSchoolMemberRequest struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

type SchoolRepository interface {
	Create(ctx context.Context, input CreateSchoolRequest, operatorID string) (*School, error)
	ListForUser(ctx context.Context, userID string) ([]School, error)
	AddMember(ctx context.Context, actorID, schoolID string, input AddSchoolMemberRequest) (*SchoolMembership, error)
	ListMembers(ctx context.Context, actorID, schoolID string) ([]SchoolMembership, error)
	ListAuditLogs(ctx context.Context, actorID, schoolID string, limit int) ([]AuditLogEntry, error)
	CanManage(ctx context.Context, actorID, schoolID string) (bool, error)
}

type SchoolService interface {
	Create(ctx context.Context, actorID string, input CreateSchoolRequest) (*School, error)
	List(ctx context.Context, actorID string) ([]School, error)
	AddMember(ctx context.Context, actorID, schoolID string, input AddSchoolMemberRequest) (*SchoolMembership, error)
	ListMembers(ctx context.Context, actorID, schoolID string) ([]SchoolMembership, error)
	ListAuditLogs(ctx context.Context, actorID, schoolID string, limit int) ([]AuditLogEntry, error)
	CanManage(ctx context.Context, actorID, schoolID string) (bool, error)
}
