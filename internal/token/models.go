package token

import (
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	tokenIssuer   = "auth-service"
	tokenAudience = "course-streaming"

	SCOPE_ACCESS        = "access"
	SCOPE_2FA_CHALLENGE = "2fa_challenge"
)

type UserAccessData struct {
	UserID   uuid.UUID `json:"id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
	Name     string    `json:"name"`
	Phone    string    `json:"phone"`
	Scope    string    `json:"scope"`
	// Permissions []string  `json:"permissions"` // is this needed???
}

type userAccessClaims struct {
	UserAccessData
	jwt.RegisteredClaims
}

type JwtUser struct {
	ID       uuid.UUID `json:"id"`
	RoleID   int       `json:"role_id"`
	Phone    string    `json:"phone"`
	Email    string    `json:"email"`
	Username string    `json:"username"`
	Name     string    `json:"name"`
}
