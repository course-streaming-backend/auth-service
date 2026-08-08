package service

import (
	"strconv"

	authv1 "github.com/course-streaming-backend/auth-service/gen/auth/v1"
	"github.com/course-streaming-backend/auth-service/internal/models"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func ToProtoUser(u *models.User) *authv1.User {
	if u == nil {
		return nil
	}

	p := &authv1.User{
		Id:           u.ID.String(),
		Email:        u.Email,
		Username:     u.Username,
		IsSuspended:  isTruthy(u.IsSuspended),
		TwoFaEnabled: u.TwoFaEnabled,
	}

	if u.PhoneNumber != nil {
		phone := strconv.Itoa(*u.PhoneNumber)
		p.Phone = &phone
	}

	if u.VerifiedAt != nil {
		p.VerifiedAt = timestamppb.New(*u.VerifiedAt)
	}

	return p
}

func isTruthy(s string) bool {
	switch s {
	case "true", "1", "t":
		return true
	}
	return false
}
