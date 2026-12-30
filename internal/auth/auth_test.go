package auth

import (
	"github.com/google/uuid"
	"net/http"
	"testing"
	"time"
)

// fixtureHash was generated once, outside the test, for fixturePassword.
// It is a literal so the tests do not depend on HashPassword being correct.
const (
	fixturePassword = "s3cret-pass"
	fixtureHash     = "$argon2id$v=19$m=65536,t=1,p=32$rw4/un8KQgCqcXB6/D4ryA$ZgdouwavgvQa0DAMH20CBWy6PMOBE5EGm03NroBSiI8"
)

func TestHashPass(t *testing.T) {
	hash1, err := HashPassword("password")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hash2, err := HashPassword("password")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if hash1 == hash2 {
		t.Fatalf("expected different hashes due to salting, got identical")
	}

	if hash1 == "password" {
		t.Errorf("hash should not equal the plain password")
	}
}

func TestCheckPasswordHash(t *testing.T) {
	tests := []struct {
		name     string
		password string
		hash     string
		want     bool
		wantErr  bool
	}{
		{
			name:     "matching password",
			password: fixturePassword,
			hash:     fixtureHash,
			want:     true,
		},
		{
			name:     "wrong password",
			password: "wrong-pass",
			hash:     fixtureHash,
			want:     false,
		},
		{
			name:     "empty password",
			password: "",
			hash:     fixtureHash,
			want:     false,
		},
		{
			name:     "malformed hash",
			password: fixturePassword,
			hash:     "not-a-hash",
			want:     false,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CheckPasswordHash(tt.password, tt.hash)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("CheckPasswordHash() error = nil, want an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("CheckPasswordHash() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("CheckPasswordHash() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestProperJWT(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "MySecret"
	token, err := MakeJWT(userID, tokenSecret, time.Minute)

	if err != nil {
		t.Fatalf("failed to make jwt token: %v", err)
	}

	parsedID, err := ValidateJWT(token, tokenSecret)
	if err != nil {
		t.Fatalf("failed to validate token: %v", err)
	}

	if userID != parsedID {
		t.Fatalf("got: %s, want: %s", parsedID, userID)
	}
}

func TestExpiredJWT(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "MySecret"
	token, err := MakeJWT(userID, tokenSecret, -time.Minute)

	if err != nil {
		t.Fatalf("failed to make jwt token: %v", err)
	}

	_, err = ValidateJWT(token, tokenSecret)
	if err == nil {
		t.Fatalf("expected error for expired token, got nil")
	}
}

func TestWrongSecret(t *testing.T) {
	userID := uuid.New()
	tokenSecret := "MySecret"
	token, err := MakeJWT(userID, tokenSecret, time.Minute)

	if err != nil {
		t.Fatalf("failed to make jwt token: %v", err)
	}

	_, err = ValidateJWT(token, "MySecret2")
	if err == nil {
		t.Fatalf("expected error for wrong token, got nil")
	}

}

func TestGetBearerToken(t *testing.T) {
	expected := "secret_token"
	headers := http.Header{}
	headers.Set("Authorization", "Bearer "+expected)

	recieved, err := GetBearerToken(headers)

	if err != nil {
		t.Fatalf("failed to get bearer token: %v", err)
	}

	if expected != recieved {
		t.Fatalf("Expected: %s, Recieved: %s", expected, recieved)
	}
}
