package auth_test

import (
	"testing"

	"github.com/alexedwards/argon2id"
	"github.com/mnisyif/hserver/internal/auth"
)

// fixtureHash was generated once, outside the test, for fixturePassword.
// It is a literal so the tests do not depend on HashPassword being correct.
const (
	fixturePassword = "s3cret-pass"
	fixtureHash     = "$argon2id$v=19$m=65536,t=1,p=32$rw4/un8KQgCqcXB6/D4ryA$ZgdouwavgvQa0DAMH20CBWy6PMOBE5EGm03NroBSiI8"
)

func TestHashPassword(t *testing.T) {
	t.Run("does not return the plaintext password", func(t *testing.T) {
		hash, err := auth.HashPassword(fixturePassword)
		if err != nil {
			t.Fatalf("HashPassword() error = %v", err)
		}

		if hash == fixturePassword {
			t.Fatalf("HashPassword() returned the plaintext password")
		}
	})

	t.Run("salts each hash so the same password hashes differently", func(t *testing.T) {
		first, err := auth.HashPassword(fixturePassword)
		if err != nil {
			t.Fatalf("HashPassword() error = %v", err)
		}
		second, err := auth.HashPassword(fixturePassword)
		if err != nil {
			t.Fatalf("HashPassword() error = %v", err)
		}

		if first == second {
			t.Fatalf("HashPassword() produced identical hashes for the same password")
		}
	})

	t.Run("produces a hash that verifies against the password", func(t *testing.T) {
		hash, err := auth.HashPassword(fixturePassword)
		if err != nil {
			t.Fatalf("HashPassword() error = %v", err)
		}

		match, err := argon2id.ComparePasswordAndHash(fixturePassword, hash)
		if err != nil {
			t.Fatalf("ComparePasswordAndHash() error = %v", err)
		}
		if !match {
			t.Fatalf("HashPassword() output does not verify against the password")
		}
	})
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
			got, err := auth.CheckPasswordHash(tt.password, tt.hash)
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
