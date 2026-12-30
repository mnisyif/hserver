package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func HashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}

	return hash, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	return argon2id.ComparePasswordAndHash(password, hash)
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	claims := &jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(expiresIn)),
		Subject:   userID.String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", err
	}

	return ss, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	myClaim := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, myClaim, func(token *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})

	if err != nil {
		return uuid.Nil, err
	} else if claim, ok := token.Claims.(*jwt.RegisteredClaims); ok {
		parsedClaim, err := uuid.Parse(claim.Subject)
		if err != nil {
			return uuid.Nil, err
		}
		return parsedClaim, nil
	}

	return uuid.Nil, errors.New("unknown claim type")
}

func GetBearerToken(headers http.Header) (string, error) {
	bearer := headers.Get("Authorization")

	if bearer == "" {
		return "", errors.New("header not found")
	}

	parts := strings.Split(bearer, " ")
	if len(parts) < 2 {
		return "", errors.New("missing bearer and token")
	} else if len(parts) > 2 {
		return "", errors.New("malformed bearer token")
	}

	if parts[0] != "Bearer" {
		return "", errors.New("missing bearer header")
	}

	return parts[1], nil

}

func MakeRefreshToken() string {
	data := make([]byte, 32)
	rand.Read(data)

	encodedStr := hex.EncodeToString(data)
	return encodedStr
}
