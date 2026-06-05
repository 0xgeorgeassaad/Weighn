package auth

import "testing"

func TestHashPassword(t *testing.T) {
	hash, err := HashPassword("mySecret123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if hash == "" {
		t.Fatal("expected non-empty hash")
	}

	if hash == "mySecret123" {
		t.Fatal("hash must not equal plaintext password")
	}
}

func TestCheckPasswordHash_ValidPassword(t *testing.T) {
	password := "mySecret123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	ok, err := CheckPasswordHash(password, hash)
	if err != nil {
		t.Fatalf("unexpected error during compare: %v", err)
	}

	if !ok {
		t.Fatal("expected password to match hash")
	}
}

func TestCheckPasswordHash_InvalidPassword(t *testing.T) {
	password := "mySecret123"
	wrongPassword := "wrongPassword"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	ok, err := CheckPasswordHash(wrongPassword, hash)
	if err != nil {
		t.Fatalf("unexpected error during compare: %v", err)
	}

	if ok {
		t.Fatal("expected password mismatch")
	}
}

func TestCheckPasswordHash_InvalidHash(t *testing.T) {
	ok, err := CheckPasswordHash("password", "not-a-valid-hash")
	if err == nil {
		t.Fatal("expected error for invalid hash input")
	}
	if ok {
		t.Fatal("expected comparison to fail")
	}
}
