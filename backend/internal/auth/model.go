package auth

import (
	"time"

	"github.com/google/uuid"
)

const (
	RoleAdmin  = "admin"
	RoleMember = "member"
)

type User struct {
	ID           uuid.UUID
	OrgID        uuid.UUID
	Email        string
	Role         string
	PasswordHash string
}

type Organization struct {
	ID   uuid.UUID
	Slug string
	Name string
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	OrgSlug  string `json:"org_slug"`
}

type LoginResult struct {
	User      User
	Org       Organization
	RawToken  string
	CSRFToken string
	Expires   time.Time
}
