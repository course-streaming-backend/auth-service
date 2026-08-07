package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID                        uuid.UUID  `json:"id"`
	Name                      string     `json:"name"`
	Username                  string     `json:"username"`
	IsSuspended               string     `json:"is_suspended"`
	Email                     string     `json:"email"`
	TwoFaEnabled              bool       `json:"two_fa_enabled"`
	TwoFaEncryptionKeyVersion int        `json:"two_fa_encryption_key_version"`
	VerifiedAt                *time.Time `json:"verified_at"`
	PhoneNumber               *int       `json:"phone_number"`
}
