package models

import (
	"time"

	"github.com/google/uuid"
)

// not needed? use gRPC instead? we'll see
type User struct {
	ID                        uuid.UUID
	Name                      string
	Username                  string
	IsSuspended               string
	Email                     string
	TwoFaEnabled              bool
	TwoFaEncryptionKeyVersion int
	VerifiedAt                *time.Time
	PhoneNumber               *int
}
