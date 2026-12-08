package auth

import (
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

func TestHashAndCheckPassword(t *testing.T) {
	password := "E2Epassword123!"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	t.Logf("Hash: %s (len=%d)", hash, len(hash))

	valid, err := CheckPasswordHash(password, hash)
	if err != nil {
		t.Fatalf("CheckPasswordHash error: %v", err)
	}
	if !valid {
		t.Fatalf("CheckPasswordHash returned false for correct password")
	}
}

func TestMigrateHashArgon2(t *testing.T) {
	password := "E2Epassword123!"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}

	returned, err := MigrateHash(password, hash)
	if err != nil {
		t.Fatalf("MigrateHash error for argon2 hash: %v", err)
	}
	if returned != hash {
		t.Fatalf("MigrateHash returned different hash: got %q want %q", returned, hash)
	}
}

func TestMigrateHashWrongPassword(t *testing.T) {
	hash, err := HashPassword("correct_password")
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}

	_, err = MigrateHash("wrong_password", hash)
	if err == nil {
		t.Fatal("MigrateHash should have returned error for wrong password")
	}
}

func TestCheckPasswordHash_WrongPassword(t *testing.T) {
	hash, err := HashPassword("correct_password")
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	valid, err := CheckPasswordHash("wrong_password", hash)
	if err == nil {
		t.Fatal("expected error for wrong password")
	}
	if valid {
		t.Fatal("expected false for wrong password")
	}
}

func TestCheckPasswordHash_InvalidFormat(t *testing.T) {
	cases := []struct{ name, hash string }{
		{"too few parts", "invalid$hash"},
		{"bad version", "$argon2id$vXXX$m=65536,t=1,p=4$AAAA$BBBB"},
		{"incompatible version", "$argon2id$v=0$m=65536,t=1,p=4$AAAA$BBBB"},
		{"bad params", "$argon2id$v=19$GARBAGE$AAAA$BBBB"},
		{"bad salt b64", "$argon2id$v=19$m=65536,t=1,p=4$!!!$BBBB"},
		{"bad hash b64", "$argon2id$v=19$m=65536,t=1,p=4$AAAA$!!!"},
	}

	argon2Version := argon2.Version

	for _, tc := range cases {
		hash := tc.hash
		if tc.name == "incompatible version" {
			hash = "$argon2id$v=0$m=65536,t=1,p=4$AAAA$BBBB"
		} else if tc.name == "bad version" {
			hash = "$argon2id$vXXX$m=65536,t=1,p=4$AAAA$BBBB"
		} else if tc.name == "incompatible version" {
			hash = strings.Replace(tc.hash, "v=0", "v=0", 1)
		}
		_ = argon2Version
		t.Run(tc.name, func(t *testing.T) {
			valid, err := CheckPasswordHash("password", hash)
			if err == nil {
				t.Errorf("expected error for case %q, got valid=%v", tc.name, valid)
			}
			if valid {
				t.Errorf("expected false for case %q", tc.name)
			}
		})
	}
}

func TestCheckPasswordHash_IncompatibleVersion(t *testing.T) {
	hash, err := HashPassword("password")
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	parts := strings.Split(hash, "$")
	parts[2] = "v=0"
	badHash := strings.Join(parts, "$")

	valid, err := CheckPasswordHash("password", badHash)
	if err == nil {
		t.Fatal("expected error for incompatible version")
	}
	if valid {
		t.Fatal("expected false for incompatible version")
	}
}

func TestMigrateHash_Bcrypt(t *testing.T) {
	password := "bcryptpassword123"
	bcryptHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt.GenerateFromPassword error: %v", err)
	}

	newHash, err := MigrateHash(password, string(bcryptHash))
	if err != nil {
		t.Fatalf("MigrateHash bcrypt error: %v", err)
	}
	if !strings.HasPrefix(newHash, "$argon2id$") {
		t.Fatalf("expected argon2 hash, got %q", newHash)
	}
}

func TestMigrateHash_BcryptWrongPassword(t *testing.T) {
	bcryptHash, err := bcrypt.GenerateFromPassword([]byte("correct"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt.GenerateFromPassword error: %v", err)
	}

	_, err = MigrateHash("wrong", string(bcryptHash))
	if err == nil {
		t.Fatal("expected error for wrong bcrypt password")
	}
}
