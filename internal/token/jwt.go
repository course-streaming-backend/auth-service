package token

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateAccessToken(user JwtUser) (string, error) {
	secret := []byte(os.Getenv("JWT_SECRET"))
	now := time.Now()

	accessClaims := userAccessClaims{
		UserAccessData: UserAccessData{
			UserID:   user.ID,
			Username: user.Username,
			Email:    user.Email,
			Name:     user.Name,
			Phone:    user.Phone,
			Scope:    SCOPE_ACCESS,
		},
		RegisteredClaims: jwt.RegisteredClaims{
			Audience:  jwt.ClaimStrings{tokenAudience},
			Issuer:    tokenIssuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(5 * time.Minute)),
		},
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(secret)
	if err != nil {
		return "", err
	}

	return accessToken, nil
}
